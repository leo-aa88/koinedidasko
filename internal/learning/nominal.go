package learning

import (
	"github.com/leo-aa88/koinedidasko/internal/content"
	"github.com/leo-aa88/koinedidasko/internal/exercise"
)

// NominalTable is a table of gender, case and number: a participle's forms
// (ADR 0019), or the article as a reference. Like FormationTable it is derived
// from the bundle; no Greek is authored for it. A cell that has not been
// taught, or that the course does not have, is empty.
type NominalTable struct {
	// Title names what is shown: "ἔχω · present active participle".
	Title string `json:"title"`
	// Genders are the columns, in the usual order, those with a form only.
	Genders []string       `json:"genders"`
	Groups  []NominalGroup `json:"groups"`
}

// NominalGroup is one number of a NominalTable.
type NominalGroup struct {
	Number string       `json:"number" enum:"singular,plural"`
	Rows   []NominalRow `json:"rows"`
}

// NominalRow is one case; Cells has one entry for each of the table's genders.
type NominalRow struct {
	Case  string            `json:"case"`
	Cells []NominalCellView `json:"cells"`
}

// NominalCellView is one form of a NominalTable, or an empty cell.
type NominalCellView struct {
	Gender  string `json:"gender"`
	Surface string `json:"surface"`
	// Pieces are the form's pieces after the stem.
	Pieces []BlockView `json:"pieces"`
	// New marks a form this step introduces.
	New      bool   `json:"new"`
	Attested bool   `json:"attested"`
	FormID   string `json:"formId,omitempty"`
}

// newNominalTable lays cells out by number, case and gender, leaving out the
// genders, cases and numbers that have none.
func newNominalTable(title string, cells map[content.Nominal]NominalCellView) *NominalTable {
	t := &NominalTable{Title: title, Genders: []string{}, Groups: []NominalGroup{}}
	for _, g := range content.Genders {
		for n := range cells {
			if n.Gender == g {
				t.Genders = append(t.Genders, g)
				break
			}
		}
	}
	for _, num := range content.Numbers {
		group := NominalGroup{Number: num, Rows: []NominalRow{}}
		for _, kase := range content.Cases {
			row, any := NominalRow{Case: kase, Cells: []NominalCellView{}}, false
			for _, g := range t.Genders {
				cell, ok := cells[content.Nominal{Gender: g, Case: kase, Number: num}]
				any = any || ok
				cell.Gender = g
				if cell.Pieces == nil {
					cell.Pieces = []BlockView{}
				}
				row.Cells = append(row.Cells, cell)
			}
			if any {
				group.Rows = append(group.Rows, row)
			}
		}
		if len(group.Rows) > 0 {
			t.Groups = append(t.Groups, group)
		}
	}
	return t
}

func nominalCell(f *content.Form) (content.Nominal, NominalCellView) {
	v := NominalCellView{Surface: f.Citation, Attested: f.Provenance.Kind == "attested", FormID: f.ID}
	for _, b := range f.Decomposition.Blocks {
		if b.Kind == content.BlockParticiple || b.Kind == content.BlockCase {
			v.Pieces = append(v.Pieces, BlockView{Kind: b.Kind, Text: b.Text, Label: b.Label})
		}
	}
	return content.Nominal{Gender: f.Features.Gender, Case: f.Features.Case, Number: f.Features.Number}, v
}

// NominalTable builds the table shown with the explanation of a concept in a
// lesson: the forms of the concept's model participle taught by the lesson's
// place in the course, or the article with the concept that explains
// agreement. It is nil for every other concept.
func (s *Service) NominalTable(ref *content.LessonRef, conceptID string) *NominalTable {
	if conceptID == content.ConceptAgreement {
		return s.articleTable()
	}
	c := s.B.Concept(conceptID)
	if c == nil || c.ModelParadigmID == "" {
		return nil
	}
	lex, con := s.B.TaughtThrough(ref.Index)
	at := exercise.Scope{Lexemes: lex, Concepts: con}
	cells := map[content.Nominal]NominalCellView{}
	title := ""
	for i := range s.B.Forms {
		f := &s.B.Forms[i]
		if f.ParadigmID != c.ModelParadigmID || !f.Features.IsParticiple() || !at.Eligible(f) {
			continue
		}
		title = s.B.Lexeme(f.LexemeID).Lemma + " · " + content.ParadigmTitle(f.CellKey())
		n, v := nominalCell(f)
		for _, id := range f.ConceptIDs {
			v.New = v.New || id == c.ID
		}
		cells[n] = v
	}
	if len(cells) == 0 {
		return nil
	}
	return newNominalTable(title, cells)
}

// articleTable is the article, counted in the pinned New Testament text. It
// is a reference; nothing about it is scored.
func (s *Service) articleTable() *NominalTable {
	cells := map[content.Nominal]NominalCellView{}
	title := ""
	for _, a := range s.B.Articles {
		n, ok := content.ParseNominal(a.Cell)
		if !ok {
			continue
		}
		if title == "" {
			title = a.Form + " · the article, “the”"
		}
		cells[n] = NominalCellView{Surface: a.Form, Attested: a.Count > 0}
	}
	if len(cells) == 0 {
		return nil
	}
	return newNominalTable(title, cells)
}
