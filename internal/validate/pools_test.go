package validate

import (
	"strings"
	"testing"

	"github.com/leo-aa88/koinedidasko/internal/content"
)

// The passage pools against the pinned text (ADR 0012): what a pool may hold
// is recounted from the corpus, every highlighted word is an attested
// indicative token of the form it is recorded as, no pool has more than
// twenty verses, a tense declared complete really is, and every token of a
// course verb that is no studied form is accounted for.
func TestPassagePoolsAgainstThePinnedText(t *testing.T) {
	b := loadBundle(t)
	rep := Run(b, testOptions)
	if errs, _ := problems(rep, "pools"); len(errs) != 0 {
		t.Fatalf("pool errors: %v", errs)
	}
	st := rep.Stats
	if st["pools.tokens.indicative"] != 9378 || st["pools.tokens.unlinked"] != 12 ||
		st["pools.unlinked.corpus"] != 4 || st["pools.unlinked.excluded"] != 7 || st["pools.unlinked.variant"] != 1 {
		t.Fatalf("tokens: %d indicative, %d unlinked (%d corpus, %d excluded, %d variant)", st["pools.tokens.indicative"], st["pools.tokens.unlinked"],
			st["pools.unlinked.corpus"], st["pools.unlinked.excluded"], st["pools.unlinked.variant"])
	}
	if st["pools.passages"] != len(b.PooledPassages()) || st["pools"] != len(b.PoolKeys()) {
		t.Fatalf("pools %d, passages %d", st["pools"], st["pools.passages"])
	}
	// A tense declared complete has every place filled; the others report
	// how far they are and fail nothing.
	if len(b.Pools.Complete) == 0 {
		t.Fatal("no tense is declared complete")
	}
	for _, tense := range b.Pools.Complete {
		if st["pools."+tense+".want"] == 0 || st["pools."+tense+".have"] != st["pools."+tense+".want"] {
			t.Errorf("%s is declared complete with %d of %d places", tense, st["pools."+tense+".have"], st["pools."+tense+".want"])
		}
	}
	el, err := Eligible(b, testOptions.CorpusDir)
	if err != nil {
		t.Fatal(err)
	}
	complete := map[string]bool{}
	for _, tense := range b.Pools.Complete {
		complete[tense] = true
	}
	for _, k := range b.PoolKeys() {
		verses := map[string]bool{}
		for _, ps := range b.Pool(k) {
			tok := ps.Token(ps.TargetTokenIDs[0])
			if el.Form[tok.ID] != b.TargetForm(ps) {
				t.Errorf("%s: the highlighted %s is not the attested token of %s", ps.ID, tok.Surface, k)
			}
			verses[ps.Verses[0]] = true
			if el.Verses[k][ps.Verses[0]] == nil {
				t.Errorf("%s: %s is not an eligible verse of %s", ps.ID, ps.Verses[0], k)
			}
		}
		// Eligible verses, less those the policy leaves out with a reason
		// (εἰμί with a participle, for one).
		eligible := len(el.Verses[k])
		for _, x := range b.Pools.Exclusions {
			if x.Pool == k {
				eligible--
			}
		}
		switch {
		case len(verses) > content.MaxPool:
			t.Errorf("%s holds %d verses", k, len(verses))
		case complete[strings.Split(k, "|")[1]] && len(verses) != min(eligible, content.MaxPool):
			t.Errorf("%s holds %d verses of %d eligible; want %d", k, len(verses), eligible, min(eligible, content.MaxPool))
		}
	}
	// A pool with fewer than twenty eligible verses holds them all: the
	// pluperfect of οἶδα has more than twenty, of μένω exactly one.
	if n := len(b.Pool("oida|plup|act")); n != 20 {
		t.Errorf("οἶδα, pluperfect: %d verses, want 20 of the %d the text has", n, len(el.Verses["oida|plup|act"]))
	}
	if n, e := len(b.Pool("meno|plup|act")), len(el.Verses["meno|plup|act"]); n != 1 || e != 1 {
		t.Errorf("μένω, pluperfect: %d verses in the pool, %d in the text", n, e)
	}

	run := func(mutate func(b *content.Bundle)) []string {
		b := loadBundle(t)
		mutate(b)
		errs, _ := problems(Run(b, testOptions), "pools")
		return errs
	}
	refused := func(name string, mutate func(b *content.Bundle), fragment string) {
		t.Helper()
		errs := run(mutate)
		for _, e := range errs {
			if strings.Contains(e, fragment) {
				return
			}
		}
		t.Errorf("%s: no pool error containing %q; got %d errors, first %v", name, fragment, len(errs), first(errs))
	}
	// Declaring a tense complete is a claim the validator checks.
	// (A pool of a complete tense is made one verse short by putting two of
	// its passages on the same verse.)
	refused("a complete tense with a place empty", func(b *content.Bundle) {
		pool := b.Pool("oida|plup|act")
		pool[0].Verses[0] = pool[1].Verses[0]
	}, "has 19 of 20 verses")
	// A token that is no studied form cannot drop out unnoticed, and a
	// classification that no longer matches the text is stale.
	refused("an unclassified token", func(b *content.Bundle) { b.Pools.Unlinked = b.Pools.Unlinked[1:] }, "is not classified in pools/policy.json")
	refused("a classification without a note", func(b *content.Bundle) { b.Pools.Unlinked[0].Note = "" }, "needs a note")
	refused("a stale classification", func(b *content.Bundle) {
		b.Pools.Unlinked = append(b.Pools.Unlinked, content.UnlinkedToken{Token: "n40001001001", Ref: "MAT 1:1", Surface: "Βίβλος", Lexeme: "lego", Class: content.UnlinkedVariant, Note: "not a token of any course verb"})
	}, "is classified as unlinked but")
	// An exclusion needs a reason and a verse that is really eligible, and
	// an excluded verse may not be in its pool.
	refused("an exclusion without a reason", func(b *content.Bundle) {
		b.Pools.Exclusions = append(b.Pools.Exclusions, content.PoolExclusion{Pool: "oida|plup|act", Verse: "JHN 2:9"})
	}, "without a reason")
	refused("an exclusion of a verse the pool cannot have", func(b *content.Bundle) {
		b.Pools.Exclusions = append(b.Pools.Exclusions, content.PoolExclusion{Pool: "oida|plup|act", Verse: "MAT 1:1", Reason: "no form of οἶδα stands in this verse"})
	}, "not an eligible verse")
	refused("an excluded verse that is in the pool", func(b *content.Bundle) {
		b.Pools.Exclusions = append(b.Pools.Exclusions, content.PoolExclusion{Pool: "meno|plup|act", Verse: "1JN 2:19", Reason: "left out for the purpose of this test"})
	}, "is excluded from pool")
	// The highlighted word must be the attested token the passage says it is.
	refused("a highlighted word that is another form", func(b *content.Bundle) {
		ps := b.Pool("meno|plup|act")[0]
		ps.Token(ps.TargetTokenIDs[0]).ID = "n40001001001"
		ps.TargetTokenIDs[0] = "n40001001001"
	}, "is not an attested indicative token or participle")
}

func first(s []string) string {
	if len(s) == 0 {
		return ""
	}
	return s[0]
}
