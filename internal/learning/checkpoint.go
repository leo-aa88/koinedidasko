package learning

import (
	"fmt"
	"sort"
	"strings"

	"github.com/leo-aa88/koinedidasko/internal/content"
	"github.com/leo-aa88/koinedidasko/internal/exercise"
)

// PassPercent is the one gate on progression: a lesson is passed, and the
// next one opens, at 70% or more of first-attempt answers correct without
// help (owner's decision, docs/adr/0007; the design document said 80% plus
// per-category requirements). ExcellentPercent earns extra XP, nothing more.
const (
	PassPercent      = 70
	PracticePercent  = 50
	ExcellentPercent = 90
)

// PassScore is PassPercent as a fraction, for display.
const PassScore = PassPercent / 100.0

// Outcomes of a lesson session, by accuracy without help.
const (
	OutcomeExcellent     = "excellent"           // 90–100%
	OutcomePassed        = "passed"              // 70–89%
	OutcomePractice      = "needs_practice"      // 50–69%
	OutcomeReinforcement = "needs_reinforcement" // below 50%
)

// ItemOutcome is what the checkpoint needs to know about one answered item.
type ItemOutcome struct {
	Kind       string
	Mode       string
	ConceptIDs []string
	Targets    []string // evidence targets the item answered correctly
	Remedial   bool
	Hinted     bool
	Correct    bool
}

// Independent: a correct, unhinted answer to a first-attempt (non-remedial) item.
func (o ItemOutcome) Independent() bool { return o.Correct && !o.Hinted && !o.Remedial }

// CheckpointView is the outcome of a lesson session.
type CheckpointView struct {
	Passed bool `json:"passed"`
	// Outcome is one of the Outcome* bands.
	Outcome            string  `json:"outcome"`
	Score              float64 `json:"score"`
	RequiredScore      float64 `json:"requiredScore"`
	Scored             int     `json:"scored"`
	IndependentCorrect int     `json:"independentCorrect"`
	// Reasons says why the lesson is not passed yet; empty when it is.
	Reasons []string `json:"reasons"`
	// Gaps are things the session left without an unaided correct answer.
	// They never block: review brings them back.
	Gaps            []string `json:"gaps"`
	Recommendations []string `json:"recommendations"`
}

// Evaluate scores a finished lesson session. The only gate is accuracy:
// PassPercent or more of first-attempt items answered correctly without a
// hint. Remedial items never count for or against the score, and a hinted or
// corrected answer is never independent evidence. What the learner did not
// yet show unaided (a new verb, a pattern, building a form, the verse) is
// reported as a gap for review, not as a failure.
func Evaluate(b *content.Bundle, l *content.Lesson, items []ItemOutcome) CheckpointView {
	cp := CheckpointView{RequiredScore: PassScore, Reasons: []string{}, Gaps: []string{}, Recommendations: []string{}}
	concept, lex := map[string]bool{}, map[string]bool{}
	prodSeen, prodOK, recogSeen, recogOK, capSeen, capOK := false, false, false, false, false, false
	for _, it := range items {
		if it.Remedial {
			continue
		}
		cp.Scored++
		ind := it.Independent()
		if ind {
			cp.IndependentCorrect++
			for _, c := range it.ConceptIDs {
				concept[c] = true
			}
			for _, t := range it.Targets {
				if strings.HasPrefix(t, "lex:") {
					lex[strings.TrimPrefix(t, "lex:")] = true
				}
			}
		}
		switch {
		case it.Kind == exercise.KindNTParse:
			capSeen, capOK = true, capOK || ind
		case it.Mode == exercise.ModeProduction:
			prodSeen, prodOK = true, prodOK || ind
		default:
			recogSeen, recogOK = true, recogOK || ind
		}
	}
	if cp.Scored > 0 {
		cp.Score = float64(cp.IndependentCorrect) / float64(cp.Scored)
	}
	// Whole numbers, so that exactly 70% (7 of 10) passes whatever the rounding.
	reached := func(percent int) bool { return cp.Scored > 0 && cp.IndependentCorrect*100 >= cp.Scored*percent }
	switch {
	case reached(ExcellentPercent):
		cp.Outcome = OutcomeExcellent
	case reached(PassPercent):
		cp.Outcome = OutcomePassed
	case reached(PracticePercent):
		cp.Outcome = OutcomePractice
	default:
		cp.Outcome = OutcomeReinforcement
	}
	cp.Passed = reached(PassPercent)

	var missing []string
	for _, c := range l.Practice.RequiredConceptIDs {
		if !concept[c] {
			if cc := b.Concept(c); cc != nil {
				missing = append(missing, cc.Title)
			}
		}
	}
	sort.Strings(missing)
	cp.Gaps = append(cp.Gaps, missing...)
	for _, id := range l.IntroLexemeIDs {
		if !lex[id] {
			if lx := b.Lexeme(id); lx != nil {
				cp.Gaps = append(cp.Gaps, "The meaning of "+lx.Lemma)
			}
		}
	}
	if prodSeen && !prodOK {
		cp.Gaps = append(cp.Gaps, "Building or typing a form yourself")
	}
	if recogSeen && !recogOK {
		cp.Gaps = append(cp.Gaps, "Recognising a form")
	}
	if capSeen && !capOK {
		cp.Gaps = append(cp.Gaps, "Parsing a verb in a New Testament verse")
	}

	switch cp.Outcome {
	case OutcomePractice:
		cp.Reasons = append(cp.Reasons, fmt.Sprintf("You answered %d of %d questions correctly without help; %d%% or more opens the next lesson.", cp.IndependentCorrect, cp.Scored, PassPercent))
		cp.Recommendations = append(cp.Recommendations, "You are close. Try again with fresh questions on the same material.")
	case OutcomeReinforcement:
		cp.Reasons = append(cp.Reasons, fmt.Sprintf("You answered %d of %d questions correctly without help; %d%% or more opens the next lesson.", cp.IndependentCorrect, cp.Scored, PassPercent))
		cp.Recommendations = append(cp.Recommendations, "Reread the lesson and its worked examples, then try again with fresh questions.")
	}
	return cp
}
