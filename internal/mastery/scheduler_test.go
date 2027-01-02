package mastery

import (
	"testing"
	"time"
)

var t0 = time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)

func days(n int) time.Time { return t0.AddDate(0, 0, n) }

func TestFirstExposure(t *testing.T) {
	s := New(t0)
	if s.Stage != 0 || !s.Due(t0) || s.Weak() || s.Retained() {
		t.Fatalf("new target: %+v", s)
	}
}

func TestIndependentCorrectClimbsTheLadderOnlyWhenDue(t *testing.T) {
	s := New(t0)
	now := t0
	for stage, interval := range []int{1, 3, 7, 14, 30} {
		next, promoted := Apply(s, Event{Correct: true, Independent: true}, now)
		if !promoted || next.Stage != stage+1 || !next.DueAt.Equal(now.AddDate(0, 0, interval)) {
			t.Fatalf("stage %d: got stage %d due %v promoted %v", stage, next.Stage, next.DueAt, promoted)
		}
		// The same day again (a new session): evidence counted, nothing postponed or promoted.
		early, promotedEarly := Apply(next, Event{Correct: true, Independent: true}, now.Add(time.Hour))
		if promotedEarly || early.Stage != next.Stage || !early.DueAt.Equal(next.DueAt) || early.IndependentCorrect != next.IndependentCorrect+1 {
			t.Fatalf("early rehearsal changed the schedule: %+v", early)
		}
		s, now = next, next.DueAt // exactly at the due instant counts as due
	}
	if s.Stage != MaxStage || !s.Retained() {
		t.Fatalf("top of ladder: %+v", s)
	}
	top, promoted := Apply(s, Event{Correct: true, Independent: true}, now)
	if top.Stage != MaxStage || !promoted || !top.DueAt.Equal(now.AddDate(0, 0, 30)) {
		t.Fatalf("stage is capped at 5 and rescheduled: %+v", top)
	}
}

func TestOneSecondBeforeDueIsEarly(t *testing.T) {
	s, _ := Apply(New(t0), Event{Correct: true, Independent: true}, t0)
	early, promoted := Apply(s, Event{Correct: true, Independent: true}, s.DueAt.Add(-time.Second))
	if promoted || early.Stage != 1 {
		t.Fatalf("promoted before due: %+v", early)
	}
}

func TestWrongDemotesAndIsDueNow(t *testing.T) {
	s := State{Stage: 3, DueAt: days(7)}
	got, promoted := Apply(s, Event{Correct: false, Independent: true}, days(2))
	if promoted || got.Stage != 2 || !got.DueAt.Equal(days(2)) || got.LapseCount != 1 || got.IndependentWrong != 1 || got.LastResult != ResultWrong || !got.Weak() {
		t.Fatalf("independent miss: %+v", got)
	}
	// A miss with a hint demotes but is not counted as an independent lapse.
	hinted, _ := Apply(s, Event{Correct: false, Independent: false}, days(2))
	if hinted.Stage != 2 || hinted.LapseCount != 0 || hinted.IndependentWrong != 0 {
		t.Fatalf("hinted miss: %+v", hinted)
	}
	floor, _ := Apply(New(t0), Event{Correct: false, Independent: true}, t0)
	if floor.Stage != 0 {
		t.Fatalf("stage went below zero: %+v", floor)
	}
}

func TestHintedCorrectNeverPromotes(t *testing.T) {
	zero, promoted := Apply(New(t0), Event{Correct: true, Independent: false}, t0.Add(time.Hour))
	if promoted || zero.Stage != 0 || !zero.DueAt.Equal(t0.Add(time.Hour)) || zero.IndependentCorrect != 0 || zero.LastResult != ResultHinted {
		t.Fatalf("hinted at stage 0 stays due now: %+v", zero)
	}
	s := State{Stage: 2, DueAt: days(1), LastResult: ResultCorrect}
	kept, promoted := Apply(s, Event{Correct: true, Independent: false}, days(1))
	if promoted || kept.Stage != 2 || !kept.DueAt.Equal(days(1)) || kept.LastResult != ResultHinted || kept.Weak() {
		t.Fatalf("hinted at stage 2 keeps its due time: %+v", kept)
	}
}

func TestHintedCorrectDoesNotRepairAMiss(t *testing.T) {
	s, _ := Apply(State{Stage: 4, DueAt: t0}, Event{Independent: true}, t0)
	for _, now := range []time.Time{days(1), days(2)} {
		next, promoted := Apply(s, Event{Correct: true}, now)
		if promoted || next.Stage != 3 || !next.DueAt.Equal(t0) || !next.Weak() || next.LastResult != ResultWrong {
			t.Fatalf("a hinted answer must leave the miss due and weak: %+v", next)
		}
		if next.LastReviewAt == nil || !next.LastReviewAt.Equal(now) || next.IndependentCorrect != 0 || next.IndependentWrong != 1 || next.LapseCount != 1 {
			t.Fatalf("only the review time should change: %+v", next)
		}
		s = next
	}
	repaired, promoted := Apply(s, Event{Correct: true, Independent: true}, days(3))
	if !promoted || repaired.Stage != 4 || repaired.Weak() || repaired.LastResult != ResultCorrect {
		t.Fatalf("independent recall should repair the miss: %+v", repaired)
	}
}

func TestSameSessionCanOnlyHurtOnce(t *testing.T) {
	s, _ := Apply(New(t0), Event{Correct: true, Independent: true}, t0) // stage 1
	again, promoted := Apply(s, Event{Correct: true, Independent: true, SeenInSession: true}, t0)
	if promoted || again != s {
		t.Fatalf("second success in a session inflated the stage: %+v", again)
	}
	miss, _ := Apply(s, Event{Correct: false, Independent: true, SeenInSession: true}, t0)
	if miss.Stage != 0 || miss.LapseCount != 1 || !miss.DueAt.Equal(t0) {
		t.Fatalf("a later independent miss should demote once: %+v", miss)
	}
	twice, _ := Apply(miss, Event{Correct: false, Independent: true, SeenInSession: true, WrongInSession: true}, t0)
	if twice != miss {
		t.Fatalf("a second miss in the same session demoted again: %+v", twice)
	}
	hinted, _ := Apply(s, Event{Correct: false, Independent: false, SeenInSession: true}, t0)
	if hinted != s {
		t.Fatalf("a hinted later miss must not demote: %+v", hinted)
	}
}

func TestWeakAndRetained(t *testing.T) {
	now := t0
	untested := State{Stage: 0, DueAt: now}
	if untested.Weak() {
		t.Error("an untested target is not weak")
	}
	if !(State{Stage: 1, LastReviewAt: &now}).Weak() || (State{Stage: 2, LastReviewAt: &now, LastResult: ResultCorrect}).Weak() {
		t.Error("stage ≤ 1 after testing is weak; stage 2 after a success is not")
	}
	if !(State{Stage: 4, LastReviewAt: &now, LastResult: ResultWrong}).Weak() {
		t.Error("an unrepaired miss is weak at any stage")
	}
	if (State{Stage: 2}).Retained() || !(State{Stage: 3}).Retained() {
		t.Error("retained starts at stage 3")
	}
}
