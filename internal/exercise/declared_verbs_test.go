package exercise_test

import (
	"sort"
	"strings"
	"testing"

	contentfs "github.com/leo-aa88/koinedidasko/content"
	"github.com/leo-aa88/koinedidasko/internal/content"
	"github.com/leo-aa88/koinedidasko/internal/exercise"
)

// The curriculum declares which verbs a lesson practises, and the engine does
// what it says (ADR 0018). The first test is about the scope alone, whatever
// the planner makes of it; the second about the questions that come of it.

func verbsInScope(e *exercise.Engine, ref *content.LessonRef) string {
	in := map[string]bool{}
	for _, f := range e.SessionView(scopeOf(ref), ref).Forms() {
		in[f.LexemeID] = true
	}
	var list []string
	for v := range in {
		list = append(list, v)
	}
	sort.Strings(list)
	return strings.Join(list, " ")
}

func TestTheScopeOfALessonIsWhatItDeclares(t *testing.T) {
	load(t)
	for id, want := range map[string]struct{ verbs, scope string }{
		// The first future: every verb whose future the lesson explains.
		"s3-act-1": {content.VerbsTaught, "akouo blepo doxazo grapho pempo pisteuo"},
		// Introduces μένω, and mixes it with the six verbs before it.
		"s1-act-5": {content.VerbsTaught, "akouo blepo grapho lyo meno pempo pisteuo"},
		// Introduce verbs, and keep to them.
		"s1-act-4": {content.VerbsOwn, "blepo pempo"},
		"s3-act-6": {content.VerbsOwn, "apostello sozo"},
		// Introduces no verb; teaches four perfect stems.
		"s5-act-3": {content.VerbsOwn, "echo ginosko horao lego"},
	} {
		ref := b.Lesson(id)
		if got := ref.Lesson.Practice.Verbs; got != want.verbs {
			t.Errorf("%s declares %q, want %q", id, got, want.verbs)
		}
		if got := verbsInScope(eng, ref); got != want.scope {
			t.Errorf("%s ranges over %s; want %s", id, got, want.scope)
		}
	}
	// Three persons of six verbs, all future active, all singular: nothing
	// that a later lesson teaches.
	ref := b.Lesson("s3-act-1")
	forms := eng.SessionView(fullScope(t), ref).Forms()
	for _, f := range forms {
		if f.ParadigmKey() != "fut.act" || f.Features.Number != "singular" {
			t.Errorf("s3-act-1 has %s (%s)", f.Surface, f.ID)
		}
	}
	if len(forms) != 18 {
		t.Errorf("s3-act-1 has %d forms", len(forms))
	}

	// The declaration decides, not what the lesson introduces: change it and
	// nothing else, and the scope follows. Without one nothing is in scope.
	own, err := content.Load(contentfs.Bundle())
	if err != nil {
		t.Fatal(err)
	}
	e := &exercise.Engine{B: own}
	five := own.Lesson("s1-act-5")
	five.Lesson.Practice.Verbs = content.VerbsOwn
	if got := verbsInScope(e, five); got != "meno" {
		t.Errorf("s1-act-5 declared to practise its own verbs ranges over %s", got)
	}
	five.Lesson.Practice.Verbs = ""
	if got := verbsInScope(e, five); got != "" {
		t.Errorf("s1-act-5 without a declaration ranges over %s", got)
	}
}

// Six verbs in scope are of no use if a session keeps asking about two of
// them. The bounds are per session of ten questions, whatever is due.
func TestALessonOnTaughtVerbsSpreadsItsQuestions(t *testing.T) {
	load(t)
	for _, c := range []struct {
		id                string
		pool              int
		fewest            int     // verbs asked about in any one session
		average           float64 // verbs asked about in a session, on average
		most, leastOfAll  float64 // share of one verb in a session; of any verb over all sessions
		exceptTheNewVerbs bool
	}{
		{id: "s3-act-1", pool: 6, fewest: 3, average: 4.5, most: 0.5, leastOfAll: 0.08},
		{id: "s3-act-2", pool: 8, fewest: 4, average: 5.5, most: 0.5, leastOfAll: 0.08},
		// Half of this one is about μένω, the verb it introduces.
		{id: "s1-act-5", pool: 7, fewest: 2, average: 3.5, most: 0.5, leastOfAll: 0.03, exceptTheNewVerbs: true},
	} {
		ref := b.Lesson(c.id)
		at := scopeOf(ref)
		introduced := map[string]bool{}
		for _, id := range ref.Lesson.IntroLexemeIDs {
			introduced[id] = c.exceptTheNewVerbs
		}
		total, sessions, verbs, questions := map[string]int{}, 0, 0, 0
		for si, st := range masteryStates(ref.Section.Tense) {
			for seed := int64(1); seed <= 20; seed++ {
				plan, err := eng.Plan(exercise.PlanInput{Lesson: ref, Scope: at, Seed: seed + int64(1000*si), Attempt: int(seed) % 3, Due: st[0], Focus: st[1]})
				if err != nil {
					t.Fatalf("%s: %v", c.id, err)
				}
				asked := map[string]int{}
				for _, pl := range plan {
					asked[verbOf(pl.Item)]++
					total[verbOf(pl.Item)]++
				}
				sessions++
				verbs += len(asked)
				questions += len(plan)
				if len(asked) < c.fewest {
					t.Errorf("%s (mastery state %d, seed %d) asks about %d verbs: %v", c.id, si, seed, len(asked), asked)
				}
				for v, n := range asked {
					if !introduced[v] && float64(n) > c.most*float64(len(plan)) {
						t.Errorf("%s (mastery state %d, seed %d) asks %d of %d questions about %s", c.id, si, seed, n, len(plan), v)
					}
				}
			}
		}
		if len(total) != c.pool {
			t.Errorf("%s asked about %d verbs, %d are in its scope: %v", c.id, len(total), c.pool, total)
		}
		if avg := float64(verbs) / float64(sessions); avg < c.average {
			t.Errorf("%s asks about %.1f verbs a session; want %.1f", c.id, avg, c.average)
		}
		for v, n := range total {
			if float64(n) < c.leastOfAll*float64(questions) {
				t.Errorf("%s asks about %s in %d of %d questions", c.id, v, n, questions)
			}
		}
	}
}
