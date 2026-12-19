package exercise_test

import (
	"math/rand"
	"sort"
	"strings"
	"testing"

	"github.com/leo-aa88/koinedidasko/internal/exercise"
)

// Granular assessment (TDD §7.4): mastery is tracked per verb, tense, voice,
// person and number, and kind of piece, and an answer moves only the
// dimensions it is real evidence about.

func outcomes(res exercise.Result) (right, wrong string) {
	var r, w []string
	for _, o := range res.Outcomes {
		if o.Correct {
			r = append(r, o.Target)
		} else {
			w = append(w, o.Target)
		}
	}
	sort.Strings(r)
	sort.Strings(w)
	return strings.Join(r, " "), strings.Join(w, " ")
}

// Building ἐλύομεν: a wrong ending is charged to the ending (and the ending
// cell), not to the augment, the stem or the augment rule; a forgotten
// augment is charged to the augment and its rule, not to the ending.
func TestAMistakeInOnePieceIsNotChargedToTheOthers(t *testing.T) {
	sc := scopeAt(t, "s2-act-2")
	it := gen(t, sc, exercise.Request{Kind: exercise.KindAssemble, FormID: "lyo.impf.act.1pl"})
	seq := it.Answer.Sequence
	if strings.Join(it.Answer.SequenceKinds, " ") != "augment stem vowel ending" {
		t.Fatalf("pieces: %v", it.Answer.SequenceKinds)
	}
	if res := exercise.Grade(it, exercise.Response{PieceIDs: seq}); !res.Correct {
		t.Fatal("the right pieces in order were graded wrong")
	} else if right, wrong := outcomes(res); wrong != "" || right != "cell:impf.act.1pl piece:augment piece:ending piece:stem piece:vowel rule:augment-syllabic" {
		t.Fatalf("a correct build credits every dimension it shows: right=%q wrong=%q", right, wrong)
	}
	// Another ending from the tray in place of -μεν.
	inAnswer := map[string]bool{}
	for _, id := range seq {
		inAnswer[id] = true
	}
	otherEnding := ""
	for _, p := range it.Prompt.Pieces {
		if !inAnswer[p.ID] && strings.Contains(p.Label, "ending") {
			otherEnding = p.ID
		}
	}
	if otherEnding == "" {
		t.Fatal("the tray offers no other ending")
	}
	res := exercise.Grade(it, exercise.Response{PieceIDs: []string{seq[0], seq[1], seq[2], otherEnding}})
	if right, wrong := outcomes(res); res.Correct || wrong != "cell:impf.act.1pl piece:ending" || right != "piece:augment piece:stem piece:vowel rule:augment-syllabic" {
		t.Fatalf("wrong ending: right=%q wrong=%q", right, wrong)
	}
	// The augment left off; everything else in place.
	res = exercise.Grade(it, exercise.Response{PieceIDs: seq[1:]})
	if right, wrong := outcomes(res); res.Correct || wrong != "piece:augment rule:augment-syllabic" || right != "cell:impf.act.1pl piece:ending piece:stem piece:vowel" {
		t.Fatalf("missing augment: right=%q wrong=%q", right, wrong)
	}
	// Two pieces swapped: one of them is out of place, never the whole word.
	res = exercise.Grade(it, exercise.Response{PieceIDs: []string{seq[1], seq[0], seq[2], seq[3]}})
	if _, wrong := outcomes(res); res.Correct || strings.Contains(wrong, "piece:ending") || strings.Contains(wrong, "piece:vowel") || wrong == "" {
		t.Fatalf("swapped augment and stem: wrong=%q", wrong)
	}
}

// Choosing among real forms: the wrong choice is charged only to the
// dimensions in which it differs from the right answer. Picking another form
// of the same verb never counts against knowing the verb.
func TestAWrongChoiceIsChargedOnlyWhereItDiffers(t *testing.T) {
	sc := scopeAt(t, "s6-challenge")
	view := eng.View(sc)
	items, wrongChoices := 0, 0
	forms := view.Forms()
	for i := 0; i < len(forms); i += 7 {
		f := forms[i]
		for _, kind := range []string{exercise.KindG2E, exercise.KindE2G, exercise.KindEnding, exercise.KindTransform, exercise.KindStem} {
			it, ok := view.Generate(exercise.Request{Kind: kind, FormID: f.ID}, rand.New(rand.NewSource(int64(i))))
			if !ok {
				continue
			}
			items++
			whole := map[string]bool{}
			for _, ev := range it.Evidence {
				if ev.Field == "" {
					whole[ev.Target] = true
				}
			}
			for _, o := range it.Prompt.Options {
				if o.ID == it.Answer.Options[0] {
					continue
				}
				wrongChoices++
				blamed := map[string]bool{}
				for _, b := range it.Answer.Blame[o.ID] {
					blamed[b] = true
				}
				res := exercise.Grade(it, exercise.Response{OptionID: o.ID})
				if res.Correct {
					t.Fatalf("%s: a distractor was graded right", it.Key)
				}
				charged := 0
				for _, out := range res.Outcomes {
					if out.Correct {
						t.Fatalf("%s: a wrong choice credited %s", it.Key, out.Target)
					}
					if !blamed[out.Target] && !whole[out.Target] {
						t.Fatalf("%s: %s was charged although the choice does not differ in it (blame %v)", it.Key, out.Target, it.Answer.Blame[o.ID])
					}
					charged++
				}
				if charged == 0 {
					t.Fatalf("%s: a wrong choice left no evidence at all", it.Key)
				}
				// Same verb chosen: the verb is not charged.
				if kind != exercise.KindStem && !blamed["lex:"+f.LexemeID] {
					for _, out := range res.Outcomes {
						if strings.HasPrefix(out.Target, "lex:") {
							t.Fatalf("%s: the verb was charged for a wrong form of the same verb", it.Key)
						}
					}
				}
			}
			// The right answer credits exactly what the item discriminated.
			res := exercise.Grade(it, exercise.Response{OptionID: it.Answer.Options[0]})
			if _, wrong := outcomes(res); !res.Correct || wrong != "" {
				t.Fatalf("%s: right answer left wrong evidence %q", it.Key, wrong)
			}
		}
	}
	if items < 500 || wrongChoices < 1500 {
		t.Fatalf("only %d items and %d wrong choices were checked", items, wrongChoices)
	}
}

// Typing a form: another real form of the verb is charged to what differs
// (here the person and number) and to the cell; never to the verb. Letters
// that are no form at all are charged to the cell alone.
func TestATypedMistakeIsChargedToWhatItShows(t *testing.T) {
	sc := scopeAt(t, "s1-act-2")
	it := gen(t, sc, exercise.Request{Kind: exercise.KindConjugate, FormID: "pisteuo.pres.act.1pl"})
	res := exercise.Grade(it, exercise.Response{Text: "πιστεύομεν"})
	if right, wrong := outcomes(res); !res.Correct || wrong != "" || right != "cell:pres.act.1pl lex:pisteuo pn:1pl tense:pres voice:act" {
		t.Fatalf("correct: right=%q wrong=%q", right, wrong)
	}
	res = exercise.Grade(it, exercise.Response{Text: "πιστεύετε"}) // 2nd person plural
	if right, wrong := outcomes(res); res.Correct || wrong != "cell:pres.act.1pl pn:1pl" || right != "" {
		t.Fatalf("another person: right=%q wrong=%q", right, wrong)
	}
	res = exercise.Grade(it, exercise.Response{Text: "πιστευκ"})
	if right, wrong := outcomes(res); res.Correct || wrong != "cell:pres.act.1pl" || right != "" {
		t.Fatalf("not a form: right=%q wrong=%q", right, wrong)
	}
}

// Naming a piece is evidence about that kind of piece only, and a review can
// ask for a particular kind.
func TestNamingAPieceIsEvidenceAboutThatPiece(t *testing.T) {
	sc := scopeAt(t, "s4-act-2")
	for _, kind := range []string{"augment", "stem", "tense", "ending"} {
		it := gen(t, sc, exercise.Request{Kind: exercise.KindDecompose, FormID: "lyo.aor.act.1pl", Variant: kind})
		if len(it.Evidence) != 1 || it.Evidence[0].Target != "piece:"+kind || it.Evidence[0].Field != "" {
			t.Fatalf("asking about the %s: evidence %+v", kind, it.Evidence)
		}
	}
	if _, ok := eng.Generate(exercise.Request{Kind: exercise.KindDecompose, FormID: "lyo.aor.act.1pl", Variant: "reduplication"}, sc, rand.New(rand.NewSource(1))); ok {
		t.Fatal("asked about a piece the form does not have")
	}
}

// A parse is graded field by field: a wrong person leaves the verb, tense
// and voice credited.
func TestParseChargesOnlyTheWrongField(t *testing.T) {
	sc := scopeAt(t, "s1-act-2")
	it := gen(t, sc, exercise.Request{Kind: exercise.KindParse, FormID: "pisteuo.pres.act.1pl"})
	resp := map[string]string{}
	for k, v := range it.Answer.Analyses[0] {
		resp[k] = v
	}
	for _, f := range it.Prompt.Fields {
		if f.Name == "person" {
			for _, o := range f.Options {
				if o.ID != resp["person"] {
					resp["person"] = o.ID
				}
			}
		}
	}
	res := exercise.Grade(it, exercise.Response{Fields: resp})
	if right, wrong := outcomes(res); res.Correct || wrong != "cell:pres.act.1pl pn:1pl" || right != "lex:pisteuo tense:pres voice:act" {
		t.Fatalf("wrong person only: right=%q wrong=%q", right, wrong)
	}
}

// Nothing is assessed before it is taught: at every point of the course the
// evidence of every item names only tenses, voices, persons and pieces that
// occur in forms the learner has been taught.
func TestOnlyIntroducedDimensionsAreAssessed(t *testing.T) {
	for _, lesson := range []string{"s1-act-1", "s1-act-2", "s2-act-1", "s3-act-1", "s4-act-2", "s5-act-1"} {
		sc := scopeAt(t, lesson)
		view := eng.View(sc)
		known := map[string]bool{}
		for _, f := range view.Forms() {
			known["tense:"+f.Features.Tense], known["voice:"+f.Features.Voice], known["pn:"+f.Features.PN()] = true, true, true
			for _, b := range f.Decomposition.Blocks {
				known["piece:"+b.Kind] = true
			}
		}
		for _, f := range view.Forms() {
			for _, req := range []exercise.Request{{Kind: exercise.KindG2E}, {Kind: exercise.KindE2G}, {Kind: exercise.KindEnding}, {Kind: exercise.KindAssemble},
				{Kind: exercise.KindDecompose}, {Kind: exercise.KindStem}, {Kind: exercise.KindTransform}, {Kind: exercise.KindConjugate}, {Kind: exercise.KindParse},
				{Kind: exercise.KindGrammar, Variant: "pn"}, {Kind: exercise.KindGrammar, Variant: "tense"}, {Kind: exercise.KindGrammar, Variant: "voice"}} {
				req.FormID = f.ID
				it, ok := view.Generate(req, rand.New(rand.NewSource(11)))
				if !ok {
					continue
				}
				for _, ev := range it.Evidence {
					kind, _, _ := strings.Cut(ev.Target, ":")
					switch kind {
					case "tense", "voice", "pn", "piece":
						if !known[ev.Target] {
							t.Fatalf("after %s, %s assesses %s, which has not been taught", lesson, it.Key, ev.Target)
						}
					case "lex":
						if !sc.Lexemes[strings.TrimPrefix(ev.Target, "lex:")] {
							t.Fatalf("after %s, %s assesses an untaught verb %s", lesson, it.Key, ev.Target)
						}
					case "rule", "stem", "irr":
						if !sc.Concepts[ev.Target] {
							t.Fatalf("after %s, %s assesses an untaught concept %s", lesson, it.Key, ev.Target)
						}
					}
				}
			}
		}
		if lesson == "s1-act-1" && (known["piece:augment"] || known["piece:reduplication"] || known["piece:tense"]) {
			t.Fatal("the first lesson's forms already carry an augment, reduplication or tense marker")
		}
	}
}

// A component the learner struggles with is practised inside an ordinary
// review, on more than one verb; a component not yet taught is never drilled.
func TestReviewDrillsAWeakComponentAcrossVerbs(t *testing.T) {
	has := func(it *exercise.Item, target string) bool {
		for _, ev := range it.Evidence {
			if ev.Target == target {
				return true
			}
		}
		return false
	}
	sc := scopeAt(t, "s4-act-2")
	for _, target := range []string{"piece:augment", "piece:ending", "piece:tense", "piece:stem", "piece:vowel", "pn:2pl", "tense:impf", "voice:act"} {
		plan, err := eng.Plan(exercise.PlanInput{Scope: sc, Seed: 5, Size: 12, Focus: []string{target}})
		if err != nil {
			t.Fatal(err)
		}
		verbs := map[string]bool{}
		n := 0
		for _, pl := range plan {
			if pl.Slot == "focus" {
				if !has(pl.Item, target) {
					t.Fatalf("%s: a focus item does not test it: %s", target, pl.Item.Key)
				}
				verbs[pl.Item.LexemeID] = true
				n++
			}
		}
		if n != 2 || len(verbs) != 2 {
			t.Fatalf("%s: %d focus items on %d verbs, want 2 on 2", target, n, len(verbs))
		}
		if len(plan) != 12 {
			t.Fatalf("%s: the review has %d questions; a weak component must not change its size", target, len(plan))
		}
	}
	// Before the imperfect is taught there is no augment to drill.
	early := scopeAt(t, "s1-act-4")
	plan, err := eng.Plan(exercise.PlanInput{Scope: early, Seed: 5, Size: 12, Focus: []string{"piece:augment", "piece:reduplication", "tense:aor"}})
	if err != nil {
		t.Fatal(err)
	}
	for _, pl := range plan {
		if pl.Slot == "focus" || has(pl.Item, "piece:augment") || has(pl.Item, "piece:reduplication") || has(pl.Item, "tense:aor") {
			t.Fatalf("an untaught component was drilled: %s", pl.Item.Key)
		}
	}
	// A missed piece gets a parallel question about the same kind of piece.
	missed := gen(t, sc, exercise.Request{Kind: exercise.KindDecompose, FormID: "lyo.aor.act.1pl", Variant: "augment"})
	rem, ok := eng.Remedial(missed, []string{"piece:augment"}, sc, nil, exercise.Filter{}, 9, []string{missed.Key}, nil)
	if !ok || !has(rem, "piece:augment") || rem.FormID == missed.FormID {
		t.Fatalf("remedial for a missed augment: %+v", rem)
	}
}

// A grammatical cell is a tense, a voice, a person and a number. A parse is
// evidence of mastering the cell only when all four are right; person and
// number alone are not enough (ADR 0011). The verb is not part of the cell.
func TestTheCellNeedsTenseVoicePersonAndNumber(t *testing.T) {
	sc := scopeAt(t, "s2-mp-2") // present and imperfect, active and middle/passive
	it := gen(t, sc, exercise.Request{Kind: exercise.KindParse, FormID: "lyo.impf.act.1pl"})
	const cell = "cell:impf.act.1pl"
	answer := func(wrong ...string) exercise.Result {
		resp := map[string]string{}
		for k, v := range it.Answer.Analyses[0] {
			resp[k] = v
		}
		for _, name := range wrong {
			for _, f := range it.Prompt.Fields {
				if f.Name != name {
					continue
				}
				for _, o := range f.Options {
					if o.ID != it.Answer.Analyses[0][name] {
						resp[name] = o.ID
						break
					}
				}
			}
		}
		return exercise.Grade(it, exercise.Response{Fields: resp})
	}
	got := func(res exercise.Result, target string) (correct, recorded bool) {
		for _, o := range res.Outcomes {
			if o.Target == target {
				return o.Correct, true
			}
		}
		return false, false
	}
	if c, ok := got(answer(), cell); !ok || !c {
		t.Fatal("a fully right parse must credit the cell")
	}
	// Each of the four on its own: the cell is missed, and so is that
	// dimension, and nothing else.
	for field, target := range map[string]string{"tense": "tense:impf", "voice": "voice:act", "person": "pn:1pl", "number": "pn:1pl"} {
		res := answer(field)
		if c, ok := got(res, cell); !ok || c {
			t.Errorf("%s wrong: cell recorded=%v correct=%v, want a miss", field, ok, c)
		}
		if _, wrong := outcomes(res); wrong != cell+" "+target {
			t.Errorf("%s wrong: charged %q, want only the cell and %s", field, wrong, target)
		}
	}
	// Person and number right, tense and voice wrong: still no credit.
	if c, _ := got(answer("tense", "voice"), cell); c {
		t.Error("person and number alone credited the cell")
	}
	// The verb is not part of the cell.
	res := answer("lemma")
	if c, ok := got(res, cell); !ok || !c {
		t.Error("a wrong verb alone must leave the cell credited")
	}
	if _, wrong := outcomes(res); wrong != "lex:lyo" {
		t.Errorf("wrong verb: charged %q", wrong)
	}

	// A shared middle/passive form: the shared label is the right voice and
	// credits the cell. A bare form offers that label alone, there being no
	// verse to tell a middle from a passive (ADR 0011); in a verse either
	// reading credits the cell too (TestAVerseParseNamesTheFormWhateverTheVerseMeans).
	mp := gen(t, scopeAt(t, "s6-challenge"), exercise.Request{Kind: exercise.KindParse, FormID: "lyo.pres.mp.3sg"})
	if len(mp.Answer.Analyses) != 1 {
		t.Fatalf("λύεται has %d accepted analyses, want 1", len(mp.Answer.Analyses))
	}
	for _, a := range mp.Answer.Analyses {
		res := exercise.Grade(mp, exercise.Response{Fields: a})
		if _, wrong := outcomes(res); !res.Correct || wrong != "" {
			t.Errorf("λύεται: an accepted voice is charged: %q", wrong)
		}
	}

	// "Who is the subject?" shows person and number only: no cell evidence,
	// neither for a bare form nor in a verse.
	pn := gen(t, sc, exercise.Request{Kind: exercise.KindGrammar, FormID: "lyo.impf.act.1pl", Variant: "pn"})
	for _, ev := range pn.Evidence {
		if strings.HasPrefix(ev.Target, "cell:") {
			t.Errorf("the subject question gives cell evidence: %+v", pn.Evidence)
		}
	}
	if len(pn.Evidence) != 1 || pn.Evidence[0].Target != "pn:1pl" {
		t.Errorf("the subject question's evidence: %+v", pn.Evidence)
	}
	// A due cell is still reviewed, by a question that shows the cell.
	plan, err := eng.Plan(exercise.PlanInput{Scope: sc, Seed: 11, Due: []string{cell}})
	if err != nil {
		t.Fatal(err)
	}
	tested := false
	for _, p := range plan {
		for _, ev := range p.Item.Evidence {
			tested = tested || ev.Target == cell
		}
		if p.Item.Kind == exercise.KindGrammar && strings.HasPrefix(p.Item.Key, "grammar:pn:") {
			for _, ev := range p.Item.Evidence {
				if ev.Target == cell {
					t.Error("a subject question was planned as cell review")
				}
			}
		}
	}
	if !tested {
		t.Error("a due cell is not reviewed")
	}
}
