package exercise_test

import (
	"encoding/json"
	"math/rand"
	"sort"
	"strings"
	"testing"

	"github.com/leo-aa88/koinedidasko/internal/content"
	"github.com/leo-aa88/koinedidasko/internal/exercise"
)

func ask(t *testing.T, sc exercise.Scope, req exercise.Request) *exercise.Item {
	t.Helper()
	it, ok := eng.Generate(req, sc, rand.New(rand.NewSource(5)))
	if !ok {
		return nil
	}
	return it
}

func targetsOf(it *exercise.Item) string {
	var out []string
	for _, ev := range it.Evidence {
		out = append(out, ev.Target)
	}
	sort.Strings(out)
	return strings.Join(out, " ")
}

// pick answers a parse by the visible words of the options.
func pick(t *testing.T, it *exercise.Item, words ...string) exercise.Result {
	t.Helper()
	r := exercise.Response{Fields: map[string]string{}}
	for _, f := range it.Prompt.Fields {
		for _, o := range f.Options {
			for _, w := range words {
				if o.Text == w {
					r.Fields[f.Name] = o.ID
				}
			}
		}
	}
	if err := exercise.Validate(it, r); err != nil {
		t.Fatalf("%v: %v", words, err)
	}
	return exercise.Grade(it, r)
}

func fieldNames(it *exercise.Item) string {
	var out []string
	for _, f := range it.Prompt.Fields {
		out = append(out, f.Name)
	}
	return strings.Join(out, " ")
}

// Nothing of a participle reaches a learner of the six sections on tenses,
// and a spelling that is also a participle is asked there as it always was.
func TestTheOtherMoodCountsOnceItIsTaught(t *testing.T) {
	before, after := scopeAt(t, "s6-challenge"), scopeAt(t, "s7-nom-7")
	for _, f := range eng.EligibleForms(before) {
		if f.Features.IsParticiple() {
			t.Fatalf("%s is practised before participles are taught", f.ID)
		}
	}
	they := "pisteuo.pres.act.3pl" // πιστεύουσιν, also “to those believing”
	pn := exercise.Request{Kind: exercise.KindGrammar, Variant: "pn", FormID: they}
	if ask(t, before, pn) == nil {
		t.Error("πιστεύουσιν: its person is not asked in the sections on tenses")
	}
	if ask(t, after, pn) != nil {
		t.Error("πιστεύουσιν: its person is asked although it may be a participle the learner knows")
	}
	if it := ask(t, before, exercise.Request{Kind: exercise.KindGrammar, Variant: "mood", FormID: they}); it != nil {
		t.Error("the kind of form is asked before participles are taught")
	}
	if it := ask(t, after, exercise.Request{Kind: exercise.KindGrammar, Variant: "mood", FormID: they}); it != nil {
		t.Error("πιστεύουσιν: finite or participle is asked of a spelling that is both")
	}
	// A parse says which kind of form it is about, so either may be asked.
	for id, mood := range map[string]string{they: content.MoodIndicative, "pisteuo.ptcp.pres.act.m.dat.pl": content.MoodParticiple} {
		it := ask(t, after, exercise.Request{Kind: exercise.KindParse, FormID: id})
		if it == nil || it.Prompt.Mood != mood {
			t.Errorf("%s: no parse that states %s", id, mood)
		}
	}
	// εὕρισκον, “they were finding”, and εὑρίσκον, “finding”, differ by the accent
	// alone: a slip until participles are known, another form after.
	typed := exercise.Request{Kind: exercise.KindConjugate, FormID: "heurisko.impf.act.3pl"}
	if res := exercise.Grade(ask(t, before, typed), exercise.Response{Text: "εὑρίσκον"}); !res.Correct || !res.AccentOnly {
		t.Errorf("before participles: %+v", res)
	}
	res := exercise.Grade(ask(t, after, typed), exercise.Response{Text: "εὑρίσκον"})
	if res.Correct || !strings.Contains(res.Diagnostic, "participle") {
		t.Errorf("after participles: %+v", res)
	}
}

// A parse offers a field once two of its values are known and states the
// rest. What it offers is the same for every form at that point.
func TestAParticipleParseAsksWhatHasBeenContrasted(t *testing.T) {
	for _, c := range []struct{ lesson, fields, stated string }{
		{"s7-nom-1", "", ""},
		{"s7-nom-2", "lemma gender", "nominative singular"},
		{"s7-nom-3", "lemma gender number", "nominative"},
		{"s7-nom-4", "lemma gender case number", ""},
		{"s7-nom-5", "lemma gender case number", ""},
	} {
		sc := scopeAt(t, c.lesson)
		n := 0
		for _, f := range eng.EligibleForms(sc) {
			if !f.Features.IsParticiple() {
				continue
			}
			n++
			it := ask(t, sc, exercise.Request{Kind: exercise.KindParse, FormID: f.ID})
			if c.fields == "" {
				if it != nil {
					t.Errorf("%s: %s is parsed with nothing to tell apart", c.lesson, f.Surface)
				}
				continue
			}
			cue := strings.TrimSuffix("present active participle · "+c.stated, " · ")
			if it == nil || fieldNames(it) != c.fields || it.Prompt.Cue != cue {
				t.Errorf("%s: %s: %+v", c.lesson, f.Surface, it)
			}
		}
		if n == 0 {
			t.Errorf("%s: no participles", c.lesson)
		}
	}
}

// Every analysis a spelling allows is right, whole analyses only, and what
// the spelling leaves open is evidence about nothing.
func TestEveryAnalysisOfAParticipleIsAccepted(t *testing.T) {
	sc := scopeAt(t, "s7-nom-7")
	it := ask(t, sc, exercise.Request{Kind: exercise.KindParse, FormID: "echo.ptcp.pres.act.m.acc.sg"}) // ἔχοντα
	for _, words := range [][]string{{"masculine", "accusative", "singular"}, {"neuter", "nominative", "plural"}, {"neuter", "accusative", "plural"}} {
		if res := pick(t, it, append(words, "ἔχω")...); !res.Correct {
			t.Errorf("ἔχοντα: %v is marked wrong", words)
		}
	}
	for _, words := range [][]string{{"masculine", "nominative", "singular"}, {"masculine", "accusative", "plural"}, {"feminine", "accusative", "singular"}} {
		if res := pick(t, it, append(words, "ἔχω")...); res.Correct {
			t.Errorf("ἔχοντα: %v is marked right", words)
		}
	}
	if got := targetsOf(it); got != "cell:ptcp.pres.act lex:echo" {
		t.Errorf("ἔχοντα is evidence about %s", got)
	}
	// ἔχοντι is masculine or neuter for every verb, recorded or not.
	it = ask(t, sc, exercise.Request{Kind: exercise.KindParse, FormID: "krino.ptcp.pres.act.m.dat.sg"})
	if res := pick(t, it, "κρίνω", "neuter", "dative", "singular"); !res.Correct {
		t.Error("κρίνοντι: neuter is marked wrong because the course has no record of it")
	}
	if got := targetsOf(it); got != "case:dative cell:ptcp.pres.act lex:krino num:singular" {
		t.Errorf("κρίνοντι is evidence about %s", got)
	}
	if ask(t, sc, exercise.Request{Kind: exercise.KindGrammar, Variant: "gender", FormID: "krino.ptcp.pres.act.m.dat.sg"}) != nil {
		t.Error("κρίνοντι: its gender is asked although the spelling leaves it open")
	}
	// A wrong case is charged to the case, not to the verb or the number.
	res := pick(t, it, "κρίνω", "masculine", "genitive", "singular")
	for _, o := range res.Outcomes {
		if want := o.Target != "case:dative" && o.Target != "cell:ptcp.pres.act"; o.Correct != want {
			t.Errorf("genitive for dative: %s %v", o.Target, o.Correct)
		}
	}
}

// Participle questions are evidence about participles: never about a person,
// a tense or a voice. None asks for the English, none shows its answer.
func TestParticipleQuestionsKeepToTheirSubject(t *testing.T) {
	sc := scopeAt(t, "s7-nom-7")
	kinds := map[string]int{}
	for _, f := range eng.EligibleForms(sc) {
		if !f.Features.IsParticiple() {
			continue
		}
		for _, req := range []exercise.Request{{Kind: exercise.KindG2E}, {Kind: exercise.KindE2G}, {Kind: exercise.KindGrammar, Variant: "pn"}, {Kind: exercise.KindGrammar, Variant: "tense"}, {Kind: exercise.KindGrammar, Variant: "voice"}} {
			req.FormID = f.ID
			if ask(t, sc, req) != nil {
				t.Errorf("%s: %s %s is asked of a participle", f.Surface, req.Kind, req.Variant)
			}
		}
		for _, req := range []exercise.Request{{Kind: exercise.KindGrammar, Variant: "mood"}, {Kind: exercise.KindGrammar, Variant: "gender"}, {Kind: exercise.KindGrammar, Variant: "case"}, {Kind: exercise.KindGrammar, Variant: "number"},
			{Kind: exercise.KindEnding}, {Kind: exercise.KindAssemble}, {Kind: exercise.KindDecompose}, {Kind: exercise.KindStem}, {Kind: exercise.KindTransform}, {Kind: exercise.KindConjugate}, {Kind: exercise.KindParse}} {
			req.FormID = f.ID
			it := ask(t, sc, req)
			if it == nil {
				continue
			}
			kinds[req.Kind+req.Variant]++
			for _, ev := range it.Evidence {
				if k, _, _ := strings.Cut(ev.Target, ":"); k == "pn" || k == "tense" || k == "voice" || k == "pat" {
					t.Errorf("%s is evidence about %s", it.Key, ev.Target)
				}
			}
			raw, _ := json.Marshal(it.Prompt)
			if strings.Contains(string(raw), "alsoCells") || strings.Contains(string(raw), it.Feedback.Explanation) {
				t.Errorf("%s: the prompt shows the answer", it.Key)
			}
		}
	}
	if len(kinds) != 11 {
		t.Errorf("kinds asked: %v", kinds)
	}
}

// A review reaches participles once they are taught, serves each of their
// dimensions when due, and its tense filter tells them from the indicative.
func TestReviewServesParticipleTargets(t *testing.T) {
	sc := scopeAt(t, "s7-nom-7")
	for _, target := range []string{"mood:participle", "mood:indicative", "gender:masculine", "gender:feminine", "gender:neuter", "case:nominative", "case:genitive", "case:dative", "case:accusative", "num:singular", "num:plural", "cell:ptcp.pres.act", "piece:participle", "piece:case"} {
		plan, err := eng.Plan(exercise.PlanInput{Scope: sc, Seed: 7, Size: 12, Due: []string{target}})
		if err != nil {
			t.Fatal(err)
		}
		served := false
		for _, pl := range plan {
			for _, ev := range pl.Item.Evidence {
				served = served || ev.Target == target
			}
		}
		if !served {
			t.Errorf("%s is due and no question shows it", target)
		}
	}
	for filter, participle := range map[string]bool{"pres": false, "ptcp.pres": true} {
		plan, err := eng.Plan(exercise.PlanInput{Scope: sc, Seed: 9, Size: 12, Filter: exercise.Filter{Tense: filter}})
		if err != nil {
			t.Fatal(err)
		}
		verses := 0
		for _, pl := range plan {
			if b.Form(pl.Item.FormID).Features.IsParticiple() != participle {
				t.Errorf("filter %s asks %s", filter, pl.Item.Key)
			}
			if pl.Item.PassageID != "" {
				verses++
			}
		}
		if verses == 0 {
			t.Errorf("filter %s: no verse in the review", filter)
		}
	}
}

// The first lesson sets participles beside finite verbs, two of each, and
// every lesson of the part fills its session.
func TestTheParticipleLessonsPlanFully(t *testing.T) {
	load(t)
	for _, ref := range b.Lessons() {
		if !ref.Section.Participial() {
			continue
		}
		for seed := int64(1); seed <= 12; seed++ {
			plan, err := eng.Plan(exercise.PlanInput{Lesson: ref, Scope: scopeOf(ref), Seed: seed, Attempt: int(seed) % 3})
			if err != nil {
				t.Fatal(err)
			}
			if len(plan) != ref.Lesson.Practice.Items {
				t.Errorf("%s seed %d: %d questions, want %d", ref.Lesson.ID, seed, len(plan), ref.Lesson.Practice.Items)
			}
			moods := map[string]int{}
			for _, pl := range plan {
				if strings.HasPrefix(pl.Item.Key, "grammar:mood:") {
					moods[b.Form(pl.Item.FormID).Features.Mood]++
				} else if f := b.Form(pl.Item.FormID); !f.Features.IsParticiple() {
					t.Errorf("%s drills the finite %s", ref.Lesson.ID, f.Surface)
				}
			}
			if ref.Lesson.ID == "s7-nom-1" && (moods[content.MoodIndicative] != 2 || moods[content.MoodParticiple] < 2) {
				t.Errorf("seed %d: kinds of form asked %v", seed, moods)
			}
		}
	}
}
