package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jatindevz/DSA-Sheet-site/apps/api/internal/identity"
)

func TestPracticeBoundary(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("Set TEST_DATABASE_URL to a migrated test DB with an imported catalog")
	}
	ctx := context.Background()
	db, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	now := time.Date(2026, 12, 18, 5, 0, 0, 0, time.UTC)
	h := api{db, &identity.Provider{Local: true}, func() time.Time { return now }}.routes()
	call := func(method, path, body, token string) (int, map[string]any) {
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		if token != "" {
			if strings.HasPrefix(token, "Guest ") {
				r.Header.Set("Authorization", token)
			} else {
				r.Header.Set("Authorization", "Bearer "+token)
			}
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		var v map[string]any
		json.Unmarshal(w.Body.Bytes(), &v)
		return w.Code, v
	}
	check := func(want int, method, path, body, token string) map[string]any {
		t.Helper()
		status, v := call(method, path, body, token)
		if status != want {
			t.Fatalf("%s %s got %d want %d %v", method, path, status, want, v)
		}
		return v
	}
	agenda := "/v1/me/agenda"
	check(200, "GET", agenda, "", "")
	check(401, "GET", "/session", "", "")
	check(401, "PUT", "/v1/me/plan", "{}", "")
	check(401, "POST", "/v1/me/attempts", "{}", "")
	anon := check(200, "POST", "/guest-session", "{}", "")["token"].(string)
	guest := "Guest " + anon
	check(401, "GET", "/session", "", guest)
	check(401, "GET", agenda, "", anon)
	check(200, "PUT", "/v1/me/plan", `{"zone":"UTC","track":"coding","daily":6}`, guest)
	if check(200, "GET", agenda, "", guest)["plan"].(map[string]any)["daily"] != float64(6) || check(200, "GET", agenda, "", "")["plan"].(map[string]any)["daily"] != float64(3) {
		t.Fatal("guest plan leaked")
	}
	a := check(200, "POST", "/session", "{}", "")["token"].(string)
	b := check(200, "POST", "/session", "{}", "")["token"].(string)
	check(401, "GET", agenda, "", "Guest "+a)
	initial := check(200, "GET", agenda, "", a)
	queue := initial["items"].([]any)
	if len(queue) != 3 || queue[1].(map[string]any)["kind"] != "design" {
		t.Fatal(initial)
	}
	id := queue[0].(map[string]any)["id"].(string)
	// Placement order and titles are independent of the exercise identity.
	sheetView := func(code, token string) map[string]any {
		return check(200, "GET", "/v1/me/sheets?sheet="+code, "", token)
	}
	slots := func(code, token string) []any { return sheetView(code, token)["entries"].([]any) }
	summary := check(200, "GET", "/v1/me/sheets?summary=true", "", a)
	if len(summary["sheets"].([]any)) != 4 || len(summary["entries"].([]any)) != 0 {
		t.Fatal("account summary should omit problem rows")
	}
	empty := check(200, "GET", "/v1/exercises?kind=design&page=100", "", a)
	if empty["total"] != float64(16) || len(empty["items"].([]any)) != 0 {
		t.Fatal("pagination must preserve the count beyond the last page")
	}
	for code, n := range map[string]int{"revision": 50, "striver": 359, "babbar": 449, "patterns": 203} {
		if got := len(slots(code, a)); got != n {
			t.Fatalf("%s placements %d", code, got)
		}
	}
	find := func(code, title, token string) map[string]any {
		t.Helper()
		for _, row := range slots(code, token) {
			v := row.(map[string]any)
			if v["title"] == title {
				return v
			}
		}
		t.Fatalf("missing %s", title)
		return nil
	}
	if find("revision", "Two Sum", a)["id"] != id || find("striver", "2Sum Problem", a)["id"] != id {
		t.Fatal("alias split")
	}
	if find("patterns", "Search in Rotated Sorted Array", a)["id"] == find("revision", "Search in Rotated Sorted Array", a)["id"] {
		t.Fatal("variants merged")
	}
	check(422, "PUT", "/v1/me/plan", `{"zone":"Asia/Kolkata","track":"coding","daily":3,"sheet":"unknown"}`, b)
	check(200, "PUT", "/v1/me/plan", `{"zone":"Asia/Kolkata","track":"coding","daily":3,"sheet":"revision","topic":"Strings"}`, b)
	focused := check(200, "GET", agenda, "", b)["items"].([]any)
	if len(focused) != 3 || focused[0].(map[string]any)["title"] != "Valid Anagram" {
		t.Fatal("sheet order and topic", focused)
	}
	detail := "/v1/exercises/" + id
	// Suggestions use canonical exercises and never change practice state.
	suggested := func(path, token, kind string) []string {
		t.Helper()
		data := check(200, "GET", path, "", token)
		ids := []string{}
		for _, raw := range data["recommendations"].([]any) {
			item := raw.(map[string]any)
			key := item["id"].(string)
			if key == data["item"].(map[string]any)["id"] || item["kind"] != kind || item["due"] != "" || item["solved"] != false || slices.Contains(ids, key) {
				t.Fatal("invalid recommendation", item)
			}
			ids = append(ids, key)
		}
		if len(ids) != 3 {
			t.Fatal("expected three recommendations", ids)
		}
		return ids
	}
	initialSuggestions := suggested(detail, "", "coding")
	suggested("/v1/exercises/"+queue[1].(map[string]any)["id"].(string), a, "design")
	recommendedID := initialSuggestions[0]
	check(200, "POST", "/v1/me/attempts", fmt.Sprintf(`{"id":"%s","request":"bb000000-0000-4000-8000-000000000001","version":0,"outcome":"tried"}`, recommendedID), guest)
	if slices.Contains(suggested(detail, guest, "coding"), recommendedID) || !slices.Equal(suggested(detail, a, "coding"), initialSuggestions) {
		t.Fatal("personalized exclusion leaked or scheduled a duplicate")
	}
	note := "/v1/me/notes/" + id
	check(200, "PUT", note, `{"version":0,"body":"mine"}`, a)
	check(412, "PUT", note, `{"version":0,"body":"stale"}`, a)
	if check(200, "GET", detail, "", a)["note"] != "mine" {
		t.Fatal("note lost")
	}
	// The session check and scope must survive overlapping reads, including
	// concurrent requests for a different learner and anonymous visitors.
	var reads sync.WaitGroup
	for _, token := range []string{a, a, b, guest, ""} {
		reads.Go(func() {
			status, data := call("GET", detail, "", token)
			if status != 200 || (data["note"] == "mine") != (token == a) {
				t.Error("concurrent detail read failed or crossed owner boundaries")
			}
		})
	}
	reads.Wait()
	for _, who := range []string{b, guest, ""} {
		if check(200, "GET", detail, "", who)["note"] != "" {
			t.Fatal("note leaked")
		}
	}
	if check(200, "GET", agenda, "", a)["done"] != float64(0) {
		t.Fatal("note advanced schedule")
	}
	submit := func(n, version int, result string) string {
		return fmt.Sprintf(`{"id":"%s","request":"aaa00000-0000-4000-8000-%012d","version":%d,"outcome":"%s"}`, id, n, version, result)
	}
	attempts, reviews := "/v1/me/attempts", "/v1/me/reviews"
	receipt := check(200, "POST", attempts, submit(1, 0, "solved"), a)
	shared := find("striver", "2Sum Problem", a)
	if shared["note"] != true || shared["solved"] != true || shared["due"] != "2026-12-21" || find("striver", "2Sum Problem", b)["solved"] != false {
		t.Fatal("shared progress", shared)
	}
	checkQueue := func(due, total int, day string) {
		t.Helper()
		q := check(200, "GET", "/v1/me/reviews", "", a)
		if q["due"] != float64(due) || q["total"] != float64(total) || q["items"].([]any)[0].(map[string]any)["due"] != day {
			t.Fatal(q)
		}
	}
	checkQueue(0, 1, "2026-12-21")
	if receipt["due"] != "2026-12-21" {
		t.Fatal(receipt)
	}
	check(409, "POST", attempts, submit(1, 0, "tried"), a)
	check(409, "POST", reviews, submit(2, 1, "unaided"), a)
	if check(200, "GET", agenda, "", b)["done"] != float64(0) {
		t.Fatal("history leaked")
	}
	check(422, "PUT", "/v1/me/plan", `{"zone":"foo","track":"design","daily":1}`, a)
	check(200, "PUT", "/v1/me/plan", `{"zone":"Asia/Kolkata","track":"design","daily":1}`, a)
	// Single Number appears under two Striver sections but schedules one review.
	repeated := find("striver", "Single Number", b)["id"].(string)
	check(200, "POST", attempts, fmt.Sprintf(`{"id":"%s","request":"cc000000-0000-4000-8000-000000000001","version":0,"outcome":"solved"}`, repeated), b)
	now = now.AddDate(0, 0, 4)
	for _, raw := range sheetView("striver", b)["sheets"].([]any) {
		sheet := raw.(map[string]any)
		if sheet["code"] == "striver" && sheet["due"] != float64(1) {
			t.Fatal("duplicated review for a repeated placement", sheet)
		}
	}
	checkQueue(1, 1, "2026-12-21")
	items := check(200, "GET", agenda, "", a)["items"].([]any)
	if len(items) != 1 || items[0].(map[string]any)["id"] != id {
		t.Fatal("overdue item did not take priority", items)
	}
	var wg sync.WaitGroup
	results := make(chan int, 2)
	for i := range 2 {
		wg.Go(func() { status, _ := call("POST", reviews, submit(2+i, 1, "unaided"), a); results <- status })
	}
	wg.Wait()
	if first, second := <-results, <-results; first+second != 609 {
		t.Fatalf("concurrent review statuses: %d %d", first, second)
	}
	if check(200, "POST", attempts, submit(1, 0, "solved"), a)["due"] != receipt["due"] {
		t.Fatal("replay changed")
	}
	checkQueue(0, 1, "2026-12-29")
	history := check(200, "GET", "/v1/me/history", "", a)
	if history["total"] != float64(2) || history["unaided"] != float64(1) {
		t.Fatal(history)
	}
	if check(200, "GET", agenda, "", a)["next"] != "2026-12-29" {
		t.Fatal("wrong date after overdue review")
	}
	var visible int
	if err = db.QueryRow(ctx, "SELECT count(*) FROM attempts").Scan(&visible); err != nil || visible != 0 {
		t.Fatal("missing owner context did not fail closed", err)
	}
	check(200, "DELETE", "/session", "", a)
	check(401, "GET", agenda, "", a)
}
