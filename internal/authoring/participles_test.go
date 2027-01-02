package authoring

import (
	"reflect"
	"strings"
	"testing"

	"github.com/leo-aa88/koinedidasko/internal/content"
)

// The pieces of a participle must spell the authored form, and say what each
// piece is.
func TestAssembleParticipleProvesTheAuthoredSpelling(t *testing.T) {
	p := nominalPatterns["ptcp.pres.act"]
	plain, compound := ParadigmSpec{Stem: "λεγ"}, ParadigmSpec{Pre: "κατα", Stem: "βαιν"}
	for _, c := range []struct {
		stem           ParadigmSpec
		cell, form     string
		blocks, labels string
	}{
		{plain, "m.nom.sg", "λέγων", "λεγ+ων", "stem+participle ending"},
		{plain, "f.gen.sg", "λεγούσης", "λεγ+ουσ+ης", "stem+participle marker+case ending"},
		{plain, "m.dat.pl", "λέγουσι(ν)", "λεγ+ουσι(ν)", "stem+participle ending"},
		{compound, "n.acc.sg", "καταβαῖνον", "κατα+βαιν+ον", "prefix+stem+participle ending"},
	} {
		d, err := assembleParticiple(p, c.stem, c.cell, c.form, strings.ReplaceAll(c.form, "(ν)", "ν"))
		if err != nil {
			t.Errorf("%s: %v", c.form, err)
			continue
		}
		var texts, labels []string
		for _, b := range d.Blocks {
			texts, labels = append(texts, b.Text), append(labels, b.Label)
		}
		if strings.Join(texts, "+") != c.blocks || strings.Join(labels, "+") != c.labels {
			t.Errorf("%s: %v %v", c.form, texts, labels)
		}
		if last := d.Steps[len(d.Steps)-1]; last.Output != d.Surface {
			t.Errorf("%s: the steps end in %s", c.form, last.Output)
		}
	}
	// The ending of another cell, and another verb's stem, are refused.
	for cell, form := range map[string]string{"m.nom.pl": "λέγοντας", "m.gen.sg": "ἔχοντος"} {
		if _, err := assembleParticiple(p, plain, cell, form, form); err == nil {
			t.Errorf("%s accepted as %s of λεγ-", form, cell)
		}
	}
}

// Every cell of the pattern is taught by exactly one concept, and the cells
// that share a spelling are those of the textbook paradigm.
func TestThePresentActiveParticiplePatternIsComplete(t *testing.T) {
	p := nominalPatterns["ptcp.pres.act"]
	n := 0
	for _, g := range p.Groups {
		n += len(g.Cells)
	}
	if len(p.Cells) != 24 || n != 24 {
		t.Fatalf("%d cells, %d in groups", len(p.Cells), n)
	}
	for _, c := range content.NominalCells {
		if p.group(c) == nil {
			t.Errorf("%s is taught by no concept", c)
		}
	}
	for cell, want := range map[string][]string{
		"m.nom.sg": nil, "m.nom.pl": nil, "f.acc.pl": nil, "f.gen.pl": nil,
		"m.acc.sg": {"n.nom.pl", "n.acc.pl"}, "n.nom.pl": {"m.acc.sg", "n.acc.pl"},
		"n.nom.sg": {"n.acc.sg"}, "m.gen.sg": {"n.gen.sg"}, "n.dat.pl": {"m.dat.pl"},
	} {
		if got := p.alsoCells(cell); !reflect.DeepEqual(got, want) {
			t.Errorf("%s is also %v, want %v", cell, got, want)
		}
	}
}
