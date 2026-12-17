package exercise_test

import (
	"encoding/json"
	"math"
	"sort"
	"strings"
	"testing"

	"github.com/leo-aa88/koinedidasko/internal/content"
	"github.com/leo-aa88/koinedidasko/internal/exercise"
	"github.com/leo-aa88/koinedidasko/internal/greek"
)

// Passage pools (ADR 0012): verse questions in reading lessons, in review and
// at the end of a section challenge draw on one shared inventory, indexed by
// verb, tense and morphological voice.

func scopeOf(ref *content.LessonRef) exercise.Scope {
	lex, con := b.TaughtThrough(ref.Index)
	return exercise.Scope{Lexemes: lex, Concepts: con}
}

func planJSON(t *testing.T, in exercise.PlanInput) string {
	t.Helper()
	plan, err := eng.Plan(in)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(plan)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func versesOfPlan(plan []exercise.Planned) []string {
	var out []string
	for _, pl := range plan {
		if ps := b.Passage(pl.Item.PassageID); ps != nil {
			out = append(out, ps.Verses...)
		}
	}
	return out
}

// Every pool holds at most twenty distinct verses, each passage is in exactly
// the pool of its highlighted form, and a pool never shows one verse twice.
func TestPoolsAreIndexedByVerbTenseAndVoice(t *testing.T) {
	load(t)
	keys := b.PoolKeys()
	if len(keys) < 120 || !sort.StringsAreSorted(keys) {
		t.Fatalf("%d pools", len(keys))
	}
	total := 0
	for _, k := range keys {
		verses := map[string]bool{}
		for _, ps := range b.Pool(k) {
			total++
			f := b.TargetForm(ps)
			if f == nil || f.PoolKey() != k || k != content.PoolKey(f.LexemeID, f.Features.Tense, f.Features.Voice) {
				t.Fatalf("%s is in pool %s", ps.ID, k)
			}
			if f.Features.Mood != content.MoodIndicative || f.Provenance.Kind != "attested" {
				t.Errorf("%s: %s is %s, %s; only attested indicative forms are eligible", ps.ID, f.Surface, f.Features.Mood, f.Provenance.Kind)
			}
			tok := ps.Token(ps.TargetTokenIDs[0])
			// (A second accent thrown back by an enclitic, ἐγνώκειτέ με, is not part of the spelling.)
			if tok.Analysis == nil || tok.Analysis.Mood != content.MoodIndicative || !f.Spelled(greek.DropEncliticAccent(tok.Surface)) && !f.Provenance.Enclitic {
				t.Errorf("%s: the highlighted token %s is not an indicative token of %s", ps.ID, tok.Surface, f.ID)
			}
			for _, ref := range ps.Verses {
				if verses[ref] {
					t.Errorf("pool %s shows %s twice", k, ref)
				}
				verses[ref] = true
			}
		}
		if len(verses) > 20 {
			t.Errorf("pool %s has %d distinct verses, more than 20", k, len(verses))
		}
	}
	if total != len(b.PooledPassages()) {
		t.Fatalf("%d passages in pools, %d pooled passages", total, len(b.PooledPassages()))
	}
	// The voice is the form's own: a shared form is in a middle/passive pool
	// whatever it means in its verse, εἰμί's ἤμην in a middle pool.
	if f := b.TargetForm(b.Passage("cap-s2-mp-4")); f.PoolKey() != "poieo|impf|mp" {
		t.Errorf("ἐποιοῦντο is in %s", f.PoolKey())
	}
	if f := b.TargetForm(b.Passage("cap-s2-mp-eimi-1")); f.PoolKey() != "eimi|impf|mid" {
		t.Errorf("ἤμην is in %s", f.PoolKey())
	}
}

// A reading session: inside the lesson's grammatical scope, no verse twice,
// half of it on the lesson's own paradigm where the pools allow, no verb
// crowding the others out, and the same for the same seed.
func TestReadingSessionsSampleThePoolsEvenly(t *testing.T) {
	load(t)
	for _, ref := range b.Lessons() {
		l := ref.Lesson
		if l.Kind != content.LessonCapstone {
			continue
		}
		sc := scopeOf(ref)
		focus := map[string]bool{}
		for _, k := range l.Practice.FocusParadigms {
			focus[k] = true
		}
		// What the pools offer this lesson: verses and verbs by paradigm.
		offered := map[string]map[string]bool{} // paradigm -> canonical verses
		verbsOffered := map[string]bool{}
		for _, k := range l.Practice.FocusParadigms {
			offered[k] = map[string]bool{}
			for _, ps := range b.VersesOf(k) {
				if f := b.TargetForm(ps); sc.Eligible(f) {
					offered[k][ps.Verses[0]] = true
					verbsOffered[f.LexemeID] = true
				}
			}
		}
		primary := l.Practice.FocusParadigms[0]
		selections := map[string]bool{}
		for seed := int64(1); seed <= 12; seed++ {
			in := exercise.PlanInput{Lesson: ref, Scope: sc, Seed: seed, Attempt: int(seed) % 3}
			plan, err := eng.Plan(in)
			if err != nil {
				t.Fatalf("%s: %v", l.ID, err)
			}
			if len(plan) != l.Practice.Items {
				t.Fatalf("%s seed %d: %d questions, %d planned", l.ID, seed, len(plan), l.Practice.Items)
			}
			seen, verbs, own := map[string]bool{}, map[string]int{}, 0
			for _, pl := range plan {
				it := pl.Item
				ps, f := b.Passage(it.PassageID), b.Form(it.FormID)
				if ps == nil || f == nil || b.TargetForm(ps) != f {
					t.Fatalf("%s: %s is not a question on a pooled verse", l.ID, it.Key)
				}
				if !focus[f.ParadigmKey()] || !sc.Eligible(f) {
					t.Errorf("%s: %s is outside the lesson's scope", l.ID, it.Key)
				}
				for _, vref := range ps.Verses {
					if seen[vref] {
						t.Errorf("%s seed %d: %s twice", l.ID, seed, vref)
					}
					seen[vref] = true
				}
				verbs[f.LexemeID]++
				if f.ParadigmKey() == primary {
					own++
				}
				// A valid question: the right answer grades right, with feedback.
				var r exercise.Response
				switch {
				case len(it.Answer.Analyses) > 0:
					r.Fields = it.Answer.Analyses[0]
				default:
					r.OptionID = it.Answer.Options[0]
				}
				if err := exercise.Validate(it, r); err != nil {
					t.Fatalf("%s: %s: %v", l.ID, it.Key, err)
				}
				if res := exercise.Grade(it, r); !res.Correct || it.Feedback.Translation == "" || it.Feedback.Explanation == "" || it.Hint == "" {
					t.Errorf("%s: %s: correct=%v, or no translation, explanation or hint", l.ID, it.Key, res.Correct)
				}
			}
			if plan[len(plan)-1].Item.Kind != exercise.KindNTParse {
				t.Errorf("%s seed %d: does not end with a parse", l.ID, seed)
			}
			// The lesson's own paradigm has half the session, or all its verses.
			if want := min(len(offered[primary]), l.Practice.Items/2-2); own < want {
				t.Errorf("%s seed %d: %d verses of %s, want at least %d (the pools offer %d)", l.ID, seed, own, primary, want, len(offered[primary]))
			}
			// No verb takes more than its share when others are waiting: with
			// v verbs offered, at most ceil(n/v)+2 questions on one of them.
			limit := int(math.Ceil(float64(l.Practice.Items)/float64(len(verbsOffered)))) + 2
			for verb, c := range verbs {
				if c > limit {
					t.Errorf("%s seed %d: %d questions on %s, with %d verbs to choose from", l.ID, seed, c, verb, len(verbsOffered))
				}
			}
			// Identical input, identical session.
			if a, b2 := planJSON(t, in), planJSON(t, in); a != b2 {
				t.Fatalf("%s seed %d: the same input gave two different sessions", l.ID, seed)
			}
			refs := versesOfPlan(plan)
			sort.Strings(refs)
			selections[strings.Join(refs, "|")] = true
		}
		// Different seeds draw different verses when there are more verses
		// than a session needs.
		all := 0
		for _, vs := range offered {
			all += len(vs)
		}
		// than a session needs (twice as many, say: with fewer, taking each
		// verb in turn leaves little to choose).
		if all >= 2*l.Practice.Items && len(selections) < 6 {
			t.Errorf("%s: 12 seeds gave only %d different selections from %d verses", l.ID, len(selections), all)
		}
	}
}

// A verse the learner met lately waits its turn: with Seen, a session takes
// the verses not on the list first, then the ones met longest ago.
func TestVerseSelectionPrefersWhatWasNotSeenLately(t *testing.T) {
	load(t)
	ref := b.Lesson("s5-act-10") // 64 verses in scope for 14 questions
	sc := scopeOf(ref)
	first, err := eng.Plan(exercise.PlanInput{Lesson: ref, Scope: sc, Seed: 5})
	if err != nil {
		t.Fatal(err)
	}
	seen := versesOfPlan(first)
	again, err := eng.Plan(exercise.PlanInput{Lesson: ref, Scope: sc, Seed: 5, Seen: seen})
	if err != nil {
		t.Fatal(err)
	}
	was := map[string]bool{}
	for _, r := range seen {
		was[r] = true
	}
	repeats, used := 0, map[string]bool{}
	for _, r := range versesOfPlan(again) {
		used[r] = true
		if was[r] {
			repeats++
		}
	}
	// With the list the same seed no longer gives the same verses.
	if repeats == len(seen) {
		t.Fatalf("all %d verses were repeated although the learner had just met them", repeats)
	}
	// A verse just met is shown again only when its verb has nothing else to
	// show in that paradigm: every other verse of the verb there was met
	// too, or is in this session already. (Today most pools are that small.)
	for _, pl := range again {
		ps, f := b.Passage(pl.Item.PassageID), b.Form(pl.Item.FormID)
		if !was[ps.Verses[0]] {
			continue
		}
		for _, other := range b.VersesOf(f.ParadigmKey()) {
			of := b.TargetForm(other)
			if of.LexemeID == f.LexemeID && sc.Eligible(of) && !was[other.Verses[0]] && !used[other.Verses[0]] {
				t.Errorf("%s was shown again although %s of the same verb had not been met", ps.ID, other.ID)
			}
		}
	}
	// Of two verses of one pool, both met before, the one met longer ago comes first.
	pool := b.Pool("pisteuo|pres|act")
	if len(pool) < 2 {
		t.Skip("the pool of πιστεύω has fewer than two verses")
	}
	full := scopeAt(t, "s6-challenge")
	for _, order := range [][]int{{0, 1}, {1, 0}} {
		var list []string
		for _, ps := range b.PooledPassages() { // everything else was met more recently still
			// (A verse can serve several pools: leave out every passage on
			// the two verses, not only the two passages.)
			if !ps.SharesVerse(pool[0]) && !ps.SharesVerse(pool[1]) {
				list = append(list, ps.Verses...)
			}
		}
		newest, oldest := pool[order[0]], pool[order[1]]
		list = append(append(list, newest.Verses...), oldest.Verses...)
		missed, ok := eng.Generate(exercise.Request{Kind: exercise.KindNTParse, PassageID: "cap-s1-act-2", TokenID: b.Passage("cap-s1-act-2").TargetTokenIDs[0]}, full, newRng(1))
		if !ok {
			t.Fatal("no item")
		}
		rem, ok := eng.Remedial(missed, nil, full, nil, exercise.Filter{}, 3, []string{missed.Key}, list)
		if rp := b.Passage(rem.PassageID); !ok || rp == nil || !rp.SharesVerse(oldest) {
			t.Fatalf("after everything else was met more recently, the retry shows %s, want the verse met longest ago (%s, %s)", rem.PassageID, oldest.ID, oldest.Verses[0])
		}
	}
}

// A section challenge keeps exactly one verse question, its last, a full
// parse; the verse now comes from the pools inside the challenge's scope and
// varies with the seed. Everything before it is as it was (see
// TestRegularLessonsPlanAsBefore).
func TestChallengesCloseOnAPooledVerse(t *testing.T) {
	load(t)
	challenges := 0
	for _, ref := range b.Lessons() {
		l := ref.Lesson
		if l.Kind != content.LessonChallenge {
			continue
		}
		challenges++
		sc := scopeOf(ref)
		focus := map[string]bool{}
		for _, k := range l.Practice.FocusParadigms {
			focus[k] = true
		}
		fixed := map[string]bool{}
		for _, c := range l.Practice.Capstones {
			fixed[c.PassageID] = true
		}
		picked, paradigms, outside := map[string]bool{}, map[string]bool{}, 0
		for seed := int64(1); seed <= 60; seed++ {
			in := exercise.PlanInput{Lesson: ref, Scope: sc, Seed: seed, Attempt: int(seed) % 3}
			plan, err := eng.Plan(in)
			if err != nil {
				t.Fatalf("%s: %v", l.ID, err)
			}
			verseItems := 0
			for _, pl := range plan {
				if pl.Item.PassageID != "" {
					verseItems++
				}
			}
			last := plan[len(plan)-1].Item
			f := b.Form(last.FormID)
			if verseItems != 1 || last.Kind != exercise.KindNTParse || pl(plan).Slot != "capstone" {
				t.Fatalf("%s seed %d: %d verse questions, last is %s", l.ID, seed, verseItems, last.Kind)
			}
			if !focus[f.ParadigmKey()] || !sc.Eligible(f) || b.TargetForm(b.Passage(last.PassageID)) != f {
				t.Errorf("%s seed %d: %s is outside the challenge's scope", l.ID, seed, last.Key)
			}
			picked[last.PassageID], paradigms[f.ParadigmKey()] = true, true
			if !fixed[last.PassageID] {
				outside++
			}
			if a, b2 := planJSON(t, in), planJSON(t, in); a != b2 {
				t.Fatalf("%s seed %d: the same input gave two different sessions", l.ID, seed)
			}
		}
		// Not the old fixed list of three to seven, and the whole scope.
		if len(picked) < 12 || outside == 0 {
			t.Errorf("%s: 60 seeds closed on %d different verses, %d outside the old fixed list", l.ID, len(picked), outside)
		}
		if len(paradigms) < min(len(focus), 2) {
			t.Errorf("%s: the closing verses cover %d of %d paradigms in scope", l.ID, len(paradigms), len(focus))
		}
	}
	if challenges != 6 {
		t.Fatalf("%d challenges, want 6", challenges)
	}
	if l := b.Lesson("s6-challenge").Lesson; l.Title != "The whole indicative" || l.Kind != content.LessonChallenge {
		t.Fatalf("the course challenge: %q, %s", l.Title, l.Kind)
	}
}

func pl(plan []exercise.Planned) exercise.Planned { return plan[len(plan)-1] }

// Review: verse questions are drawn from the pools inside what the learner
// has unlocked and the filter they chose, never the same verse twice. They
// ask about the form (ADR 0015) or, for the contextual target, its meaning
// in a verse with a reading; the retry of a missed verse question comes from
// the pool of what was missed.
func TestReviewDrawsVersesFromThePoolOfItsTarget(t *testing.T) {
	sc := scopeAt(t, "s5-mp-4")
	due := []string{exercise.TargetContextVoice, "tense:impf", "voice:mp", "pn:3sg", "cell:perf.mp.3sg", "lex:grapho"}
	for _, filter := range []exercise.Filter{{}, {Tense: "perf"}, {LexemeID: "poieo"}, {Tense: "aor"}} {
		verseQuestions, contextual := 0, 0
		for seed := int64(1); seed <= 25; seed++ {
			plan, err := eng.Plan(exercise.PlanInput{Scope: sc, Seed: seed, Due: due, Filter: filter})
			if err != nil {
				t.Fatal(err)
			}
			seen := map[string]bool{}
			for _, pl := range plan {
				it := pl.Item
				f := b.Form(it.FormID)
				if f != nil && ((filter.Tense != "" && f.Features.Tense != filter.Tense) || (filter.LexemeID != "" && f.LexemeID != filter.LexemeID) || !sc.Eligible(f)) {
					t.Errorf("filter %+v: %s is outside it", filter, it.Key)
				}
				ps := b.Passage(it.PassageID)
				if ps == nil {
					continue
				}
				verseQuestions++
				// What a form means in its verse is asked only for the
				// contextual target, on a verse with a reading.
				if strings.HasPrefix(it.Key, "nt:use:") && (ps.Reading == nil || it.Evidence[0].Target != exercise.TargetContextVoice) {
					t.Errorf("a review planned the verse question %s", it.Key)
				}
				if strings.HasPrefix(it.Key, "nt:use:") {
					contextual++
				}
				for _, vref := range ps.Verses {
					if seen[vref] {
						t.Errorf("%s twice in one review", vref)
					}
					seen[vref] = true
				}
			}
		}
		// Every review reads verses. A reading exists for the perfect and
		// for ποιέω, none for the aorist.
		if verseQuestions < 25 || (filter.Tense == "aor") != (contextual == 0) {
			t.Errorf("filter %+v: %d verse questions in 25 reviews, %d contextual", filter, verseQuestions, contextual)
		}
	}
	// Before anything middle/passive is unlocked the contextual target has no verse, and gets none.
	early, err := eng.Plan(exercise.PlanInput{Scope: scopeAt(t, "s1-act-9"), Seed: 2, Due: due})
	if err != nil {
		t.Fatal(err)
	}
	for _, pl := range early {
		if strings.HasPrefix(pl.Item.Key, "nt:use:") {
			t.Errorf("a review before the middle/passive asks %s", pl.Item.Key)
		}
	}
	// The retry of a missed verse question comes from the pool of what was
	// missed: the same tense for a missed tense, the same verb for a missed
	// verb, and never a verse already in the session.
	full := scopeAt(t, "s6-challenge")
	ps := b.Passage("cap-s4-act-2")
	missed, ok := eng.Generate(exercise.Request{Kind: exercise.KindNTParse, PassageID: ps.ID, TokenID: ps.TargetTokenIDs[0]}, full, newRng(1))
	if !ok {
		t.Fatal("no item")
	}
	mf := b.Form(missed.FormID)
	for target, same := range map[string]func(f *content.Form) bool{
		exercise.TargetTense(mf.Features.Tense): func(f *content.Form) bool { return f.Features.Tense == mf.Features.Tense },
		exercise.TargetLex(mf.LexemeID):         func(f *content.Form) bool { return f.LexemeID == mf.LexemeID },
		exercise.TargetPN(mf.Features.PN()):     func(f *content.Form) bool { return f.Features.PN() == mf.Features.PN() },
	} {
		for seed := int64(1); seed <= 10; seed++ {
			rem, ok := eng.Remedial(missed, []string{target}, full, nil, exercise.Filter{}, seed, []string{missed.Key}, nil)
			if !ok {
				continue // a pool of one verse has no other verse to offer
			}
			if rp := b.Passage(rem.PassageID); rp == nil || rp.SharesVerse(ps) || !same(b.Form(rem.FormID)) {
				t.Errorf("retry for %s: %s", target, rem.Key)
			}
		}
	}
}

// How often a reading session asks what a shared form means in its verse is
// what it was with the fixed passages, lesson by lesson, and it is set by the
// lesson's scope, not by the size of the pools (measured 2026-12-10, before
// the pools, over 600 sessions a lesson).
func TestContextualQuestionsKeepTheirFrequency(t *testing.T) {
	load(t)
	// (The reading lesson of the future middle had 0.65 a session while its
	// focus reached into the present middle/passive. That entry was not
	// among the lesson's stated objectives and was removed by ADR 0013, so
	// the lesson has no shared middle/passive form left to ask about.)
	before := map[string]float64{"s1-mp-3": 1.51, "s2-mp-3": 1.85, "s5-mp-4": 1.64, "s6-mp-4": 1.09}
	const sessions = 250
	total, was := 0.0, 0.0
	for _, ref := range b.Lessons() {
		l := ref.Lesson
		if l.Kind != content.LessonCapstone {
			continue
		}
		sc := scopeOf(ref)
		n, most := 0, 0
		for seed := int64(1); seed <= sessions; seed++ {
			plan, err := eng.Plan(exercise.PlanInput{Lesson: ref, Scope: sc, Seed: seed, Attempt: int(seed) % 3})
			if err != nil {
				t.Fatal(err)
			}
			k := 0
			for _, pl := range plan {
				if strings.HasPrefix(pl.Item.Key, "nt:use:") {
					k++
					if pl.Item.Kind != exercise.KindGrammar || b.Passage(pl.Item.PassageID).Reading == nil {
						t.Fatalf("%s: %s", l.ID, pl.Item.Key)
					}
				}
			}
			if len(plan) != l.Practice.Items {
				t.Fatalf("%s: %d questions, %d planned: a contextual question must take a place, not add one", l.ID, len(plan), l.Practice.Items)
			}
			n += k
			most = max(most, k)
		}
		mean := float64(n) / sessions
		total += mean
		was += before[l.ID]
		if math.Abs(mean-before[l.ID]) > 0.45 || most > 2 {
			t.Errorf("%s: %.2f contextual questions a session (at most %d), was %.2f", l.ID, mean, most, before[l.ID])
		}
	}
	if math.Abs(total-was)/was > 0.08 {
		t.Errorf("over the fourteen reading lessons: %.2f contextual questions, was %.2f", total, was)
	}
}

func TestPassageOfKey(t *testing.T) {
	for key, want := range map[string]string{
		"nt_parse:cap-s2-mp-4:n44027018008":                                "cap-s2-mp-4",
		"nt:use:cap-s2-mp-5:n45001009023":                                  "cap-s2-mp-5",
		"nt:grammar:pn:poieo.impf.mp.3pl@cap-s2-mp-4:n44027018008":         "cap-s2-mp-4",
		"nt:grammar:tense:eimi.impf.mid.1sg@cap-s2-mp-eimi-1:n46013011002": "cap-s2-mp-eimi-1",
		"parse:lyo.pres.act.1sg":                                           "",
		"grammar:pn:lyo.pres.act.1sg":                                      "",
		"conjugate:lyo.pres.act.1sg":                                       "",
		"nt:":                                                              "",
	} {
		if got := exercise.PassageOfKey(key); got != want {
			t.Errorf("PassageOfKey(%q) = %q, want %q", key, got, want)
		}
	}
	// Every verse question the planner makes carries its passage in its key.
	load(t)
	ref := b.Lesson("s6-mp-4")
	plan, err := eng.Plan(exercise.PlanInput{Lesson: ref, Scope: scopeOf(ref), Seed: 1})
	if err != nil {
		t.Fatal(err)
	}
	for _, pl := range plan {
		if exercise.PassageOfKey(pl.Item.Key) != pl.Item.PassageID || pl.Item.PassageID == "" {
			t.Errorf("%s: passage %q", pl.Item.Key, pl.Item.PassageID)
		}
	}
}
