package validate

import (
	"strings"
	"testing"

	"github.com/leo-aa88/koinedidasko/internal/content"
)

// A contextual reading is the course's own, reasoned interpretation of one
// verse. The validator checks it for what it is. It does not require it to
// agree with the corpus tag, and it never accepts the tag in its place
// (ADR 0011).
func TestContextReadingsAreEditorialJudgements(t *testing.T) {
	rep := Run(loadBundle(t), testOptions)
	errs, warns := problems(rep, "reading")
	if len(errs) != 0 {
		t.Fatalf("reading errors: %v", errs)
	}
	// Sixteen verses have a reading today; none is recorded as open to both
	// (disputed verses wait for the reviewer), and as it happens none
	// differs from the corpus tag, so nothing is reported.
	if rep.Stats["readings"] != 16 || rep.Stats["readings.open"] != 0 || rep.Stats["readings.differ"] != 0 || len(warns) != 0 {
		t.Fatalf("readings: %d, open %d, differing %d, warnings %v", rep.Stats["readings"], rep.Stats["readings.open"], rep.Stats["readings.differ"], warns)
	}

	passage := func(b *content.Bundle, id string) *content.Passage {
		p := b.Passage(id)
		if p == nil {
			t.Fatalf("no passage %s", id)
		}
		return p
	}
	run := func(mutate func(b *content.Bundle)) (errs, warns []string) {
		b := loadBundle(t)
		mutate(b)
		return problems(Run(b, testOptions), "reading")
	}
	refused := func(name string, mutate func(b *content.Bundle), fragment string) {
		t.Helper()
		errs, _ := run(mutate)
		for _, e := range errs {
			if strings.Contains(e, fragment) {
				return
			}
		}
		t.Errorf("%s: no reading error containing %q; got %v", name, fragment, errs)
	}
	reason := "The subject does the action and the verb has an object."
	// The tag is not a reason: a reading must say why.
	refused("no reason", func(b *content.Bundle) { passage(b, "cap-s5-mp-1").Reading.Reason = "" }, "without its reason")
	refused("a word is not a reason", func(b *content.Bundle) { passage(b, "cap-s5-mp-1").Reading.Reason = "passive" }, "without its reason")
	// Only a shared form with two readings has anything to decide.
	refused("an active form", func(b *content.Bundle) {
		passage(b, "cap-s1-act-1").Reading = &content.ContextReading{Voice: content.ReadingPassive, Reason: reason, CorpusVoice: content.VoiceActive}
	}, "only for a shared middle/passive form")
	refused("middle in form, active in meaning", func(b *content.Bundle) {
		passage(b, "intro-erchomai").Reading = &content.ContextReading{Voice: content.ReadingMiddle, Reason: reason, CorpusVoice: content.VoiceMiddle}
	}, "only for a shared middle/passive form")
	refused("unknown reading", func(b *content.Bundle) { passage(b, "cap-s5-mp-1").Reading.Voice = "mp" }, "unknown reading")
	// The corpus tag is recorded beside the reading and must be the corpus's.
	refused("tag misrecorded", func(b *content.Bundle) { passage(b, "cap-s5-mp-1").Reading.CorpusVoice = content.VoiceMiddle }, "the corpus has passive")

	// The reading and the tag are independent. A reasoned reading that
	// departs from the tag is allowed, and reported so that a reviewer sees it.
	errs, warns = run(func(b *content.Bundle) {
		passage(b, "cap-s5-mp-4").Reading = &content.ContextReading{Voice: content.ReadingMiddle, Reason: "Read here as “has risen”: Christ is the one who rises.", CorpusVoice: content.VoicePassive}
	})
	if len(errs) != 0 || len(warns) != 1 || !strings.Contains(warns[0], "the course reads ἐγήγερται") || !strings.Contains(warns[0], "the corpus tags the token passive") {
		t.Errorf("a reading that departs from the corpus tag: errors %v, warnings %v", errs, warns)
	}
	// So is a verse recorded as open to both, on which nothing is graded.
	errs, warns = run(func(b *content.Bundle) {
		passage(b, "cap-s5-mp-4").Reading = &content.ContextReading{Voice: content.ReadingEither, Reason: "Both “has been raised” and “has risen” are defended.", CorpusVoice: content.VoicePassive}
	})
	if len(errs) != 0 || len(warns) != 1 || !strings.Contains(warns[0], "open to both readings") {
		t.Errorf("a verse open to both readings: errors %v, warnings %v", errs, warns)
	}
	// And a verse with a corpus tag and no reading is simply not asked about:
	// that is the state of ἐγήγερται today.
	if p := passage(loadBundle(t), "cap-s5-mp-4"); p.Reading != nil {
		t.Errorf("cap-s5-mp-4 has a reading: %+v", p.Reading)
	}
}
