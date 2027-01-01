package exercise_test

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"sort"
	"strings"
	"testing"

	"github.com/leo-aa88/koinedidasko/internal/content"
	"github.com/leo-aa88/koinedidasko/internal/exercise"
)

var (
	updateGolden  = flag.Bool("update", false, "rewrite testdata/regular_plans.golden.json from the current planner; needs -changed")
	goldenChanged = flag.String("changed", "", "with -update: the ids, comma-separated, whose sessions are meant to change; any other difference is refused")
)

// Sessions are pinned: the same questions in the same order for the same
// seed. The golden file was first written from the planner as it stood
// before the passage pools (2026-12-10), and the pools left every regular
// lesson as it was. It was rewritten on 2026-12-11 for ADR 0013, which gives
// a lesson a grammatical scope of its own: warm-up and review questions from
// other tenses left the lessons, by design, and the section challenges of
// the imperfect, future, aorist and perfect were narrowed to their tense.
// The review sessions in the file were not affected by that change (they
// were compared before and after in the commit that made it); ADR 0015
// changed them, and only them. On 2026-12-18 the voice choices of the
// imperfect of εἰμί became active, middle and passive (ADR 0010); that
// changed s2-mp-eimi and s2-challenge, the two lessons that ask them, and
// no other question in any lesson or review. The same day a bare parse in
// the present, imperfect, perfect and pluperfect came to offer active and
// middle/passive only (ADR 0011), and "which voice?" in the imperfect
// stopped borrowing εἰμί's "middle": that changed 37 lessons from s2-mp-eimi
// on and the reviews at s3-challenge, and no lesson before s2-mp-eimi. Then
// a parse came to carry its voice choices per tense (ADR 0016): every
// digest changed, the lessons before s2-mp-eimi by that field alone (their
// plans are otherwise identical), the later ones by the voices on offer.
// On 2026-12-19 verse parses came to offer what bare parses do (ADR 0016):
// that changed s2-mp-eimi and the reviews at s3-challenge and s6-challenge,
// the pinned sessions with a verse parse, and nothing else. Then hints and
// feedback came to name a voice only once its name is taught (ADR 0010):
// that changed the wording of questions in the lessons before s3-pas-1.
// On 2026-12-28 a lesson that introduces verbs came to ask about those verbs
// only, and a taught stem stopped bringing in paradigms outside the lesson's
// focus (ADR 0017): that changed 32 lessons (27 that introduce verbs, the
// three on forms of εἰμί, the one on four perfect stems, and s4-pas-1, which
// asked the future passive of βάλλω) and no review, no challenge and no
// other lesson about a mechanism. s5-act-7 changed once more when its focus
// came to list the imperfect middle/passive its rule teaches.
// For a section challenge everything but its last question, the New
// Testament parse, is pinned; that one is drawn from the pools.
//
// On 2026-12-29 the curriculum came to declare which verbs a lesson practises
// (ADR 0018): that changed s1-act-5, which ranges over every verb taught
// again and has the digest it had before ADR 0017, and s3-act-1 and s3-act-2,
// between which the rule of ψ and ξ moved; and nothing else.
//
// On 2027-01-01 a tray of pieces stopped offering extra pieces that build the
// form a second way (α and μεν beside αμεν): that changed extra pieces in one
// question of s4-act-9 and one of the unfiltered review at s6-challenge, and
// nothing else.
//
// A change to the forms or lessons of the course legitimately changes these
// sessions. Name them: -update -changed s1-act-5,s3-act-1 rewrites the file
// only if exactly those sessions differ, so that a session nobody meant to
// change cannot slip into a regenerated file. Say why in the commit.
func TestRegularLessonsPlanAsBefore(t *testing.T) {
	load(t)
	got := map[string]string{}
	for _, ref := range b.Lessons() {
		l := ref.Lesson
		if l.Kind == content.LessonCapstone {
			continue // reading lessons are what changed
		}
		lex, con := b.TaughtThrough(ref.Index)
		sc := exercise.Scope{Lexemes: lex, Concepts: con}
		h := sha256.New()
		for seed := int64(1); seed <= 4; seed++ {
			plan, err := eng.Plan(exercise.PlanInput{Lesson: ref, Scope: sc, Seed: seed, Attempt: int(seed) % 3})
			if err != nil {
				t.Fatalf("%s: %v", l.ID, err)
			}
			if l.Kind == content.LessonChallenge {
				if last := plan[len(plan)-1].Item; last.Kind != exercise.KindNTParse {
					t.Fatalf("%s: the last question is %s", l.ID, last.Kind)
				}
				plan = plan[:len(plan)-1]
			}
			for _, pl := range plan {
				raw, _ := json.Marshal(pl.Item)
				h.Write([]byte(pl.Slot + "\x00"))
				h.Write(raw)
				h.Write([]byte{'\n'})
			}
		}
		got[l.ID] = hex.EncodeToString(h.Sum(nil))
	}
	// Review and practice sessions range over everything the learner has
	// acquired and are not narrowed by any lesson. Pinned from the planner as
	// it stood before sessions had a grammatical scope (2026-12-10), and
	// rewritten on 2026-12-17 for ADR 0015, which asks about a quarter of a
	// review in New Testament verses; no lesson's digest changed then.
	for i, at := range []string{"s1-mp-3", "s3-challenge", "s6-challenge"} {
		ref := b.Lesson(at)
		lex, con := b.TaughtThrough(ref.Index)
		sc := exercise.Scope{Lexemes: lex, Concepts: con}
		for j, in := range []exercise.PlanInput{
			{Scope: sc, Seed: 11},
			{Scope: sc, Seed: 12, Due: []string{"tense:pres", "voice:mp", "pn:3pl", "lex:pisteuo", "piece:ending", exercise.TargetContextVoice}},
			{Scope: sc, Seed: 13, Due: []string{"cell:pres.act.3sg", "lex:lyo"}, Focus: []string{"pn:1pl"}, Filter: exercise.Filter{Tense: "pres"}},
			{Scope: sc, Seed: 14, Filter: exercise.Filter{LexemeID: "pisteuo"}},
		} {
			plan, err := eng.Plan(in)
			if err != nil {
				t.Fatalf("review at %s, input %d: %v", at, j, err)
			}
			raw, _ := json.Marshal(plan)
			sum := sha256.Sum256(raw)
			got[fmt.Sprintf("review:%d:%d", i, j)] = hex.EncodeToString(sum[:])
		}
	}
	const path = "testdata/regular_plans.golden.json"
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{}
	if err := json.Unmarshal(raw, &want); err != nil {
		t.Fatal(err)
	}
	var changed []string
	for id, digest := range want {
		if got[id] != digest {
			changed = append(changed, id)
		}
	}
	for id := range got {
		if _, ok := want[id]; !ok {
			changed = append(changed, id)
		}
	}
	sort.Strings(changed)
	if *updateGolden {
		meant := strings.FieldsFunc(*goldenChanged, func(r rune) bool { return r == ',' || r == ' ' })
		sort.Strings(meant)
		if strings.Join(meant, " ") != strings.Join(changed, " ") {
			t.Fatalf("golden file not rewritten: -changed names [%s], the sessions that differ are [%s]", strings.Join(meant, " "), strings.Join(changed, " "))
		}
		raw, _ := json.MarshalIndent(got, "", "  ")
		if err := os.WriteFile(path, append(raw, '\n'), 0o644); err != nil {
			t.Fatal(err)
		}
		t.Logf("wrote %d lesson digests", len(got))
		return
	}
	if len(changed) > 0 {
		t.Fatalf("%d of %d pinned sessions no longer plan as before: %s", len(changed), len(want), strings.Join(changed, " "))
	}
}
