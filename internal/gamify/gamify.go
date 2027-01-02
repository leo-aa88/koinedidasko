// Package gamify holds the supporting motivation rules (TDD §8): XP amounts,
// streak arithmetic and achievement ids. None of it gates progression.
package gamify

import (
	"sort"
	"strconv"
	"time"
)

// XP amounts.
const (
	XPIndependentCorrect = 10
	XPScoredOther        = 3
	XPLessonPassed       = 20
	// XPLessonExcellent is added once per lesson for a session at 90% or
	// more. Higher accuracy earns more; it never restricts progression.
	XPLessonExcellent = 10
)

// Achievement ids.
const (
	AchFirstLesson = "first-lesson"
	AchFirstReview = "first-review"
	AchAllSections = "all-sections"
	AchStreak7     = "streak-7"
)

// AchSection is the achievement for completing a section.
func AchSection(order int) string { return "section-" + strconv.Itoa(order) }

// AchievementTitles are the learner-facing names.
var AchievementTitles = map[string]string{
	AchFirstLesson: "First lesson passed", AchFirstReview: "First review completed",
	AchAllSections: "All six tenses", AchStreak7: "Seven-day streak",
	"section-1": "Present indicative complete", "section-2": "Imperfect indicative complete",
	"section-3": "Future indicative complete", "section-4": "Aorist indicative complete",
	"section-5": "Perfect indicative complete", "section-6": "Pluperfect indicative complete",
	"section-7": "Present participles complete",
}

const dateLayout = "2006-01-02"

// LocalDate is the calendar date of instant t in the IANA zone tz. An
// unknown zone falls back to UTC rather than failing a learner's session.
func LocalDate(t time.Time, tz string) string {
	loc, err := time.LoadLocation(tz)
	if err != nil || tz == "" {
		loc = time.UTC
	}
	return t.In(loc).Format(dateLayout)
}

// Streak derives the current and longest streak from credited local dates.
// The current streak is alive when its last day is today or yesterday.
func Streak(dates []string, today string) (current, longest int) {
	if len(dates) == 0 {
		return 0, 0
	}
	ds := append([]string{}, dates...)
	sort.Strings(ds)
	parse := func(s string) time.Time {
		t, _ := time.Parse(dateLayout, s)
		return t
	}
	run := 1
	longest = 1
	for i := 1; i < len(ds); i++ {
		switch gap := int(parse(ds[i]).Sub(parse(ds[i-1])).Hours() / 24); {
		case gap == 0:
		case gap == 1:
			run++
		default:
			run = 1
		}
		if run > longest {
			longest = run
		}
	}
	last := parse(ds[len(ds)-1])
	if gap := int(parse(today).Sub(last).Hours() / 24); gap > 1 || gap < 0 {
		return 0, longest
	}
	return run, longest
}
