package gamify

import (
	"testing"
	"time"
)

func TestLocalDateUsesTheLearnersZone(t *testing.T) {
	at := time.Date(2026, 12, 8, 1, 30, 0, 0, time.UTC)
	for tz, want := range map[string]string{"UTC": "2026-12-08", "America/Sao_Paulo": "2026-12-07", "Pacific/Auckland": "2026-12-08",
		"America/Los_Angeles": "2026-12-07", "": "2026-12-08", "Not/AZone": "2026-12-08"} {
		if got := LocalDate(at, tz); got != want {
			t.Errorf("LocalDate(%s) = %s, want %s", tz, got, want)
		}
	}
}

func TestLocalDateAcrossDaylightSaving(t *testing.T) {
	// New York springs forward on 2026-03-08: 06:59 UTC is 01:59 EST, 07:00 UTC is 03:00 EDT.
	before := time.Date(2026, 3, 8, 4, 30, 0, 0, time.UTC) // 23:30 on the 7th
	after := time.Date(2026, 3, 8, 5, 30, 0, 0, time.UTC)  // 00:30 on the 8th
	if LocalDate(before, "America/New_York") != "2026-03-07" || LocalDate(after, "America/New_York") != "2026-03-08" {
		t.Fatal("date boundary wrong around the DST change")
	}
	// The 23-hour day still counts as exactly one calendar day in a streak.
	if cur, _ := Streak([]string{"2026-03-07", "2026-03-08", "2026-03-09"}, "2026-03-09"); cur != 3 {
		t.Fatalf("streak across DST = %d", cur)
	}
	// Autumn: the 25-hour day (2026-11-01).
	if cur, _ := Streak([]string{"2026-10-31", "2026-11-01", "2026-11-02"}, "2026-11-02"); cur != 3 {
		t.Fatalf("streak across the autumn change = %d", cur)
	}
}

func TestStreak(t *testing.T) {
	cases := []struct {
		name          string
		dates         []string
		today         string
		current, long int
	}{
		{"none", nil, "2026-12-07", 0, 0},
		{"today only", []string{"2026-12-07"}, "2026-12-07", 1, 1},
		{"yesterday still alive", []string{"2026-12-05", "2026-12-06"}, "2026-12-07", 2, 2},
		{"gap resets", []string{"2026-12-01", "2026-12-02", "2026-12-03"}, "2026-12-07", 0, 3},
		{"longest is kept", []string{"2026-11-01", "2026-11-02", "2026-11-03", "2026-11-04", "2026-12-06", "2026-12-07"}, "2026-12-07", 2, 4},
		{"unsorted and duplicated input", []string{"2026-12-07", "2026-12-05", "2026-12-06", "2026-12-06"}, "2026-12-07", 3, 3},
		{"across a month and year end", []string{"2026-12-30", "2026-12-31", "2027-01-01"}, "2027-01-01", 3, 3},
		{"a date in the future does not count as today", []string{"2026-12-09"}, "2026-12-07", 0, 1},
	}
	for _, c := range cases {
		cur, long := Streak(c.dates, c.today)
		if cur != c.current || long != c.long {
			t.Errorf("%s: Streak = %d/%d, want %d/%d", c.name, cur, long, c.current, c.long)
		}
	}
}

func TestXPAmounts(t *testing.T) {
	if XPIndependentCorrect != 10 || XPScoredOther != 3 || XPLessonPassed != 20 {
		t.Fatal("XP amounts differ from the design contract")
	}
	for _, id := range []string{AchFirstLesson, AchFirstReview, AchAllSections, AchStreak7, AchSection(1), AchSection(6)} {
		if AchievementTitles[id] == "" {
			t.Errorf("achievement %s has no title", id)
		}
	}
}
