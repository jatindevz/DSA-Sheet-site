package main

import (
	"bytes"
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5"
	"net/url"
	"os"
	"strconv"
)

var expected = map[string]int{"revision": 50, "striver": 359, "babbar": 449, "patterns": 203}

func loadPlacements(data []byte) ([][]any, error) {
	rows, err := csv.NewReader(bytes.NewReader(data)).ReadAll()
	if err != nil {
		return nil, err
	}
	if len(rows) < 2 || len(rows[0]) != 7 {
		return nil, errors.New("invalid sheet snapshot")
	}
	count := map[string]int{}
	out := make([][]any, 0, len(rows)-1)
	for i, r := range rows[1:] {
		code := r[0]
		count[code]++
		pos, err := strconv.Atoi(r[2])
		if err != nil || count[code] != pos || pos > expected[code] || r[1] == "" || r[3] == "" || r[4] == "" {
			return nil, fmt.Errorf("invalid placement at row %d", i+2)
		}
		u, err := url.Parse(r[6])
		if err != nil || u.Scheme != "https" || u.User != nil {
			return nil, fmt.Errorf("invalid destination at row %d", i+2)
		}
		switch u.Host {
		case "leetcode.com", "www.geeksforgeeks.org", "www.spoj.com", "www.hackerearth.com", "www.hackerrank.com", "www.baeldung.com":
		default:
			return nil, fmt.Errorf("unknown host at row %d", i+2)
		}
		out = append(out, []any{code, r[1], pos, r[3], r[4], r[5], r[6]})
	}
	for k, n := range expected {
		if count[k] != n {
			return nil, fmt.Errorf("expected %d placements in %s", n, k)
		}
	}
	return out, nil
}
func seedSheets(ctx context.Context, tx pgx.Tx, s *snapshot) error {
	data, err := os.ReadFile("../../database/seeds/sheets.csv")
	if err != nil {
		return err
	}
	s.digest.Write(data)
	entries, err := loadPlacements(data)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `CREATE TEMP TABLE slots(sheet text,section text,position int,label text,source_key text,level text,link text) ON COMMIT DROP`)
	if err != nil {
		return err
	}
	_, err = tx.CopyFrom(ctx, pgx.Identifier{"slots"}, []string{"sheet", "section", "position", "label", "source_key", "level", "link"}, pgx.CopyFromRows(entries))
	if err != nil {
		return err
	}
	// Canonical company metadata takes precedence. Extra sources become exercises
	// in their own right, including readings and non-LeetCode problem links.
	_, err = tx.Exec(ctx, `INSERT INTO exercises(source_key,kind,title,difficulty,url,topics,sheet_only)
 SELECT source_key,'coding',(array_agg(label ORDER BY sheet,position))[1],
 (array_agg(level ORDER BY (level='Unrated'),sheet,position))[1],
 (array_agg(link ORDER BY sheet,position))[1],array_agg(DISTINCT section ORDER BY section),true FROM slots GROUP BY source_key
 ON CONFLICT(source_key) DO UPDATE SET active=true,title=excluded.title,difficulty=excluded.difficulty,url=excluded.url,topics=excluded.topics
 WHERE exercises.sheet_only;
 DELETE FROM placements;
 INSERT INTO placements(sheet,section,position,label,item)
 SELECT sheet,section,position,label,id FROM slots JOIN exercises USING(source_key)`)
	return err
}
