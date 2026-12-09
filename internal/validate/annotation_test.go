package validate

import (
	"strings"
	"testing"

	contentfs "github.com/leo-aa88/koinedidasko/content"
	"github.com/leo-aa88/koinedidasko/internal/content"
)

var testOptions = Options{CorpusDir: "../../content/corpus", LockPath: "../../content/sources.lock.json", Quick: true}

func loadBundle(t *testing.T) *content.Bundle {
	t.Helper()
	b, err := content.Load(contentfs.Bundle())
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func problems(rep *Report, code string) (errs, warns []string) {
	for _, p := range rep.Errors {
		if p.Code == code {
			errs = append(errs, p.Subject+": "+p.Message)
		}
	}
	for _, p := range rep.Warnings {
		if p.Code == code {
			warns = append(warns, p.Subject+": "+p.Message)
		}
	}
	return errs, warns
}

// Attestation and annotation are separate questions. Every attested form's
// token count is recounted from the corpus extract whatever voice the corpus
// gives it; the corpus's voice tag agrees with the course for every form but
// two, and those two are declared, with reasons, and reported.
func TestAttestationIsCheckedApartFromAnnotation(t *testing.T) {
	rep := Run(loadBundle(t), testOptions)
	if errs, _ := problems(rep, "attestation"); len(errs) != 0 {
		t.Fatalf("attestation errors: %v", errs)
	}
	errs, warns := problems(rep, "annotation")
	if len(errs) != 0 {
		t.Fatalf("annotation errors: %v", errs)
	}
	if len(warns) != 2 || !strings.HasPrefix(warns[0], "eimi.impf.act.2sg: ἦσθα is attested (2×) and tagged middle") ||
		!strings.HasPrefix(warns[1], "exerchomai.impf.mp.3pl: ἐξήρχοντο is attested (1×) and tagged active") {
		t.Fatalf("declared disagreements with the corpus's tags: %v", warns)
	}
	if rep.Stats["annotation.overrides"] != 2 || rep.Stats["annotation.attestedForms"] < 900 || rep.Stats["annotation.agree"] != rep.Stats["annotation.attestedForms"]-2 {
		t.Fatalf("stats: %v", rep.Stats)
	}
	if !rep.Valid {
		t.Fatalf("the committed bundle is not valid: %v", rep.Errors)
	}
}

// The rules behind that: a disagreement must be declared; a declaration must
// be needed and must match the corpus; and a form the text has is never
// passed off as unattested.
func TestAnnotationOverridesAreNarrowAndChecked(t *testing.T) {
	find := func(b *content.Bundle, id string) *content.Form {
		f := b.Form(id)
		if f == nil {
			t.Fatalf("no form %s", id)
		}
		return f
	}
	expect := func(name string, mutate func(b *content.Bundle), code, fragment string) {
		t.Helper()
		b := loadBundle(t)
		mutate(b)
		rep := Run(b, testOptions)
		errs, _ := problems(rep, code)
		for _, e := range errs {
			if strings.Contains(e, fragment) {
				return
			}
		}
		t.Errorf("%s: no %s error containing %q; got %v", name, code, fragment, errs)
	}
	// ἦσθα's two tokens are tagged middle: without the override that is an error, not silence.
	expect("override removed", func(b *content.Bundle) { find(b, "eimi.impf.act.2sg").Provenance.Overrides = nil },
		"annotation", "eimi.impf.act.2sg: the corpus tags 2 token(s) of this form as middle and the course teaches it as active")
	// Classifying ἤμην as active again would contradict all fifteen tokens.
	expect("ἤμην made active", func(b *content.Bundle) { find(b, "eimi.impf.mid.1sg").Features.Voice = content.VoiceActive },
		"annotation", "the corpus tags 15 token(s) of this form as middle and the course teaches it as active")
	// Calling ἤμην middle/passive is not a disagreement the validator can see from the tag alone,
	// so the mixed-paradigm rule is checked where it is made, in the build; here: an override
	// where corpus and course already agree is refused.
	expect("needless override", func(b *content.Bundle) {
		f := find(b, "eimi.impf.act.3sg")
		f.Provenance.Overrides = []content.AnnotationOverride{{Spelling: f.Surface, CorpusVoice: content.VoiceActive, Count: 314, Reason: "none"}}
	}, "annotation", "is not one: the corpus tag active agrees with the course")
	// An override for tokens the corpus does not have.
	expect("stale override", func(b *content.Bundle) {
		f := find(b, "eimi.impf.act.3sg")
		f.Provenance.Overrides = []content.AnnotationOverride{{Spelling: f.Surface, CorpusVoice: content.VoiceMiddle, Count: 3, Reason: "none"}}
	}, "annotation", "an override declares 3 token(s) the corpus does not have under that tag")
	// An override without a reason.
	expect("no reason", func(b *content.Bundle) { find(b, "eimi.impf.act.2sg").Provenance.Overrides[0].Reason = "" },
		"annotation", "needs a reason and a token count")
	// Attestation: a form the text has cannot be recorded as unattested, and a count cannot drift.
	expect("attested form hidden", func(b *content.Bundle) { find(b, "eimi.impf.mid.1pl").Provenance.Kind = "paradigm" },
		"attestation", "ἤμεθα occurs 5× in the New Testament but is recorded as unattested")
	expect("count drift", func(b *content.Bundle) { find(b, "eimi.impf.act.3sg").Provenance.Count = 300 },
		"attestation", "records 300 tokens; the corpus has 314")
	expect("invented attestation", func(b *content.Bundle) {
		f := find(b, "eimi.fut.mid.1sg")
		f.Surface, f.Citation = "ἔσομεν", "ἔσομεν"
	}, "attestation", "is recorded as attested but the corpus has no token")
}
