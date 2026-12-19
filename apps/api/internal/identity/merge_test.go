package identity

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jatindevz/DSA-Sheet-site/apps/api/internal/practice"
)

// Use the runtime role, including forced RLS, and leave no test learners behind.
func TestMergeGuest(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("requires a migrated test database with a catalog")
	}
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	ctx := context.Background()
	conn, err := pgx.Connect(ctx, dsn)
	must(err)
	defer conn.Close(ctx)
	tx, err := conn.Begin(ctx)
	must(err)
	defer tx.Rollback(ctx)
	rows, err := tx.Query(ctx, "SELECT id::text FROM exercises WHERE active ORDER BY id LIMIT 5")
	must(err)
	items, err := pgx.CollectRows(rows, pgx.RowTo[string])
	must(err)
	if len(items) != 5 {
		t.Fatal("missing catalog")
	}

	provider := Provider{issuer: "https://test.invalid"}
	principal := Principal{issuer: provider.issuer, subject: token()}
	session := func(secret string, guest bool) practice.Store {
		t.Helper()
		id, err := provider.Session(ctx, tx, secret, false, guest)
		must(err)
		return practice.Store{Tx: tx, Ctx: ctx, Owner: id}
	}
	// Generate a deterministic receipt collision across the two learners.
	record := func(s practice.Store, i, version, day int, outcome string) {
		t.Helper()
		s.Now = time.Date(2026, 1, day, 10, 0, 0, 0, time.UTC)
		r := practice.Result{ID: items[i], Version: version, Outcome: outcome,
			Request: fmt.Sprintf("12345678-1234-4000-8000-%06d%06d", i, version)}
		_, err := s.Record(r, outcome == "unaided")
		must(err)
	}
	note := func(s practice.Store, i, version int, body string) {
		t.Helper()
		_, err := s.SaveNote(items[i], practice.Note{Body: body, Version: version})
		must(err)
	}
	detail := func(s practice.Store, i int) map[string]any {
		t.Helper()
		v, err := s.Detail(items[i])
		must(err)
		return v.(map[string]any)
	}
	accountText, guestText := strings.Repeat("a", 8000), strings.Repeat("界", 8000)
	old, err := principal.NewSession(ctx, tx, "")
	must(err)
	member := session(old, false)
	record(member, 0, 0, 1, "solved")
	record(member, 0, 1, 4, "unaided") // next Jan 11
	record(member, 1, 0, 3, "solved")
	for version, day := range []int{1, 4, 11, 25, 55} {
		outcome := "unaided"
		if version == 0 {
			outcome = "solved"
		}
		record(member, 3, version, day, outcome)
	}
	note(member, 0, 0, accountText)
	note(member, 1, 0, "account only")
	note(member, 2, 0, "")
	note(member, 4, 0, "same")

	guestToken, err := NewGuest(ctx, tx)
	must(err)
	guest := session(guestToken, true)
	record(guest, 0, 0, 3, "solved") // next Jan 6
	record(guest, 2, 0, 5, "solved")
	record(guest, 3, 0, 5, "tried")
	note(guest, 0, 0, guestText)
	note(guest, 1, 0, "")
	note(guest, 2, 0, "guest only")
	note(guest, 4, 0, "same")

	// Check with the source owner's scope so RLS cannot hide orphaned rows.
	assertRemoved := func(owner string) {
		t.Helper()
		_, err := tx.Exec(ctx, "SELECT set_config('app.owner',$1,true)", owner)
		must(err)
		var remaining int
		must(tx.QueryRow(ctx, `SELECT
 (SELECT count(*) FROM accounts WHERE id=$1) +
 (SELECT count(*) FROM sessions WHERE owner_id=$1) +
 (SELECT count(*) FROM plans WHERE owner_id=$1) +
 (SELECT count(*) FROM attempts WHERE owner_id=$1) +
 (SELECT count(*) FROM practice_state WHERE owner_id=$1) +
 (SELECT count(*) FROM annotations WHERE owner_id=$1)`, owner).Scan(&remaining))
		if remaining != 0 {
			t.Fatalf("guest cleanup left %d source rows", remaining)
		}
	}

	// A second session must make cleanup fail closed. The failed login
	// rolls back even the copies already written to the destination.
	err = pgx.BeginFunc(ctx, tx, func(nested pgx.Tx) error {
		_, err := nested.Exec(ctx, "INSERT INTO sessions(digest,owner_id) VALUES($1,$2)", []byte(token()), guest.Owner)
		must(err)
		_, err = principal.NewSession(ctx, nested, guestToken)
		return err
	})
	if !errors.Is(err, errGuestCleanup) {
		t.Fatal("guest with another session was not protected", err)
	}
	if detail(session(guestToken, true), 0)["note"] != guestText ||
		detail(session(old, false), 0)["noteVersion"] != 1 {
		t.Fatal("cleanup failure did not roll back the transfer")
	}

	// Aborting a login after the merge must restore both the guest credential
	// and the initial account state, including note and review versions.
	savepoint, err := tx.Begin(ctx)
	must(err)
	_, err = principal.NewSession(ctx, savepoint, guestToken)
	must(err)
	must(savepoint.Rollback(ctx))
	if detail(session(guestToken, true), 0)["note"] != guestText ||
		detail(session(old, false), 0)["noteVersion"] != 1 {
		t.Fatal("failed login changed a learner")
	}
	fresh, err := principal.NewSession(ctx, tx, guestToken)
	must(err)
	assertRemoved(guest.Owner)
	if _, err = provider.Session(ctx, tx, guestToken, false, true); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatal("guest credential still valid", err)
	}
	_, err = principal.NewSession(ctx, tx, guestToken)
	must(err)
	member = session(fresh, false)
	for i, want := range []practice.Progress{
		{Version: 3, Solved: true, Streak: 1, Due: "2026-01-06", Last: "2026-01-04"},
		{Version: 1, Solved: true, Due: "2026-01-06", Last: "2026-01-03"},
		{Version: 1, Solved: true, Due: "2026-01-08", Last: "2026-01-05"},
		{Version: 6, Solved: true, Streak: 4, Last: "2026-02-24"},
	} {
		if got := detail(member, i)["progress"]; got != want {
			t.Fatalf("exercise %d: got %+v, want %+v", i, got, want)
		}
	}
	for i, want := range []string{accountText, "account only", "guest only", "", "same"} {
		v := detail(member, i)
		var copies []string
		if i == 0 {
			copies = []string{guestText}
		}
		if v["note"] != want || !slices.Equal(v["importedNotes"].([]string), copies) {
			t.Fatalf("lost or duplicated note on exercise %d", i)
		}
	}
	var dates []string
	must(tx.QueryRow(ctx, `SELECT array_agg(next_due::text ORDER BY version)
 FROM attempts WHERE item=$1`, items[0]).Scan(&dates))
	if !slices.Equal(dates, []string{"2026-01-04", "2026-01-11", "2026-01-06"}) {
		t.Fatal("lost original review dates", dates)
	}
	// Account sessions cannot be used to claim another user's data.
	other := Principal{issuer: provider.issuer, subject: token()}
	unrelated, err := other.NewSession(ctx, tx, old)
	must(err)
	if detail(session(unrelated, false), 0)["note"] != "" {
		t.Fatal("account token accepted as guest")
	}
	// A guest cookie can be presented to a different account after the first
	// login. Neither a replay nor a session outside its lifetime may import.
	expired, err := NewGuest(ctx, tx)
	must(err)
	inactive := session(expired, true)
	note(inactive, 0, 0, "expired guest")
	_, err = tx.Exec(ctx, "UPDATE sessions SET created=now()-interval '91 days' WHERE owner_id=$1", inactive.Owner)
	must(err)
	for _, stale := range []string{guestToken, expired, token()} {
		otherLogin, err := other.NewSession(ctx, tx, stale)
		must(err)
		if detail(session(otherLogin, false), 0)["note"] != "" {
			t.Fatal("stale guest token imported data into another account")
		}
	}
	// A provisioned guest without a first save has no plan. It still needs
	// cleanup, while the expired guest and all of its data must survive.
	empty, err := NewGuest(ctx, tx)
	must(err)
	var emptyID string
	hash := sha256.Sum256([]byte(empty))
	must(tx.QueryRow(ctx, "SELECT owner_id::text FROM sessions WHERE digest=$1", hash[:]).Scan(&emptyID))
	_, err = principal.NewSession(ctx, tx, empty)
	must(err)
	assertRemoved(emptyID)
	_, err = tx.Exec(ctx, "SELECT set_config('app.owner',$1,true)", inactive.Owner)
	must(err)
	if detail(inactive, 0)["note"] != "expired guest" {
		t.Fatal("unclaimed guest was modified")
	}

	// Even if the server supplies a signed-in identity as the cleanup target,
	// the database must refuse deletion. Test without a protective session.
	var protected string
	must(tx.QueryRow(ctx, "INSERT INTO accounts(issuer,subject) VALUES($1,$2) RETURNING id::text", provider.issuer, token()).Scan(&protected))
	_, err = tx.Exec(ctx, "SELECT set_config('app.owner',$1,true), set_config('app.merging_guest',$2,true)", member.Owner, protected)
	must(err)
	tag, err := tx.Exec(ctx, "DELETE FROM accounts WHERE id=$1", protected)
	must(err)
	if tag.RowsAffected() != 0 {
		t.Fatal("cleanup policy allowed deletion of a non-guest")
	}

	member = session(old, false)
	note(member, 0, 2, "updated")
	if len(detail(member, 0)["importedNotes"].([]string)) != 1 {
		t.Fatal("editing removed guest copy")
	}
	record(member, 0, 3, 6, "unaided")
	if got := detail(member, 0)["progress"].(practice.Progress); got.Due != "2026-01-20" || got.Version != 4 {
		t.Fatal("review did not continue from merged progress", got)
	}
}
