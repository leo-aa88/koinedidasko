package learning

import (
	"strings"
	"testing"

	contentfs "github.com/leo-aa88/koinedidasko/content"
	"github.com/leo-aa88/koinedidasko/internal/content"
	"github.com/leo-aa88/koinedidasko/internal/exercise"
)

// Lessons show new endings as a table, derived from the validated forms of
// the bundle (ADR 0014). These tests walk every explanation step of the
// course.

func tablesOfTheCourse(t *testing.T) (*content.Bundle, *Service) {
	t.Helper()
	b, err := content.Load(contentfs.Bundle())
	if err != nil {
		t.Fatal(err)
	}
	return b, &Service{B: b}
}

func TestEveryEndingStepHasItsTable(t *testing.T) {
	b, s := tablesOfTheCourse(t)
	kinds := map[string]int{}
	models := map[string]string{} // pattern -> model paradigm, the same for both halves
	tenses, voices := map[string]bool{}, map[string]bool{}
	for _, ref := range b.Lessons() {
		lex, con := b.TaughtThrough(ref.Index)
		at := exercise.Scope{Lexemes: lex, Concepts: con}
		for _, st := range ref.Lesson.Steps {
			if st.Kind != content.StepExplain {
				continue
			}
			c := b.Concept(st.ConceptID)
			tb := s.FormationTable(ref, st.ConceptID)
			if strings.HasPrefix(c.ID, "pat:"+content.PtcpPrefix) {
				// A participle has a table of its own kind (nominal_test.go).
				if tb != nil {
					t.Errorf("%s: %s has a table of persons", ref.Lesson.ID, c.ID)
				}
				continue
			}
			pattern, irregular, contraction := c.Type == "pattern", strings.HasPrefix(c.ID, "irr:"), strings.HasPrefix(c.ID, "rule:contract-") && c.ID != "rule:contract-lengthening"
			if !pattern && !irregular && !contraction {
				if tb != nil {
					t.Errorf("%s: %s has a table", ref.Lesson.ID, c.ID)
				}
				continue
			}
			if tb == nil || len(tb.Rows) == 0 {
				t.Errorf("%s: %s introduces forms and has no table", ref.Lesson.ID, c.ID)
				continue
			}
			where := ref.Lesson.ID + " " + c.ID
			newRows, plural := 0, 0
			seenPN := map[string]bool{}
			for _, row := range tb.Rows {
				f := b.Form(row.FormID)
				// Derived from the bundle, never typed: the row is the form.
				if f == nil || f.ParadigmID != c.ModelParadigmID || row.Surface != f.Citation || row.English != f.English[0] || row.Person != content.PersonNumberNames[f.Features.PN()] {
					t.Fatalf("%s: row %s is not the bundle's form", where, row.FormID)
				}
				// Nothing ahead of the lesson is shown.
				if !at.Eligible(f) {
					t.Errorf("%s: shows %s (%s), which this lesson has not taught", where, f.Surface, f.ID)
				}
				if len(row.Pronouns) == 0 {
					t.Errorf("%s: %s has no subject pronoun", where, row.PN)
				}
				tenses[f.Features.Tense], voices[f.Features.Voice] = true, true
				seenPN[row.PN] = true
				if row.New {
					newRows++
				}
				if f.Features.Number == "plural" {
					plural++
				}
				// The pieces are the validated decomposition's, in order.
				var want []string
				after := contraction
				for _, bl := range f.Decomposition.Blocks {
					if after && !f.Decomposition.WholeForm {
						want = append(want, bl.Kind+":"+bl.Text)
					}
					after = after || bl.Kind == content.BlockStem
				}
				var got []string
				for _, p := range row.Pieces {
					got = append(got, p.Kind+":"+p.Text)
				}
				if strings.Join(got, " ") != strings.Join(want, " ") {
					t.Errorf("%s %s: pieces %v, the decomposition has %v", where, f.Surface, got, want)
				}
				if f.Decomposition.WholeForm != tb.Whole {
					t.Errorf("%s: %s whole=%v in a table with whole=%v", where, f.Surface, f.Decomposition.WholeForm, tb.Whole)
				}
			}
			// The column is called what it holds.
			onlyEndings, anyPiece := true, false
			for _, row := range tb.Rows {
				for _, p := range row.Pieces {
					anyPiece = true
					onlyEndings = onlyEndings && p.Kind == content.BlockEnding
				}
			}
			switch {
			case tb.Whole && (tb.Column != "" || anyPiece):
				t.Errorf("%s: a whole-word paradigm has a column %q of pieces", where, tb.Column)
			case !tb.Whole && onlyEndings && tb.Column != "Ending", !tb.Whole && !onlyEndings && tb.Column != "Formation":
				t.Errorf("%s: column %q; only endings: %v", where, tb.Column, onlyEndings)
			}
			switch {
			case pattern && strings.HasSuffix(c.ID, ":sg"):
				kinds["singular"]++
				if len(tb.Rows) != 3 || newRows != 3 || plural != 0 {
					t.Errorf("%s: %d rows, %d new, %d plural; want the three singular forms, all new", where, len(tb.Rows), newRows, plural)
				}
			case pattern:
				kinds["plural"]++
				if len(tb.Rows) != 6 || len(seenPN) != 6 || newRows != 3 || plural != 3 {
					t.Errorf("%s: %d rows, %d new; want six persons with the three plural ones new", where, len(tb.Rows), newRows)
				}
				for _, row := range tb.Rows {
					if row.New != strings.HasSuffix(row.PN, "pl") {
						t.Errorf("%s: %s new=%v", where, row.PN, row.New)
					}
				}
			case contraction:
				kinds["contraction"]++
				if len(tb.Rows) != 6 || newRows != 0 || tb.Column != "Formation" {
					t.Errorf("%s: %d rows, %d new, column %q; want six rows, none new, the whole formation", where, len(tb.Rows), newRows, tb.Column)
				}
				for _, row := range tb.Rows {
					if len(row.Pieces) == 0 || row.Pieces[0].Kind != content.BlockStem && row.Pieces[0].Kind != content.BlockAugment {
						t.Errorf("%s %s: a contract verb's formation starts with its stem: %v", where, row.Surface, row.Pieces)
					}
				}
			case irregular:
				kinds["irregular"]++
				// Whole words where the bundle has them as whole words (εἰμί,
				// οἶδα); pieces where it has pieces (ᾔδειν). Never both.
				if newRows == 0 {
					t.Errorf("%s: no row is new", where)
				}
			}
			if pattern {
				base := c.ID[:strings.LastIndex(c.ID, ":")]
				if m, ok := models[base]; ok && m != c.ModelParadigmID {
					t.Errorf("%s: the plural step uses %s, the singular step %s", base, c.ModelParadigmID, m)
				}
				models[base] = c.ModelParadigmID
			}
		}
	}
	if kinds["singular"] != 29 || kinds["plural"] != 29 || kinds["contraction"] != 3 || kinds["irregular"] != 6 {
		t.Fatalf("tables: %v; want 29 singular, 29 plural, 3 contraction, 6 irregular", kinds)
	}
	if len(tenses) != 6 || len(voices) != 4 {
		t.Fatalf("tables cover %d tenses and %d voices", len(tenses), len(voices))
	}
}

func TestFormationTablesOfParticularLessons(t *testing.T) {
	b, s := tablesOfTheCourse(t)
	table := func(lesson, concept string) *FormationTable {
		t.Helper()
		tb := s.FormationTable(b.Lesson(lesson), concept)
		if tb == nil {
			t.Fatalf("%s %s: no table", lesson, concept)
		}
		return tb
	}
	line := func(tb *FormationTable) string {
		var rows []string
		for _, r := range tb.Rows {
			var ps []string
			for _, p := range r.Pieces {
				ps = append(ps, p.Text)
			}
			mark := ""
			if r.New {
				mark = "*"
			}
			rows = append(rows, r.PN+mark+" "+strings.Join(ps, "+")+" "+r.Surface)
		}
		return strings.Join(rows, " | ")
	}
	// The first lesson: three singular forms of λύω, endings only.
	sg := table("s1-act-1", "pat:pres.act:sg")
	if sg.Title != "λύω · present active" || sg.Column != "Ending" || line(sg) != "1sg* ω λύω | 2sg* εις λύεις | 3sg* ει λύει" {
		t.Errorf("first lesson: %q %q %s", sg.Title, sg.Column, line(sg))
	}
	if sg.Rows[0].Pronouns[0].Form != "ἐγώ" || sg.Rows[0].English != "I am releasing" {
		t.Errorf("first row: %+v", sg.Rows[0])
	}
	// The second: the same verb, all six, the plural new; a connecting vowel
	// now shows, so the column is the formation.
	pl := table("s1-act-2", "pat:pres.act:pl")
	if pl.Title != sg.Title || pl.Column != "Formation" || line(pl) != "1sg ω λύω | 2sg εις λύεις | 3sg ει λύει | 1pl* ο+μεν λύομεν | 2pl* ε+τε λύετε | 3pl* ουσι(ν) λύουσι(ν)" {
		t.Errorf("second lesson: %q %q %s", pl.Title, pl.Column, line(pl))
	}
	// A tense marker is a piece of its own kind, apart from the ending.
	aor := table("s4-act-1", "pat:aor1.act:sg")
	if aor.Column != "Formation" || aor.Rows[0].Pieces[0].Kind != content.BlockTense || aor.Rows[0].Pieces[1].Kind != content.BlockEnding {
		t.Errorf("first aorist: %q %s %+v", aor.Column, line(aor), aor.Rows[0].Pieces)
	}
	// A contract verb: the uncontracted formation beside the contracted spelling.
	con := table("s1-act-6", "rule:contract-e")
	if con.Title != "λαλέω · present active" || !strings.Contains(line(con), "1pl λαλε+ο+μεν λαλοῦμεν") || strings.Contains(line(con), "*") {
		t.Errorf("λαλέω: %q %s", con.Title, line(con))
	}
	// εἰμί: whole words, no pieces, no column.
	eimi := table("s1-act-8", "irr:eimi.pres")
	if !eimi.Whole || eimi.Column != "" || len(eimi.Rows) != 6 || len(eimi.Rows[0].Pieces) != 0 || eimi.Rows[0].Surface != "εἰμί" {
		t.Errorf("εἰμί: %+v", eimi)
	}
	// Its imperfect, first met: ἤμην as a word, no ἤμεθα yet and no voice named.
	impf := table("s2-act-9", "irr:eimi.impf")
	for _, r := range impf.Rows {
		if strings.Contains(r.Surface, "ἤμεθα") || r.VoiceNote != "" {
			t.Errorf("first εἰμί imperfect table: %+v", r)
		}
	}
	// Later, in the lesson on ἤμην and ἤμεθα: both marked new and middle in form.
	mid := table("s2-mp-eimi", "irr:eimi.impf.mid")
	marked := 0
	for _, r := range mid.Rows {
		if r.New {
			marked++
			if r.VoiceNote != "middle in form" {
				t.Errorf("%s: voice note %q", r.Surface, r.VoiceNote)
			}
		}
	}
	if marked != 2 || len(mid.Rows) != 7 {
		t.Errorf("ἤμην and ἤμεθα: %d new of %d rows: %s", marked, len(mid.Rows), line(mid))
	}
	// A lesson's table does not depend on the learner: there is no learner in the call.
	// And a step that introduces no forms has none.
	if tb := s.FormationTable(b.Lesson("s1-act-1"), "orient:verb"); tb != nil {
		t.Errorf("the orientation step has a table: %+v", tb)
	}
	// The sentence listing the endings is gone from the lesson's prose; the authored paragraphs stay.
	for _, st := range b.Lesson("s1-act-1").Lesson.Steps {
		if st.ConceptID != "pat:pres.act:sg" {
			continue
		}
		if len(st.Body) != 3 || strings.HasPrefix(st.Body[len(st.Body)-1], "Singular endings:") {
			t.Errorf("prose of the first endings step: %q", st.Body)
		}
	}
}
