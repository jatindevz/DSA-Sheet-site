package practice

import (
	"testing"
	"time"
	_ "time/tzdata"
)

func TestCalendarDays(t *testing.T) {
	for _, tc := range []struct{ zone, day, want string }{
		{"America/New_York", "2026-03-07T23:30", "2026-03-10"},
		{"America/New_York", "2026-10-31T00:30", "2026-11-03"},
		{"Asia/Kolkata", "2024-02-26T22:00", "2024-02-29"},
		{"Pacific/Auckland", "2026-12-30T23:59", "2027-01-02"},
	} {
		z, err := time.LoadLocation(tc.zone)
		if err != nil {
			t.Fatal(err)
		}
		now, err := time.ParseInLocation("2006-01-02T15:04", tc.day, z)
		if err != nil {
			t.Fatal(err)
		}
		p, err := Advance(Progress{}, "solved", now)
		if err != nil || p.Due != tc.want {
			t.Errorf("%s got %+v %v", tc.zone, p, err)
		}
	}
}

func TestFirstReviewOutcomes(t *testing.T) {
	solveDay := time.Date(2026, time.December, 22, 9, 0, 0, 0, time.UTC)
	solved, err := Advance(Progress{}, "solved", solveDay)
	if err != nil || solved.Due != "2026-12-25" {
		t.Fatalf("first solve: %+v, %v", solved, err)
	}
	for _, tc := range []struct {
		outcome    string
		reviewDay  int
		wantDue    string
		wantStreak int
	}{
		{"again", 25, "2026-12-26", 0},
		{"help", 25, "2026-12-28", 0},
		{"unaided", 25, "2027-01-01", 1},
		// Late reviews count from when the learner actually practiced.
		{"unaided", 27, "2027-01-03", 1},
	} {
		day := time.Date(2026, time.December, tc.reviewDay, 9, 0, 0, 0, time.UTC)
		next, err := Advance(solved, tc.outcome, day)
		if err != nil || !next.Solved || next.Due != tc.wantDue || next.Streak != tc.wantStreak {
			t.Errorf("%s on %s: got %+v, %v", tc.outcome, day.Format(Date), next, err)
		}
	}
}

func TestRecallCycle(t *testing.T) {
	now := time.Date(2026, 12, 18, 8, 0, 0, 0, time.UTC)
	p := Progress{}
	for i, step := range []struct {
		outcome      string
		days, streak int
	}{
		{"tried", 1, 0}, {"solved", 3, 0}, {"unaided", 7, 1}, {"help", 3, 1}, {"again", 1, 0},
		{"unaided", 7, 1}, {"unaided", 14, 2}, {"unaided", 30, 3}, {"unaided", 0, 4}, {"restart", 3, 0},
	} {
		n, err := Advance(p, step.outcome, now)
		if err != nil || n.Version != i+1 || n.Streak != step.streak || n.Solved != (i > 0) {
			t.Fatalf("%s: %+v %v", step.outcome, n, err)
		}
		if step.days > 0 {
			if _, err = Advance(n, "again", now); err == nil {
				t.Error("accepted an early review")
			}
			now = now.AddDate(0, 0, step.days)
			if n.Due != now.Format(Date) {
				t.Fatal(n)
			}
		} else if n.Due != "" {
			t.Error("maintenance has a due date")
		}
		p = n
	}
}
func TestInvalidResult(t *testing.T) {
	for _, v := range []string{"unaided", "again", "restart", ""} {
		if _, err := Advance(Progress{}, v, time.Now()); err == nil {
			t.Error(v)
		}
	}
}

func TestMixedPlans(t *testing.T) {
	c, d := []Item{{ID: "a"}, {ID: "b"}}, []Item{{ID: "x"}, {ID: "y"}}
	if got := mix(1, 1, 0, 0, c, d); got[0].ID != "x" {
		t.Fatal("one-item plan skipped system design", got)
	}
	if got := mix(2, 0, 0, 1, c, d); got[0].ID != "a" || got[1].ID != "b" {
		t.Fatal("completing chapter first changed remaining work", got)
	}
	if got := mix(3, 0, 0, 0, c, nil); len(got) != 2 {
		t.Fatal("exhausted track", got)
	}
}
