package exercise_test

import (
	"math/rand"
	"testing"

	"github.com/leo-aa88/koinedidasko/internal/exercise"
)

// Session generation, measured so that a larger passage inventory can be
// compared with what it replaced (go test -bench Plan ./internal/exercise).

func benchLesson(bm *testing.B, lessonID string) {
	load(&testing.T{})
	ref := b.Lesson(lessonID)
	lex, con := b.TaughtThrough(ref.Index)
	sc := exercise.Scope{Lexemes: lex, Concepts: con}
	bm.ResetTimer()
	for i := 0; i < bm.N; i++ {
		if _, err := eng.Plan(exercise.PlanInput{Lesson: ref, Scope: sc, Seed: int64(i + 1), Attempt: i % 3}); err != nil {
			bm.Fatal(err)
		}
	}
}

func BenchmarkPlanReadingEarly(bm *testing.B)  { benchLesson(bm, "s2-mp-3") }
func BenchmarkPlanReadingLate(bm *testing.B)   { benchLesson(bm, "s6-mp-4") }
func BenchmarkPlanChallenge(bm *testing.B)     { benchLesson(bm, "s6-challenge") }
func BenchmarkPlanRegularLesson(bm *testing.B) { benchLesson(bm, "s4-act-3") }
func BenchmarkPlanParticiples(bm *testing.B)   { benchLesson(bm, "s7-nom-5") }

func BenchmarkPlanReview(bm *testing.B) {
	load(&testing.T{})
	ref := b.Lesson("s6-challenge")
	lex, con := b.TaughtThrough(ref.Index)
	sc := exercise.Scope{Lexemes: lex, Concepts: con}
	due := []string{exercise.TargetContextVoice, "tense:aor", "voice:mp", "pn:3pl", "cell:impf.act.3sg", "lex:poieo", "piece:augment"}
	bm.ResetTimer()
	for i := 0; i < bm.N; i++ {
		if _, err := eng.Plan(exercise.PlanInput{Scope: sc, Seed: int64(i + 1), Due: due}); err != nil {
			bm.Fatal(err)
		}
	}
}

func BenchmarkRemedialVerse(bm *testing.B) {
	load(&testing.T{})
	ref := b.Lesson("s6-challenge")
	lex, con := b.TaughtThrough(ref.Index)
	sc := exercise.Scope{Lexemes: lex, Concepts: con}
	p := b.Passage("cap-s2-mp-4")
	missed, ok := eng.Generate(exercise.Request{Kind: exercise.KindNTParse, PassageID: p.ID, TokenID: p.TargetTokenIDs[0]}, sc, rand.New(rand.NewSource(1)))
	if !ok {
		bm.Fatal("no item")
	}
	bm.ResetTimer()
	for i := 0; i < bm.N; i++ {
		if _, ok := eng.Remedial(missed, []string{"tense:impf"}, sc, nil, exercise.Filter{}, int64(i+1), []string{missed.Key}, nil); !ok {
			bm.Fatal("no remedial")
		}
	}
}

func newRng(seed int64) *rand.Rand { return rand.New(rand.NewSource(seed)) }
