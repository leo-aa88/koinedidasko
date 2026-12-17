package exercise_test

import (
	"sort"
	"strings"
	"testing"

	"github.com/leo-aa88/koinedidasko/internal/content"
	"github.com/leo-aa88/koinedidasko/internal/exercise"
)

// Verses in review (ADR 0015): about a quarter of a review or practice
// session asks about a verb in a New Testament verse, drawn from the passage
// pools, as a goal that never costs a due target, the session's length or
// its filter.

// reviewPoints are learners at several places in the course.
var reviewPoints = []string{"s1-act-1", "s1-act-7", "s1-challenge", "s2-mp-2", "s3-challenge", "s4-challenge", "s5-mp-1", "s6-challenge"}

func TestReviewsReadTheNewTestament(t *testing.T) {
	load(t)
	for _, at := range reviewPoints {
		sc := scopeAt(t, at)
		short := 0
		for seed := int64(1); seed <= 30; seed++ {
			var filter exercise.Filter
			switch seed % 3 {
			case 1:
				filter.Tense = "pres"
			case 2:
				filter.LexemeID = "pisteuo"
			}
			due := masteryStates("pres")[1]
			in := exercise.PlanInput{Scope: sc, Seed: seed, Filter: filter}
			if seed%2 == 0 {
				in.Due, in.Focus = due[0], due[1]
			}
			plan, err := eng.Plan(in)
			if err != nil {
				t.Fatalf("%s seed %d: %v", at, seed, err)
			}
			if len(plan) > 12 {
				t.Fatalf("%s seed %d: %d questions", at, seed, len(plan))
			}
			ctxDue := false
			for _, d := range append(in.Due, in.Focus...) {
				ctxDue = ctxDue || d == exercise.TargetContextVoice
			}
			verses, parses, form := 0, 0, 0
			shown := map[string]bool{}
			for _, pl := range plan {
				it := pl.Item
				ps := b.Passage(it.PassageID)
				if ps == nil {
					continue
				}
				verses++
				for _, ref := range ps.Verses {
					if shown[ref] {
						t.Errorf("%s seed %d: %s twice", at, seed, ref)
					}
					shown[ref] = true
				}
				f := b.Form(it.FormID)
				if !sc.Eligible(f) || (filter.Tense != "" && f.Features.Tense != filter.Tense) || (filter.LexemeID != "" && f.LexemeID != filter.LexemeID) {
					t.Errorf("%s seed %d, filter %+v: %s is outside it", at, seed, filter, it.Key)
				}
				// Morphology, or the contextual question for its own target;
				// never a reading derived where the course has none.
				switch {
				case it.Kind == exercise.KindNTParse:
					parses++
					form++
				case strings.HasPrefix(it.Key, "nt:use:"):
					if !ctxDue || ps.Reading == nil || len(it.Evidence) != 1 || it.Evidence[0].Target != exercise.TargetContextVoice {
						t.Errorf("%s seed %d: %s", at, seed, it.Key)
					}
				case strings.HasPrefix(it.Key, "nt:grammar:pn:"), strings.HasPrefix(it.Key, "nt:grammar:tense:"), strings.HasPrefix(it.Key, "nt:grammar:voice:"):
					form++
				default:
					t.Errorf("%s seed %d: a review asked the verse question %s", at, seed, it.Key)
				}
			}
			// A quarter is the goal; a contextual question due on top of it
			// may add one.
			if verses > 3 && !(ctxDue && verses == 4) {
				t.Errorf("%s seed %d: %d verse questions", at, seed, verses)
			}
			if verses < 3 {
				short++
			}
			// One place is a full parse, so one-feature questions never take
			// them all.
			if form > 0 && parses == 0 {
				t.Errorf("%s seed %d: %d verse questions and no full parse", at, seed, form)
			}
		}
		// Right after the first lesson a review has few questions to give
		// up; from the end of the first section a review reaches its goal
		// almost always (the filter to πιστεύω leaves it fewer verses).
		if at != "s1-act-1" && short > 3 {
			t.Errorf("%s: %d of 30 reviews have fewer than three verse questions", at, short)
		}
	}
}

// What is due is served as it was: with no more due targets than the due
// share, every one is tested, and a verb's meaning by a question about its
// meaning, never only by the verb field of a parse.
func TestVersesInReviewKeepEveryDueTarget(t *testing.T) {
	load(t)
	for _, at := range reviewPoints {
		sc := scopeAt(t, at)
		// Targets a learner here can have: what reviews at this point test.
		var cands []string
		seen := map[string]bool{}
		for seed := int64(100); seed < 140; seed++ {
			for _, pl := range mustPlan(t, exercise.PlanInput{Scope: sc, Seed: seed}) {
				for _, ev := range pl.Item.Evidence {
					kind, _, _ := strings.Cut(ev.Target, ":")
					if !seen[ev.Target] && (kind == "tense" || kind == "voice" || kind == "pn" || kind == "cell" || kind == "lex") {
						seen[ev.Target] = true
						cands = append(cands, ev.Target)
					}
				}
			}
		}
		sort.Strings(cands)
		for seed := int64(1); seed <= 40; seed++ {
			r := newRng(seed)
			due := append([]string{}, cands...)
			r.Shuffle(len(due), func(i, j int) { due[i], due[j] = due[j], due[i] })
			due = due[:min(len(due), 4+r.Intn(5))] // within the due share of eight
			plan, err := eng.Plan(exercise.PlanInput{Scope: sc, Seed: seed, Due: due})
			if err != nil {
				t.Fatal(err)
			}
			hit, meaning := map[string]bool{}, map[string]bool{}
			for _, pl := range plan {
				for _, ev := range pl.Item.Evidence {
					hit[ev.Target] = true
					if ev.Field != "lemma" {
						meaning[ev.Target] = true
					}
				}
			}
			for _, d := range due {
				if !hit[d] {
					t.Errorf("%s seed %d: due %s is not tested (due %v)", at, seed, d, due)
				}
				if strings.HasPrefix(d, "lex:") && !meaning[d] {
					t.Errorf("%s seed %d: the meaning of %s is asked only as a parse's verb field", at, seed, d)
				}
			}
		}
	}
}

// Verses the learner has not met lately come first, and a review's verses
// vary: different verbs, and all the tenses over many sessions, without the
// large aorist pools taking over.
func TestReviewVersesPreferTheUnseenAndVary(t *testing.T) {
	full := fullScope(t)
	tenses := map[string]int{}
	total, sameVerb := 0, 0
	for seed := int64(1); seed <= 60; seed++ {
		in := exercise.PlanInput{Scope: full, Seed: seed}
		first := versesOfPlan(mustPlan(t, in))
		if len(first) == 0 {
			t.Fatalf("seed %d: no verse", seed)
		}
		in.Seen = first
		met := map[string]bool{}
		for _, ref := range first {
			met[ref] = true
		}
		plan := mustPlan(t, in)
		verbs := map[string]bool{}
		k := 0
		for _, pl := range plan {
			ps := b.Passage(pl.Item.PassageID)
			if ps == nil {
				continue
			}
			for _, ref := range ps.Verses {
				if met[ref] {
					t.Errorf("seed %d: %s again, with thousands not met", seed, ref)
				}
			}
			f := b.Form(pl.Item.FormID)
			tenses[f.Features.Tense]++
			verbs[f.LexemeID] = true
			total++
			k++
		}
		if len(verbs) < k {
			sameVerb++
		}
	}
	if sameVerb > 2 {
		t.Errorf("%d of 60 reviews show one verb in two verses", sameVerb)
	}
	for _, tn := range content.Tenses {
		if tenses[tn] == 0 {
			t.Errorf("no verse in the %s in 60 reviews: %v", tn, tenses)
		}
	}
	if float64(tenses["aor"])/float64(total) > 0.4 {
		t.Errorf("the aorist takes %d of %d verse questions", tenses["aor"], total)
	}
}

// The few verses with an editorial reading are kept for the contextual
// question while it is due: a question about the form never uses them up.
func TestContextualVersesAreKeptForTheirQuestion(t *testing.T) {
	sc := scopeAt(t, "s5-mp-4")
	for seed := int64(1); seed <= 40; seed++ {
		plan := mustPlan(t, exercise.PlanInput{Scope: sc, Seed: seed, Due: []string{exercise.TargetContextVoice, "voice:mp", "tense:perf", "pn:3sg", "cell:perf.mp.3sg"}})
		ctx := 0
		for _, pl := range plan {
			ps := b.Passage(pl.Item.PassageID)
			if ps == nil {
				continue
			}
			if strings.HasPrefix(pl.Item.Key, "nt:use:") {
				ctx++
			} else if ps.Reading != nil {
				t.Errorf("seed %d: %s uses a verse with a reading while its question is due", seed, pl.Item.Key)
			}
		}
		if ctx != 1 {
			t.Errorf("seed %d: %d contextual questions", seed, ctx)
		}
	}
}

func mustPlan(t *testing.T, in exercise.PlanInput) []exercise.Planned {
	t.Helper()
	plan, err := eng.Plan(in)
	if err != nil {
		t.Fatal(err)
	}
	return plan
}
