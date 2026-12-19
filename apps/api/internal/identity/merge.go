package identity

import (
	"context"
	"crypto/sha256"
	"errors"

	"github.com/jackc/pgx/v5"
)

var errGuestCleanup = errors.New("could not retire the merged guest")

// mergeGuest runs inside the verified login transaction. A guest write updates
// the same session row, so it either finishes before the claim or sees an
// expired token. A rollback restores the token as well as both histories.
func mergeGuest(ctx context.Context, tx pgx.Tx, account, secret string) error {
	key := sha256.Sum256([]byte(secret))
	var guest string
	err := tx.QueryRow(ctx, `DELETE FROM sessions s USING accounts a
 WHERE s.digest=$1 AND s.owner_id=a.id AND a.issuer='guest' AND a.supabase_user_id IS NULL
 AND s.created > now()-interval '90 days'
 RETURNING s.owner_id::text`, key[:]).Scan(&guest)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil // Stale, already claimed or not a guest token.
	}
	if err != nil {
		return err
	}

	// Read under the guest's normal RLS policy, then write under the account's.
	// No elevated role, cross-owner policy, or client-supplied learner IDs.
	if _, err = tx.Exec(ctx, "SELECT set_config('app.owner',$1,true)", guest); err != nil {
		return err
	}
	var plan, attempts, states, notes []byte
	err = tx.QueryRow(ctx, `SELECT (SELECT to_jsonb(p) FROM plans p WHERE p.owner_id=$1),
 (SELECT jsonb_agg(a) FROM attempts a WHERE a.owner_id=$1),
 (SELECT jsonb_agg(s) FROM practice_state s WHERE s.owner_id=$1),
 (SELECT jsonb_agg(n) FROM annotations n WHERE n.owner_id=$1 AND n.body<>'')`, guest).Scan(&plan, &attempts, &states, &notes)
	if err != nil {
		return err
	}
	if _, err = tx.Exec(ctx, `SELECT set_config('app.owner',$1,true),
 set_config('app.merging_guest',$2,true)`, account, guest); err != nil {
		return err
	}

	// Use the same lock as Record. A second browser may be recording a review
	// or signing into this account with its own guest history at the same time.
	batch := &pgx.Batch{}
	// A guest session may exist even if the first save never committed.
	if len(plan) == 0 {
		batch.Queue("INSERT INTO plans(owner_id) VALUES ($1) ON CONFLICT DO NOTHING", account)
	} else {
		batch.Queue(`INSERT INTO plans(owner_id,zone,track,daily,topic,difficulty,sheet,section)
 SELECT $1,zone,track,daily,topic,difficulty,sheet,section
 FROM jsonb_populate_record(NULL::plans,$2) ON CONFLICT (owner_id) DO NOTHING`, account, plan)
	}
	batch.Queue("SELECT owner_id FROM plans WHERE owner_id=$1 FOR UPDATE", account)
	if len(attempts) != 0 {
		batch.Queue(mergeAttempts, account, attempts)
	}
	if len(states) != 0 {
		batch.Queue(mergeProgress, account, states)
	}
	if len(notes) != 0 {
		batch.Queue(mergeNotes, account, notes)
	}
	if err = tx.SendBatch(ctx, batch).Close(); err != nil {
		return err
	}

	// Retire the source only after every copy succeeded. A policy refusal
	// affects zero rows and must abort the login just like a database error.
	tag, err := tx.Exec(ctx, `DELETE FROM accounts
 WHERE id=$1 AND issuer='guest' AND supabase_user_id IS NULL`, guest)
	if err != nil {
		return err
	}
	if tag.RowsAffected() != 1 {
		return errGuestCleanup
	}
	return nil
}

// Preserve timestamps, local days, original schedules and account receipts.
// Append guest versions after the current version of each shared exercise.
const mergeAttempts = `INSERT INTO attempts
 (owner_id,item,request_id,version,outcome,at_time,day,zone,prior_due,next_due,rule)
 SELECT $1,g.item,CASE WHEN a.request_id IS NULL THEN g.request_id ELSE gen_random_uuid() END,
 coalesce(p.version,0)+g.version,g.outcome,g.at_time,g.day,g.zone,g.prior_due,g.next_due,g.rule
 FROM jsonb_populate_recordset(NULL::attempts,$2) g
 LEFT JOIN practice_state p ON p.owner_id=$1 AND p.item=g.item
 LEFT JOIN attempts a ON a.owner_id=$1 AND a.request_id=g.request_id`

// Never un-solve a problem or restart a completed review sequence. For two
// active schedules, keep the earlier date and the stronger recall streak.
const mergeProgress = `INSERT INTO practice_state AS p(owner_id,item,version,solved,streak,due,last_day)
 SELECT $1,item,version,solved,streak,due,last_day
 FROM jsonb_populate_recordset(NULL::practice_state,$2)
 ON CONFLICT (owner_id,item) DO UPDATE SET
 version=p.version+excluded.version,
 solved=p.solved OR excluded.solved,
 streak=greatest(p.streak,excluded.streak),
 due=CASE WHEN greatest(p.streak,excluded.streak)=4 THEN NULL
          ELSE least(p.due,excluded.due) END,
 last_day=greatest(p.last_day,excluded.last_day)`

// A conflict can contain two full-length notes. Keep the primary editable
// and store distinct guest copies without concatenating or truncating them.
const mergeNotes = `INSERT INTO annotations AS n(owner_id,item,body,version)
 SELECT $1,item,body,version FROM jsonb_populate_recordset(NULL::annotations,$2)
 ON CONFLICT (owner_id,item) DO UPDATE SET
 body=CASE WHEN n.body='' THEN excluded.body ELSE n.body END,
 imported_notes=CASE WHEN n.body='' THEN n.imported_notes
                     ELSE array_append(n.imported_notes,excluded.body) END,
 version=n.version+excluded.version
 WHERE n.body<>excluded.body AND NOT (excluded.body=ANY(n.imported_notes))`
