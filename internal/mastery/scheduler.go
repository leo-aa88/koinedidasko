// Package mastery is the review scheduler v1 (TDD §7.1): a small, explainable
// stage ladder, deliberately not an ML model. The functions here are pure;
// internal/learning applies them inside the grading transaction.
package mastery

import "time"

// Intervals are the days until the next review for stages 0–5.
var Intervals = [6]int{0, 1, 3, 7, 14, 30}

// MaxStage is the top of the ladder; RetainedStage is where a target is
// labelled "retained" (delayed recall succeeded at least at the 7-day step).
const (
	MaxStage      = 5
	RetainedStage = 3
)

// Results used by the scheduler. A hint does not clear an outstanding miss.
const (
	ResultCorrect = "correct"
	ResultHinted  = "hinted"
	ResultWrong   = "wrong"
)

// State is the schedule of one target for one learner.
type State struct {
	Stage              int
	DueAt              time.Time
	LastReviewAt       *time.Time
	LastResult         string
	IndependentCorrect int
	IndependentWrong   int
	LapseCount         int
}

// Event is one piece of evidence about a target.
type Event struct {
	Correct bool
	// Independent: a first, unhinted response on a non-remedial item.
	Independent bool
	// SeenInSession: this target already produced evidence in this session.
	SeenInSession bool
	// WrongInSession: it already produced a wrong answer in this session.
	WrongInSession bool
}

// New is the state of a target at its first eligible exposure: stage 0, due now.
func New(now time.Time) State { return State{Stage: 0, DueAt: now} }

// Due reports whether the target is due for review.
func (s State) Due(now time.Time) bool { return !s.DueAt.After(now) }

// Weak reports whether a tested target is weak: still at stage 0–1, or its
// last independent answer was a miss that has not been repaired since.
func (s State) Weak() bool {
	return s.LastReviewAt != nil && (s.Stage <= 1 || s.LastResult == ResultWrong)
}

// Retained reports whether delayed recall has been demonstrated.
func (s State) Retained() bool { return s.Stage >= RetainedStage }

// Apply returns the state after an event and whether the stage moved up.
//
// For the first response to a target in a session:
//   - wrong: stage drops by one (not below 0) and the target is due now; an
//     independent miss also counts a lapse.
//   - correct with a hint or after correction: no promotion; a stage-0 target
//     stays due now, any other keeps its due date.
//   - correct independently: counted; promoted one stage only when the target
//     was due (or at stage 0), and then scheduled by the new stage's
//     interval. An early rehearsal records the success without postponing or
//     promoting anything.
//
// A later response to the same target in the same session can only hurt:
// one independent miss demotes it once; nothing inflates the stage twice.
func Apply(s State, ev Event, now time.Time) (State, bool) {
	if ev.SeenInSession {
		if !ev.Correct && ev.Independent && !ev.WrongInSession {
			return demote(s, true, now), false
		}
		return s, false
	}
	t := now
	switch {
	case !ev.Correct:
		return demote(s, ev.Independent, now), false
	case !ev.Independent:
		s.LastReviewAt = &t
		if s.LastResult != ResultWrong {
			s.LastResult = ResultHinted
		}
		if s.Stage == 0 {
			s.DueAt = now
		}
		return s, false
	}
	wasDue := s.Due(now) || s.Stage == 0
	s.LastReviewAt, s.LastResult = &t, ResultCorrect
	s.IndependentCorrect++
	if !wasDue {
		return s, false
	}
	if s.Stage < MaxStage {
		s.Stage++
	}
	s.DueAt = now.AddDate(0, 0, Intervals[s.Stage])
	return s, true
}

func demote(s State, independent bool, now time.Time) State {
	t := now
	if s.Stage > 0 {
		s.Stage--
	}
	s.DueAt, s.LastReviewAt, s.LastResult = now, &t, ResultWrong
	if independent {
		s.IndependentWrong++
		s.LapseCount++
	}
	return s
}
