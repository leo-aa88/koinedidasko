package validate

import (
	"slices"
	"strings"

	"github.com/leo-aa88/koinedidasko/internal/content"
	"github.com/leo-aa88/koinedidasko/internal/exercise"
)

// models checks the paradigm shown as a table with an explanation (ADR
// 0014). The table is built from the forms of the model paradigm that the
// lesson has taught, so the model must be a paradigm of the bundle and must
// have, at the lesson that explains the concept, the forms the table is
// for: the three singular persons for the first half of a pattern, all six
// for its second half and for a contract verb, something for an irregular
// paradigm. Both halves of a pattern show the same verb. A pattern
// explained without a model would be a step without its table.
func (v *validator) models() {
	b := v.b
	paradigms := map[string][]*content.Form{}
	for _, lx := range b.Lexemes {
		for _, f := range b.FormsOf(lx.ID) {
			paradigms[f.ParadigmID] = append(paradigms[f.ParadigmID], f)
		}
	}
	shown := map[string]string{} // pattern -> model of the half already seen
	tables := 0
	for _, ref := range b.Lessons() {
		lex, con := b.TaughtThrough(ref.Index)
		at := exercise.Scope{Lexemes: lex, Concepts: con}
		for _, st := range ref.Lesson.Steps {
			if st.Kind != content.StepExplain || st.ConceptID == "" {
				continue
			}
			c := b.Concept(st.ConceptID)
			if c == nil {
				continue // reported by curriculum()
			}
			if c.ModelParadigmID == "" {
				if c.Type == "pattern" {
					v.err("models", ref.Lesson.ID, "%s is explained without a model paradigm", c.ID)
				}
				continue
			}
			forms := paradigms[c.ModelParadigmID]
			if len(forms) == 0 {
				v.err("models", ref.Lesson.ID, "%s: model paradigm %s is not in the bundle", c.ID, c.ModelParadigmID)
				continue
			}
			tables++
			if strings.HasPrefix(c.ID, "pat:"+content.PtcpPrefix) {
				// A participle pattern shows the one verb that has all its
				// forms; those of this concept must be taught here.
				here := 0
				for _, f := range forms {
					if slices.Contains(f.ConceptIDs, c.ID) && at.Eligible(f) {
						here++
					}
				}
				if here == 0 || len(forms) != len(content.NominalCells) {
					v.err("models", ref.Lesson.ID, "%s: %s has %d forms, %d of them taught by this concept; want the whole paradigm", c.ID, c.ModelParadigmID, len(forms), here)
				}
				continue
			}
			singular, all := map[int]bool{}, map[string]bool{}
			for _, f := range forms {
				if !at.Eligible(f) {
					continue
				}
				all[f.Features.PN()] = true
				if f.Features.Number == "singular" {
					singular[f.Features.Person] = true
				}
			}
			switch {
			case c.Type == "pattern" && strings.HasSuffix(c.ID, ":sg"):
				if len(singular) != 3 {
					v.err("models", ref.Lesson.ID, "%s: %s has %d of its 3 singular persons taught here", c.ID, c.ModelParadigmID, len(singular))
				}
			case c.Type == "pattern" || strings.HasPrefix(c.ID, "rule:"):
				if len(all) != 6 {
					v.err("models", ref.Lesson.ID, "%s: %s has %d of its 6 persons taught here", c.ID, c.ModelParadigmID, len(all))
				}
			case len(all) == 0:
				v.err("models", ref.Lesson.ID, "%s: no form of %s is taught here", c.ID, c.ModelParadigmID)
			}
			if c.Type == "pattern" {
				pattern := strings.TrimSuffix(strings.TrimSuffix(c.ID, ":sg"), ":pl")
				if other, ok := shown[pattern]; ok && other != c.ModelParadigmID {
					v.err("models", ref.Lesson.ID, "%s shows %s but the other half of the pattern shows %s", c.ID, c.ModelParadigmID, other)
				}
				shown[pattern] = c.ModelParadigmID
			}
		}
	}
	v.rep.Stats["formationTables"] = tables
}
