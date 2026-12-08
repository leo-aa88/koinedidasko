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
	// 4 of 5 passes; 3 of 5 (60%) does not.
	if cp := clone(func(c []ItemOutcome) []ItemOutcome { c[4].Correct = false; return c }); !cp.Passed {
		t.Errorf("80%% with every requirement met should pass: %+v", cp)
	}
	if cp := clone(func(c []ItemOutcome) []ItemOutcome { c[4].Correct, c[2].Correct = false, false; return c }); cp.Passed || !strings.Contains(strings.Join(cp.Reasons, " "), "70%") {
		t.Errorf("60%% should fail on score: %+v", cp)
	}
	// The pass mark is 70% or more: exactly 7 of 10 passes, 6 of 10 does not.
	ten := func(wrong int) CheckpointView {
		c := append([]ItemOutcome{}, perfect...)
		for i := 0; i < 5; i++ {
			c = append(c, item(exercise.KindG2E, rec, i >= wrong, false, false, con, "cell:pres.act.3sg"))
		}
		return Evaluate(b, lesson, c)
	}
	if cp := ten(3); !cp.Passed || cp.Scored != 10 || cp.IndependentCorrect != 7 || cp.RequiredScore != 0.7 {
		t.Errorf("exactly 70%% (7 of 10) should pass: %+v", cp)
	}
	if cp := ten(4); cp.Passed || cp.IndependentCorrect != 6 {
		t.Errorf("60%% (6 of 10) should not pass: %+v", cp)
	}
	// A hinted correct answer is not independent evidence: it lowers the
	// score. It no longer blocks by itself: at 80% the lesson is passed, and
	// the missing unaided build is reported as a gap for review.
	hinted := clone(func(c []ItemOutcome) []ItemOutcome { c[3].Hinted = true; return c })
	if !hinted.Passed || hinted.IndependentCorrect != 4 || len(hinted.Reasons) != 0 || strings.Join(hinted.Gaps, "|") != "Building or typing a form yourself" {
		t.Errorf("the only production item was hinted at 80%%: %+v", hinted)
	}
	// Remedial retries neither count nor rescue.
	withRemedial := clone(func(c []ItemOutcome) []ItemOutcome {
		c[0].Correct, c[0].Targets = false, nil
		return append(c, item(exercise.KindLexical, rec, true, false, true, nil, "lex:pisteuo"))
	})
	if withRemedial.Scored != 5 || withRemedial.IndependentCorrect != 4 {
		t.Errorf("a remedial item changed the score: %+v", withRemedial)
	}
	// No category is a gate. A new verb never shown without help, a required
	// pattern never answered unaided and a missed New Testament verse are gaps
	// that review brings back; at 70% or more the lesson is still passed.
	noLex := clone(func(c []ItemOutcome) []ItemOutcome {
		c[1].Hinted = true
		c[2].Targets = []string{"cell:pres.act.1sg"}
		return c
	})
	if !noLex.Passed || !strings.Contains(strings.Join(noLex.Gaps, " "), "λύω") {
		t.Errorf("λύω never shown independently is a gap, not a failure: %+v", noLex)
	}
	noConcept := Evaluate(b, lesson, []ItemOutcome{
		item(exercise.KindLexical, rec, true, false, false, nil, "lex:pisteuo"), item(exercise.KindLexical, rec, true, false, false, nil, "lex:lyo"),
		item(exercise.KindLexical, rec, true, false, false, nil, "lex:lyo"), item(exercise.KindLexical, rec, true, false, false, nil, "lex:lyo"),
		item(exercise.KindAssemble, prod, true, false, false, nil, "cell:x"), item(exercise.KindG2E, rec, false, false, false, con),
	})
	if !noConcept.Passed || len(noConcept.Gaps) != 1 || len(noConcept.Reasons) != 0 {
		t.Errorf("a pattern with no unaided answer at 83%% is one gap: %+v", noConcept)
	}
	capLesson := b.Lesson("s1-act-9").Lesson
	base := []ItemOutcome{item(exercise.KindG2E, rec, true, false, false, nil), item(exercise.KindG2E, rec, true, false, false, nil), item(exercise.KindG2E, rec, true, false, false, nil),
		item(exercise.KindG2E, rec, true, false, false, nil), item(exercise.KindConjugate, prod, true, false, false, nil), item(exercise.KindNTParse, rec, false, false, false, nil)}
	if cp := Evaluate(b, capLesson, base); !cp.Passed || !strings.Contains(strings.Join(cp.Gaps, " "), "New Testament verse") {
		t.Errorf("a missed verse at 83%% is a gap, not a failure: %+v", cp)
	}
	// The four outcomes follow accuracy alone.
	for wrong, want := range map[int]string{0: OutcomeExcellent, 1: OutcomeExcellent, 2: OutcomePassed, 3: OutcomePassed, 4: OutcomePractice, 5: OutcomePractice} {
		if cp := ten(wrong); cp.Outcome != want || cp.Passed != (wrong <= 3) || (len(cp.Reasons) == 0) != cp.Passed || (len(cp.Recommendations) == 0) != cp.Passed {
			t.Errorf("%d of 10 wrong: outcome %q passed=%v, want %q: %+v", wrong, cp.Outcome, cp.Passed, want, cp)
		}
	}
	weak := Evaluate(b, lesson, []ItemOutcome{item(exercise.KindG2E, rec, true, false, false, con), item(exercise.KindG2E, rec, false, false, false, con), item(exercise.KindG2E, rec, false, false, false, con)})
	if weak.Outcome != OutcomeReinforcement || weak.Passed {
		t.Errorf("33%%: %+v", weak)
	}
	if cp := Evaluate(b, lesson, nil); cp.Passed || cp.Outcome != OutcomeReinforcement {
		t.Errorf("an empty session must not pass: %+v", cp)
	}
}
