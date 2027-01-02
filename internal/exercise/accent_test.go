package exercise_test

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/leo-aa88/koinedidasko/internal/content"
	"github.com/leo-aa88/koinedidasko/internal/exercise"
	"github.com/leo-aa88/koinedidasko/internal/greek"
)

// Accents are forgiven in a typed answer, with a note, unless what was typed
// is another form of the verb: μένει is “he remains”, μενεῖ “he will remain”
// (ADR 0011).

type accentPair struct {
	asked *content.Form
	twin  *content.Form
	typed string // a spelling of twin with the letters of asked
}

// accentPairs finds every pair of forms of one verb that only the accent
// tells apart, in both directions, straight from the bundle.
func accentPairs(t *testing.T) []accentPair {
	t.Helper()
	load(t)
	var out []accentPair
	for i := range b.Forms {
		f := &b.Forms[i]
		seen := map[string]bool{}
		for _, sp := range f.Spellings() {
			for _, tw := range b.AccentTwins(sp) {
				if tw.LexemeID != f.LexemeID {
					continue
				}
				for _, tsp := range tw.Spellings() {
					if greek.LetterKey(tsp) == greek.LetterKey(sp) && !f.Spelled(tsp) && !seen[tw.ID+tsp] {
						seen[tw.ID+tsp] = true
						out = append(out, accentPair{f, tw, tsp})
					}
				}
			}
		}
	}
	return out
}

func TestAFormThatOnlyTheAccentTellsApartIsNotAccepted(t *testing.T) {
	sc := scopeAt(t, "s6-challenge")
	pairs := accentPairs(t)
	checked, sawMenei := 0, false
	for _, p := range pairs {
		it, ok := eng.Generate(exercise.Request{Kind: exercise.KindConjugate, FormID: p.asked.ID}, sc, rand.New(rand.NewSource(3)))
		if !ok {
			continue // the dictionary form is never asked back (μένω)
		}
		if p.twin.Features.IsParticiple() {
			continue // not taught at this point: see TestTheOtherMoodCountsOnceItIsTaught
		}
		checked++
		sawMenei = sawMenei || (p.asked.ID == "meno.pres.act.3sg" && p.typed == "μενεῖ")
		res := exercise.Grade(it, exercise.Response{Text: p.typed})
		if res.Correct || res.AccentOnly {
			t.Errorf("%s (%s) asked, %s (%s) typed: accepted", p.asked.Surface, p.asked.ID, p.typed, p.twin.ID)
			continue
		}
		if !strings.Contains(res.Diagnostic, exercise.Describe(p.twin)) || !strings.Contains(res.Diagnostic, "accent") {
			t.Errorf("%s for %s: the feedback must say which form was typed: %q", p.typed, p.asked.Surface, res.Diagnostic)
		}
		// The miss is charged to what differs, never to the verb.
		_, wrong := outcomes(res)
		if strings.Contains(wrong, "lex:") {
			t.Errorf("%s for %s: the verb is charged: %s", p.typed, p.asked.Surface, wrong)
		}
		if p.twin.Features.Tense != p.asked.Features.Tense && !strings.Contains(wrong, exercise.TargetTense(p.asked.Features.Tense)) {
			t.Errorf("%s for %s: the tense is not charged: %s", p.typed, p.asked.Surface, wrong)
		}
		if p.twin.Features.Voice != p.asked.Features.Voice && !strings.Contains(wrong, exercise.TargetVoice(p.asked.Features.Voice)) {
			t.Errorf("%s for %s: the voice is not charged: %s", p.typed, p.asked.Surface, wrong)
		}
		// The same with a one-accent keyboard (an acute where the twin has a
		// circumflex) and without the breathing: the accented syllable decides.
		for _, variant := range []string{greek.StressKey(p.typed)} {
			if res := exercise.Grade(it, exercise.Response{Text: variant}); res.Correct {
				t.Errorf("%s asked, %s typed (the accent of %s): accepted", p.asked.Surface, variant, p.typed)
			}
		}
	}
	// μένω and κρίνω, present against future in four persons each way, and
	// ἐπλήρου against ἐπληροῦ; less the two dictionary forms.
	if checked < 16 || !sawMenei {
		t.Fatalf("only %d accent pairs were checked (μένει/μενεῖ seen: %v); the bundle has %d", checked, sawMenei, len(pairs))
	}
}

func TestAccentToleranceIsOtherwiseUnchanged(t *testing.T) {
	sc := scopeAt(t, "s6-challenge")
	type want struct{ correct, accentOnly bool }
	cases := map[string]map[string]want{
		"meno.pres.act.3sg": {
			"μένει": {true, false}, "Μένει ": {true, false},
			"μενει": {true, true},                            // no accent: the benefit of the doubt
			"μὲνει": {true, false},                           // a grave is the same accent as an acute
			"μενεῖ": {false, false}, "μενεί": {false, false}, // the future's accent
			"μένεις": {false, false},
		},
		"meno.fut.act.3sg": {
			"μενεῖ": {true, false},
			"μενει": {true, true},
			"μενεί": {true, true}, // right syllable, acute for circumflex
			"μένει": {false, false},
		},
		"pleroo.impf.act.3sg": {
			"ἐπλήρου": {true, false}, "επληρου": {true, true}, "επλήρου": {true, true}, "ἑπλήρου": {true, true},
			"ἐπληροῦ": {false, false}, "επληρού": {false, false},
		},
		// A verb with no such twin keeps the whole of its latitude.
		"lyo.impf.act.3sg": {
			"ἔλυεν": {true, false}, "ἔλυε": {true, false}, "ελυεν": {true, true}, "ἐλύεν": {true, true}, "ελυέν": {true, true},
			"ἔλυες": {false, false},
		},
	}
	for id, answers := range cases {
		it := gen(t, sc, exercise.Request{Kind: exercise.KindConjugate, FormID: id})
		for in, w := range answers {
			if err := exercise.Validate(it, exercise.Response{Text: in}); err != nil {
				t.Fatalf("%s: %q rejected as malformed: %v", id, in, err)
			}
			res := exercise.Grade(it, exercise.Response{Text: in})
			if res.Correct != w.correct || res.AccentOnly != w.accentOnly {
				t.Errorf("%s: %q: correct=%v accentOnly=%v, want %v/%v", id, in, res.Correct, res.AccentOnly, w.correct, w.accentOnly)
			}
			if res.AccentOnly && res.Diagnostic == "" {
				t.Errorf("%s: %q: an accent-only match needs corrective feedback", id, in)
			}
		}
	}
}

// An accepted spelling always wins: what a form accepts is right as written
// even if the same spelling is also listed as another form, and text accented
// like an accepted spelling is never taken for that other form.
func TestAnAcceptedSpellingTakesPrecedenceOverAConflictingForm(t *testing.T) {
	it := &exercise.Item{Kind: exercise.KindConjugate,
		Prompt: exercise.Prompt{Kind: exercise.KindConjugate, TypedInput: true, MaxLength: 40},
		Answer: exercise.Answer{Texts: []string{"μένει", "μενεῖ"},
			Other: map[string]string{"μενεῖ": "μενεῖ is another form.", "μενεῖς": "μενεῖς is another form."},
			Blame: map[string][]string{"μενεῖ": {"tense:pres"}}},
		Evidence: []exercise.Evidence{{Target: "tense:pres", Field: exercise.OnBlame}}}
	for in, accentOnly := range map[string]bool{"μενεῖ": false, "μένει": false, "μενεί": true, "μενει": true} {
		res := exercise.Grade(it, exercise.Response{Text: in})
		if !res.Correct || res.AccentOnly != accentOnly {
			t.Errorf("%q: correct=%v accentOnly=%v; an accepted alternative spelling must win", in, res.Correct, res.AccentOnly)
		}
		if _, wrong := outcomes(res); wrong != "" {
			t.Errorf("%q: charged %s", in, wrong)
		}
	}
	// In the real bundle no item lists an accepted spelling as another form,
	// and every accepted spelling (movable nu, variant) is exactly right.
	sc := scopeAt(t, "s6-challenge")
	n := 0
	for _, f := range eng.EligibleForms(sc) {
		it, ok := eng.Generate(exercise.Request{Kind: exercise.KindConjugate, FormID: f.ID}, sc, rand.New(rand.NewSource(5)))
		if !ok {
			continue
		}
		for _, sp := range f.Spellings() {
			n++
			if _, clash := it.Answer.Other[greek.AccentKey(sp)]; clash {
				t.Errorf("%s: accepted spelling %s is listed as another form", f.ID, sp)
			}
			if res := exercise.Grade(it, exercise.Response{Text: sp}); !res.Correct || res.AccentOnly {
				t.Errorf("%s: accepted spelling %s: correct=%v accentOnly=%v", f.ID, sp, res.Correct, res.AccentOnly)
			}
		}
	}
	if n < 2000 {
		t.Fatalf("only %d accepted spellings checked", n)
	}
}

// Recognition: the two words are asked apart and may stand side by side.
func TestAccentTwinsAreToldApartInRecognition(t *testing.T) {
	sc := scopeAt(t, "s6-challenge")
	pres, fut := b.Form("meno.pres.act.3sg"), b.Form("meno.fut.act.3sg")
	for _, f := range []*content.Form{pres, fut} {
		// The tense of the word can be asked: its accent settles it.
		it := gen(t, sc, exercise.Request{Kind: exercise.KindGrammar, FormID: f.ID, Variant: "tense"})
		if it.Feedback.Correct != content.TenseNames[f.Features.Tense] {
			t.Errorf("tense of %s: %q", f.Surface, it.Feedback.Correct)
		}
		// A parse accepts the one analysis the accent allows.
		p := gen(t, sc, exercise.Request{Kind: exercise.KindParse, FormID: f.ID})
		if len(p.Answer.Analyses) != 1 {
			t.Errorf("%s has %d accepted analyses, want 1", f.Surface, len(p.Answer.Analyses))
		}
		// Its meaning never includes the other word's.
		g := gen(t, sc, exercise.Request{Kind: exercise.KindG2E, FormID: f.ID})
		if g.Feedback.Correct != f.English[0] {
			t.Errorf("meaning of %s: %q", f.Surface, g.Feedback.Correct)
		}
	}
	// "Which form says: he will remain?" may offer μένει, and choosing it is
	// a mistake about the tense alone.
	offered := false
	for seed := int64(1); seed <= 60 && !offered; seed++ {
		it, ok := eng.Generate(exercise.Request{Kind: exercise.KindE2G, FormID: fut.ID}, sc, rand.New(rand.NewSource(seed)))
		if !ok {
			continue
		}
		id := optionID(it, pres.Surface)
		if id == "" {
			continue
		}
		offered = true
		res := exercise.Grade(it, exercise.Response{OptionID: id})
		if _, wrong := outcomes(res); res.Correct || !strings.Contains(wrong, "tense:fut") || strings.Contains(wrong, "lex:") || strings.Contains(wrong, "pn:") {
			t.Errorf("μένει for “he will remain”: correct=%v wrong=%q", res.Correct, wrong)
		}
	}
	if !offered {
		t.Error("μένει is never offered beside μενεῖ")
	}
	// Changing only the tense of μένει gives μενεῖ.
	found := false
	for seed := int64(1); seed <= 200 && !found; seed++ {
		it, ok := eng.Generate(exercise.Request{Kind: exercise.KindTransform, FormID: pres.ID}, sc, rand.New(rand.NewSource(seed)))
		found = ok && it.FormID == fut.ID
	}
	if !found {
		t.Error("μένει is never transformed into μενεῖ")
	}
}
