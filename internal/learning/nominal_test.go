package learning

import (
	"strings"
	"testing"

	"github.com/leo-aa88/koinedidasko/internal/content"
	"github.com/leo-aa88/koinedidasko/internal/exercise"
)

// The tables of gender, case and number (ADR 0019): every step that
// introduces forms of a participle shows its model with what has been taught
// and nothing more, and the step on agreement shows the article.
func TestEveryParticiplePatternHasItsTable(t *testing.T) {
	b, s := tablesOfTheCourse(t)
	sizes := map[string][2]int{} // concept -> forms shown, forms new
	for _, ref := range b.Lessons() {
		lex, con := b.TaughtThrough(ref.Index)
		at := exercise.Scope{Lexemes: lex, Concepts: con}
		for _, st := range ref.Lesson.Steps {
			if st.Kind != content.StepExplain {
				continue
			}
			tb := s.NominalTable(ref, st.ConceptID)
			pattern := strings.HasPrefix(st.ConceptID, "pat:"+content.PtcpPrefix)
			if (tb != nil) != (pattern || st.ConceptID == content.ConceptAgreement) {
				t.Errorf("%s: %s has a table: %v", ref.Lesson.ID, st.ConceptID, tb != nil)
			}
			if !pattern || tb == nil {
				continue
			}
			shown, fresh := 0, 0
			for _, g := range tb.Groups {
				for _, r := range g.Rows {
					if len(r.Cells) != len(tb.Genders) {
						t.Errorf("%s: %s %s has %d cells for %d genders", st.ConceptID, r.Case, g.Number, len(r.Cells), len(tb.Genders))
					}
					for _, c := range r.Cells {
						if c.Surface == "" {
							continue
						}
						f := b.Form(c.FormID)
						if f == nil || c.Surface != f.Citation || f.Features.Gender != c.Gender || f.Features.Case != r.Case || f.Features.Number != g.Number {
							t.Fatalf("%s: %+v is not the bundle's form", st.ConceptID, c)
						}
						if !at.Eligible(f) {
							t.Errorf("%s: shows %s, which this lesson has not taught", ref.Lesson.ID, f.ID)
						}
						pieces := ""
						for _, p := range c.Pieces {
							pieces += p.Text
						}
						if pieces == "" {
							t.Errorf("%s has no pieces after its stem", f.ID)
						}
						shown++
						if c.New {
							fresh++
						}
					}
				}
			}
			sizes[strings.TrimPrefix(st.ConceptID, "pat:ptcp.pres.act:")] = [2]int{shown, fresh}
		}
	}
	want := map[string][2]int{"m": {1, 1}, "fn": {3, 2}, "pl": {6, 3}, "acc": {12, 6}, "gendat": {24, 12}}
	for k, w := range want {
		if sizes[k] != w {
			t.Errorf("%s: %d forms, %d new; want %v", k, sizes[k][0], sizes[k][1], w)
		}
	}
	if len(sizes) != len(want) {
		t.Errorf("tables: %v", sizes)
	}
}

func TestTheArticleIsShownWithAgreement(t *testing.T) {
	b, s := tablesOfTheCourse(t)
	tb := s.NominalTable(b.Lesson("s7-nom-6"), content.ConceptAgreement)
	if tb == nil || len(tb.Genders) != 3 || len(tb.Groups) != 2 || len(tb.Groups[0].Rows) != 4 {
		t.Fatalf("the article: %+v", tb)
	}
	if c := tb.Groups[0].Rows[2].Cells[0]; c.Surface != "τῷ" || c.New || c.FormID != "" {
		t.Errorf("masculine dative singular: %+v", c)
	}
}

// Every target a session can record has a name a learner understands, never
// its id.
func TestParticipleTargetsAreNamed(t *testing.T) {
	_, s := tablesOfTheCourse(t)
	for id, want := range map[string]string{
		"cell:ptcp.pres.act": "present active participle — gender, case and number together",
		"mood:participle":    "Recognising a participle", "mood:indicative": "Recognising a finite verb (indicative)",
		"gender:neuter": "Recognising the neuter of a participle", "case:dative": "Recognising the dative of a participle",
		"num:plural": "Recognising the plural of a participle", "piece:participle": "The participle marker", "piece:case": "The case ending",
	} {
		label, tense, _ := s.describeTarget(id)
		if label != want {
			t.Errorf("%s: %q, want %q", id, label, want)
		}
		if (tense == "ptcp.pres") != (id == "cell:ptcp.pres.act") {
			t.Errorf("%s counts for tense %q", id, tense)
		}
	}
}

// A review filter keeps the two kinds of form apart.
func TestReviewFiltersTellParticiplesFromFiniteVerbs(t *testing.T) {
	_, s := tablesOfTheCourse(t)
	due := []string{"cell:pres.act.3sg", "tense:pres", "pn:3sg", "mood:indicative", "cell:ptcp.pres.act", "gender:neuter", "case:dative", "num:plural", "mood:participle", "piece:stem"}
	for tense, want := range map[string]string{
		"pres":      "cell:pres.act.3sg tense:pres pn:3sg mood:indicative piece:stem",
		"ptcp.pres": "cell:ptcp.pres.act gender:neuter case:dative num:plural mood:participle piece:stem",
		"":          strings.Join(due, " "),
	} {
		if got := strings.Join(s.filterTargets(due, exercise.Filter{Tense: tense}), " "); got != want {
			t.Errorf("filter %q keeps %s\nwant %s", tense, got, want)
		}
	}
}
