// Command catalog is a one-way offline importer. No legacy code is executed.
package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/csv"
	"flag"
	"fmt"
	"hash"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
)

var problemURL = regexp.MustCompile(`^https://leetcode\.com/problems/([a-z0-9-]+)/?$`)
var meta = regexp.MustCompile(`(?m)^(slug|title): "([^"]+)"\s*$`)
var figure = regexp.MustCompile(`\./images/[^"\r\n]+\.png`)
var h1 = regexp.MustCompile(`^# [^\n]*\n`)

type exercise struct {
	key, kind, title, level, url, body string
	topics                             []string
	chapter, priority                  int
}
type snapshot struct {
	digest       hash.Hash
	items        map[string]*exercise
	observations [][]any
	figures      map[string][]byte
	chapters     int
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
func (s *snapshot) read(root, file string) []byte {
	b, err := os.ReadFile(file)
	must(err)
	rel, err := filepath.Rel(root, file)
	must(err)
	fmt.Fprintf(s.digest, "%s %x\n", filepath.ToSlash(rel), sha256.Sum256(b))
	return b
}
func (s *snapshot) csv(root, file string) {
	company := strings.TrimSuffix(filepath.Base(file), ".csv")
	rows, err := csv.NewReader(bytes.NewReader(s.read(root, file))).ReadAll()
	must(err)
	if len(rows) == 0 || strings.Join(rows[0], ",") != "ID,URL,Title,Difficulty,Acceptance %,Frequency %,Topics,Timeframe" {
		log.Fatal("Invalid header ", file)
	}
	for i, row := range rows[1:] {
		m := problemURL.FindStringSubmatch(row[1])
		if m == nil || row[2] == "" || !slices.Contains([]string{"Easy", "Medium", "Hard"}, row[3]) || !slices.Contains([]string{"30_days", "3_months", "6_months", "more_than_6m", "all"}, row[7]) {
			log.Fatalf("Invalid record %s:%d", file, i+2)
		}
		k := "leetcode:" + m[1]
		it := s.items[k]
		if it == nil {
			it = &exercise{key: k, kind: "coding", title: row[2], level: row[3], url: strings.TrimSuffix(row[1], "/"), topics: []string{}}
			s.items[k] = it
		}
		for _, topic := range strings.Split(row[6], ",") {
			t := strings.TrimSpace(topic)
			if t != "" && !slices.Contains(it.topics, t) {
				it.topics = append(it.topics, t)
			}
		}
		if row[7] == "all" {
			it.priority++
		}
		var score any
		if row[5] != "" {
			v, err := strconv.ParseFloat(strings.TrimSuffix(row[5], "%"), 64)
			must(err)
			score = v
		}
		s.observations = append(s.observations, []any{company, k, row[7], score})
	}
}
func (s *snapshot) chapter(root, file string) {
	raw := strings.ReplaceAll(string(s.read(root, file)), "\r\n", "\n")
	header, body, ok := strings.Cut(raw, "\n---\n")
	fields := map[string]string{}
	for _, m := range meta.FindAllStringSubmatch(header, -1) {
		fields[m[1]] = m[2]
	}
	key := "design:" + fields["slug"]
	if !ok || fields["slug"] == "" || fields["title"] == "" || s.items[key] != nil {
		log.Fatal("Invalid chapter ", file)
	}
	dir := filepath.Dir(file)
	index, err := strconv.Atoi(strings.SplitN(filepath.Base(dir), ".", 2)[0])
	must(err)
	body = h1.ReplaceAllString(strings.TrimSpace(body), "")
	body = figure.ReplaceAllStringFunc(body, func(ref string) string {
		if filepath.Clean(ref) != filepath.Join("images", filepath.Base(ref)) {
			log.Fatal("Invalid figure path")
		}
		data := s.read(root, filepath.Join(dir, ref))
		if !bytes.HasPrefix(data, []byte("\x89PNG\r\n\x1a\n")) {
			log.Fatal("Expected PNG")
		}
		digest := fmt.Sprintf("%x", sha256.Sum256(data))
		s.figures[digest] = data
		return "/figures/" + digest
	})
	s.items[key] = &exercise{key: key, kind: "design", title: fields["title"], topics: []string{"System design"}, chapter: index, body: body}
	s.chapters++
}
func files(root, pattern string) []string {
	list, err := filepath.Glob(filepath.Join(root, pattern))
	must(err)
	if len(list) == 0 {
		log.Fatal("Missing input ", pattern)
	}
	return list
}
func main() {
	root := flag.String("source", "", "Directory containing data/companies and public/system-design")
	flag.Parse()
	if *root == "" || os.Getenv("ADMIN_DATABASE_URL") == "" {
		log.Fatal("Pass -source and set ADMIN_DATABASE_URL")
	}
	s := snapshot{sha256.New(), map[string]*exercise{}, nil, map[string][]byte{}, 0}
	for _, f := range files(*root, "data/companies/*.csv") {
		s.csv(*root, f)
	}
	for _, f := range files(*root, "public/system-design/*/README.md") {
		s.chapter(*root, f)
	}
	if len(s.observations) == 0 {
		log.Fatal("Refusing empty catalog")
	}
	ctx := context.Background()
	db, err := pgx.Connect(ctx, os.Getenv("ADMIN_DATABASE_URL"))
	if err != nil {
		log.Fatal("Catalog database connection failed. Check the database configuration.")
	}
	defer db.Close(ctx)
	tx, err := db.Begin(ctx)
	must(err)
	defer tx.Rollback(ctx)
	if os.Getenv("REVISIT_SCHEMA") == "revisit" {
		_, err = tx.Exec(ctx, "SET LOCAL search_path TO revisit")
		must(err)
	}
	_, err = tx.Exec(ctx, `SELECT pg_advisory_xact_lock(764003);
 CREATE TEMP TABLE incoming (LIKE exercises INCLUDING DEFAULTS) ON COMMIT DROP;
 CREATE TEMP TABLE evidence (company text, source_key text, period text, frequency float8) ON COMMIT DROP;
 DELETE FROM figures; DELETE FROM observations;`)
	must(err)
	items := [][]any{}
	for _, it := range s.items {
		items = append(items, []any{it.key, it.kind, it.title, it.level, it.topics, it.url, it.chapter, it.body, it.priority})
	}
	_, err = tx.CopyFrom(ctx, pgx.Identifier{"incoming"}, strings.Fields("source_key kind title difficulty topics url chapter body priority"), pgx.CopyFromRows(items))
	must(err)
	_, err = tx.CopyFrom(ctx, pgx.Identifier{"evidence"}, strings.Fields("company source_key period frequency"), pgx.CopyFromRows(s.observations))
	must(err)
	figs := [][]any{}
	for digest, data := range s.figures {
		figs = append(figs, []any{digest, data})
	}
	_, err = tx.CopyFrom(ctx, pgx.Identifier{"figures"}, []string{"digest", "png"}, pgx.CopyFromRows(figs))
	must(err)
	_, err = tx.Exec(ctx, `UPDATE exercises SET active=false WHERE active AND source_key NOT IN (SELECT source_key FROM incoming);
 INSERT INTO exercises(source_key,kind,title,difficulty,topics,url,chapter,body,priority)
 SELECT source_key,kind,title,difficulty,topics,url,chapter,body,priority FROM incoming
 ON CONFLICT(source_key) DO UPDATE SET title=excluded.title,difficulty=excluded.difficulty,topics=excluded.topics,url=excluded.url,chapter=excluded.chapter,body=excluded.body,priority=excluded.priority,active=true,sheet_only=false;
 INSERT INTO observations SELECT company,id,period,frequency FROM evidence JOIN exercises USING(source_key)`)
	must(err)
	must(seedSheets(ctx, tx, &s))
	_, err = tx.Exec(ctx, "INSERT INTO imports(checksum,records,exercises,chapters) VALUES($1,$2,$3,$4)", fmt.Sprintf("%x", s.digest.Sum(nil)), len(s.observations), len(s.items)-s.chapters, s.chapters)
	must(err)
	must(tx.Commit(ctx))
	log.Printf("Loaded %d coding problems, %d company records, %d chapters and %d distinct referenced figures", len(s.items)-s.chapters, len(s.observations), s.chapters, len(figs))
}
