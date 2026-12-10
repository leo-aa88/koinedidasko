package exercise_test

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"os"
	"strings"
	"testing"

	"github.com/leo-aa88/koinedidasko/internal/content"
	"github.com/leo-aa88/koinedidasko/internal/exercise"
)

var updateGolden = flag.Bool("update", false, "rewrite testdata/regular_plans.golden.json from the current planner")

// Regular lessons are planned exactly as before the passage pools existed:
// the same questions in the same order for the same seed. The golden file
// was written from the planner as it stood before the pools (2026-12-10).
// For a section challenge everything but its last question, the New
// Testament parse, is pinned; that one is now drawn from the pools.
//
// A change to the forms or lessons of the course legitimately changes these
// sessions: rerun with -update and say why in the commit.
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
	const path = "testdata/regular_plans.golden.json"
	if *updateGolden {
		raw, _ := json.MarshalIndent(got, "", "  ")
		if err := os.WriteFile(path, append(raw, '\n'), 0o644); err != nil {
			t.Fatal(err)
		}
		t.Logf("wrote %d lesson digests", len(got))
		return
	}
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
	if len(got) != len(want) || len(changed) > 0 {
		t.Fatalf("%d of %d regular lessons no longer plan as before: %s", len(changed), len(want), strings.Join(changed, " "))
	}
}
