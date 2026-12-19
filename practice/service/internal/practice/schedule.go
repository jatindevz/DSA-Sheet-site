package practice

import (
	"errors"
	"time"
)

const Date = "2006-01-02"

type Progress struct {
	Version int    `json:"version"`
	Solved  bool   `json:"solved"`
	Streak  int    `json:"streak"`
	Due     string `json:"due"`
	Last    string `json:"last"`
}

// Advance operates on local calendar days. The caller locks the learner's plan
// and checks the expected version before advancing a particular occurrence.
func Advance(p Progress, outcome string, now time.Time) (Progress, error) {
	today := now.Format(Date)
	var days int
	if p.Version > 0 && p.Due > today {
		return p, errors.New("This item is already scheduled.")
	}
	switch {
	case p.Streak == 4 && outcome == "restart":
		days = 3
		p.Streak = 0
	case !p.Solved && outcome == "tried":
		days = 1
	case !p.Solved && outcome == "solved":
		p.Solved = true
		days = 3
	case p.Solved && p.Streak < 4:
		switch outcome {
		case "again":
			days = 1
			p.Streak = 0
		case "help":
			days = 3
		case "unaided":
			days = []int{7, 14, 30, 0}[p.Streak]
			p.Streak++
		default:
			return p, errors.New("Choose a review result.")
		}
	default:
		return p, errors.New("Choose a valid result for this exercise.")
	}
	p.Version++
	p.Last = today
	p.Due = ""
	if days > 0 {
		p.Due = now.AddDate(0, 0, days).Format(Date)
	}
	return p, nil
}

// mix continues a 2:1 rotation across days, including for a one-item goal.
// Remove completed slots by track so studying a chapter first doesn't add
// another chapter at the expense of a coding problem.
func mix(limit, prior, codeDone, designDone int, code, design []Item) []Item {
	result := []Item{}
	for slot := prior; len(result) < limit && len(code)+len(design) > 0; slot++ {
		chapter := slot%3 == 1
		if chapter && designDone > 0 {
			designDone--
			continue
		}
		if !chapter && codeDone > 0 {
			codeDone--
			continue
		}
		if len(code) == 0 || (chapter && len(design) > 0) {
			result = append(result, design[0])
			design = design[1:]
		} else {
			result = append(result, code[0])
			code = code[1:]
		}
	}
	return result
}
