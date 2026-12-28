package validate

import (
	"strings"
	"testing"

	"github.com/leo-aa88/koinedidasko/internal/content"
)

// The curriculum states the grammatical scope of every lesson (ADR 0013): a
// focus keeps to the section's tense unless another tense is declared as an
// explicit comparison or belongs to the verbs the lesson introduces; a
// section challenge keeps to its tense; only the course challenge is
// cumulative.
func TestFocusDefinitionsKeepToTheirTense(t *testing.T) {
	b := loadBundle(t)
	rep := Run(b, testOptions)
	if errs, _ := problems(rep, "scope"); len(errs) != 0 {
		t.Fatalf("scope errors: %v", errs)
	}
	// The definitions as they stand.
	declared := 0
	for _, ref := range b.Lessons() {
		l := ref.Lesson
		declared += len(l.Practice.CompareParadigms)
		if l.Kind != content.LessonChallenge {
			continue
		}
		for _, k := range l.Practice.FocusParadigms {
			if l.ID != "s6-challenge" && !strings.HasPrefix(k, ref.Section.Tense+".") {
				t.Errorf("%s has %s in its focus", l.ID, k)
			}
		}
	}
	if whole := b.Lesson("s6-challenge").Lesson; len(whole.Practice.FocusParadigms) != 14 || len(whole.Practice.CompareParadigms) != 12 {
		t.Errorf("The whole indicative: focus %v", whole.Practice.FocusParadigms)
	}
	if declared < 30 {
		t.Errorf("only %d comparisons are declared", declared)
	}
	// The reading lesson of the aorist middle compares nothing with the future any more.
	if got := strings.Join(b.Lesson("s4-mid-2").Lesson.Practice.FocusParadigms, " "); got != "aor.mid aor.act" {
		t.Errorf("s4-mid-2 focus: %s", got)
	}

	refused := func(name string, mutate func(b *content.Bundle), fragment string) {
		t.Helper()
		b := loadBundle(t)
		mutate(b)
		errs, _ := problems(Run(b, testOptions), "scope")
		for _, e := range errs {
			if strings.Contains(e, fragment) {
				return
			}
		}
		t.Errorf("%s: no scope error containing %q; got %v", name, fragment, errs)
	}
	practice := func(b *content.Bundle, id string) *content.Practice { return &b.Lesson(id).Lesson.Practice }
	refused("a lesson reaching into another tense unannounced", func(b *content.Bundle) {
		p := practice(b, "s2-act-1")
		p.FocusParadigms = append(p.FocusParadigms, "pres.act")
	}, "s2-act-1: focus reaches into another tense (pres.act)")
	refused("a reading lesson reaching into another tense unannounced", func(b *content.Bundle) {
		p := practice(b, "s4-mid-2")
		p.FocusParadigms = append(p.FocusParadigms, "fut.mid")
	}, "s4-mid-2: focus reaches into another tense (fut.mid)")
	refused("a section challenge made cumulative", func(b *content.Bundle) {
		p := practice(b, "s2-challenge")
		p.FocusParadigms = append(p.FocusParadigms, "pres.act")
		p.CompareParadigms = append(p.CompareParadigms, "pres.act")
	}, "a section challenge keeps to its own tense")
	refused("a comparison with the lesson's own tense", func(b *content.Bundle) {
		p := practice(b, "s2-act-2")
		p.CompareParadigms = append(p.CompareParadigms, "impf.act")
	}, "compares impf.act")
	// What a lesson teaches, its focus names: a taught stem brings no
	// paradigm into the practice by itself (ADR 0017).
	refused("a lesson teaching a stem whose paradigm its focus does not name", func(b *content.Bundle) {
		p := practice(b, "s5-act-6")
		var kept []string
		for _, k := range p.FocusParadigms {
			if k != "aor.mid" {
				kept = append(kept, k)
			}
		}
		p.FocusParadigms = kept
	}, "s5-act-6: teaches stem:tithemi.mid, and none of its 6 forms")
	// A lesson that introduces verbs covers them in the tenses it lists: allowed.
	if l := b.Lesson("s2-act-5").Lesson; len(l.IntroLexemeIDs) == 0 || len(l.Practice.CompareParadigms) != 0 || strings.Join(l.Practice.FocusParadigms, " ") != "pres.act impf.act" {
		t.Errorf("s2-act-5: %v %v %v", l.IntroLexemeIDs, l.Practice.FocusParadigms, l.Practice.CompareParadigms)
	}
}
