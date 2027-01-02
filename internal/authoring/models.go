package authoring

import (
	"sort"
	"strings"

	"github.com/leo-aa88/koinedidasko/internal/content"
)

// contractRules are the rules whose lessons show a contract verb's paradigm:
// no new endings, but every ending looks different once it has contracted.
var contractRules = map[string]bool{"rule:contract-e": true, "rule:contract-a": true, "rule:contract-o": true}

// assignModels chooses, for every concept that introduces a set of forms,
// the paradigm its lesson shows as a table (ADR 0014): one verb for the
// singular and the plural step of a pattern, the paradigm itself for an
// irregular one, a contract verb's paradigm for a contraction rule (its
// present where the course has one). It only chooses among forms the bundle
// already has, proved from their pieces and checked against the text; and
// only among forms taught by the lesson that teaches the concept, so a table
// never shows a learner what is still ahead.
func (b *builder) assignModels() {
	type knowledge struct{ lex, con map[string]bool }
	copyOf := func(m map[string]bool) map[string]bool {
		out := make(map[string]bool, len(m))
		for k := range m {
			out[k] = true
		}
		return out
	}
	lex, con := map[string]bool{}, map[string]bool{}
	taughtAt := map[string]knowledge{}   // concept -> what is known through its lesson
	lessonVerbs := map[string][]string{} // concept -> verbs of its lesson's worked examples
	for _, s := range b.sections {
		for _, sub := range s.Subsections {
			for _, l := range sub.Lessons {
				for _, id := range l.IntroLexemeIDs {
					lex[id] = true
				}
				for _, id := range l.TeachesConceptIDs {
					con[id] = true
				}
				k := knowledge{copyOf(lex), copyOf(con)}
				var verbs []string
				for _, st := range l.Steps {
					if st.Kind == content.StepWorked {
						verbs = append(verbs, strings.SplitN(st.FormID, ".", 2)[0])
					}
				}
				verbs = append(verbs, l.IntroLexemeIDs...)
				for _, id := range l.TeachesConceptIDs {
					taughtAt[id], lessonVerbs[id] = k, verbs
				}
			}
		}
	}
	eligible := func(f *content.Form, k knowledge) bool {
		if !k.lex[f.LexemeID] {
			return false
		}
		for _, c := range f.ConceptIDs {
			if !k.con[c] {
				return false
			}
		}
		return true
	}
	byParadigm := map[string][]*content.Form{}
	carries := map[string][]string{} // concept -> paradigms with a form that carries it, in bundle order
	seen := map[string]bool{}
	for i := range b.forms {
		f := &b.forms[i]
		byParadigm[f.ParadigmID] = append(byParadigm[f.ParadigmID], f)
		for _, c := range append(append([]string{}, f.ConceptIDs...), f.VoiceConceptID) {
			if c != "" && !seen[c+"\x00"+f.ParadigmID] {
				seen[c+"\x00"+f.ParadigmID] = true
				carries[c] = append(carries[c], f.ParadigmID)
			}
		}
	}
	// complete reports whether a paradigm has all three persons of the given
	// numbers among the forms taught at k.
	complete := func(paradigm string, k knowledge, numbers ...string) bool {
		have := map[string]bool{}
		for _, f := range byParadigm[paradigm] {
			if eligible(f, k) {
				have[f.Features.PN()] = true
			}
		}
		for _, n := range numbers {
			for _, p := range []string{"1", "2", "3"} {
				if !have[p+n] {
					return false
				}
			}
		}
		return true
	}
	order := map[string]int{}
	for i, le := range b.lexicon {
		order[le.ID] = i
	}
	// choose prefers the verb of the concept's own examples, then a verb of
	// the lesson's worked examples, then the present active, then the verb
	// met first.
	choose := func(cands []string, examples []string, verbs []string) string {
		rank := func(p string) [4]int {
			f := byParadigm[p][0]
			r := [4]int{2, 1, 1, order[f.LexemeID]}
			for _, v := range verbs {
				if v == f.LexemeID {
					r[0] = 1
				}
			}
			for _, e := range examples {
				if strings.SplitN(e, ".", 2)[0] == f.LexemeID {
					r[0] = 0
				}
			}
			if f.Features.Tense == content.TensePresent {
				r[1] = 0
			}
			if f.Features.Voice == content.VoiceActive {
				r[2] = 0
			}
			return r
		}
		sort.SliceStable(cands, func(i, j int) bool {
			a, c := rank(cands[i]), rank(cands[j])
			for x := range a {
				if a[x] != c[x] {
					return a[x] < c[x]
				}
			}
			return false
		})
		if len(cands) == 0 {
			return ""
		}
		return cands[0]
	}
	idx := map[string]int{}
	for i := range b.concepts {
		idx[b.concepts[i].ID] = i
	}
	for i := range b.concepts {
		c := &b.concepts[i]
		k, taught := taughtAt[c.ID]
		if !taught {
			continue
		}
		if _, g, ok := patternGroup(c.ID); ok {
			// A participle pattern shows its one complete paradigm, the model
			// verb's, as far as the lesson has taught it.
			for _, p := range carries[c.ID] {
				have := map[string]bool{}
				for _, f := range byParadigm[p] {
					if eligible(f, k) {
						have[f.Features.Cell()] = true
					}
				}
				if len(byParadigm[p]) != len(content.NominalCells) {
					continue
				}
				whole := true
				for _, cell := range g.Cells {
					whole = whole && have[cell]
				}
				if whole {
					c.ModelParadigmID = p
				}
			}
			if c.ModelParadigmID == "" {
				b.errf("concept %s: the model verb's forms are not taught by the lesson that teaches it, so its table cannot be shown", c.ID)
			}
			continue
		}
		switch {
		case c.Type == "pattern" && strings.HasSuffix(c.ID, ":sg"):
			// One verb for both halves: its singular taught by the singular
			// step's lesson, all six persons by the plural step's.
			pl, ok := idx[strings.TrimSuffix(c.ID, ":sg")+":pl"]
			kpl, taughtPl := taughtAt[strings.TrimSuffix(c.ID, ":sg")+":pl"]
			if !ok || !taughtPl {
				b.errf("concept %s: its plural half is never taught", c.ID)
				continue
			}
			var cands []string
			for _, p := range carries[c.ID] {
				if complete(p, k, "sg") && complete(p, kpl, "sg", "pl") {
					cands = append(cands, p)
				}
			}
			plc := &b.concepts[pl]
			m := choose(cands, append(append([]string{}, c.ExampleFormIDs...), plc.ExampleFormIDs...), append(append([]string{}, lessonVerbs[c.ID]...), lessonVerbs[plc.ID]...))
			if m == "" {
				b.errf("concept %s: no verb has this whole paradigm taught by the lessons that teach it, so its table cannot be shown", c.ID)
				continue
			}
			c.ModelParadigmID, plc.ModelParadigmID = m, m
		case strings.HasPrefix(c.ID, "irr:"):
			// The irregular paradigm itself; its table shows the forms taught so far.
			for _, p := range carries[c.ID] {
				for _, f := range byParadigm[p] {
					if eligible(f, k) && c.ModelParadigmID == "" {
						c.ModelParadigmID = p
					}
				}
			}
			if c.ModelParadigmID == "" {
				b.errf("concept %s: none of its forms is taught by the lesson that teaches it", c.ID)
			}
		case contractRules[c.ID]:
			var cands []string
			for _, p := range carries[c.ID] {
				if complete(p, k, "sg", "pl") {
					cands = append(cands, p)
				}
			}
			if c.ModelParadigmID = choose(cands, c.ExampleFormIDs, lessonVerbs[c.ID]); c.ModelParadigmID == "" {
				b.errf("concept %s: no contract verb has a whole paradigm taught by its lesson", c.ID)
			}
		}
	}
}
