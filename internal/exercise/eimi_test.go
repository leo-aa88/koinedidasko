package exercise_test

import (
	"encoding/json"
	"math/rand"
	"os"
	"sort"
	"strings"
	"testing"

	"github.com/leo-aa88/koinedidasko/internal/content"
	"github.com/leo-aa88/koinedidasko/internal/exercise"
)

// εἰμί across the six tense sections, with the corpus as the source of truth
// (ADR 0010).

func eimiForm(t *testing.T, id string) *content.Form {
	t.Helper()
	load(t)
	f := b.Form(id)
	if f == nil {
		t.Fatalf("no form %s", id)
	}
	return f
}

// εἰμί is a defective verb: the New Testament has it in the present,
// imperfect and future only, and the course teaches exactly those three
// paradigms. Nothing is supplied for the aorist, perfect or pluperfect.
func TestEimiIsDefective(t *testing.T) {
	load(t)
	paradigms := map[string]bool{}
	for _, f := range b.FormsOf("eimi") {
		paradigms[f.ParadigmID] = true
		if f.Provenance.Kind != "attested" {
			t.Errorf("%s (%s) is taught although the New Testament does not have it", f.ID, f.Surface)
		}
	}
	var got []string
	for p := range paradigms {
		got = append(got, p)
	}
	sort.Strings(got)
	if strings.Join(got, " ") != "eimi.fut.mid eimi.impf.act eimi.pres.act" {
		t.Fatalf("paradigms of εἰμί: %v", got)
	}
	// The corpus itself: no indicative token of εἰμί outside those tenses, and
	// none in the present middle or passive.
	raw, err := os.ReadFile("../../content/corpus/lexical-candidates.json")
	if err != nil {
		t.Fatal(err)
	}
	var cands []struct {
		LexemeID   string                     `json:"lexemeId"`
		Indicative map[string]json.RawMessage `json:"indicative"`
	}
	if err := json.Unmarshal(raw, &cands); err != nil {
		t.Fatal(err)
	}
	cells := 0
	for _, c := range cands {
		if c.LexemeID != "eimi" {
			continue
		}
		for cell := range c.Indicative {
			cells++
			tv := cell[:strings.LastIndex(cell, ".")]
			switch tv {
			case "pres.act", "impf.act", "impf.mid", "fut.mid":
			default:
				t.Errorf("the corpus has εἰμί in %s, which the course does not account for", cell)
			}
		}
	}
	if cells == 0 {
		t.Fatal("no corpus cells were read for εἰμί")
	}
}

// The imperfect of εἰμί is one paradigm of mixed morphology: ἤμην and ἤμεθα
// are middle in form, the rest active. It is not duplicated, nothing in it is
// labelled passive or middle/passive, and no other paradigm in the course is
// mixed.
func TestEimiImperfectIsOneParadigmOfMixedVoice(t *testing.T) {
	load(t)
	voice := map[string]string{}
	for _, f := range b.FormsOf("eimi") {
		if f.Features.Tense != content.TenseImperfect {
			continue
		}
		if f.ParadigmID != "eimi.impf.act" || f.ParadigmKey() != "impf.act" {
			t.Errorf("%s is in paradigm %s (key %s)", f.ID, f.ParadigmID, f.ParadigmKey())
		}
		voice[f.Surface] = f.Features.Voice
		if f.Sense != "active" || f.English[0] == "" || strings.Contains(f.English[0], "being") {
			t.Errorf("%s: sense %q, English %q; every form of εἰμί simply means “was/were”", f.ID, f.Sense, f.English[0])
		}
	}
	var got []string
	for surface, v := range voice {
		got = append(got, surface+"="+v)
	}
	sort.Strings(got)
	if strings.Join(got, " ") != "ἤμεθα=mid ἤμην=mid ἦμεν=act ἦν=act ἦς=act ἦσαν=act ἦτε=act" {
		t.Fatalf("imperfect of εἰμί: %v", got)
	}
	emin, emetha, es := eimiForm(t, "eimi.impf.mid.1sg"), eimiForm(t, "eimi.impf.mid.1pl"), eimiForm(t, "eimi.impf.act.2sg")
	// ἤμην is the only form of its cell: known as a word from the imperfect
	// active lesson, its voice taught later. ἤμεθα arrives with that lesson.
	if strings.Join(emin.ConceptIDs, " ") != "irr:eimi.impf" || emin.VoiceConceptID != "irr:eimi.impf.mid" {
		t.Errorf("ἤμην: concepts %v, voice concept %q", emin.ConceptIDs, emin.VoiceConceptID)
	}
	if strings.Join(emetha.ConceptIDs, " ") != "irr:eimi.impf irr:eimi.impf.mid" || emetha.VoiceConceptID != "" {
		t.Errorf("ἤμεθα: concepts %v, voice concept %q", emetha.ConceptIDs, emetha.VoiceConceptID)
	}
	// ἦσθα is an older active by-form of ἦς. The corpus tags it middle; the
	// course records that and does not follow it.
	if len(es.Aliases) != 1 || es.Aliases[0] != "ἦσθα" || es.Features.Voice != content.VoiceActive {
		t.Fatalf("ἦς: aliases %v, voice %s", es.Aliases, es.Features.Voice)
	}
	if len(es.Provenance.Overrides) != 1 || es.Provenance.Overrides[0].Spelling != "ἦσθα" || es.Provenance.Overrides[0].CorpusVoice != content.VoiceMiddle ||
		es.Provenance.Overrides[0].Count != 2 || es.Provenance.Overrides[0].Reason == "" {
		t.Fatalf("ἦσθα's corpus tag is not recorded as an override: %+v", es.Provenance.Overrides)
	}
	// Everywhere else a form's voice is its paradigm's.
	mixed := 0
	for i := range b.Forms {
		if f := &b.Forms[i]; f.OwnVoice() {
			mixed++
			if f.LexemeID != "eimi" {
				t.Errorf("%s has a voice of its own", f.ID)
			}
		}
	}
	if mixed != 2 {
		t.Errorf("%d forms have a voice of their own, want ἤμην and ἤμεθα", mixed)
	}
}

func kindsFor(t *testing.T, sc exercise.Scope, formID string) map[string]*exercise.Item {
	t.Helper()
	out := map[string]*exercise.Item{}
	for _, req := range []exercise.Request{{Kind: exercise.KindG2E}, {Kind: exercise.KindE2G}, {Kind: exercise.KindConjugate}, {Kind: exercise.KindParse},
		{Kind: exercise.KindTransform}, {Kind: exercise.KindGrammar, Variant: "pn"}, {Kind: exercise.KindGrammar, Variant: "tense"}, {Kind: exercise.KindGrammar, Variant: "voice"}} {
		req.FormID = formID
		for seed := int64(1); seed <= 6; seed++ {
			if it, ok := eng.Generate(req, sc, rand.New(rand.NewSource(seed))); ok {
				out[req.Kind+":"+req.Variant] = it
				break
			}
		}
	}
	return out
}

// After the imperfect active lesson ἤμην is practised as a word, “I was”:
// its meaning, person and tense. Its voice is not asked, not named in a
// prompt and not counted, and ἤμεθα is not met at all, until the lesson in
// the imperfect middle/passive subsection.
func TestEimiMiddleVoiceWaitsForItsLesson(t *testing.T) {
	before := scopeAt(t, "s2-mp-2")
	items := kindsFor(t, before, "eimi.impf.mid.1sg")
	for _, k := range []string{"greek_to_english:", "english_to_greek:", "conjugate:", "grammar_choice:pn", "grammar_choice:tense"} {
		if items[k] == nil {
			t.Errorf("before its voice lesson ἤμην has no %s question", k)
		}
	}
	for _, k := range []string{"parse:", "grammar_choice:voice", "transform:"} {
		if items[k] != nil {
			t.Errorf("before its voice lesson ἤμην is asked a %s question: %s", k, items[k].Prompt.Instruction)
		}
	}
	for k, it := range items {
		if strings.Contains(it.Prompt.Cue+it.Prompt.Instruction, "middle") {
			t.Errorf("%s names the voice before it is taught: %q %q", k, it.Prompt.Instruction, it.Prompt.Cue)
		}
		for _, ev := range it.Evidence {
			if strings.HasPrefix(ev.Target, "voice:") {
				t.Errorf("%s counts voice evidence (%s) before the voice is taught", k, ev.Target)
			}
		}
	}
	if got := kindsFor(t, before, "eimi.impf.mid.1pl"); len(got) != 0 {
		t.Errorf("ἤμεθα is practised before its lesson: %d kinds", len(got))
	}
	// Nor does "middle" appear among the voices of other imperfect questions.
	for _, id := range []string{"eimi.impf.act.3sg", "lyo.impf.mp.3sg", "pisteuo.impf.act.3pl"} {
		it, ok := eng.Generate(exercise.Request{Kind: exercise.KindParse, FormID: id}, before, rand.New(rand.NewSource(2)))
		if !ok {
			t.Fatalf("no parse for %s", id)
		}
		for _, f := range it.Prompt.Fields {
			for _, o := range f.Options {
				if f.Name == "voice" && o.Text == "middle" {
					t.Errorf("parsing %s offers “middle” before any middle form is taught", id)
				}
			}
		}
	}
	// A verse whose highlighted word is ἤμην is not parsed yet either.
	if _, ok := eng.Generate(exercise.Request{Kind: exercise.KindNTParse, PassageID: "cap-s2-mp-eimi-1", TokenID: b.Passage("cap-s2-mp-eimi-1").TargetTokenIDs[0]}, before, rand.New(rand.NewSource(1))); ok {
		t.Error("the verse with ἤμην is parsed before its voice is taught")
	}
}

// Nor is ἤμην's voice named anywhere a learner reads before its lesson: not
// in a hint, a feedback line, or the explanation of a wrong choice, in any
// session of the lessons that come before it (ADR 0010).
func TestEimiMiddleIsNotNamedBeforeItsLesson(t *testing.T) {
	load(t)
	names := func(text string) bool {
		return strings.Contains(strings.ReplaceAll(text, "middle/passive", ""), "middle")
	}
	checked := 0
	for _, id := range []string{"s2-act-9", "s2-act-10", "s2-mp-1", "s2-mp-2"} {
		ref := b.Lesson(id)
		lex, con := b.TaughtThrough(ref.Index)
		for seed := int64(1); seed <= 12; seed++ {
			plan, err := eng.Plan(exercise.PlanInput{Lesson: ref, Scope: exercise.Scope{Lexemes: lex, Concepts: con}, Seed: seed})
			if err != nil {
				t.Fatal(err)
			}
			for _, pl := range plan {
				it := pl.Item
				about := strings.HasPrefix(it.FormID, "eimi.impf.mid")
				texts := []string{it.Hint, it.Feedback.Correct, it.Feedback.Explanation, it.Prompt.Cue, it.Prompt.Instruction}
				for _, d := range it.Answer.Diagnostics {
					texts = append(texts, d)
				}
				for _, d := range it.Answer.Other {
					texts = append(texts, d)
				}
				for _, text := range texts {
					if (about || strings.Contains(text, "ἤμην") || strings.Contains(text, "ἤμεθα")) && names(text) {
						t.Errorf("%s (seed %d), %s: %q", id, seed, it.Key, text)
					}
				}
				if about {
					checked++
				}
			}
		}
	}
	if checked == 0 {
		t.Fatal("no question about ἤμην in the lessons before its voice is taught")
	}
}

func voiceOptions(it *exercise.Item) (texts []string, id map[string]string) {
	id = map[string]string{}
	for _, f := range it.Prompt.Fields {
		if f.Name == "voice" {
			for _, o := range f.Options {
				texts = append(texts, o.Text)
				id[o.Text] = o.ID
			}
		}
	}
	return texts, id
}

// voicesFor is what the page shows in a parse's voice field once the verb
// and the tense named lemma and tense are chosen: the entry for that verb
// and tense, else the entry for the tense (frontend draft.voiceOptionIds).
func voicesFor(it *exercise.Item, lemma, tense string) []string {
	id, text := map[string]string{}, map[string]string{}
	for _, f := range it.Prompt.Fields {
		for _, o := range f.Options {
			id[f.Name+"|"+o.Text] = o.ID
			text[o.ID] = o.Text
		}
	}
	l, t := id["lemma|"+lemma], id["tense|"+tense]
	var pick []string
	for _, c := range it.Prompt.VoiceChoices {
		if c.Tense == t && c.Lemma == "" && pick == nil {
			pick = c.Options
		}
	}
	for _, c := range it.Prompt.VoiceChoices {
		if c.Tense == t && l != "" && c.Lemma == l {
			pick = c.Options
		}
	}
	var out []string
	for _, o := range pick {
		out = append(out, text[o])
	}
	return out
}

// Once taught, ἤμην and ἤμεθα parse as middle and only as middle: not
// active and not passive. The imperfect of εἰμί is a paradigm of mixed voice,
// so every voice question on any of its forms, a parse included, offers
// active, middle and passive: never the shared label middle/passive, which
// would overlap the middle (owner's decision, 2026-12-18; ADR 0010, ADR
// 0016). In a parse those three go with the verb εἰμί and the imperfect as
// the learner chooses them, so they tell neither ἦν from ἤμην nor the verb.
func TestEimiMiddleFormsParseAsMiddleNeverPassive(t *testing.T) {
	sc := scopeAt(t, "s2-mp-eimi")
	for _, id := range []string{"eimi.impf.mid.1sg", "eimi.impf.mid.1pl"} {
		it, ok := eng.Generate(exercise.Request{Kind: exercise.KindParse, FormID: id}, sc, rand.New(rand.NewSource(3)))
		if !ok {
			t.Fatalf("no parse for %s after its lesson", id)
		}
		_, voiceID := voiceOptions(it)
		if texts := voicesFor(it, "εἰμί", "imperfect"); strings.Join(texts, "|") != "active|middle|passive" {
			t.Fatalf("%s: voice options %v, want active, middle, passive", id, texts)
		}
		if len(it.Answer.Analyses) != 1 {
			t.Fatalf("%s: %d accepted analyses, want exactly one", id, len(it.Answer.Analyses))
		}
		for voice, want := range map[string]bool{"middle": true, "active": false, "passive": false} {
			resp := map[string]string{}
			for k, v := range it.Answer.Analyses[0] {
				resp[k] = v
			}
			resp["voice"] = voiceID[voice]
			res := exercise.Grade(it, exercise.Response{Fields: resp})
			if res.Correct != want || res.Fields["voice"] != want || !res.Fields["tense"] || !res.Fields["lemma"] {
				t.Errorf("%s parsed as %s: correct=%v fields=%v", id, voice, res.Correct, res.Fields)
			}
		}
		// The voice question: the same three, nothing overlapping.
		vq, ok := eng.Generate(exercise.Request{Kind: exercise.KindGrammar, Variant: "voice", FormID: id}, sc, rand.New(rand.NewSource(3)))
		if !ok {
			t.Fatalf("no voice question for %s", id)
		}
		var opts []string
		for _, o := range vq.Prompt.Options {
			opts = append(opts, o.Text)
		}
		if strings.Join(opts, "|") != "active|middle|passive" || vq.Feedback.Correct != "middle" {
			t.Errorf("%s voice question: options %v, answer %q", id, opts, vq.Feedback.Correct)
		}
	}
	// The active forms of the paradigm offer the same three, from this lesson
	// on, and also once passive forms of other verbs have been taught.
	for _, at := range []string{"s2-mp-eimi", "s6-challenge"} {
		sc := scopeAt(t, at)
		for _, f := range b.FormsOf("eimi") {
			if f.Features.Tense != content.TenseImperfect {
				continue
			}
			for _, req := range []exercise.Request{{Kind: exercise.KindParse}, {Kind: exercise.KindGrammar, Variant: "voice"}} {
				req.FormID = f.ID
				it := gen(t, sc, req)
				var opts []string
				if req.Kind == exercise.KindParse {
					opts = voicesFor(it, "εἰμί", "imperfect")
				} else {
					for _, o := range it.Prompt.Options {
						opts = append(opts, o.Text)
					}
				}
				if strings.Join(opts, "|") != "active|middle|passive" {
					t.Errorf("%s at %s, %s: voice options %v", f.Surface, at, req.Kind, opts)
				}
			}
		}
	}
	// And the reverse: a shared middle/passive form is never set against
	// “middle”, and its parse offers the shared label, not εἰμί's three,
	// unless the learner chooses εἰμί as the verb.
	vq := gen(t, sc, exercise.Request{Kind: exercise.KindGrammar, Variant: "voice", FormID: "lyo.impf.mp.3sg"})
	for _, o := range vq.Prompt.Options {
		if o.Text == "middle" || o.Text == "passive" {
			t.Errorf("the voice question on a middle/passive form offers %q as a wrong answer", o.Text)
		}
	}
	elueto := gen(t, sc, exercise.Request{Kind: exercise.KindParse, FormID: "lyo.impf.mp.3sg"})
	if texts := voicesFor(elueto, "λύω", "imperfect"); strings.Join(texts, "|") != "active|middle/passive" {
		t.Errorf("parsing ἐλύετο offers %v", texts)
	}
	// The verse: parsed as middle, as the corpus has it, with the same three.
	p := b.Passage("cap-s2-mp-eimi-1")
	nt := gen(t, sc, exercise.Request{Kind: exercise.KindNTParse, PassageID: p.ID, TokenID: p.TargetTokenIDs[0]})
	_, voiceID := voiceOptions(nt)
	if texts := voicesFor(nt, "εἰμί", "imperfect"); strings.Join(texts, "|") != "active|middle|passive" {
		t.Errorf("the verse with ἤμην: voice options %v", texts)
	}
	for _, a := range nt.Answer.Analyses {
		if a["voice"] != voiceID["middle"] {
			t.Errorf("the verse with ἤμην accepts a voice other than middle")
		}
	}
}

// ἦμεν and ἤμεθα both say “we were”. No question treats the difference as a
// change of meaning, and no question offers both as rival answers.
func TestEimiSameMeaningFormsAreNeverRivals(t *testing.T) {
	sc := scopeAt(t, "s6-challenge")
	for _, f := range b.FormsOf("eimi") {
		if f.Features.Tense != content.TenseImperfect {
			continue
		}
		for seed := int64(1); seed <= 25; seed++ {
			if it, ok := eng.Generate(exercise.Request{Kind: exercise.KindTransform, FormID: f.ID}, sc, rand.New(rand.NewSource(seed))); ok {
				target := b.Form(it.FormID)
				if strings.Contains(it.Prompt.Instruction, "only the voice") || target.English[0] == f.English[0] {
					t.Fatalf("%s: %q turns %s into %s, which means the same", it.Key, it.Prompt.Instruction, f.Surface, target.Surface)
				}
			}
			if it, ok := eng.Generate(exercise.Request{Kind: exercise.KindE2G, FormID: f.ID}, sc, rand.New(rand.NewSource(seed))); ok {
				meaning := map[string]int{}
				for _, o := range it.Prompt.Options {
					for _, sister := range b.FormsOf("eimi") {
						if sister.Surface == o.Text && sister.Features.Tense == content.TenseImperfect {
							meaning[sister.English[0]]++
						}
					}
				}
				for en, n := range meaning {
					if n > 1 {
						t.Fatalf("%s offers %d forms that all mean %q", it.Key, n, en)
					}
				}
			}
		}
	}
}

// The lesson in the imperfect middle/passive subsection: it asks the voice of
// ἤμην and ἤμεθα and parses each, sets them against the active forms of the
// same paradigm, and ends on a real verse. It is an ordinary lesson, and the
// verses it uses contain no participle (periphrasis is for a later module).
func TestEimiMiddleLesson(t *testing.T) {
	sc := scopeAt(t, "s2-mp-eimi")
	ref := b.Lesson("s2-mp-eimi")
	if ref.Lesson.Kind != content.LessonOrdinary || len(ref.Lesson.Practice.Capstones) != 3 {
		t.Fatalf("kind %q with %d verses", ref.Lesson.Kind, len(ref.Lesson.Practice.Capstones))
	}
	if prev := b.Lessons()[ref.Index-1].Lesson.ID; prev != "s2-mp-2" {
		t.Errorf("the lesson follows %s, want the plural endings (s2-mp-2)", prev)
	}
	if next := b.Lessons()[ref.Index+1].Lesson; next.ID != "s2-mp-3" || next.Kind != content.LessonCapstone {
		t.Errorf("the lesson is followed by %s (%s), want the subsection's reading lesson", next.ID, next.Kind)
	}
	versesSeen := map[string]bool{}
	for attempt := 0; attempt < 6; attempt++ {
		plan, err := eng.Plan(exercise.PlanInput{Lesson: ref, Scope: sc, Seed: int64(20 + attempt), Attempt: attempt})
		if err != nil {
			t.Fatal(err)
		}
		if len(plan) < ref.Lesson.Practice.Items {
			t.Errorf("attempt %d: %d questions, %d planned", attempt, len(plan), ref.Lesson.Practice.Items)
		}
		asked := map[string]bool{}
		activeEimi := 0
		for _, pl := range plan {
			it := pl.Item
			variant := ""
			if strings.HasPrefix(it.Key, "grammar:voice:") {
				variant = "voice"
			}
			asked[it.Kind+":"+variant+":"+it.FormID] = true
			if f := b.Form(it.FormID); f != nil && f.LexemeID == "eimi" && f.Features.Voice == content.VoiceActive && f.Features.Tense == content.TenseImperfect {
				activeEimi++
			}
		}
		for _, id := range []string{"eimi.impf.mid.1sg", "eimi.impf.mid.1pl"} {
			if !asked["grammar_choice:voice:"+id] || !asked["parse::"+id] {
				t.Errorf("attempt %d: %s is not both asked for its voice and parsed", attempt, id)
			}
		}
		if activeEimi == 0 {
			t.Errorf("attempt %d: no active form of εἰμί to set the middle forms against", attempt)
		}
		last := plan[len(plan)-1].Item
		if last.Kind != exercise.KindNTParse || last.Prompt.Passage == nil {
			t.Fatalf("attempt %d: the session ends with %s, want a verse", attempt, last.Kind)
		}
		versesSeen[last.PassageID] = true
	}
	if len(versesSeen) != 3 {
		t.Errorf("retries used %d of the lesson's 3 verses", len(versesSeen))
	}
	// No verse with εἰμί anywhere in the course is periphrastic.
	checked := 0
	for i := range b.Passages {
		p := &b.Passages[i]
		tok := p.Token(p.TargetTokenIDs[0])
		if tok == nil || !strings.HasPrefix(tok.FormID, "eimi.") {
			continue
		}
		checked++
		for _, other := range p.Tokens {
			if other.Analysis != nil && other.Analysis.Mood == "participle" {
				t.Errorf("%s (%s) has εἰμί beside the participle %s", p.ID, p.Reference, other.Surface)
			}
		}
	}
	if checked < 6 {
		t.Errorf("only %d verses with εἰμί were checked", checked)
	}
}
