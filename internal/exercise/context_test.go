package exercise_test

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/leo-aa88/koinedidasko/internal/content"
	"github.com/leo-aa88/koinedidasko/internal/exercise"
)

// Parsing a form and reading it in a verse are two competences (ADR 0011).
// A parse names the form: for a shared middle/passive form the label and
// both readings are right, whatever the verse. What the form means in a
// verse is a separate question, asked only where the course has an explicit
// editorial reading of that verse, and its evidence never touches morphology.

func useRequest(p *content.Passage) exercise.Request {
	return exercise.Request{Kind: exercise.KindGrammar, Variant: exercise.VariantUse, PassageID: p.ID, TokenID: p.TargetTokenIDs[0]}
}

func passage(t *testing.T, id string) *content.Passage {
	t.Helper()
	load(t)
	p := b.Passage(id)
	if p == nil || len(p.TargetTokenIDs) != 1 {
		t.Fatalf("no passage %s with one target", id)
	}
	return p
}

func targetForm(p *content.Passage) *content.Form {
	return b.Form(p.Token(p.TargetTokenIDs[0]).FormID)
}

// The corpus tag alone never makes an interpretation question. Every verse
// of the course is checked: a question about meaning exists exactly where an
// editor wrote a middle or passive reading with its reason.
func TestTheContextualQuestionNeedsAnEditorialReading(t *testing.T) {
	sc := scopeAt(t, "s6-challenge")
	asked, shared := 0, 0
	for i := range b.Passages {
		p := &b.Passages[i]
		if len(p.TargetTokenIDs) != 1 {
			continue
		}
		tok := p.Token(p.TargetTokenIDs[0])
		f := b.Form(tok.FormID)
		if f == nil {
			continue
		}
		it, ok := eng.Generate(useRequest(p), sc, rand.New(rand.NewSource(1)))
		if f.Features.Voice == content.VoiceMP && f.Applicability != "deponent" {
			shared++
		}
		switch {
		case p.Reading == nil && ok:
			t.Errorf("%s (%s): a graded question about meaning without an editorial reading; the corpus tags it %s", p.ID, tok.Surface, tok.Analysis.Voice)
		case p.Reading != nil && !ok:
			t.Errorf("%s: has a reading but no question", p.ID)
		case p.Reading != nil:
			asked++
			if f.Features.Voice != content.VoiceMP || f.Applicability == "deponent" {
				t.Errorf("%s: a reading on %s, which is not a shared form with two readings", p.ID, tok.Surface)
			}
			if len(strings.Fields(p.Reading.Reason)) < 6 {
				t.Errorf("%s: the reading has no real reason: %q", p.ID, p.Reading.Reason)
			}
			if p.Reading.CorpusVoice != tok.Analysis.Voice {
				t.Errorf("%s: corpus tag recorded as %s, token has %s", p.ID, p.Reading.CorpusVoice, tok.Analysis.Voice)
			}
			if len(it.Evidence) != 1 || it.Evidence[0].Target != exercise.TargetContextVoice {
				t.Errorf("%s: evidence %+v, want only the contextual target", p.ID, it.Evidence)
			}
			want := map[string]string{content.ReadingMiddle: "Middle", content.ReadingPassive: "Passive"}[p.Reading.Voice]
			for _, o := range it.Prompt.Options {
				if (o.ID == it.Answer.Options[0]) != strings.HasPrefix(o.Text, want) {
					t.Errorf("%s: reading %s but the key says %q is %v", p.ID, p.Reading.Voice, o.Text, o.ID == it.Answer.Options[0])
				}
			}
			if !strings.Contains(it.Feedback.Explanation, p.Reading.Reason) {
				t.Errorf("%s: the feedback does not give the reason", p.ID)
			}
		}
	}
	if asked < 16 || shared <= asked {
		t.Fatalf("%d verses are asked about, of %d with a shared form: want at least 16 asked and some left to the reviewer", asked, shared)
	}
	// Named cases. ἐγήγερται (1 Corinthians 15:13) is tagged passive by the
	// corpus and is disputed ("has been raised" / "has risen"): it is left to
	// the reviewer, so it has no reading and no question.
	if p := passage(t, "cap-s5-mp-4"); p.Reading != nil || p.Token(p.TargetTokenIDs[0]).Analysis.Voice != content.VoicePassive {
		t.Errorf("ἐγήγερται: reading %+v; want none, with the corpus tag left as it is", p.Reading)
	}
	// A verb that is middle in form with an active meaning has no passive
	// reading to weigh, and a form that is not shared has nothing to decide.
	for _, id := range []string{"intro-erchomai", "intro-dynamai", "cap-s2-mp-eimi-1", "cap-s1-act-1"} {
		if _, ok := eng.Generate(useRequest(passage(t, id)), sc, rand.New(rand.NewSource(1))); ok {
			t.Errorf("%s: asked whether it is middle or passive in meaning", id)
		}
	}
}

// A mistake of interpretation is a mistake of interpretation: it is charged
// to its own target and leaves voice, cell, tense and verb alone.
func TestAContextualMistakeDoesNotTouchMorphology(t *testing.T) {
	sc := scopeAt(t, "s2-mp-3")
	for id, want := range map[string]string{"cap-s2-mp-4": "middle", "cap-s2-mp-3": "passive"} {
		p := passage(t, id)
		it := gen(t, sc, useRequest(p))
		if it.Feedback.Correct != want+" in this verse" {
			t.Fatalf("%s: %q", id, it.Feedback.Correct)
		}
		if strings.Contains(it.Prompt.Instruction, want) && !strings.Contains(it.Prompt.Instruction, "middle or passive") {
			t.Fatalf("%s: the instruction gives the answer away: %q", id, it.Prompt.Instruction)
		}
		for _, o := range it.Prompt.Options {
			res := exercise.Grade(it, exercise.Response{OptionID: o.ID})
			right, wrong := outcomes(res)
			if res.Correct != (o.ID == it.Answer.Options[0]) {
				t.Fatalf("%s: %q graded %v", id, o.Text, res.Correct)
			}
			if res.Correct && (right != exercise.TargetContextVoice || wrong != "") {
				t.Errorf("%s right: credited %q, charged %q", id, right, wrong)
			}
			if !res.Correct {
				if wrong != exercise.TargetContextVoice || right != "" {
					t.Errorf("%s wrong: charged %q, credited %q; want only the contextual target", id, wrong, right)
				}
				if !strings.Contains(res.Diagnostic, p.Reading.Reason) {
					t.Errorf("%s wrong: the feedback does not explain the verse: %q", id, res.Diagnostic)
				}
			}
		}
	}
}

// A parse names the form. In a verse where the meaning is plainly passive
// ("it is written") the form is still named by the shared label, the only
// voice besides active on offer with its tense (ADR 0016): it credits the
// voice and the cell, and the parse gives no evidence about interpretation
// at all. What the form means in the verse is the question of its own.
func TestAVerseParseNamesTheFormWhateverTheVerseMeans(t *testing.T) {
	sc := scopeAt(t, "s6-challenge")
	for _, id := range []string{"cap-s5-mp-1", "cap-s2-mp-4"} {
		p := passage(t, id)
		f := targetForm(p)
		it := gen(t, sc, exercise.Request{Kind: exercise.KindNTParse, PassageID: p.ID, TokenID: p.TargetTokenIDs[0]})
		if !strings.Contains(it.Prompt.Instruction, "form") || strings.Contains(it.Prompt.Instruction, "as it is used") {
			t.Errorf("%s: the parse prompt must ask for the form: %q", id, it.Prompt.Instruction)
		}
		for _, ev := range it.Evidence {
			if ev.Target == exercise.TargetContextVoice {
				t.Errorf("%s: a parse gives evidence about interpretation", id)
			}
		}
		offered := voicesFor(it, b.Lexeme(f.LexemeID).Lemma, content.TenseNames[f.Features.Tense])
		if strings.Join(offered, "|") != "active|middle/passive" {
			t.Errorf("%s: with its tense chosen the verse parse offers %v", id, offered)
		}
		_, voiceID := voiceOptions(it)
		for _, voice := range []string{"active", "middle", "passive", "middle/passive"} {
			resp := map[string]string{}
			for k, v := range it.Answer.Analyses[0] {
				resp[k] = v
			}
			resp["voice"] = voiceID[voice]
			res := exercise.Grade(it, exercise.Response{Fields: resp})
			right, wrong := outcomes(res)
			switch voice {
			case "middle/passive":
				if !res.Correct || wrong != "" || !strings.Contains(right, exercise.TargetVoice(content.VoiceMP)) || !strings.Contains(right, exercise.TargetCell(f)) {
					t.Errorf("%s parsed as %s: correct=%v right=%q wrong=%q", id, voice, res.Correct, right, wrong)
				}
			default: // not on offer with this tense, or active
				if res.Correct {
					t.Errorf("%s parsed as %s is accepted", id, voice)
				}
			}
		}
		// The feedback keeps the two apart and gives the verse's reading.
		if ex := it.Feedback.Explanation; !strings.Contains(ex, "as a form this is middle/passive") || !strings.Contains(ex, p.Reading.Reason) {
			t.Errorf("%s: feedback %q", id, ex)
		}
	}
}

// A verse recorded as open to both readings is never graded on its meaning;
// the parse feedback says that both can be defended. (No verse of the course
// is recorded so yet: disputed verses wait for the reviewer.)
func TestAVerseOpenToBothReadingsIsNotGraded(t *testing.T) {
	sc := scopeAt(t, "s6-challenge")
	load(t)
	for i := range b.Passages {
		if r := b.Passages[i].Reading; r != nil && r.Voice == content.ReadingEither {
			t.Fatalf("%s is recorded as open to both readings; that is the reviewer's call", b.Passages[i].ID)
		}
	}
	p := passage(t, "cap-s5-mp-4")
	saved := p.Reading
	defer func() { p.Reading = saved }()
	p.Reading = &content.ContextReading{Voice: content.ReadingEither, Reason: "Both “has been raised” and “has risen” are defended.", CorpusVoice: content.VoicePassive}
	if _, ok := eng.Generate(useRequest(p), sc, rand.New(rand.NewSource(1))); ok {
		t.Fatal("a verse open to both readings is graded on its meaning")
	}
	it := gen(t, sc, exercise.Request{Kind: exercise.KindNTParse, PassageID: p.ID, TokenID: p.TargetTokenIDs[0]})
	if !strings.Contains(it.Feedback.Explanation, "both readings can be defended") || !strings.Contains(it.Feedback.Explanation, p.Reading.Reason) {
		t.Fatalf("feedback: %q", it.Feedback.Explanation)
	}
}

// The verses added for the middle of ποιέω are really read in their lesson:
// their forms are taught by then, inside the lesson's focus, listed among its
// passages, and they turn up in its sessions, with the question about meaning.
func TestTheMiddleVersesAreReadInTheirLesson(t *testing.T) {
	const lessonID = "s2-mp-3"
	sc := scopeAt(t, lessonID)
	ref := b.Lesson(lessonID)
	l := ref.Lesson
	if l.Kind != content.LessonCapstone {
		t.Fatalf("%s is a %s lesson, want a New Testament reading lesson", lessonID, l.Kind)
	}
	focus := map[string]bool{}
	for _, k := range l.Practice.FocusParadigms {
		focus[k] = true
	}
	own := map[string]bool{}
	for _, c := range l.Practice.Capstones {
		own[c.PassageID] = true
	}
	verses := map[string]string{"cap-s2-mp-4": "poieo.impf.mp.3pl", "cap-s2-mp-5": "poieo.pres.mp.1sg", "cap-s2-mp-6": "poieo.pres.mp.3pl"}
	for id, formID := range verses {
		p := passage(t, id)
		f := targetForm(p)
		switch {
		case f == nil || f.ID != formID:
			t.Fatalf("%s: target is %v, want %s", id, f, formID)
		case !sc.Eligible(f):
			t.Errorf("%s: %s is not taught by %s", id, f.Surface, lessonID)
		case !focus[f.ParadigmKey()]:
			t.Errorf("%s: %s (%s) is outside the lesson's focus %v", id, f.Surface, f.ParadigmKey(), l.Practice.FocusParadigms)
		case !own[id]:
			t.Errorf("%s is not among the lesson's passages", id)
		case p.Reading == nil || p.Reading.Voice != content.ReadingMiddle || f.Sense != "middle":
			t.Errorf("%s: reading %+v, gloss sense %q; want the middle", id, p.Reading, f.Sense)
		}
		// Not before the verb and its endings are taught.
		if _, ok := eng.Generate(useRequest(p), scopeAt(t, "s1-mp-3"), rand.New(rand.NewSource(1))); ok {
			t.Errorf("%s can be asked in Section 1, before ποιέω is taught", id)
		}
	}
	shown, asked := map[string]int{}, map[string]int{}
	const sessions = 30
	for seed := int64(1); seed <= sessions; seed++ {
		plan, err := eng.Plan(exercise.PlanInput{Lesson: ref, Scope: sc, Seed: seed, Attempt: int(seed) % 3})
		if err != nil {
			t.Fatal(err)
		}
		for _, pl := range plan {
			if _, ok := verses[pl.Item.PassageID]; ok {
				shown[pl.Item.PassageID]++
				if strings.HasPrefix(pl.Item.Key, "nt:use:") {
					asked[pl.Item.PassageID]++
				}
			}
		}
	}
	for id := range verses {
		// The lesson's passages are no longer forced in (ADR 0012); each of
		// these is drawn in some sessions, like any verse of its pool.
		if shown[id] == 0 {
			t.Errorf("%s was read in none of %d sessions of %s", id, sessions, lessonID)
		}
		if asked[id] == 0 {
			t.Errorf("%s was never asked about its meaning in %d sessions", id, sessions)
		}
	}
}

// The glosses that prompted this: ποιέω's present and imperfect middle/passive
// are rendered as the middle the New Testament uses, and δύναμαι is middle in
// form with an active meaning in every tense. These are statements about two
// verbs, not a rule that a corpus tag settles what a form can mean: other
// verbs keep the passive rendering whatever the tags of their tokens.
func TestMiddleGlossesOfPoieoAndDynamai(t *testing.T) {
	load(t)
	n := 0
	for _, f := range b.FormsOf("poieo") {
		if f.Features.Voice != content.VoiceMP {
			continue
		}
		n++
		if f.Sense != "middle" || strings.Contains(f.English[0], "being done") || !strings.Contains(f.English[0], "making for") {
			t.Errorf("%s: sense %q, gloss %q", f.ID, f.Sense, f.English[0])
		}
	}
	if n != 12 {
		t.Fatalf("%d middle/passive forms of ποιέω, want 12", n)
	}
	for _, f := range b.FormsOf("dynamai") {
		if f.Sense != "active" || f.Applicability != "deponent" {
			t.Errorf("%s: sense %q, %s; want middle in form with an active meaning", f.ID, f.Sense, f.Applicability)
		}
	}
	sc := scopeAt(t, "s6-challenge")
	d := gen(t, sc, exercise.Request{Kind: exercise.KindParse, FormID: "dynamai.pres.mp.1sg"})
	if ex := d.Feedback.Explanation; strings.Contains(ex, "also serves as") || !strings.Contains(ex, "active meaning") {
		t.Errorf("δύναμαι: %q", ex)
	}
	p := gen(t, sc, exercise.Request{Kind: exercise.KindParse, FormID: "poieo.pres.mp.1sg"})
	if ex := p.Feedback.Explanation; !strings.Contains(ex, "I am making for myself") || !strings.Contains(ex, "also serves as the passive") {
		t.Errorf("ποιοῦμαι: %q", ex)
	}
	// The passive rendering stays the default elsewhere.
	if f := b.Form("lyo.pres.mp.3sg"); f.Sense != "passive" {
		t.Errorf("λύεται: sense %q", f.Sense)
	}
}

// Reading in context is reviewed like any other target, by the one review
// engine, with a verse that has a reading.
func TestContextualReadingIsReviewedByTheSameEngine(t *testing.T) {
	sc := scopeAt(t, "s2-mp-3")
	plan, err := eng.Plan(exercise.PlanInput{Scope: sc, Seed: 9, Due: []string{exercise.TargetContextVoice}})
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, pl := range plan {
		for _, ev := range pl.Item.Evidence {
			if ev.Target == exercise.TargetContextVoice {
				found = true
				if pl.Item.Prompt.Passage == nil || b.Passage(pl.Item.PassageID).Reading == nil {
					t.Errorf("reviewed with %s, which has no verse with a reading", pl.Item.Key)
				}
			}
		}
	}
	if !found {
		t.Fatal("a due contextual target is not reviewed")
	}
	// Before any such verse is in reach there is nothing to ask, and nothing is.
	early, err := eng.Plan(exercise.PlanInput{Scope: scopeAt(t, "s1-act-9"), Seed: 9, Due: []string{exercise.TargetContextVoice}})
	if err == nil {
		for _, pl := range early {
			if strings.HasPrefix(pl.Item.Key, "nt:use:") {
				t.Errorf("asked %s before the middle/passive is taught", pl.Item.Key)
			}
		}
	}
	// A missed question about meaning comes back on another verse.
	missed := gen(t, sc, useRequest(passage(t, "cap-s2-mp-4")))
	rem, ok := eng.Remedial(missed, []string{exercise.TargetContextVoice}, sc, nil, exercise.Filter{}, 4, []string{missed.Key}, nil)
	if !ok || rem.PassageID == missed.PassageID || !strings.HasPrefix(rem.Key, "nt:use:") {
		t.Fatalf("remedial after a contextual miss: ok=%v %+v", ok, rem)
	}
}
