package validate

import (
	"strings"
	"testing"

	"github.com/leo-aa88/koinedidasko/internal/content"
)

// What the validator demands of participles and of a section being written
// (ADR 0019).
func TestParticiplesAreCheckedAndADraftIsNotReleased(t *testing.T) {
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
	blocked := false
	for _, p := range rep.ReleaseBlockers {
		blocked = blocked || p.Code == "draft" && p.Subject == "s7"
	}
	if !blocked {
		t.Error("a draft section does not block the release")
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
