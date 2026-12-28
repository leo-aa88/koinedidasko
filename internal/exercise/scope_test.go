package exercise_test

import (
	"encoding/json"
	"math/rand"
	"strings"
	"testing"

	"github.com/leo-aa88/koinedidasko/internal/content"
	"github.com/leo-aa88/koinedidasko/internal/exercise"
)

// A session has a grammatical scope of its own, apart from everything the
// learner has acquired (ADR 0013). These tests take a learner who has
// finished the course back through every lesson and challenge.

func fullScope(t *testing.T) exercise.Scope {
	t.Helper()
	load(t)
	lessons := b.Lessons()
	return scopeOf(lessons[len(lessons)-1])
}

// masteryStates are due and struggling targets a learner might carry into a
// lesson: none; a spread over every tense and dimension; and only material
// from other tenses, which no single-tense lesson can serve.
func masteryStates(tense string) [][2][]string {
	spread := []string{"tense:pres", "tense:impf", "tense:fut", "tense:aor", "tense:perf", "tense:plup", "voice:act", "voice:mp", "voice:mid", "voice:pas",
		"pn:1sg", "pn:3pl", "cell:pres.act.3sg", "cell:impf.act.3pl", "cell:aor.act.3sg", "cell:perf.mp.3sg", "lex:laleo", "lex:pisteuo", "lex:erchomai",
		"piece:augment", "piece:ending", "piece:reduplication", "rule:contract-e", exercise.TargetContextVoice}
	var elsewhere []string
	for _, tn := range content.Tenses {
		if tn != tense {
			elsewhere = append(elsewhere, "tense:"+tn, "cell:"+tn+".act.3sg")
		}
	}
	return [][2][]string{{nil, nil}, {spread, {"pn:3pl", "piece:augment"}}, {elsewhere, elsewhere[:2]}}
}

// scopeRule is the rule restated from the curriculum alone, independently of
// the engine: which forms a lesson may show (ADR 0013 as amended by ADR 0017).
func scopeRule(ref *content.LessonRef) func(f *content.Form) (bool, string) {
	l := ref.Lesson
	set := func(list []string) map[string]bool {
		m := map[string]bool{}
		for _, k := range list {
			m[k] = true
		}
		return m
	}
	focus, compare, intro, teaches := set(l.Practice.FocusParadigms), set(l.Practice.CompareParadigms), set(l.IntroLexemeIDs), set(l.TeachesConceptIDs)
	lex, con := b.TaughtThrough(ref.Index)
	at := exercise.Scope{Lexemes: lex, Concepts: con}
	carries := func(f *content.Form) bool {
		for _, c := range append(append([]string{}, f.ConceptIDs...), f.VoiceConceptID) {
			if teaches[c] {
				return true
			}
		}
		return false
	}
	// A lesson is about particular verbs when it introduces some, or teaches
	// nothing but the stems of particular verbs.
	onlyStems := len(l.TeachesConceptIDs) > 0
	for _, id := range l.TeachesConceptIDs {
		onlyStems = onlyStems && b.Concept(id).Type == "stem"
	}
	aboutVerbs := len(l.IntroLexemeIDs) > 0 || onlyStems
	// Its verbs, and the paradigms of mixed voice it teaches a form of.
	verbs, mixed := set(l.IntroLexemeIDs), map[string]bool{}
	for i := range b.Forms {
		if f := &b.Forms[i]; carries(f) {
			verbs[f.LexemeID] = true
			mixed[f.ParadigmID] = mixed[f.ParadigmID] || f.OwnVoice()
		}
	}
	return func(f *content.Form) (bool, string) {
		if !at.Eligible(f) {
			return false, "taught after this lesson"
		}
		key := f.ParadigmKey()
		if l.Kind != content.LessonOrdinary {
			return focus[key], "outside the focus"
		}
		if !focus[key] && !compare[key] {
			return false, "a paradigm the lesson does not declare"
		}
		if !aboutVerbs {
			if f.Features.Tense == ref.Section.Tense || compare[key] || carries(f) {
				return true, ""
			}
			return false, "another tense, not compared, not a concept of the lesson"
		}
		if compare[key] {
			return verbs[f.LexemeID], "compared, but not one of the lesson's verbs"
		}
		if intro[f.LexemeID] || carries(f) || mixed[f.ParadigmID] {
			return true, ""
		}
		return false, "a verb the lesson neither introduces nor teaches a concept of"
	}
}

// greekShown lists every whole Greek form a question puts before the learner
// besides its target: the form displayed and the forms offered as choices.
func greekShown(it *exercise.Item) []string {
	if it.Kind == exercise.KindLexical {
		return nil // dictionary forms
	}
	var out []string
	if it.Prompt.Greek != "" {
		out = append(out, it.Prompt.Greek)
	}
	for _, o := range it.Prompt.Options {
		if o.Lang == "grc" && !strings.HasPrefix(o.Text, "-") && !strings.HasSuffix(o.Text, "-") {
			out = append(out, o.Text)
		}
	}
	return out
}

func TestNoQuestionLeavesTheSessionScope(t *testing.T) {
	full := fullScope(t)
	questions, retries, shown := 0, 0, 0
	for _, ref := range b.Lessons() {
		l := ref.Lesson
		rule := scopeRule(ref)
		check := func(it *exercise.Item, what string) {
			t.Helper()
			f := b.Form(it.FormID)
			if f != nil {
				if ok, why := rule(f); !ok {
					t.Errorf("%s: %s %s is on %s (%s): %s", l.ID, what, it.Key, f.Surface, f.ParadigmKey(), why)
				}
			}
			if it.PassageID != "" {
				if tf := b.TargetForm(b.Passage(it.PassageID)); tf != f {
					t.Errorf("%s: %s highlights another verb than it asks about", l.ID, it.Key)
				}
			}
			for _, g := range greekShown(it) {
				shown++
				forms := b.Homographs(g)
				ok := len(forms) == 0 // a piece or stem
				for _, h := range forms {
					in, _ := rule(h)
					ok = ok || in
				}
				if !ok {
					t.Errorf("%s: %s %s shows %s, which is no form of the lesson's scope", l.ID, what, it.Key, g)
				}
			}
			// A section challenge stays in its own tense, whatever else is known.
			if l.Kind == content.LessonChallenge && l.ID != "s6-challenge" && f != nil && f.Features.Tense != ref.Section.Tense {
				t.Errorf("%s: %s %s is %s", l.ID, what, it.Key, content.TenseNames[f.Features.Tense])
			}
		}
		for si, st := range masteryStates(ref.Section.Tense) {
			for seed := int64(1); seed <= 2; seed++ {
				in := exercise.PlanInput{Lesson: ref, Scope: full, Seed: seed + int64(10*si), Attempt: int(seed) % 3, Due: st[0], Focus: st[1]}
				plan, err := eng.Plan(in)
				if err != nil {
					t.Fatalf("%s: %v", l.ID, err)
				}
				var keys []string
				for _, pl := range plan {
					keys = append(keys, pl.Item.Key)
				}
				for _, pl := range plan {
					questions++
					check(pl.Item, "question")
					// Miss it every way it can be missed: each target on its own, and all together.
					var all []string
					for _, ev := range pl.Item.Evidence {
						all = append(all, ev.Target)
					}
					misses := [][]string{all}
					for _, tg := range all {
						misses = append(misses, []string{tg})
					}
					for mi, wrong := range misses {
						if rem, ok := eng.Remedial(pl.Item, wrong, full, ref, exercise.Filter{}, in.Seed+int64(mi)+1, keys, nil); ok {
							retries++
							check(rem, "the retry of "+pl.Item.Key+",")
						}
					}
				}
			}
		}
	}
	if questions < 5000 || retries < 5000 || shown < 5000 {
		t.Fatalf("checked %d questions, %d retries, %d Greek forms shown", questions, retries, shown)
	}
	t.Logf("%d questions, %d retries and %d Greek forms shown, all inside their lesson's scope", questions, retries, shown)
}

// What a learner went on to learn does not change a lesson. With the same
// seed, the same mastery targets and the same recently met verses, the
// session of a learner who has finished the course is, to the byte, the
// session of a learner who has only just reached the lesson.
func TestALessonRevisitedIsTheLessonItWas(t *testing.T) {
	full := fullScope(t)
	recent := [][]string{nil, {"ROM 1:9", "JHN 4:8", "ACT 27:18", "MAT 12:7", "LUK 5:33", "1CO 15:13", "GAL 4:23", "JHN 1:35"}}
	compared := 0
	for _, ref := range b.Lessons() {
		at := scopeOf(ref)
		for si, st := range masteryStates(ref.Section.Tense) {
			for seed := int64(1); seed <= 2; seed++ {
				in := exercise.PlanInput{Lesson: ref, Seed: seed + int64(7*si), Attempt: int(seed) % 3, Due: st[0], Focus: st[1], Seen: recent[(si+int(seed))%2]}
				in.Scope = at
				then := planJSON(t, in)
				in.Scope = full
				now := planJSON(t, in)
				compared++
				if then != now {
					t.Fatalf("%s (seed %d, mastery state %d): a learner who has finished the course gets a different session from one who has just reached the lesson", ref.Lesson.ID, in.Seed, si)
				}
			}
		}
	}
	if compared != len(b.Lessons())*6 {
		t.Fatalf("compared %d sessions", compared)
	}
}

// Due and weak targets that the lesson cannot serve are not served by
// leaving the lesson: their places go to in-scope questions, and the session
// is as long as it would have been.
func TestOutOfScopeTargetsDoNotChangeALessonsLength(t *testing.T) {
	full := fullScope(t)
	for _, ref := range b.Lessons() {
		st := masteryStates(ref.Section.Tense)
		for seed := int64(1); seed <= 3; seed++ {
			plain, err := eng.Plan(exercise.PlanInput{Lesson: ref, Scope: full, Seed: seed})
			if err != nil {
				t.Fatal(err)
			}
			loaded, err := eng.Plan(exercise.PlanInput{Lesson: ref, Scope: full, Seed: seed, Due: st[2][0], Focus: st[2][1]})
			if err != nil {
				t.Fatal(err)
			}
			if d := len(loaded) - len(plain); d < -1 || d > 1 || len(loaded) < ref.Lesson.Practice.Items {
				t.Errorf("%s seed %d: %d questions with out-of-scope targets due, %d without, %d planned", ref.Lesson.ID, seed, len(loaded), len(plain), ref.Lesson.Practice.Items)
			}
		}
	}
}

// The section challenges are about their own tense; "The whole indicative"
// alone is cumulative, and stays so.
func TestChallengesKeepToTheirTense(t *testing.T) {
	full := fullScope(t)
	for _, ref := range b.Lessons() {
		l := ref.Lesson
		if l.Kind != content.LessonChallenge {
			continue
		}
		tenses := map[string]bool{}
		for seed := int64(1); seed <= 30; seed++ {
			plan, err := eng.Plan(exercise.PlanInput{Lesson: ref, Scope: full, Seed: seed, Due: masteryStates(ref.Section.Tense)[1][0]})
			if err != nil {
				t.Fatal(err)
			}
			for _, pl := range plan {
				if f := b.Form(pl.Item.FormID); f != nil {
					tenses[f.Features.Tense] = true
				}
			}
			if last := plan[len(plan)-1].Item; last.Kind != exercise.KindNTParse {
				t.Fatalf("%s: ends with %s", l.ID, last.Kind)
			}
		}
		if l.ID == "s6-challenge" {
			if len(tenses) != len(content.Tenses) {
				t.Errorf("The whole indicative covers %d of %d tenses: %v", len(tenses), len(content.Tenses), tenses)
			}
			continue
		}
		if len(tenses) != 1 || !tenses[ref.Section.Tense] {
			t.Errorf("%s shows %v; want only the %s", l.ID, tenses, content.TenseNames[ref.Section.Tense])
		}
	}
}

// Names are not Greek. A lesson on one tense still offers the names of the
// tenses and voices the learner had met by then, so that "which tense?" and
// a parse keep their point; only the forms shown are held to the scope.
func TestTaughtLabelsStayAvailable(t *testing.T) {
	full := fullScope(t)
	ref := b.Lesson("s2-challenge") // imperfect only
	view := eng.SessionView(full, ref)
	for _, f := range view.Forms() {
		if f.Features.Tense != "impf" {
			t.Fatalf("%s is in the imperfect challenge", f.ID)
		}
	}
	tenseQ, ok := view.Generate(exercise.Request{Kind: exercise.KindGrammar, Variant: "tense", FormID: "lyo.impf.act.3sg"}, rand.New(rand.NewSource(1)))
	if !ok || strings.Join(texts(tenseQ), " ") != "present imperfect" {
		t.Fatalf("which tense? in the imperfect challenge offers %v", texts(tenseQ))
	}
	parse, ok := view.Generate(exercise.Request{Kind: exercise.KindParse, FormID: "lyo.impf.mp.3sg"}, rand.New(rand.NewSource(1)))
	if !ok {
		t.Fatal("no parse")
	}
	for _, fl := range parse.Prompt.Fields {
		var names []string
		for _, o := range fl.Options {
			names = append(names, o.Text)
		}
		switch fl.Name {
		case "tense":
			if strings.Join(names, " ") != "present imperfect" {
				t.Errorf("tense names in a parse: %v", names)
			}
		case "voice":
			// εἰμί's ἤμην has taught "middle" by then, but a bare imperfect
			// of λύω is named by the shared label alone.
			if got := strings.Join(voicesFor(parse, "λύω", "imperfect"), " "); got != "active middle/passive" {
				t.Errorf("voice names in a parse of the imperfect: %v", got)
			}
		}
	}
	// Names taught later are not offered: the lesson is cut off at its place.
	if strings.Contains(strings.Join(texts(tenseQ), " "), "future") {
		t.Error("a tense taught after the lesson is offered as a name")
	}
	// Greek choices are another matter: all of them are imperfects.
	e2g, ok := view.Generate(exercise.Request{Kind: exercise.KindE2G, FormID: "laleo.impf.act.3sg"}, rand.New(rand.NewSource(2)))
	if !ok {
		t.Fatal("no form question")
	}
	for _, o := range e2g.Prompt.Options {
		in := false
		for _, h := range b.Homographs(o.Text) {
			in = in || h.Features.Tense == "impf"
		}
		if !in {
			t.Errorf("%s is offered beside an imperfect in the imperfect challenge", o.Text)
		}
	}
	// And a form of another tense cannot be asked about there at all.
	if _, ok := view.Generate(exercise.Request{Kind: exercise.KindG2E, FormID: "laleo.pres.act.3sg"}, rand.New(rand.NewSource(1))); ok {
		t.Error("a present form can be asked about in the imperfect challenge")
	}
}

// Narrowing a session must not make a right answer wrong. γεννᾷ is "he
// fathers" (active) and "you are being born" (middle/passive). In the lesson
// that introduces γεννάω the middle/passive is outside the scope, yet the
// learner knows it: a parse still accepts every reading, and a question
// that only one reading could answer is not asked.
func TestAmbiguousFormsKeepEveryAnalysisInANarrowSession(t *testing.T) {
	full := fullScope(t)
	ref := b.Lesson("s5-act-9")
	f := b.Form("gennao.pres.act.3sg")
	other := b.Form("gennao.pres.mp.2sg")
	if f == nil || other == nil || !f.Spelled(other.Surface) {
		t.Fatalf("γεννᾷ is no longer two forms: %v %v", f, other)
	}
	ls := eng.LessonScope(full, ref)
	if !ls.Allows(f) || ls.Allows(other) || !ls.Known.Eligible(other) {
		t.Fatalf("scope of %s: active %v, middle/passive %v (known %v)", ref.Lesson.ID, ls.Allows(f), ls.Allows(other), ls.Known.Eligible(other))
	}
	view := eng.SessionView(full, ref)
	wide := eng.View(ls.Known) // the same knowledge with no session scope
	parse, ok := view.Generate(exercise.Request{Kind: exercise.KindParse, FormID: f.ID}, rand.New(rand.NewSource(1)))
	open, ok2 := wide.Generate(exercise.Request{Kind: exercise.KindParse, FormID: f.ID}, rand.New(rand.NewSource(1)))
	if !ok || !ok2 {
		t.Fatal("no parse of γεννᾷ")
	}
	a, _ := json.Marshal(parse.Answer.Analyses)
	o, _ := json.Marshal(open.Answer.Analyses)
	// "He fathers", and "you are being born" by the shared label: a bare
	// form offers no separate middle or passive (ADR 0011).
	if string(a) != string(o) || len(parse.Answer.Analyses) != 2 {
		t.Fatalf("the narrow session accepts %d analyses of γεννᾷ, the open one %d", len(parse.Answer.Analyses), len(open.Answer.Analyses))
	}
	// One-feature questions that the spelling cannot settle are left out.
	for _, variant := range []string{"voice", "pn"} {
		if it, ok := view.Generate(exercise.Request{Kind: exercise.KindGrammar, Variant: variant, FormID: f.ID}, rand.New(rand.NewSource(1))); ok {
			t.Errorf("%s is asked of γεννᾷ, which has two answers: %s", variant, it.Key)
		}
	}
	// Its other meaning is never offered as a wrong one.
	for seed := int64(1); seed <= 20; seed++ {
		it, ok := view.Generate(exercise.Request{Kind: exercise.KindG2E, FormID: f.ID}, rand.New(rand.NewSource(seed)))
		if !ok {
			continue
		}
		for _, opt := range it.Prompt.Options {
			for _, en := range other.English {
				if opt.Text == en {
					t.Fatalf("“%s”, a right meaning of γεννᾷ, is offered as a wrong one", en)
				}
			}
		}
	}
	// The shared middle/passive label still accepts both readings in a
	// session narrowed to one tense.
	mp, ok := eng.SessionView(full, b.Lesson("s2-challenge")).Generate(exercise.Request{Kind: exercise.KindParse, FormID: "lyo.impf.mp.3sg"}, rand.New(rand.NewSource(1)))
	if !ok || len(mp.Answer.Analyses) < 1 {
		t.Fatal("no parse of ἐλύετο")
	}
}

// Review and practice sessions are not narrowed: they range over everything
// the learner has acquired, and a filter narrows them as it always did. (The
// exact sessions are pinned in TestRegularLessonsPlanAsBefore.)
func TestReviewStillRangesOverEverythingAcquired(t *testing.T) {
	full := fullScope(t)
	tenses := map[string]bool{}
	for seed := int64(1); seed <= 12; seed++ {
		plan, err := eng.Plan(exercise.PlanInput{Scope: full, Seed: seed, Due: masteryStates("pres")[1][0]})
		if err != nil {
			t.Fatal(err)
		}
		for _, pl := range plan {
			if f := b.Form(pl.Item.FormID); f != nil {
				tenses[f.Features.Tense] = true
			}
		}
	}
	if len(tenses) != len(content.Tenses) {
		t.Fatalf("general review reached %d of %d tenses", len(tenses), len(content.Tenses))
	}
	plan, err := eng.Plan(exercise.PlanInput{Scope: full, Seed: 3, Filter: exercise.Filter{Tense: "aor"}, Due: masteryStates("aor")[1][0]})
	if err != nil {
		t.Fatal(err)
	}
	for _, pl := range plan {
		if f := b.Form(pl.Item.FormID); f != nil && f.Features.Tense != "aor" {
			t.Errorf("a review filtered to the aorist asks about %s", f.ID)
		}
	}
}
