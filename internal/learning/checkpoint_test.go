package learning

import (
	"strings"
	"testing"

	contentfs "github.com/leo-aa88/koinedidasko/content"
	"github.com/leo-aa88/koinedidasko/internal/content"
	"github.com/leo-aa88/koinedidasko/internal/exercise"
)

func item(kind, mode string, correct, hinted, remedial bool, concepts []string, targets ...string) ItemOutcome {
	o := ItemOutcome{Kind: kind, Mode: mode, Correct: correct, Hinted: hinted, Remedial: remedial, ConceptIDs: concepts}
	if correct {
		o.Targets = targets
	}
	return o
}

func TestCheckpoint(t *testing.T) {
	b, err := content.Load(contentfs.Bundle())
	if err != nil {
		t.Fatal(err)
	}
	lesson := b.Lesson("s1-act-1").Lesson // new verbs πιστεύω, λύω; requires pat:pres.act:sg
	con := []string{"pat:pres.act:sg"}
	rec, prod := exercise.ModeRecognition, exercise.ModeProduction
	perfect := []ItemOutcome{
		item(exercise.KindLexical, rec, true, false, false, nil, "lex:pisteuo"),
		item(exercise.KindLexical, rec, true, false, false, nil, "lex:lyo"),
		item(exercise.KindG2E, rec, true, false, false, con, "lex:lyo", "cell:pres.act.1sg"),
		item(exercise.KindAssemble, prod, true, false, false, con, "cell:pres.act.2sg"),
		item(exercise.KindParse, rec, true, false, false, con, "lex:pisteuo"),
	}
	if cp := Evaluate(b, lesson, perfect); !cp.Passed || cp.Score != 1 || cp.Scored != 5 {
		t.Fatalf("all correct: %+v", cp)
	}
	clone := func(mut func([]ItemOutcome) []ItemOutcome) CheckpointView {
		c := append([]ItemOutcome{}, perfect...)
		return Evaluate(b, lesson, mut(c))
	}
	// 4 of 5 = exactly 80% passes; 3 of 5 does not.
	if cp := clone(func(c []ItemOutcome) []ItemOutcome { c[4].Correct = false; return c }); !cp.Passed {
		t.Errorf("80%% with every requirement met should pass: %+v", cp)
	}
	if cp := clone(func(c []ItemOutcome) []ItemOutcome { c[4].Correct, c[2].Correct = false, false; return c }); cp.Passed || !strings.Contains(strings.Join(cp.Reasons, " "), "80%") {
		t.Errorf("60%% should fail on score: %+v", cp)
	}
	// A hinted correct answer is not independent evidence.
	if cp := clone(func(c []ItemOutcome) []ItemOutcome { c[3].Hinted = true; return c }); cp.Passed || cp.IndependentCorrect != 4 {
		t.Errorf("the only production item was hinted, so no independent construction: %+v", cp)
	}
	// Remedial retries neither count nor rescue.
	withRemedial := clone(func(c []ItemOutcome) []ItemOutcome {
		c[0].Correct, c[0].Targets = false, nil
		return append(c, item(exercise.KindLexical, rec, true, false, true, nil, "lex:pisteuo"))
	})
	if withRemedial.Scored != 5 || withRemedial.IndependentCorrect != 4 {
		t.Errorf("a remedial item changed the score: %+v", withRemedial)
	}
	// The meaning of a new verb must be shown without help at least once.
	noLex := clone(func(c []ItemOutcome) []ItemOutcome {
		c[1].Hinted = true
		c[2].Targets = []string{"cell:pres.act.1sg"}
		return c
	})
	if noLex.Passed || !strings.Contains(strings.Join(noLex.Reasons, " "), "λύω") {
		t.Errorf("λύω never shown independently should fail: %+v", noLex)
	}
	// A required concept with no independent success fails even at a high score.
	noConcept := Evaluate(b, lesson, []ItemOutcome{
		item(exercise.KindLexical, rec, true, false, false, nil, "lex:pisteuo"), item(exercise.KindLexical, rec, true, false, false, nil, "lex:lyo"),
		item(exercise.KindLexical, rec, true, false, false, nil, "lex:lyo"), item(exercise.KindLexical, rec, true, false, false, nil, "lex:lyo"),
		item(exercise.KindAssemble, prod, true, false, false, nil, "cell:x"), item(exercise.KindG2E, rec, false, false, false, con),
	})
	if noConcept.Passed || len(noConcept.Recommendations) == 0 {
		t.Errorf("missing required concept should fail with a recommendation: %+v", noConcept)
	}
	// A voice subsection's capstone must be parsed independently.
	capLesson := b.Lesson("s1-act-9").Lesson
	base := []ItemOutcome{item(exercise.KindG2E, rec, true, false, false, nil), item(exercise.KindG2E, rec, true, false, false, nil), item(exercise.KindG2E, rec, true, false, false, nil),
		item(exercise.KindG2E, rec, true, false, false, nil), item(exercise.KindConjugate, prod, true, false, false, nil), item(exercise.KindNTParse, rec, false, false, false, nil)}
	if cp := Evaluate(b, capLesson, base); cp.Passed || !strings.Contains(strings.Join(cp.Reasons, " "), "New Testament passage") {
		t.Errorf("a missed capstone should fail the subsection lesson: %+v", cp)
	}
	base[5].Correct = true
	if cp := Evaluate(b, capLesson, base); !cp.Passed {
		t.Errorf("capstone parsed independently should pass: %+v", cp)
	}
	if cp := Evaluate(b, lesson, nil); cp.Passed && cp.Scored == 0 && len(lesson.Practice.RequiredConceptIDs) > 0 {
		t.Error("an empty session must not pass")
	}
}
