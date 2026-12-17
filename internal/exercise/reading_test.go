package exercise_test

import (
	"strings"
	"testing"

	"github.com/leo-aa88/koinedidasko/internal/content"
	"github.com/leo-aa88/koinedidasko/internal/exercise"
)

// The lesson that closes each voice subsection, "Reading … in the New
// Testament", is read entirely in the New Testament: every question shows a
// real verse with a taught verb highlighted, no verse appears twice, and the
// session is as long as planned. Other lessons are unaffected.
func TestReadingLessonsUseOnlyNewTestamentVerses(t *testing.T) {
	load(t)
	reading := 0
	for _, ref := range b.Lessons() {
		l := ref.Lesson
		lex, con := b.TaughtThrough(ref.Index)
		sc := exercise.Scope{Lexemes: lex, Concepts: con}
		if l.Kind != content.LessonCapstone {
			if strings.HasPrefix(l.Title, "Reading the") {
				t.Errorf("%s is a reading lesson but not of kind capstone", l.ID)
			}
			continue
		}
		reading++
		firstVerses := map[int]string{}
		for attempt := 0; attempt < 3; attempt++ {
			plan, err := eng.Plan(exercise.PlanInput{Lesson: ref, Scope: sc, Seed: int64(40 + attempt), Attempt: attempt})
			if err != nil {
				t.Fatalf("%s: %v", l.ID, err)
			}
			if len(plan) != l.Practice.Items {
				t.Errorf("%s: %d questions, %d planned", l.ID, len(plan), l.Practice.Items)
			}
			seen := map[string]bool{}
			kinds := map[string]int{}
			focus := map[string]bool{}
			for _, k := range l.Practice.FocusParadigms {
				focus[k] = true
			}
			for _, pl := range plan {
				it := pl.Item
				ps := b.Passage(it.PassageID)
				if it.Prompt.Passage == nil || ps == nil || it.TokenID == "" {
					t.Fatalf("%s: %s shows no verse", l.ID, it.Key)
				}
				if it.Prompt.Greek != "" && it.Kind != exercise.KindNTParse {
					t.Errorf("%s: %s shows the bare form as well as the verse", l.ID, it.Key)
				}
				// No verse twice, by its canonical reference: an excerpt and
				// the whole verse are the same verse.
				for _, vref := range ps.Verses {
					if seen[vref] {
						t.Errorf("%s: %s appears twice", l.ID, vref)
					}
					seen[vref] = true
				}
				// The verse is the corpus text, token for token, with exactly the tested word highlighted.
				marked := 0
				for i, tok := range it.Prompt.Passage.Tokens {
					if tok.Surface != ps.Tokens[i].Surface {
						t.Fatalf("%s: %s token %d differs from the passage", l.ID, it.Key, i)
					}
					if tok.Target {
						marked++
						if ps.Tokens[i].ID != it.TokenID || ps.Tokens[i].FormID != it.FormID {
							t.Fatalf("%s: %s highlights a word other than the one it tests", l.ID, it.Key)
						}
					}
				}
				if marked != 1 || len(it.Prompt.Passage.Tokens) != len(ps.Tokens) {
					t.Fatalf("%s: %s highlights %d words", l.ID, it.Key, marked)
				}
				// The translation is feedback, never part of the question.
				if it.Feedback.Translation != ps.Translation || it.Feedback.Translation == "" {
					t.Errorf("%s: %s does not carry the verse's translation as feedback", l.ID, it.Key)
				}
				if f := b.Form(it.FormID); f == nil || !sc.Eligible(f) {
					t.Fatalf("%s: %s tests a form not yet taught", l.ID, it.Key)
				}
				// Inside the lesson's own grammatical scope.
				if f := b.Form(it.FormID); !focus[f.ParadigmKey()] {
					t.Errorf("%s: %s (%s) is outside the lesson's focus %v", l.ID, it.Key, f.ParadigmKey(), l.Practice.FocusParadigms)
				}
				kinds[it.Kind]++
			}
			if kinds[exercise.KindNTParse] == 0 || kinds[exercise.KindGrammar] == 0 || len(kinds) != 2 {
				t.Errorf("%s: kinds %v, want verse parses and one-feature verse questions only", l.ID, kinds)
			}
			if plan[len(plan)-1].Item.Kind != exercise.KindNTParse {
				t.Errorf("%s: the session does not end with a parse", l.ID)
			}
			var refs []string
			for r := range seen {
				refs = append(refs, r)
			}
			firstVerses[attempt] = strings.Join(refs, "|")
		}
	}
	if reading != 14 {
		t.Fatalf("%d reading lessons, want 14", reading)
	}
	// An ordinary lesson still mixes bare forms.
	ref := b.Lesson("s1-act-2")
	lex, con := b.TaughtThrough(ref.Index)
	plan, err := eng.Plan(exercise.PlanInput{Lesson: ref, Scope: exercise.Scope{Lexemes: lex, Concepts: con}, Seed: 3})
	if err != nil {
		t.Fatal(err)
	}
	for _, pl := range plan {
		if pl.Item.Prompt.Passage != nil {
			t.Fatalf("an ordinary lesson shows a verse in %s", pl.Item.Key)
		}
	}
}

// A missed verse question comes back as a different verse, never as a bare form.
func TestAMissedVerseComesBackAsAnotherVerse(t *testing.T) {
	sc := scopeAt(t, "s2-act-10")
	ref := b.Lesson("s2-act-10")
	plan, err := eng.Plan(exercise.PlanInput{Lesson: ref, Scope: sc, Seed: 2})
	if err != nil {
		t.Fatal(err)
	}
	var keys []string
	for _, pl := range plan {
		keys = append(keys, pl.Item.Key)
	}
	for _, pl := range plan {
		missed := pl.Item
		wrong := []string{missed.Evidence[0].Target}
		rem, ok := eng.Remedial(missed, wrong, sc, nil, exercise.Filter{}, 77, keys, nil)
		if !ok {
			t.Fatalf("no second look for %s", missed.Key)
		}
		if rem.Prompt.Passage == nil || rem.PassageID == "" || rem.PassageID == missed.PassageID {
			t.Fatalf("the second look for %s is not another verse: %s", missed.Key, rem.Key)
		}
		for _, k := range keys {
			if strings.Contains(k, rem.PassageID+":") {
				t.Fatalf("the second look for %s reuses a verse of the session: %s", missed.Key, rem.Key)
			}
		}
	}
}
