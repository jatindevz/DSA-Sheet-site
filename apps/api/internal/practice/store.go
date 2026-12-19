package practice

import (
	"context"
	"errors"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

type Store struct {
	Ctx   context.Context
	Tx    pgx.Tx
	Owner string
	Now   time.Time
}
type Fault struct {
	Code    int
	Message string
}

func (f Fault) Error() string { return f.Message }

type Plan struct {
	Sheet      string `json:"sheet"`
	Track      string `json:"track"`
	Topic      string `json:"topic"`
	Difficulty string `json:"difficulty"`
	Daily      int    `json:"daily"`
	Zone       string `json:"zone"`
}

func (s Store) plan(lock bool) (Plan, time.Time, error) {
	// Public reads have no owner context. Forced row-level security hides
	// every learner's results, while the catalog and initial plan stay usable.
	p := Plan{Track: "mixed", Daily: 3, Zone: "Asia/Kolkata"}
	if s.Owner != "" {
		q := "SELECT track,topic,difficulty,daily,zone,coalesce(sheet,'') FROM plans WHERE owner_id=$1"
		if lock {
			q += " FOR UPDATE"
		}
		err := s.Tx.QueryRow(s.Ctx, q, s.Owner).Scan(&p.Track, &p.Topic, &p.Difficulty, &p.Daily, &p.Zone, &p.Sheet)
		// A first-time learner has no stored plan until the first write.
		if err != nil && (lock || !errors.Is(err, pgx.ErrNoRows)) {
			return p, time.Time{}, err
		}
	}
	tz, err := time.LoadLocation(p.Zone)
	if err != nil {
		return p, time.Time{}, err
	}
	return p, s.Now.In(tz), nil
}
func (s Store) SavePlan(p Plan) (any, error) {
	_, err := time.LoadLocation(p.Zone)
	if err != nil || p.Zone == "" || p.Zone == "Local" || p.Daily < 1 || p.Daily > 10 || !slices.Contains([]string{"mixed", "coding", "design"}, p.Track) || !slices.Contains([]string{"", "Easy", "Medium", "Hard"}, p.Difficulty) {
		return nil, Fault{422, "Check your daily limit, track, difficulty and time zone."}
	}
	if p.Track == "design" {
		p.Sheet = ""
		p.Topic = ""
		p.Difficulty = ""
	}
	if p.Track != "design" {
		var exists bool
		err = s.Tx.QueryRow(s.Ctx, `SELECT EXISTS(SELECT 1 FROM exercises e WHERE active AND kind='coding'
 AND ($2='' OR difficulty=$2) AND (
 ($3='' AND NOT e.sheet_only AND ($1='' OR $1=ANY(topics))) OR
 ($3<>'' AND EXISTS (SELECT 1 FROM placements x WHERE x.item=e.id AND x.sheet=$3 AND ($1='' OR x.section=$1)))))`, p.Topic, p.Difficulty, p.Sheet).Scan(&exists)
		if err != nil {
			return nil, err
		}
		if !exists {
			return nil, Fault{422, "No problems match this combination. Try a broader topic or difficulty."}
		}
	}
	_, err = s.Tx.Exec(s.Ctx, "UPDATE plans SET track=$2,topic=$3,difficulty=$4,daily=$5,zone=$6,sheet=NULLIF($7,'') WHERE owner_id=$1", s.Owner, p.Track, p.Topic, p.Difficulty, p.Daily, p.Zone, p.Sheet)
	return p, err
}

type Item struct {
	ID         string   `json:"id"`
	Title      string   `json:"title"`
	Kind       string   `json:"kind"`
	Difficulty string   `json:"difficulty"`
	Topics     []string `json:"topics"`
	Chapter    int      `json:"chapter"`
	Due        string   `json:"due"`
	Solved     bool     `json:"solved"`
}

const cols = `e.id::text,e.title,e.kind,e.difficulty,e.topics,e.chapter,coalesce(p.due::text,''),coalesce(p.solved,false)`

// All private joins below are isolated by forced RLS in a scoped transaction.
const join = ` FROM exercises e LEFT JOIN practice_state p ON p.item=e.id WHERE e.active `

func (s Store) items(sql string, args ...any) ([]Item, error) {
	rows, err := s.Tx.Query(s.Ctx, "SELECT "+cols+join+sql, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Item])
}

// Fetch the summary and ordered page in one network round trip. Always
// consume both results before the transaction can be reused.
func pageRows[T any](s Store, batch *pgx.Batch, totals ...any) ([]T, error) {
	results := s.Tx.SendBatch(s.Ctx, batch)
	defer results.Close()
	if err := results.QueryRow().Scan(totals...); err != nil {
		return nil, err
	}
	rows, err := results.Query()
	if err != nil {
		return nil, err
	}
	page, err := pgx.CollectRows(rows, pgx.RowToStructByPos[T])
	if err != nil {
		return nil, err
	}
	return page, results.Close()
}

func (s Store) Explore(q, kind, topic, level, company string, page int) (any, error) {
	if len(q) > 250 || page < 1 || page > 10000 {
		return nil, Fault{422, "Invalid search or page number."}
	}
	args := []any{strings.TrimSpace(q), kind, topic, level, company}
	filter := ` AND ($1='' OR strpos(lower(e.title),lower($1))>0 OR EXISTS(SELECT 1 FROM placements x WHERE x.item=e.id AND strpos(lower(x.label),lower($1))>0))
 AND ($2='' OR e.kind=$2) AND ($3='' OR $3=ANY(e.topics)) AND ($4='' OR e.difficulty=$4)
 AND ($5='' OR EXISTS(SELECT 1 FROM observations o WHERE o.company=$5 AND o.item=e.id)) `
	var total int
	// Counts do not depend on progress. Batch the page and count even for empty pages.
	batch := &pgx.Batch{}
	batch.Queue("SELECT count(*) FROM exercises e WHERE e.active "+filter, args...)
	batch.Queue("SELECT "+cols+join+filter+"ORDER BY e.kind,e.chapter,e.priority DESC,e.title,e.id LIMIT 25 OFFSET $6", append(args, 25*(page-1))...)
	items, err := pageRows[Item](s, batch, &total)
	return map[string]any{"total": total, "items": items}, err
}
func (s Store) Agenda() (any, error) {
	p, now, err := s.plan(false)
	if err != nil {
		return nil, err
	}
	today := now.Format(Date)
	var done, due int
	var next string
	active := []string{}
	if s.Owner != "" {
		err = s.Tx.QueryRow(s.Ctx, `SELECT (SELECT count(DISTINCT item) FROM attempts WHERE day=$1::text::date),
 count(*) FILTER(WHERE due<=$1::text::date),coalesce(min(due) FILTER(WHERE due>$1::text::date)::text,''),
 ARRAY(SELECT DISTINCT day::text FROM attempts WHERE day BETWEEN $1::text::date-6 AND $1::text::date ORDER BY 1)
 FROM practice_state JOIN exercises ON item=id WHERE active`, today).Scan(&done, &due, &next, &active)
		if err != nil {
			return nil, err
		}
	}
	left := max(0, p.Daily-done)
	queue := []Item{}
	if due > 0 && left > 0 {
		queue, err = s.items(" AND p.due<=$1::text::date ORDER BY p.due,e.title,e.id LIMIT $2", today, left)
		if err != nil {
			return nil, err
		}
	}
	if n := left - len(queue); n > 0 {
		// Alternate one design chapter with every two coding problems, filling
		// gaps from either track. Filters never hide an existing review.
		var coding, design []Item
		if p.Track != "design" {
			coding, err = s.newCoding(p, n)
		}
		if err != nil {
			return nil, err
		}
		if p.Track != "coding" {
			design, err = s.items(" AND e.kind='design' AND p.item IS NULL ORDER BY chapter,e.id LIMIT $1", n)
		}
		if err != nil {
			return nil, err
		}
		var prior, codeToday, designToday int
		if p.Track == "mixed" && s.Owner != "" {
			err = s.Tx.QueryRow(s.Ctx, `SELECT count(*) FILTER(WHERE day<$1::text::date),
			count(*) FILTER(WHERE day=$1::text::date AND kind='coding'),
			count(*) FILTER(WHERE day=$1::text::date AND kind='design')
			FROM attempts JOIN exercises ON id=item WHERE version=1`, today).Scan(&prior, &codeToday, &designToday)
			if err != nil {
				return nil, err
			}
		}
		queue = append(queue, mix(n, prior, codeToday, designToday, coding, design)...)
	}
	return map[string]any{"plan": p, "today": today, "done": done, "due": due, "items": queue, "next": next, "active": active}, nil
}
func (s Store) progress(id string) (Progress, error) {
	var p Progress
	err := s.Tx.QueryRow(s.Ctx, `SELECT version,solved,streak,coalesce(due::text,''),last_day::text FROM practice_state WHERE item=$1`, id).Scan(&p.Version, &p.Solved, &p.Streak, &p.Due, &p.Last)
	if errors.Is(err, pgx.ErrNoRows) {
		err = nil
	}
	return p, err
}

// Recommend unseen exercises by canonical ID, so aliases on other sheets
// never duplicate a suggestion and nothing scheduled is brought forward.
func (s Store) recommendations(item Item) ([]Item, error) {
	if item.Kind == "design" {
		return s.items(` AND e.kind='design' AND e.id<>$1 AND p.item IS NULL
 ORDER BY (e.chapter>$2) DESC, abs(e.chapter-$2), e.id LIMIT 3`, item.ID, item.Chapter)
	}
	// Some sheet-only exercises have no topic tags. Their section still
	// provides a useful relationship without creating duplicate placements.
	return s.items(` AND e.kind='coding' AND e.id<>$1 AND p.item IS NULL
 ORDER BY (SELECT count(*) FROM unnest(e.topics) topic WHERE topic=ANY($2::text[])) DESC,
 (e.id IN (SELECT peer.item FROM placements src JOIN placements peer
    ON peer.sheet=src.sheet AND peer.section=src.section WHERE src.item=$1)) DESC,
 (e.difficulty=$3) DESC, e.priority DESC, e.title, e.id LIMIT 3`, item.ID, item.Topics, item.Difficulty)
}

func (s Store) Detail(id string) (any, error) {
	var key pgtype.UUID
	if key.Scan(id) != nil {
		return nil, pgx.ErrNoRows
	}
	// A single snapshot keeps the exercise, progress and notes consistent.
	// Both private joins remain under the transaction's forced owner RLS.
	var it Item
	var p Progress
	var body, url, note string
	var imported []string
	var version int
	err := s.Tx.QueryRow(s.Ctx, `SELECT `+cols+`,e.body,e.url,coalesce(p.version,0),
 coalesce(p.streak,0),coalesce(p.last_day::text,''),coalesce(n.body,''),
 coalesce(n.version,0),coalesce(n.imported_notes,'{}'::text[])
 FROM exercises e LEFT JOIN practice_state p ON p.item=e.id
 LEFT JOIN annotations n ON n.item=e.id WHERE e.active AND e.id=$1`, key).Scan(
		&it.ID, &it.Title, &it.Kind, &it.Difficulty, &it.Topics, &it.Chapter, &it.Due, &it.Solved,
		&body, &url, &p.Version, &p.Streak, &p.Last, &note, &version, &imported)
	if err != nil {
		return nil, err
	}
	p.Due, p.Solved = it.Due, it.Solved
	today := ""
	if s.Owner != "" {
		_, now, err := s.plan(false)
		if err != nil {
			return nil, err
		}
		today = now.Format(Date)
	}
	suggestions, err := s.recommendations(it)
	if err != nil {
		return nil, err
	}
	return map[string]any{"item": it, "recommendations": suggestions, "body": body, "url": url, "progress": p, "note": note, "importedNotes": imported, "noteVersion": version, "today": today}, nil
}

type Note struct {
	Version int    `json:"version"`
	Body    string `json:"body"`
}

func (s Store) SaveNote(id string, n Note) (any, error) {
	var key pgtype.UUID
	if key.Scan(id) != nil {
		return nil, pgx.ErrNoRows
	}
	if n.Version < 0 || utf8.RuneCountInString(n.Body) > 8000 || strings.ContainsRune(n.Body, 0) {
		return nil, Fault{422, "Use up to 8,000 characters of plain text."}
	}
	var version int
	err := s.Tx.QueryRow(s.Ctx, `INSERT INTO annotations(owner_id,item,body)
 SELECT $1,id,$3 FROM exercises WHERE active AND id=$2 AND ($4::int=0 OR EXISTS(SELECT 1 FROM annotations WHERE item=$2))
 ON CONFLICT(owner_id,item) DO UPDATE SET body=excluded.body,version=annotations.version+1
 WHERE annotations.version=$4 RETURNING version`, s.Owner, key, n.Body, n.Version).Scan(&version)
	if err == pgx.ErrNoRows {
		return nil, Fault{412, "Your note changed in another tab. Compare it with your draft below."}
	}
	return map[string]int{"version": version}, err
}

type Result struct {
	ID      string `json:"id"`
	Request string `json:"request"`
	Version int    `json:"version"`
	Outcome string `json:"outcome"`
}

func (s Store) Record(r Result, review bool) (any, error) {
	var key pgtype.UUID
	if key.Scan(r.ID) != nil || key.Scan(r.Request) != nil || r.Version < 0 || review != slices.Contains([]string{"again", "help", "unaided"}, r.Outcome) {
		return nil, Fault{422, "Invalid practice submission."}
	}
	plan, now, err := s.plan(true)
	if err != nil {
		return nil, err
	}
	var old Result
	var due string
	err = s.Tx.QueryRow(s.Ctx, `SELECT item::text,version-1,outcome,coalesce(next_due::text,'') FROM attempts WHERE request_id=$1`, r.Request).Scan(&old.ID, &old.Version, &old.Outcome, &due)
	if err == nil {
		if old.ID != r.ID || old.Version != r.Version || old.Outcome != r.Outcome {
			return nil, Fault{409, "That receipt belongs to another submission."}
		}
		return map[string]string{"due": due, "receipt": r.Request}, nil
	}
	if err != pgx.ErrNoRows {
		return nil, err
	}
	var exists bool
	if err = s.Tx.QueryRow(s.Ctx, "SELECT EXISTS(SELECT 1 FROM exercises WHERE id=$1 AND active)", r.ID).Scan(&exists); err != nil {
		return nil, err
	}
	if !exists {
		return nil, pgx.ErrNoRows
	}
	p, err := s.progress(r.ID)
	if err != nil {
		return nil, err
	}
	if p.Version != r.Version {
		return nil, Fault{409, "This exercise was updated elsewhere. Check the latest review date."}
	}
	next, err := Advance(p, r.Outcome, now)
	if err != nil {
		return nil, Fault{409, err.Error()}
	}
	_, err = s.Tx.Exec(s.Ctx, `INSERT INTO practice_state(owner_id,item,version,solved,streak,due,last_day)
 VALUES($1,$2,$3,$4,$5,nullif($6,'')::date,$7::text::date)
 ON CONFLICT(owner_id,item) DO UPDATE SET version=excluded.version,solved=excluded.solved,streak=excluded.streak,due=excluded.due,last_day=excluded.last_day`, s.Owner, r.ID, next.Version, next.Solved, next.Streak, next.Due, next.Last)
	if err != nil {
		return nil, err
	}
	_, err = s.Tx.Exec(s.Ctx, `INSERT INTO attempts(owner_id,item,request_id,version,outcome,day,zone,prior_due,next_due)
 VALUES($1,$2,$3,$4,$5,$6::text::date,$7,nullif($8,'')::date,nullif($9,'')::date)`, s.Owner, r.ID, r.Request, next.Version, r.Outcome, next.Last, plan.Zone, p.Due, next.Due)
	return map[string]string{"receipt": r.Request, "due": next.Due}, err
}

type Event struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Kind    string `json:"kind"`
	Day     string `json:"day"`
	Outcome string `json:"outcome"`
	Due     string `json:"due"`
}

func (s Store) History(page int) (any, error) {
	if page < 1 || page > 10000 {
		return nil, Fault{422, "Invalid page."}
	}
	var solved, reviews, unaided, total int
	events := []Event{}
	var err error
	if s.Owner != "" {
		batch := &pgx.Batch{}
		batch.Queue(`SELECT count(DISTINCT item) FILTER(WHERE outcome='solved'),count(*) FILTER(WHERE outcome IN ('again','help','unaided')),count(*) FILTER(WHERE outcome='unaided'),count(*) FROM attempts`)
		batch.Queue(`SELECT item::text,title,kind,day::text,outcome,coalesce(next_due::text,'') FROM attempts JOIN exercises ON id=item ORDER BY at_time DESC,request_id LIMIT 25 OFFSET $1`, (page-1)*25)
		events, err = pageRows[Event](s, batch, &solved, &reviews, &unaided, &total)
	}
	return map[string]any{"events": events, "solved": solved, "reviews": reviews, "unaided": unaided, "total": total}, err
}
