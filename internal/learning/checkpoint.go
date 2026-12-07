package learning

import (
	"fmt"
	"sort"
	"strings"

	"github.com/leo-aa88/koinedidasko/internal/content"
	"github.com/leo-aa88/koinedidasko/internal/exercise"
)

// PassScore is the share of independent first-attempt items that must be
// correct to pass a checkpoint.
const PassScore = 0.8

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

// CheckpointView is the outcome of a lesson checkpoint.
type CheckpointView struct {
	Passed             bool     `json:"passed"`
	Score              float64  `json:"score"`
	RequiredScore      float64  `json:"requiredScore"`
	Scored             int      `json:"scored"`
	IndependentCorrect int      `json:"independentCorrect"`
	Reasons            []string `json:"reasons"`
	Recommendations    []string `json:"recommendations"`
}

// Evaluate applies the unlock criteria of TDD §7.3 to a finished lesson
// session. Remedial items never count for or against the score, and a
// hinted or corrected answer is never independent evidence.
func Evaluate(b *content.Bundle, l *content.Lesson, items []ItemOutcome) CheckpointView {
	cp := CheckpointView{RequiredScore: PassScore, Reasons: []string{}, Recommendations: []string{}}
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
	if cp.Score < PassScore {
		cp.Reasons = append(cp.Reasons, fmt.Sprintf("You answered %d of %d items correctly without help; %d%% is needed.", cp.IndependentCorrect, cp.Scored, int(PassScore*100)))
	}
	var missing []string
	for _, c := range l.Practice.RequiredConceptIDs {
		if !concept[c] {
			if cc := b.Concept(c); cc != nil {
				missing = append(missing, cc.Title)
			}
		}
	}
	sort.Strings(missing)
	for _, m := range missing {
		cp.Reasons = append(cp.Reasons, "No unaided correct answer yet for: "+m+".")
		cp.Recommendations = append(cp.Recommendations, "Reread “"+m+"” and its worked example, then try again.")
	}
	for _, id := range l.IntroLexemeIDs {
		if !lex[id] {
			if lx := b.Lexeme(id); lx != nil {
				cp.Reasons = append(cp.Reasons, "The meaning of "+lx.Lemma+" was not yet shown without help.")
				cp.Recommendations = append(cp.Recommendations, "Look at the card for "+lx.Lemma+" again.")
			}
		}
	}
	if prodSeen && !prodOK {
		cp.Reasons = append(cp.Reasons, "No form was built or typed correctly without help.")
		cp.Recommendations = append(cp.Recommendations, "Use the worked examples to see how the pieces join, then build a form yourself.")
	}
	if recogSeen && !recogOK {
		cp.Reasons = append(cp.Reasons, "No form was recognised correctly without help.")
	}
	if capSeen && !capOK {
		cp.Reasons = append(cp.Reasons, "The New Testament passage was not parsed correctly without help.")
		cp.Recommendations = append(cp.Recommendations, "A fresh session gives you a different passage to parse.")
	}
	cp.Passed = len(cp.Reasons) == 0
	if !cp.Passed && len(cp.Recommendations) == 0 {
		cp.Recommendations = append(cp.Recommendations, "Start a fresh session: you will get parallel questions on the same material.")
	}
	return cp
}
