package validate

import (
	"strings"
	"testing"

	"github.com/leo-aa88/koinedidasko/internal/content"
)

// What the validator demands of participles and of the section that teaches
// them (ADR 0019).
func TestParticiplesAreChecked(t *testing.T) {
	b := loadBundle(t)
	rep := Run(b, testOptions)
	for _, kind := range []string{"participles", "article"} {
		if errs, _ := problems(rep, kind); len(errs) != 0 {
			t.Errorf("%s errors: %v", kind, errs)
		}
	}
	if rep.Stats["forms.participles"] == 0 {
		t.Error("no participle was checked")
	}
	refused := func(name, kind string, mutate func(b *content.Bundle), fragment string) {
		t.Helper()
		b := loadBundle(t)
		mutate(b)
		errs, _ := problems(Run(b, testOptions), kind)
		for _, e := range errs {
			if strings.Contains(e, fragment) {
				return
			}
		}
		t.Errorf("%s: no %s error containing %q; got %v", name, kind, fragment, errs)
	}
	// Only a section on participles may be taught before its ten verbs and its
	// challenge are written.
	refused("a tense of the indicative without its challenge", "curriculum", func(b *content.Bundle) {
		s := &b.Sections[5]
		s.Subsections = s.Subsections[:len(s.Subsections)-1]
	}, "no cumulative challenge")
	refused("a tense of the indicative without its ten verbs", "sections", func(b *content.Bundle) {
		b.Sections[5].IntroLexemeIDs = b.Sections[5].IntroLexemeIDs[:9]
	}, "want exactly 10")
	refused("a spelling whose other cell is not declared", "participles", func(b *content.Bundle) {
		b.Form("echo.ptcp.pres.act.m.gen.sg").AlsoCells = nil
	}, "which the form does not say")
	refused("a cell that is none", "participles", func(b *content.Bundle) {
		b.Form("echo.ptcp.pres.act.m.gen.sg").AlsoCells = []string{"n.gen.sg", "m.voc.sg"}
	}, "is not another cell")
	refused("an article typed by hand", "article", func(b *content.Bundle) {
		b.Articles[0].Count++
	}, "does not match the corpus extract")
}
