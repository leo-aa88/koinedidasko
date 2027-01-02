package validate

import (
	"strings"
	"testing"

	"github.com/leo-aa88/koinedidasko/internal/content"
)

// Every explanation of a pattern has a model paradigm whose forms the lesson
// has taught (ADR 0014), and the validator refuses a bundle where one has not.
func TestModelParadigmsAreTaughtWhereTheyAreShown(t *testing.T) {
	b := loadBundle(t)
	rep := Run(b, testOptions)
	if errs, _ := problems(rep, "models"); len(errs) != 0 {
		t.Fatalf("model errors: %v", errs)
	}
	if rep.Stats["formationTables"] != 72 {
		t.Errorf("tables: %d, want 72 (67 of the indicative, 5 of the present active participle)", rep.Stats["formationTables"])
	}

	refused := func(name string, mutate func(b *content.Bundle), fragment string) {
		t.Helper()
		b := loadBundle(t)
		mutate(b)
		errs, _ := problems(Run(b, testOptions), "models")
		for _, e := range errs {
			if strings.Contains(e, fragment) {
				return
			}
		}
		t.Errorf("%s: no models error containing %q; got %v", name, fragment, errs)
	}
	refused("a model the course does not have", func(b *content.Bundle) {
		b.Concept("pat:pres.act:sg").ModelParadigmID = "lyo.pres.opt"
	}, "is not in the bundle")
	refused("a pattern without its table", func(b *content.Bundle) {
		b.Concept("pat:pres.act:pl").ModelParadigmID = ""
	}, "without a model paradigm")
	refused("a model whose forms come later in the course", func(b *content.Bundle) {
		b.Concept("pat:pres.act:sg").ModelParadigmID = b.Concept("pat:aor1.act:sg").ModelParadigmID
	}, "singular persons taught here")
	refused("a different verb for the plural", func(b *content.Bundle) {
		b.Concept("pat:pres.act:pl").ModelParadigmID = "pisteuo.pres.act"
	}, "the other half of the pattern shows")
}
