package exercise_test

import (
	"fmt"
	"math/rand"
	"sort"
	"strings"
	"testing"

	"github.com/leo-aa88/koinedidasko/internal/content"
	"github.com/leo-aa88/koinedidasko/internal/exercise"
)

// A lesson that practises its own verbs is about those verbs (ADR 0017), and
// the curriculum declares which lessons do (ADR 0018). These
// tests name the cases one by one; TestNoQuestionLeavesTheSessionScope checks
// the rule itself over every lesson.

// verbOf is the verb a question is about: the verb of its form, or the verb
// whose meaning it asks.
func verbOf(it *exercise.Item) string {
	if f := b.Form(it.FormID); f != nil {
		return f.LexemeID
	}
	return it.LexemeID
}

// offLesson lists what a question shows that is not of the given verbs: the
// verb it is about, and every whole Greek form it displays or offers.
func offLesson(it *exercise.Item, verbs map[string]bool) []string {
	var out []string
	if v := verbOf(it); !verbs[v] {
		out = append(out, "is about "+v)
	}
	for _, g := range greekShown(it) {
		forms := b.Homographs(g)
		ok := len(forms) == 0 // a piece or a stem
		for _, h := range forms {
			ok = ok || verbs[h.LexemeID]
		}
		if !ok {
			out = append(out, "shows "+g)
		}
	}
	return out
}

// unrelatedDue are due and struggling targets on verbs and grammar a lesson
// on σῴζω and ἀποστέλλω does not own: other verbs, other verbs' stems and
// rules, and dimensions that other verbs could serve as well.
var unrelatedDue = [][2][]string{
	{nil, nil},
	{{"lex:pisteuo", "lex:zeteo", "lex:lego", "lex:krino", "stem:lego.fut", "rule:liquid-future", "rule:contract-e", "cell:fut.act.1pl", "cell:pres.act.3sg", "tense:fut", "tense:pres", "tense:impf", "voice:act", "pn:3pl", "piece:tense", "piece:ending"},
		{"lex:pisteuo", "pn:2sg", "piece:stem"}},
	{{"lex:laleo", "lex:eimi", "cell:impf.act.3pl", "cell:pres.mp.3sg", "tense:impf", "voice:mp", exercise.TargetContextVoice}, {"lex:akouo", "tense:impf"}},
}

func TestALessonOnNewVerbsAsksOnlyAboutThem(t *testing.T) {
	load(t)
	ref := b.Lesson("s3-act-6")
	verbs := map[string]bool{"sozo": true, "apostello": true}
	// A learner who has just reached the lesson (the first practice), and one
	// who has finished the course and practises it again.
	learners := map[string]exercise.Scope{"first practice": scopeOf(ref), "practising again after the course": fullScope(t)}
	questions, retries, due := 0, 0, 0
	for who, sc := range learners {
		for si, st := range unrelatedDue {
			for seed := int64(1); seed <= 6; seed++ {
				in := exercise.PlanInput{Lesson: ref, Scope: sc, Seed: seed + int64(100*si), Attempt: int(seed) % 3, Due: st[0], Focus: st[1]}
				plan, err := eng.Plan(in)
				if err != nil {
					t.Fatalf("%s: %v", who, err)
				}
				if len(plan) < ref.Lesson.Practice.Items {
					t.Errorf("%s (mastery state %d, seed %d): %d questions, the lesson has %d", who, si, seed, len(plan), ref.Lesson.Practice.Items)
				}
				var used []string
				for _, pl := range plan {
					used = append(used, pl.Item.Key)
				}
				for _, pl := range plan {
					questions++
					if pl.Slot == "warmup" {
						t.Errorf("%s: %s is a warm-up on earlier material", who, pl.Item.Key)
					}
					if pl.Slot == "due" {
						due++
					}
					for _, off := range offLesson(pl.Item, verbs) {
						t.Errorf("%s (mastery state %d, seed %d): %s question %s %s", who, si, seed, pl.Slot, pl.Item.Key, off)
					}
					// A wrong answer, missed every way it can be: the retry
					// keeps to the lesson's verbs too.
					var all []string
					for _, ev := range pl.Item.Evidence {
						all = append(all, ev.Target)
					}
					misses := [][]string{all}
					for _, tg := range all {
						misses = append(misses, []string{tg})
					}
					for mi, wrong := range misses {
						rem, ok := eng.Remedial(pl.Item, wrong, sc, ref, exercise.Filter{}, in.Seed+int64(mi)+1, used, nil)
						if !ok {
							continue
						}
						retries++
						for _, off := range offLesson(rem, verbs) {
							t.Errorf("%s: the retry of %s, %s, %s", who, pl.Item.Key, rem.Key, off)
						}
					}
				}
			}
		}
	}
	if questions < 400 || retries < 400 || due == 0 {
		t.Fatalf("checked %d questions (%d on due targets) and %d retries", questions, due, retries)
	}
}

// The same holds for every lesson that introduces verbs, teaches no concept
// and practises its own verbs: nothing but its new verbs, whatever is due.
func TestLessonsThatOnlyIntroduceVerbsKeepToThem(t *testing.T) {
	full := fullScope(t)
	lessons := 0
	for _, ref := range b.Lessons() {
		l := ref.Lesson
		if l.Practice.Verbs != content.VerbsOwn || len(l.IntroLexemeIDs) == 0 || len(l.TeachesConceptIDs) > 0 {
			continue
		}
		lessons++
		verbs := map[string]bool{}
		for _, id := range l.IntroLexemeIDs {
			verbs[id] = true
		}
		for si, st := range masteryStates(ref.Section.Tense) {
			for seed := int64(1); seed <= 3; seed++ {
				plan, err := eng.Plan(exercise.PlanInput{Lesson: ref, Scope: full, Seed: seed + int64(10*si), Due: st[0], Focus: st[1]})
				if err != nil {
					t.Fatalf("%s: %v", l.ID, err)
				}
				if len(plan) < l.Practice.Items {
					t.Errorf("%s: %d questions, the lesson has %d", l.ID, len(plan), l.Practice.Items)
				}
				for _, pl := range plan {
					for _, off := range offLesson(pl.Item, verbs) {
						t.Errorf("%s (mastery state %d, seed %d): %s %s", l.ID, si, seed, pl.Item.Key, off)
					}
				}
			}
		}
	}
	if lessons < 10 {
		t.Fatalf("only %d lessons introduce verbs and teach nothing else", lessons)
	}
}

// A lesson about a mechanism keeps the verbs taught before it: the temporal
// augment is shown on every verb that begins with a vowel, beside the verbs
// that take the plain augment.
func TestALessonOnAMechanismKeepsEarlierVerbs(t *testing.T) {
	load(t)
	ref := b.Lesson("s2-act-3")
	if l := ref.Lesson; len(l.IntroLexemeIDs) != 0 || strings.Join(l.TeachesConceptIDs, " ") != "rule:augment-temporal" {
		t.Fatalf("s2-act-3 is no longer the lesson on the temporal augment alone: %v %v", l.IntroLexemeIDs, l.TeachesConceptIDs)
	}
	at := scopeOf(ref)
	// Every verb taught so far that has an imperfect active is in the session.
	want, got := map[string]bool{}, map[string]bool{}
	for i := range b.Forms {
		if f := &b.Forms[i]; at.Eligible(f) && f.ParadigmKey() == "impf.act" {
			want[f.LexemeID] = true
		}
	}
	for _, f := range eng.SessionView(at, ref).Forms() {
		got[f.LexemeID] = true
	}
	if len(want) < 5 || len(got) != len(want) {
		t.Fatalf("the session has %d verbs, %d verbs taught so far have an imperfect active", len(got), len(want))
	}
	asked, rule, plain, warmup := map[string]bool{}, 0, 0, 0
	for si, st := range masteryStates("impf") {
		for seed := int64(1); seed <= 6; seed++ {
			plan, err := eng.Plan(exercise.PlanInput{Lesson: ref, Scope: at, Seed: seed + int64(10*si), Due: st[0], Focus: st[1]})
			if err != nil {
				t.Fatal(err)
			}
			for _, pl := range plan {
				f := b.Form(pl.Item.FormID)
				if f == nil {
					continue
				}
				asked[f.LexemeID] = true
				if strings.Contains(" "+strings.Join(f.ConceptIDs, " ")+" ", " rule:augment-temporal ") {
					rule++
				} else {
					plain++
				}
				if pl.Slot == "warmup" {
					warmup++
				}
			}
		}
	}
	if len(asked) < 5 || rule == 0 || plain == 0 || warmup == 0 {
		t.Fatalf("asked about %d verbs: %d questions on the temporal augment, %d on other imperfects, %d warm-ups", len(asked), rule, plain, warmup)
	}
}

// A stem serves several tenses. Teaching it does not bring a paradigm into a
// lesson that the lesson does not declare: the lesson on ἔγνων teaches γνω-,
// and the future passive γνωσθήσονται, built on γνω- too, stays out of it.
func TestASharedStemDoesNotBringInAnUndeclaredParadigm(t *testing.T) {
	full := fullScope(t)
	checked, outside := 0, 0
	for _, ref := range b.Lessons() {
		l := ref.Lesson
		if l.Kind != content.LessonOrdinary {
			continue
		}
		declared, teaches := map[string]bool{}, map[string]bool{}
		for _, k := range append(append([]string{}, l.Practice.FocusParadigms...), l.Practice.CompareParadigms...) {
			declared[k] = true
		}
		for _, c := range l.TeachesConceptIDs {
			teaches[c] = true
		}
		// The forms a taught concept is carried by outside the declared
		// paradigms: taught by now, and not this lesson's.
		at := scopeOf(ref)
		view := eng.SessionView(full, ref)
		for i := range b.Forms {
			f := &b.Forms[i]
			carried := false
			for _, c := range f.ConceptIDs {
				carried = carried || teaches[c]
			}
			if carried && at.Eligible(f) && !declared[f.ParadigmKey()] {
				outside++
				if view.Has(f) {
					t.Errorf("%s: %s (%s) is in the session, and %s is not a paradigm of the lesson", l.ID, f.Surface, f.ID, f.ParadigmKey())
				}
			}
		}
		for si, st := range masteryStates(ref.Section.Tense) {
			for seed := int64(1); seed <= 2; seed++ {
				plan, err := eng.Plan(exercise.PlanInput{Lesson: ref, Scope: full, Seed: seed + int64(10*si), Due: st[0], Focus: st[1]})
				if err != nil {
					t.Fatalf("%s: %v", l.ID, err)
				}
				for _, pl := range plan {
					if f := b.Form(pl.Item.FormID); f != nil {
						checked++
						if !declared[f.ParadigmKey()] {
							t.Errorf("%s: %s is on %s, %s, which the lesson does not declare", l.ID, pl.Item.Key, f.Surface, f.ParadigmKey())
						}
					}
				}
			}
		}
	}
	// The case that was reported: γνωσθήσονται in the lesson on ἔγνων.
	ref := b.Lesson("s4-act-7")
	view := eng.SessionView(full, ref)
	found := false
	for i := range b.Forms {
		f := &b.Forms[i]
		if f.LexemeID == "ginosko" && f.ParadigmKey() == "fut.pas" && scopeOf(ref).Eligible(f) {
			found = true
			if view.Has(f) {
				t.Errorf("s4-act-7 still has %s", f.Surface)
			}
		}
	}
	if !found || outside < 20 || checked < 2000 {
		t.Fatalf("the future passive of γινώσκω taught by s4-act-7: %v; %d forms outside a declared paradigm, %d questions checked", found, outside, checked)
	}
}

// Everything a lesson teaches can be practised in it: a concept that has
// forms by the lesson's place has some in the lesson's session.
func TestEveryTaughtConceptHasAFormInItsLesson(t *testing.T) {
	load(t)
	for _, ref := range b.Lessons() {
		l := ref.Lesson
		at := scopeOf(ref)
		view := eng.SessionView(at, ref)
		for _, c := range l.TeachesConceptIDs {
			taught, in := 0, 0
			for i := range b.Forms {
				f := &b.Forms[i]
				has := f.VoiceConceptID == c
				for _, fc := range f.ConceptIDs {
					has = has || fc == c
				}
				if has && at.Eligible(f) {
					taught++
					if view.Has(f) {
						in++
					}
				}
			}
			if taught > 0 && in == 0 {
				t.Errorf("%s teaches %s, and none of its %d forms is in the lesson's practice", l.ID, c, taught)
			}
		}
	}
}

// A review is not a lesson: for the same learner, with the same verbs due, it
// goes on asking about every verb acquired.
func TestReviewIsNotNarrowedToALessonsVerbs(t *testing.T) {
	load(t)
	sc := scopeOf(b.Lesson("s3-act-6"))
	asked := map[string]bool{}
	for si, st := range unrelatedDue {
		for seed := int64(1); seed <= 4; seed++ {
			plan, err := eng.Plan(exercise.PlanInput{Scope: sc, Seed: seed + int64(100*si), Due: st[0], Focus: st[1]})
			if err != nil {
				t.Fatal(err)
			}
			for _, pl := range plan {
				asked[verbOf(pl.Item)] = true
			}
		}
	}
	var list []string
	for v := range asked {
		list = append(list, v)
	}
	sort.Strings(list)
	if len(list) < 15 || !asked["pisteuo"] || !asked["lego"] {
		t.Fatalf("review at s3-act-6 asked about %d verbs: %s", len(list), fmt.Sprint(list))
	}
}

// Headwords are not forms. A question keeps to the lesson in the form it
// tests; the dictionary forms it offers as choices (the verb field of a
// parse, the verbs of "which Greek verb has this meaning?") are the verbs
// taught by the lesson's place, the lesson's own and earlier ones alike.
// With the lesson's verbs alone, naming the verb of a form in a lesson on
// one verb would be no question at all. Nothing taught after the lesson is
// ever offered (ADR 0017).
func TestHeadwordChoicesAreTheVerbsTaughtSoFar(t *testing.T) {
	full := fullScope(t)
	byLemma := map[string]string{}
	for i := range b.Lexemes {
		byLemma[b.Lexemes[i].Lemma] = b.Lexemes[i].ID
	}
	parses, meanings, earlier := 0, 0, 0
	for _, ref := range b.Lessons() {
		l := ref.Lesson
		if l.Kind != content.LessonOrdinary || len(l.IntroLexemeIDs) == 0 {
			continue
		}
		taught, _ := b.TaughtThrough(ref.Index)
		own := map[string]bool{}
		for _, id := range l.IntroLexemeIDs {
			own[id] = true
		}
		// headwords checks the dictionary forms a question offers: each a
		// verb taught by now, the right one among them, and never alone.
		headwords := func(it *exercise.Item, opts []exercise.Option, right string) {
			t.Helper()
			seen := map[string]bool{}
			for _, o := range opts {
				id, ok := byLemma[o.Text]
				if !ok {
					t.Errorf("%s: %s offers %s, which is no headword", l.ID, it.Key, o.Text)
					continue
				}
				seen[id] = true
				if !taught[id] {
					t.Errorf("%s: %s offers %s, a verb taught after the lesson", l.ID, it.Key, o.Text)
				}
				if !own[id] {
					earlier++
				}
			}
			if !seen[right] || (len(taught) > 1 && len(seen) < 2) {
				t.Errorf("%s: %s offers %d verbs; the right one among them: %v", l.ID, it.Key, len(seen), seen[right])
			}
		}
		for seed := int64(1); seed <= 4; seed++ {
			plan, err := eng.Plan(exercise.PlanInput{Lesson: ref, Scope: full, Seed: seed})
			if err != nil {
				t.Fatalf("%s: %v", l.ID, err)
			}
			for _, pl := range plan {
				it := pl.Item
				if it.Kind != exercise.KindParse {
					continue
				}
				f := b.Form(it.FormID)
				if f == nil {
					t.Fatalf("%s: %s parses no form", l.ID, it.Key)
				}
				for _, fd := range it.Prompt.Fields {
					if fd.Name == "lemma" {
						parses++
						headwords(it, fd.Options, f.LexemeID)
					}
				}
			}
		}
		// "Which Greek verb has this meaning?", asked of each new verb.
		view := eng.SessionView(full, ref)
		for i, id := range l.IntroLexemeIDs {
			it, ok := view.Generate(exercise.Request{Kind: exercise.KindLexical, LexemeID: id, Variant: "e2g"}, rand.New(rand.NewSource(int64(i)+1)))
			if !ok {
				continue // fewer than three other verbs taught yet
			}
			meanings++
			if it.LexemeID != id {
				t.Errorf("%s: %s is about %s", l.ID, it.Key, it.LexemeID)
			}
			headwords(it, it.Prompt.Options, id)
		}
	}
	if parses < 100 || meanings < 30 || earlier < 300 {
		t.Fatalf("checked %d parses and %d meaning questions; %d headwords of earlier verbs on offer", parses, meanings, earlier)
	}
}
