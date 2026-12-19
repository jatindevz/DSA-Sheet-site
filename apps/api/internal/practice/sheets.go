package practice

import (
	"github.com/jackc/pgx/v5"
)

type Sheet struct {
	Code     string   `json:"code"`
	Name     string   `json:"name"`
	Total    int      `json:"total"`
	Solved   int      `json:"solved"`
	Due      int      `json:"due"`
	Sections []string `json:"sections"`
}
type Placement struct {
	ID         string   `json:"id"`
	Title      string   `json:"title"`
	Section    string   `json:"section"`
	Position   int      `json:"position"`
	Difficulty string   `json:"difficulty"`
	Solved     bool     `json:"solved"`
	Due        string   `json:"due"`
	Version    int      `json:"version"`
	Note       bool     `json:"note"`
	Shared     []string `json:"shared"`
}

func (s Store) Sheets(code string, summary bool) (any, error) {
	plan, now, err := s.plan(false)
	if err != nil {
		return nil, err
	}
	today := now.Format(Date)
	if code == "" {
		code = plan.Sheet
	}
	if code == "" {
		code = "revision"
	}
	batch := &pgx.Batch{}
	batch.Queue(`SELECT c.code,c.name,count(*),count(*) FILTER(WHERE p.solved),count(DISTINCT x.item) FILTER(WHERE p.due<=$1::text::date),
 ARRAY(SELECT section FROM placements WHERE sheet=c.code GROUP BY section ORDER BY min(position))
 FROM curricula c JOIN placements x ON x.sheet=c.code JOIN exercises e ON e.id=x.item AND e.active
 LEFT JOIN practice_state p ON p.item=x.item GROUP BY c.code ORDER BY c.ordinal`, today)
	if !summary {
		batch.Queue(`SELECT e.id::text,x.label,x.section,x.position,e.difficulty,
 coalesce(p.solved,false),coalesce(p.due::text,''),coalesce(p.version,0),coalesce(n.body<>'' OR cardinality(n.imported_notes)>0,false),
 ARRAY(SELECT DISTINCT c.name FROM placements other JOIN curricula c ON c.code=other.sheet
   WHERE other.item=e.id AND other.sheet<>x.sheet ORDER BY c.name)
 FROM placements x JOIN exercises e ON x.item=e.id AND e.active
 LEFT JOIN practice_state p ON p.item=e.id LEFT JOIN annotations n ON n.item=e.id
 WHERE x.sheet=$1 ORDER BY x.position`, code)
	}
	results := s.Tx.SendBatch(s.Ctx, batch)
	defer results.Close()
	rows, err := results.Query()
	if err != nil {
		return nil, err
	}
	sheets, err := pgx.CollectRows(rows, pgx.RowToStructByPos[Sheet])
	if err != nil {
		return nil, err
	}
	entries := []Placement{}
	if !summary {
		rows, err = results.Query()
		if err != nil {
			return nil, err
		}
		entries, err = pgx.CollectRows(rows, pgx.RowToStructByPos[Placement])
		if err != nil {
			return nil, err
		}
	}
	if err := results.Close(); err != nil {
		return nil, err
	}
	if !summary && len(entries) == 0 && len(sheets) > 0 {
		return nil, pgx.ErrNoRows
	}
	return map[string]any{"today": today, "plan": plan, "sheets": sheets, "code": code, "entries": entries}, nil
}

func (s Store) Reviews(page int) (any, error) {
	if page < 1 || page > 10000 {
		return nil, Fault{422, "Invalid page."}
	}
	_, now, err := s.plan(false)
	if err != nil {
		return nil, err
	}
	today := now.Format(Date)
	var due, total int
	batch := &pgx.Batch{}
	batch.Queue(`SELECT count(*) FILTER(WHERE due<=$1::text::date),count(*) FROM practice_state JOIN exercises ON item=id WHERE active AND due IS NOT NULL`, today)
	batch.Queue("SELECT "+cols+join+" AND p.due IS NOT NULL ORDER BY p.due,e.title,e.id LIMIT 25 OFFSET $1", 25*(page-1))
	items, err := pageRows[Item](s, batch, &due, &total)
	return map[string]any{"today": today, "items": items, "due": due, "total": total}, err
}

func (s Store) newCoding(p Plan, n int) ([]Item, error) {
	if p.Sheet == "" {
		return s.items(` AND e.kind='coding' AND p.item IS NULL AND NOT e.sheet_only
  AND ($1='' OR $1=ANY(e.topics)) AND ($2='' OR e.difficulty=$2)
  ORDER BY e.priority DESC,e.title,e.id LIMIT $3`, p.Topic, p.Difficulty, n)
	}
	// Rank the first matching slot per exercise, even if a sheet repeats a problem.
	rows, err := s.Tx.Query(s.Ctx, "SELECT "+cols+` FROM exercises e
 JOIN (SELECT item,min(position) AS position FROM placements
       WHERE sheet=$1 AND ($2='' OR section=$2) GROUP BY item) x ON x.item=e.id
 LEFT JOIN practice_state p ON p.item=e.id
 WHERE e.active AND p.item IS NULL AND ($3='' OR e.difficulty=$3)
 ORDER BY x.position LIMIT $4`, p.Sheet, p.Topic, p.Difficulty, n)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Item])
}
