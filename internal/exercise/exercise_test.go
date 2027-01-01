package exercise_test

import (
	"encoding/json"
	"errors"
	"math/rand"
	"sort"
	"strings"
	"testing"

	contentfs "github.com/leo-aa88/koinedidasko/content"
	"github.com/leo-aa88/koinedidasko/internal/content"
	"github.com/leo-aa88/koinedidasko/internal/exercise"
)

var (
	b   *content.Bundle
	eng *exercise.Engine
)

func load(t *testing.T) {
	t.Helper()
	if b != nil {
		return
	}
	var err error
	if b, err = content.Load(contentfs.Bundle()); err != nil {
		t.Fatal(err)
	}
	eng = &exercise.Engine{B: b}
}

// scopeAt is what a learner has been taught after passing the given lesson.
func scopeAt(t *testing.T, lessonID string) exercise.Scope {
	t.Helper()
	load(t)
	ref := b.Lesson(lessonID)
	if ref == nil {
		t.Fatalf("no lesson %s", lessonID)
	}
	lex, con := b.TaughtThrough(ref.Index)
	return exercise.Scope{Lexemes: lex, Concepts: con}
}

func gen(t *testing.T, sc exercise.Scope, req exercise.Request) *exercise.Item {
	t.Helper()
	it, ok := eng.Generate(req, sc, rand.New(rand.NewSource(7)))
	if !ok {
		t.Fatalf("could not generate %+v", req)
	}
	return it
}

func optionID(it *exercise.Item, text string) string {
	for _, o := range it.Prompt.Options {
		if o.Text == text {
			return o.ID
		}
	}
	return ""
}

func texts(it *exercise.Item) []string {
	var out []string
	for _, o := range it.Prompt.Options {
		out = append(out, o.Text)
	}
	return out
}

func TestNothingIsTestedBeforeItIsTaught(t *testing.T) {
	sc := scopeAt(t, "s1-act-1") // πιστεύω, λύω; singular present active only
	for _, f := range eng.EligibleForms(sc) {
		if f.Features.Number != "singular" || f.Features.Tense != "pres" || f.Features.Voice != "act" || (f.LexemeID != "pisteuo" && f.LexemeID != "lyo") {
			t.Fatalf("%s is eligible after lesson 1", f.ID)
		}
	}
	for _, req := range []exercise.Request{
		{Kind: exercise.KindG2E, FormID: "lyo.pres.act.1pl"}, {Kind: exercise.KindConjugate, FormID: "akouo.pres.act.1sg"},
		{Kind: exercise.KindParse, FormID: "lyo.impf.act.1sg"}, {Kind: exercise.KindLexical, LexemeID: "grapho", Variant: "g2e"},
	} {
		if _, ok := eng.Generate(req, sc, rand.New(rand.NewSource(1))); ok {
			t.Errorf("generated an item for untaught material: %+v", req)
		}
	}
	// Headwords of untaught verbs are never offered as options.
	if _, ok := eng.Generate(exercise.Request{Kind: exercise.KindLexical, LexemeID: "lyo", Variant: "e2g"}, sc, rand.New(rand.NewSource(1))); ok {
		t.Error("English→Greek lexical item offered with only two verbs introduced")
	}
	// A contract verb's forms wait for the contraction rule, even once the verb is known.
	sc5 := scopeAt(t, "s1-act-5")
	sc5.Lexemes["laleo"] = true
	if _, ok := eng.Generate(exercise.Request{Kind: exercise.KindG2E, FormID: "laleo.pres.act.1pl"}, sc5, rand.New(rand.NewSource(1))); ok {
		t.Error("λαλοῦμεν was testable before contraction was taught")
	}
}

func TestChoiceGradingAndDiagnostics(t *testing.T) {
	sc := scopeAt(t, "s1-act-2")
	it := gen(t, sc, exercise.Request{Kind: exercise.KindG2E, FormID: "lyo.pres.act.1pl"})
	if len(it.Prompt.Options) != 4 || it.Prompt.Greek != "λύομεν" {
		t.Fatalf("prompt: %+v", it.Prompt)
	}
	right := exercise.Grade(it, exercise.Response{OptionID: it.Answer.Options[0]})
	if !right.Correct || len(right.Outcomes) != 2 || !right.Outcomes[0].Correct {
		t.Fatalf("correct answer: %+v", right)
	}
	for _, o := range it.Prompt.Options {
		if o.ID == it.Answer.Options[0] {
			continue
		}
		res := exercise.Grade(it, exercise.Response{OptionID: o.ID})
		if res.Correct || res.Diagnostic == "" || !strings.Contains(res.Diagnostic, "would be") {
			t.Fatalf("distractor %q: %+v", o.Text, res)
		}
	}
	// Shape errors are format errors, not wrong answers.
	for _, bad := range []exercise.Response{{}, {OptionID: "nope"}, {OptionID: it.Answer.Options[0], Text: "x"}, {PieceIDs: []string{"a"}}, {Fields: map[string]string{"tense": "x"}}} {
		if err := exercise.Validate(it, bad); !errors.Is(err, exercise.ErrFormat) {
			t.Errorf("Validate(%+v) = %v", bad, err)
		}
	}
}

func TestHomographsAreNeverUnfair(t *testing.T) {
	sc := scopeAt(t, "s2-act-2") // imperfect active taught
	// ἔλυον is both “I was releasing” and “they were releasing”.
	it := gen(t, sc, exercise.Request{Kind: exercise.KindG2E, FormID: "lyo.impf.act.1sg"})
	for _, tx := range texts(it) {
		if tx == "they were releasing" {
			t.Fatalf("the other true meaning of ἔλυον is offered as a wrong option: %v", texts(it))
		}
	}
	// Person/number cannot be asked of ἔλυον on its own.
	if _, ok := eng.Generate(exercise.Request{Kind: exercise.KindGrammar, FormID: "lyo.impf.act.1sg", Variant: "pn"}, sc, rand.New(rand.NewSource(1))); ok {
		t.Fatal("asked for the person of an ambiguous spelling")
	}
	// A full parse accepts either complete analysis and nothing else.
	p := gen(t, sc, exercise.Request{Kind: exercise.KindParse, FormID: "lyo.impf.act.1sg"})
	if len(p.Answer.Analyses) != 2 {
		t.Fatalf("ἔλυον should have two accepted analyses, has %d", len(p.Answer.Analyses))
	}
	for _, a := range p.Answer.Analyses {
		if !exercise.Grade(p, exercise.Response{Fields: a}).Correct {
			t.Fatal("an accepted analysis was graded wrong")
		}
	}
	mixed := map[string]string{}
	for k, v := range p.Answer.Analyses[0] {
		mixed[k] = v
	}
	mixed["number"] = p.Answer.Analyses[1]["number"] // 1st person + plural: not a reading of ἔλυον
	if p.Answer.Analyses[0]["number"] != p.Answer.Analyses[1]["number"] && exercise.Grade(p, exercise.Response{Fields: mixed}).Correct {
		t.Fatal("a mixture of two analyses was accepted")
	}
	// ἵστημι: ἔστησαν is “they stood” as well as “they made stand”.
	all := scopeAt(t, "s6-challenge")
	e := gen(t, all, exercise.Request{Kind: exercise.KindE2G, FormID: "histemi.aor.pas.3pl"})
	for _, tx := range texts(e) {
		if tx == "ἔστησαν" {
			t.Fatalf("ἔστησαν offered as a wrong answer for “they stood”: %v", texts(e))
		}
	}
}

func TestParseScoresEachFieldSeparately(t *testing.T) {
	sc := scopeAt(t, "s2-act-3")
	it := gen(t, sc, exercise.Request{Kind: exercise.KindParse, FormID: "akouo.impf.act.1pl"})
	if it.Prompt.Mood != "indicative" || len(it.Prompt.Fields) != 5 {
		t.Fatalf("parse prompt: %+v", it.Prompt)
	}
	resp := map[string]string{}
	for k, v := range it.Answer.Analyses[0] {
		resp[k] = v
	}
	// Get only the tense wrong.
	right := resp["tense"]
	for _, f := range it.Prompt.Fields {
		if f.Name == "tense" {
			for _, o := range f.Options {
				if o.ID != right {
					resp["tense"] = o.ID
				}
			}
		}
	}
	res := exercise.Grade(it, exercise.Response{Fields: resp})
	if res.Correct || res.Fields["tense"] || !res.Fields["lemma"] || !res.Fields["voice"] || !res.Fields["person"] || !res.Fields["number"] {
		t.Fatalf("per-field result: %+v", res.Fields)
	}
	got := map[string]bool{}
	for _, o := range res.Outcomes {
		got[o.Target] = o.Correct
	}
	// The cell is the tense, voice, person and number together, so a wrong
	// tense is a miss on the cell too; the verb, voice and person stand.
	want := map[string]bool{"lex:akouo": true, "tense:impf": false, "voice:act": true, "pn:1pl": true, "cell:impf.act.1pl": false}
	for k, v := range want {
		if c, ok := got[k]; !ok || c != v {
			t.Errorf("evidence %s = %v (present %v), want %v: one wrong field must not erase the others", k, c, ok, v)
		}
	}
	if err := exercise.Validate(it, exercise.Response{Fields: map[string]string{"tense": resp["tense"]}}); !errors.Is(err, exercise.ErrFormat) {
		t.Error("a parse with missing fields must be a format error")
	}
}

// A shared middle/passive form is named by the shared label. A parse
// offers that label alone, on its own or in a verse, and the label is
// right; what the form means in a verse is a question of its own (ADR 0016,
// TestAVerseParseNamesTheFormWhateverTheVerseMeans).
func TestSharedMiddlePassiveAcceptsEveryDefensibleVoice(t *testing.T) {
	sc := scopeAt(t, "s4-pas-1") // by now middle and passive exist as separate labels
	it := gen(t, sc, exercise.Request{Kind: exercise.KindParse, FormID: "pisteuo.pres.mp.3sg"})
	var voice exercise.Field
	for _, f := range it.Prompt.Fields {
		if f.Name == "voice" {
			voice = f
		}
	}
	if got := strings.Join(voicesFor(it, "πιστεύω", "present"), "|"); got != "active|middle/passive" {
		t.Fatalf("with the present chosen, πιστεύεται offers %s", got)
	}
	// Every voice in the field, graded with the right verb and tense: only the
	// shared label is right, as only it is on offer with the present.
	accepted := map[string]bool{}
	for _, o := range voice.Options {
		resp := map[string]string{}
		for k, v := range it.Answer.Analyses[0] {
			resp[k] = v
		}
		resp["voice"] = o.ID
		accepted[o.Text] = exercise.Grade(it, exercise.Response{Fields: resp}).Correct
	}
	if !accepted["middle/passive"] || accepted["active"] || accepted["middle"] || accepted["passive"] {
		t.Fatalf("voice acceptance for a bare shared form: %v", accepted)
	}
	// A truly distinct form does not get the same latitude.
	aor := gen(t, sc, exercise.Request{Kind: exercise.KindParse, FormID: "lyo.aor.pas.3sg"})
	if len(aor.Answer.Analyses) != 1 {
		t.Fatalf("ἐλύθη has %d accepted analyses, want 1", len(aor.Answer.Analyses))
	}
}

// The voices a parse offers follow the tense the learner chooses, never the
// right answer (ADR 0016). With a tense whose middle and passive share their
// forms, a bare form offers active and middle/passive only: with no verse
// there is nothing to tell a middle from a passive. With the future or the
// aorist, whose middle and passive are separate forms, it offers active,
// middle and passive, never the shared label. Every parse in a scope
// carries the same choices per tense, whatever form it asks about, and the
// "which voice?" question of the imperfect does not borrow εἰμί's "middle".
func TestParseVoicesFollowTheChosenTense(t *testing.T) {
	choices := func(it *exercise.Item) string {
		tenses := map[string]string{}
		for _, f := range it.Prompt.Fields {
			if f.Name == "tense" {
				for _, o := range f.Options {
					tenses[o.ID] = o.Text
				}
			}
		}
		var out []string
		for _, c := range it.Prompt.VoiceChoices {
			if c.Lemma == "" {
				out = append(out, tenses[c.Tense]+": "+strings.Join(voicesFor(it, "", tenses[c.Tense]), "|"))
			}
		}
		return strings.Join(out, "; ")
	}
	for at, want := range map[string]string{
		"s2-mp-eimi":   "present: active|middle/passive; imperfect: active|middle/passive",
		"s6-challenge": "present: active|middle/passive; imperfect: active|middle/passive; future: active|middle|passive; aorist: active|middle|passive; perfect: active|middle/passive; pluperfect: active|middle/passive",
	} {
		sc := scopeAt(t, at)
		ids := []string{"poieo.impf.mp.1pl", "poieo.impf.act.1pl", "pisteuo.pres.mp.3sg", "lyo.pres.act.1sg", "eimi.impf.mid.1sg"}
		if at == "s6-challenge" {
			ids = append(ids, "lyo.perf.mp.3sg", "lyo.aor.pas.3sg", "lyo.aor.act.1sg", "lyo.fut.pas.3sg")
		}
		for _, id := range ids {
			it := gen(t, sc, exercise.Request{Kind: exercise.KindParse, FormID: id})
			if got := choices(it); got != want {
				t.Errorf("at %s, parsing %s offers %s", at, b.Form(id).Surface, got)
			}
			// The right answer is among what its own verb and tense offer.
			f := b.Form(id)
			if v := strings.Join(voicesFor(it, b.Lexeme(f.LexemeID).Lemma, content.TenseNames[f.Features.Tense]), "|"); !strings.Contains("|"+v+"|", "|"+content.VoiceNames[f.Features.Voice]+"|") {
				t.Errorf("at %s, %s is %s but its verb and tense offer %s", at, f.Surface, content.VoiceNames[f.Features.Voice], v)
			}
		}
		vq := gen(t, sc, exercise.Request{Kind: exercise.KindGrammar, Variant: "voice", FormID: "poieo.impf.act.3sg"})
		if got := strings.Join(texts(vq), "|"); got != "active|middle/passive" {
			t.Errorf("at %s, which voice is ἐποίει? offers %s", at, got)
		}
	}
}

// The server decides what may be chosen: a voice that is not on offer with
// the verb and the tense chosen is wrong, though the page could never send
// it, and is not credited field by field. An item stored before voice
// choices existed offers every voice, as it did then.
func TestAVoiceNotOnOfferWithTheChosenTenseIsWrong(t *testing.T) {
	sc := scopeAt(t, "s6-challenge")
	option := func(it *exercise.Item, field, text string) string {
		for _, f := range it.Prompt.Fields {
			for _, o := range f.Options {
				// "another verb" is any verb on offer but εἰμί.
				if f.Name == field && (o.Text == text || (text == "another verb" && o.Text != "εἰμί")) {
					return o.ID
				}
			}
		}
		t.Fatalf("%s: no %s option %q", it.Key, field, text)
		return ""
	}
	answer := func(it *exercise.Item, changes map[string]string) exercise.Result {
		resp := map[string]string{}
		for k, v := range it.Answer.Analyses[0] {
			resp[k] = v
		}
		for field, text := range changes {
			resp[field] = option(it, field, text)
		}
		if err := exercise.Validate(it, exercise.Response{Fields: resp}); err != nil {
			t.Fatalf("%s: %v", it.Key, err)
		}
		return exercise.Grade(it, exercise.Response{Fields: resp})
	}
	for _, c := range []struct {
		form    string
		changes map[string]string
	}{
		{"lyo.pres.mp.3sg", map[string]string{"tense": "aorist"}},         // middle/passive with the aorist
		{"ginomai.aor.mid.3sg", map[string]string{"tense": "present"}},    // middle with the present
		{"lyo.aor.pas.3sg", map[string]string{"tense": "imperfect"}},      // passive with the imperfect
		{"eimi.impf.mid.1sg", map[string]string{"lemma": "another verb"}}, // middle with another verb and the imperfect
	} {
		it := gen(t, sc, exercise.Request{Kind: exercise.KindParse, FormID: c.form})
		if res := answer(it, nil); !res.Correct {
			t.Fatalf("%s: the right answer is not accepted: %v", c.form, res.Fields)
		}
		res := answer(it, c.changes)
		if res.Correct || res.Fields["voice"] {
			t.Errorf("%s with %v: correct=%v, voice credited=%v", c.form, c.changes, res.Correct, res.Fields["voice"])
		}
		// Stored before voice choices existed: graded field by field, as then.
		old := *it
		old.Prompt.VoiceChoices = nil
		if res := answer(&old, c.changes); !res.Fields["voice"] {
			t.Errorf("%s with %v, an item without choices: voice not credited", c.form, c.changes)
		}
	}
}

// The imperfect of εἰμί has voices of its own (ADR 0010). In a parse they
// go with the verb and the tense the learner chooses: an entry for εἰμί with
// the imperfect is sent whenever εἰμί is one of the verbs on offer, whatever
// the right answer, so it gives away neither the verb nor the tense.
func TestTheVoicesOfEimiFollowTheChosenVerb(t *testing.T) {
	sc := scopeAt(t, "s2-mp-eimi")
	withEimi, without := 0, 0
	for seed := int64(1); seed <= 40; seed++ {
		for _, id := range []string{"poieo.impf.mp.1pl", "eimi.impf.act.3sg", "lyo.pres.act.1sg"} {
			it, ok := eng.Generate(exercise.Request{Kind: exercise.KindParse, FormID: id}, sc, rand.New(rand.NewSource(seed)))
			if !ok {
				t.Fatalf("no parse of %s", id)
			}
			offered := false
			for _, f := range it.Prompt.Fields {
				for _, o := range f.Options {
					offered = offered || (f.Name == "lemma" && o.Text == "εἰμί")
				}
			}
			entries := 0
			for _, c := range it.Prompt.VoiceChoices {
				if c.Lemma != "" {
					entries++
				}
			}
			if offered != (entries == 1) || entries > 1 {
				t.Fatalf("%s (seed %d): εἰμί on offer %v, %d entries of a verb's own", id, seed, offered, entries)
			}
			if offered {
				withEimi++
				if got := strings.Join(voicesFor(it, "εἰμί", "imperfect"), "|"); got != "active|middle|passive" {
					t.Errorf("%s: εἰμί with the imperfect offers %s", id, got)
				}
				if got := strings.Join(voicesFor(it, "εἰμί", "present"), "|"); got != "active|middle/passive" {
					t.Errorf("%s: εἰμί with the present offers %s", id, got)
				}
			} else {
				without++
			}
		}
	}
	if withEimi == 0 || without == 0 {
		t.Fatalf("εἰμί was on offer in %d parses and absent from %d; want both", withEimi, without)
	}
}

func TestTypedAnswersFollowTheAccentPolicy(t *testing.T) {
	sc := scopeAt(t, "s2-act-2")
	it := gen(t, sc, exercise.Request{Kind: exercise.KindConjugate, FormID: "lyo.impf.act.3sg"})
	cases := map[string]struct{ correct, accentOnly bool }{
		"ἔλυεν": {true, false}, "ἔλυε": {true, false}, "  Ἔλυεν ": {true, false},
		"ελυεν": {true, true}, "ἐλύεν": {true, true},
		"ἔλυες": {false, false}, "λύει": {false, false}, "elyen": {false, false},
	}
	for in, want := range cases {
		if err := exercise.Validate(it, exercise.Response{Text: in}); err != nil {
			t.Fatalf("%q rejected as malformed: %v", in, err)
		}
		res := exercise.Grade(it, exercise.Response{Text: in})
		if res.Correct != want.correct || res.AccentOnly != want.accentOnly {
			t.Errorf("%q: correct=%v accentOnly=%v, want %v/%v", in, res.Correct, res.AccentOnly, want.correct, want.accentOnly)
		}
		if res.AccentOnly && res.Diagnostic == "" {
			t.Errorf("%q: an accent-only match needs corrective feedback", in)
		}
	}
	// Typing another real form of the verb is diagnosed as that form.
	if d := exercise.Grade(it, exercise.Response{Text: "ἔλυες"}).Diagnostic; !strings.Contains(d, "2nd person singular") {
		t.Errorf("diagnostic for a different real form: %q", d)
	}
	for _, bad := range []string{"", strings.Repeat("α", 41)} {
		if err := exercise.Validate(it, exercise.Response{Text: bad}); !errors.Is(err, exercise.ErrFormat) {
			t.Errorf("Validate(%q) = %v", bad, err)
		}
	}
	// The dictionary form is never asked back when the cue shows it.
	if _, ok := eng.Generate(exercise.Request{Kind: exercise.KindConjugate, FormID: "lyo.pres.act.1sg"}, sc, rand.New(rand.NewSource(1))); ok {
		t.Error("asked to type the headword that the cue displays")
	}
}

func TestAssembleNeedsTheRightPiecesInOrder(t *testing.T) {
	sc := scopeAt(t, "s4-act-2")
	it := gen(t, sc, exercise.Request{Kind: exercise.KindAssemble, FormID: "grapho.aor.act.1pl"})
	seq := it.Answer.Sequence
	if len(seq) != 4 || len(it.Prompt.Pieces) <= len(seq) {
		t.Fatalf("ἐγράψαμεν should be augment + stem + marker + ending with distractors: %d pieces, %d in tray", len(seq), len(it.Prompt.Pieces))
	}
	if !exercise.Grade(it, exercise.Response{PieceIDs: seq}).Correct {
		t.Fatal("the right pieces in order were graded wrong")
	}
	rev := []string{seq[1], seq[0], seq[2], seq[3]}
	if r := exercise.Grade(it, exercise.Response{PieceIDs: rev}); r.Correct || r.Diagnostic == "" {
		t.Fatalf("wrong order: %+v", r)
	}
	if exercise.Grade(it, exercise.Response{PieceIDs: seq[:3]}).Correct {
		t.Fatal("an incomplete build was accepted")
	}
	if err := exercise.Validate(it, exercise.Response{PieceIDs: []string{seq[0], seq[0]}}); !errors.Is(err, exercise.ErrFormat) {
		t.Fatal("a repeated piece must be a format error")
	}
	raw, _ := json.Marshal(it.Prompt)
	for _, label := range []string{"augment", "stem", "tense marker"} {
		if !strings.Contains(string(raw), label) {
			t.Errorf("tray pieces should be labelled (%s)", label)
		}
	}
}

func TestOtherSpellingIsTheSameWordCutElsewhere(t *testing.T) {
	ending, marker := "personal ending", "tense marker"
	for _, c := range []struct {
		name   string
		answer []exercise.Option
		extra  []exercise.Option
		want   string
	}{
		{"one piece split in two", []exercise.Option{{Text: "σ", Label: marker}, {Text: "αμεν", Label: ending}},
			[]exercise.Option{{Text: "μεν", Label: ending}, {Text: "α", Label: ending}}, "σ+α+μεν"},
		{"the cut moved", []exercise.Option{{Text: "θη", Label: marker}, {Text: "σαν", Label: ending}},
			[]exercise.Option{{Text: "αν", Label: ending}, {Text: "σ", Label: marker}}, "θη+σ+αν"},
		{"two pieces in one", []exercise.Option{{Text: "α", Label: ending}, {Text: "μεν", Label: ending}},
			[]exercise.Option{{Text: "αμεν", Label: ending}}, "αμεν"},
		{"a final sigma", []exercise.Option{{Text: "κ", Label: marker}, {Text: "εις", Label: ending}},
			[]exercise.Option{{Text: "ει", Label: ending}, {Text: "ς", Label: ending}}, "κ+ει+ς"},
		{"half of a second cut", []exercise.Option{{Text: "σ", Label: marker}, {Text: "αμεν", Label: ending}},
			[]exercise.Option{{Text: "α", Label: ending}, {Text: "ατε", Label: ending}}, ""},
		{"the same cut under another label", []exercise.Option{{Text: "ἐ", Label: "augment"}, {Text: "στη", Label: "stem"}},
			[]exercise.Option{{Text: "ἐ", Label: "reduplication"}}, ""},
		{"the answer's own pieces in another order", []exercise.Option{{Text: "σω", Label: "stem"}, {Text: "σ", Label: marker}, {Text: "ω", Label: ending}},
			[]exercise.Option{{Text: "ομεν", Label: ending}}, ""},
	} {
		var tray []exercise.Option
		var seq []string
		for i, p := range append(append([]exercise.Option{}, c.answer...), c.extra...) {
			p.ID = string(rune('a' + i))
			if i < len(c.answer) {
				seq = append(seq, p.ID)
			}
			tray = append(tray, p)
		}
		var got []string
		for _, p := range exercise.OtherSpelling(tray, seq) {
			got = append(got, p.Text)
		}
		if s := strings.Join(got, "+"); s != c.want {
			t.Errorf("%s: got %q, want %q", c.name, s, c.want)
		}
	}
}

// No extra piece lets a learner build the form with other cuts: ἠγαπήσαμεν
// asks for ἐ + ἀγαπη + σ + αμεν, so the tray may hold α or μεν, never both.
func TestNoTrayBuildsTheFormASecondWay(t *testing.T) {
	sc := fullScope(t)
	check := func(formID string, seed int64) bool {
		it, ok := eng.Generate(exercise.Request{Kind: exercise.KindAssemble, FormID: formID}, sc, rand.New(rand.NewSource(seed)))
		if !ok {
			return false
		}
		if len(it.Prompt.Pieces) != len(it.Answer.Sequence)+4 {
			t.Errorf("%s: %d extra pieces, want 4", formID, len(it.Prompt.Pieces)-len(it.Answer.Sequence))
		}
		if other := exercise.OtherSpelling(it.Prompt.Pieces, it.Answer.Sequence); other != nil {
			var pieces []string
			for _, p := range other {
				pieces = append(pieces, p.Text+" ("+p.Label+")")
			}
			t.Errorf("%s: %s also builds the form", formID, strings.Join(pieces, " + "))
		}
		return true
	}
	// σώσω is also σ + ω + σω, its own pieces out of order: still a question.
	for seed := int64(1); seed <= 8; seed++ {
		for _, id := range []string{"agapao.aor.act.1pl", "sozo.fut.act.1sg"} {
			if !check(id, seed) {
				t.Fatalf("no question for %s", id)
			}
		}
	}
	n := 0
	for _, f := range b.Forms {
		if check(f.ID, 1) {
			n++
		}
	}
	if n == 0 {
		t.Fatal("no form was asked for from its pieces")
	}
}

func TestPromptNeverCarriesTheKey(t *testing.T) {
	sc := scopeAt(t, "s3-challenge")
	for _, req := range []exercise.Request{
		{Kind: exercise.KindG2E, FormID: "grapho.fut.act.1sg"}, {Kind: exercise.KindE2G, FormID: "grapho.fut.act.1sg"},
		{Kind: exercise.KindEnding, FormID: "lyo.impf.mp.3pl"}, {Kind: exercise.KindTransform, FormID: "lyo.pres.act.3sg"},
		{Kind: exercise.KindStem, FormID: "didasko.fut.act.3sg"}, {Kind: exercise.KindDecompose, FormID: "lyo.impf.act.1pl"},
		{Kind: exercise.KindParse, FormID: "lambano.fut.mid.3sg"}, {Kind: exercise.KindConjugate, FormID: "meno.fut.act.3sg"},
		{Kind: exercise.KindNTParse, PassageID: "cap-s3-pas-1", TokenID: b.Passage("cap-s3-pas-1").TargetTokenIDs[0]},
	} {
		it := gen(t, sc, req)
		raw, _ := json.Marshal(it.Prompt)
		s := string(raw)
		for _, w := range it.Answer.Diagnostics {
			if strings.Contains(s, w) {
				t.Errorf("%s: prompt contains a diagnostic", it.Key)
			}
		}
		if it.Feedback.Translation != "" && strings.Contains(s, it.Feedback.Translation) {
			t.Errorf("%s: the translation is visible before answering", it.Key)
		}
		if it.Prompt.TypedInput && strings.Contains(s, it.Answer.Texts[0]) {
			t.Errorf("%s: the typed answer is in the prompt", it.Key)
		}
		if strings.Contains(s, it.Feedback.Explanation) {
			t.Errorf("%s: the explanation is in the prompt", it.Key)
		}
	}
}

func TestContextualParseIsBoundToTheToken(t *testing.T) {
	sc := scopeAt(t, "s1-challenge")
	p := b.Passage("cap-s1-mp-1") // Romans 10:10, πιστεύεται
	it := gen(t, sc, exercise.Request{Kind: exercise.KindNTParse, PassageID: p.ID, TokenID: p.TargetTokenIDs[0]})
	marked := 0
	for _, tok := range it.Prompt.Passage.Tokens {
		if tok.Target {
			marked++
			if tok.Surface != "πιστεύεται" {
				t.Fatalf("highlighted %q", tok.Surface)
			}
		}
	}
	if marked != 1 || it.Prompt.Passage.Reference != "Romans 10:10" || it.Feedback.Translation == "" {
		t.Fatalf("passage prompt: %d highlighted, ref %q", marked, it.Prompt.Passage.Reference)
	}
	// A token that is not the passage's studied target cannot be asked.
	if _, ok := eng.Generate(exercise.Request{Kind: exercise.KindNTParse, PassageID: p.ID, TokenID: p.Tokens[0].ID}, sc, rand.New(rand.NewSource(1))); ok {
		t.Fatal("generated a contextual parse for a non-target token")
	}
}

func keys(plan []exercise.Planned) []string {
	var out []string
	for _, p := range plan {
		out = append(out, p.Item.Key)
	}
	return out
}

func TestPlansAreDeterministicAndVaried(t *testing.T) {
	// A lesson about a mechanism (the temporal augment): it has a warm-up on
	// the verbs taught before it. A lesson that introduces verbs has none
	// (ADR 0017).
	sc := scopeAt(t, "s2-act-3")
	ref := b.Lesson("s2-act-3")
	in := exercise.PlanInput{Lesson: ref, Scope: sc, Seed: 42, Due: []string{"lex:pisteuo", "cell:impf.act.3pl"}}
	a, err := eng.Plan(in)
	if err != nil {
		t.Fatal(err)
	}
	again, _ := eng.Plan(in)
	if strings.Join(keys(a), "|") != strings.Join(keys(again), "|") {
		t.Fatal("the same input produced a different plan")
	}
	ja, _ := json.Marshal(a)
	jb, _ := json.Marshal(again)
	if string(ja) != string(jb) {
		t.Fatal("the same input produced different option ids or order")
	}
	in.Seed = 43
	other, _ := eng.Plan(in)
	if strings.Join(keys(a), "|") == strings.Join(keys(other), "|") {
		t.Fatal("a different seed produced the identical session")
	}
	seen := map[string]bool{}
	slots := map[string]int{}
	for _, p := range a {
		if seen[p.Item.Key] {
			t.Fatalf("item %s repeated in one session", p.Item.Key)
		}
		seen[p.Item.Key] = true
		slots[p.Slot]++
	}
	if slots["due"] == 0 || slots["warmup"] == 0 || slots["current"] == 0 || slots["integration"] != 1 {
		t.Fatalf("composition by slot: %v", slots)
	}
	if len(a) != ref.Lesson.Practice.Items {
		t.Fatalf("%d items, lesson asks for %d", len(a), ref.Lesson.Practice.Items)
	}
}

func TestReviewPlanTargetsDueItemsAndRespectsFilters(t *testing.T) {
	sc := scopeAt(t, "s2-challenge")
	plan, err := eng.Plan(exercise.PlanInput{Scope: sc, Seed: 5, Due: []string{"lex:echo", "cell:impf.act.3sg", "tense:impf", "rule:contract-e"}})
	if err != nil {
		t.Fatal(err)
	}
	hit := map[string]bool{}
	for _, p := range plan {
		for _, ev := range p.Item.Evidence {
			hit[ev.Target] = true
		}
	}
	for _, target := range []string{"lex:echo", "cell:impf.act.3sg", "tense:impf", "rule:contract-e"} {
		if !hit[target] {
			t.Errorf("due target %s is not tested by the review", target)
		}
	}
	filtered, err := eng.Plan(exercise.PlanInput{Scope: sc, Seed: 5, Filter: exercise.Filter{Tense: "impf", LexemeID: "echo"}})
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range filtered {
		if f := b.Form(p.Item.FormID); f == nil || f.LexemeID != "echo" || f.Features.Tense != "impf" {
			t.Fatalf("filter leaked %s", p.Item.Key)
		}
	}
	if _, err := eng.Plan(exercise.PlanInput{Scope: sc, Seed: 5, Filter: exercise.Filter{Tense: "plup"}}); err == nil {
		t.Fatal("a filter for an untaught tense should yield nothing")
	}
}

func TestRemedialIsAParallelItem(t *testing.T) {
	sc := scopeAt(t, "s1-act-5")
	missed := gen(t, sc, exercise.Request{Kind: exercise.KindE2G, FormID: "lyo.pres.act.3pl"})
	rem, ok := eng.Remedial(missed, []string{"cell:pres.act.3pl"}, sc, nil, exercise.Filter{}, 99, []string{missed.Key}, nil)
	if !ok {
		t.Fatal("no remedial item")
	}
	if rem.Key == missed.Key || rem.FormID == missed.FormID {
		t.Fatalf("the remedial item repeats the missed question: %s", rem.Key)
	}
	tested := false
	for _, ev := range rem.Evidence {
		tested = tested || ev.Target == "cell:pres.act.3pl"
	}
	if !tested {
		t.Fatalf("the remedial item does not test the missed target: %+v", rem.Evidence)
	}
}

// A retry in a filtered review stays inside the filter, for a bare form and
// for a verse alike. A missed person and number exists in every tense and on
// every verb, so without the filter the retry is free to leave it.
func TestARetryKeepsTheReviewFilter(t *testing.T) {
	sc := fullScope(t)
	ps := b.Passage("cap-s4-act-2")
	verse := gen(t, sc, exercise.Request{Kind: exercise.KindNTParse, PassageID: ps.ID, TokenID: ps.TargetTokenIDs[0]})
	vf := b.Form(verse.FormID)
	bare := gen(t, sc, exercise.Request{Kind: exercise.KindParse, FormID: vf.ID})
	for _, filter := range []exercise.Filter{{Tense: vf.Features.Tense}, {LexemeID: vf.LexemeID}, {Tense: vf.Features.Tense, LexemeID: vf.LexemeID}} {
		for _, missed := range []*exercise.Item{bare, verse} {
			left := 0
			for seed := int64(1); seed <= 30; seed++ {
				wrong := []string{exercise.TargetPN(vf.Features.PN())}
				if rem, ok := eng.Remedial(missed, wrong, sc, nil, filter, seed, []string{missed.Key}, nil); ok {
					if f := b.Form(rem.FormID); f == nil || (filter.Tense != "" && f.Features.Tense != filter.Tense) || (filter.LexemeID != "" && f.LexemeID != filter.LexemeID) {
						t.Errorf("filter %+v: the retry of %s is %s", filter, missed.Key, rem.Key)
					}
				}
				if rem, ok := eng.Remedial(missed, wrong, sc, nil, exercise.Filter{}, seed, []string{missed.Key}, nil); ok {
					if f := b.Form(rem.FormID); f.Features.Tense != vf.Features.Tense || f.LexemeID != vf.LexemeID {
						left++
					}
				}
			}
			if left == 0 {
				t.Errorf("%s: unfiltered, no retry ever left %s %s, so the check above proves nothing", missed.Key, vf.Features.Tense, vf.LexemeID)
			}
		}
	}
}

func TestEveryKindIsReachable(t *testing.T) {
	sc := scopeAt(t, "s6-challenge")
	view := eng.View(sc)
	seen := map[string]bool{}
	for _, f := range view.Forms()[:400] {
		for _, req := range []exercise.Request{{Kind: exercise.KindG2E}, {Kind: exercise.KindE2G}, {Kind: exercise.KindEnding}, {Kind: exercise.KindAssemble},
			{Kind: exercise.KindDecompose}, {Kind: exercise.KindStem}, {Kind: exercise.KindTransform}, {Kind: exercise.KindConjugate}, {Kind: exercise.KindParse},
			{Kind: exercise.KindGrammar, Variant: "tense"}} {
			req.FormID = f.ID
			if it, ok := view.Generate(req, rand.New(rand.NewSource(3))); ok {
				seen[it.Kind] = true
			}
		}
	}
	var kinds []string
	for k := range seen {
		kinds = append(kinds, k)
	}
	sort.Strings(kinds)
	if len(kinds) != 10 {
		t.Fatalf("form-based kinds generated: %v", kinds)
	}
}

// A question must have one right answer a learner can identify from what is
// on the screen.

// "Make it 1st person" leaves singular or plural open: the instruction spells
// out the whole target form.
func TestTransformNamesTheWholeTarget(t *testing.T) {
	sc := scopeAt(t, "s6-challenge")
	view := eng.View(sc)
	checked := 0
	for _, f := range view.Forms() {
		for seed := int64(1); seed <= 3; seed++ {
			it, ok := view.Generate(exercise.Request{Kind: exercise.KindTransform, FormID: f.ID}, rand.New(rand.NewSource(seed)))
			if !ok {
				continue
			}
			target := b.Form(it.FormID)
			if !strings.Contains(it.Prompt.Instruction, exercise.Describe(target)) {
				t.Fatalf("%s: instruction %q does not name the target %q", it.Key, it.Prompt.Instruction, exercise.Describe(target))
			}
			// No other choice fits the instruction: only the answer has the
			// target's description (ἵστημι has two aorists).
			for _, o := range it.Prompt.Options {
				if o.ID != it.Answer.Options[0] && len(it.Answer.Blame[o.ID]) == 0 {
					t.Fatalf("%s: the wrong choice %q has the same description as the answer", it.Key, o.Text)
				}
			}
			if !strings.Contains(it.Prompt.Cue, exercise.Describe(f)) {
				t.Fatalf("%s: cue %q does not describe the form shown", it.Key, it.Prompt.Cue)
			}
			checked++
		}
	}
	if checked < 1000 {
		t.Fatalf("only %d transform items were checked", checked)
	}
}

// A verb that shares a meaning with the one asked about ("to go": πορεύομαι
// and ἔρχομαι) is never offered as a wrong answer, in either direction.
func TestLexicalOptionsNeverShareAMeaning(t *testing.T) {
	sc := scopeAt(t, "s6-challenge")
	byText := map[string]*content.Lexeme{}
	for i := range b.Lexemes {
		l := &b.Lexemes[i]
		byText[l.Lemma] = l
		byText[l.Glosses[0]] = l
	}
	generated := 0
	for i := range b.Lexemes {
		lx := &b.Lexemes[i]
		own := map[string]bool{}
		for _, gl := range lx.Glosses {
			own[gl] = true
		}
		for _, variant := range []string{"g2e", "e2g"} {
			for seed := int64(1); seed <= 40; seed++ {
				it, ok := eng.Generate(exercise.Request{Kind: exercise.KindLexical, LexemeID: lx.ID, Variant: variant}, sc, rand.New(rand.NewSource(seed)))
				if !ok {
					t.Fatalf("no %s lexical item for %s", variant, lx.Lemma)
				}
				generated++
				for _, o := range it.Prompt.Options {
					other := byText[o.Text]
					if other == nil || other.ID == lx.ID || o.ID == it.Answer.Options[0] {
						continue
					}
					for _, gl := range other.Glosses {
						if own[gl] {
							t.Fatalf("%s (%s): the wrong option %q belongs to %s, which also means %q", lx.Lemma, variant, o.Text, other.Lemma, gl)
						}
					}
				}
			}
		}
	}
	if generated != 60*2*40 {
		t.Fatalf("%d lexical items generated", generated)
	}
}
