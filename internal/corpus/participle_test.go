package corpus

import (
	"path/filepath"
	"reflect"
	"testing"
)

func TestNominalCell(t *testing.T) {
	for _, c := range []struct {
		gender, kase, number, want string
	}{
		{"masculine", "nominative", "singular", "m.nom.sg"},
		{"feminine", "dative", "plural", "f.dat.pl"},
		{"neuter", "accusative", "singular", "n.acc.sg"},
		{"masculine", "vocative", "plural", "m.voc.pl"},
		{"", "nominative", "singular", ""},
		{"masculine", "", "singular", ""},
		{"masculine", "nominative", "", ""},
	} {
		if got := (Token{Gender: c.gender, Case: c.kase, Number: c.number}).NominalCell(); got != c.want {
			t.Errorf("%s %s %s: %q, want %q", c.gender, c.kase, c.number, got, c.want)
		}
	}
}

// The article of a cell is its most frequent spelling in the text, with that
// spelling's own count and first place. Other words, and vocatives, are none.
func TestArticlesAreDerivedFromTheText(t *testing.T) {
	det := func(ref, surface, gender, kase, number string) Token {
		return Token{Ref: ref, Surface: surface, Lemma: "ὁ", Class: "det", Gender: gender, Case: kase, Number: number}
	}
	nt := &NT{Tokens: []Token{
		det("MAT 1:1", "τὴν", "feminine", "accusative", "singular"),
		det("MAT 1:2", "Ὁ", "masculine", "nominative", "singular"),
		det("MAT 1:3", "ὁ", "masculine", "nominative", "singular"),
		det("MAT 1:4", "τὴν", "feminine", "accusative", "singular"),
		det("MAT 1:5", "ὁ", "masculine", "vocative", "singular"),
		{Ref: "MAT 1:6", Surface: "οὗτος", Lemma: "οὗτος", Class: "det", Gender: "masculine", Case: "nominative", Number: "singular"},
	}}
	want := []Article{
		{Cell: "m.nom.sg", Form: "ὁ", Count: 2, Ref: "MAT 1:2"},
		{Cell: "f.acc.sg", Form: "τήν", Count: 2, Ref: "MAT 1:1"},
	}
	if got := nt.Articles(); !reflect.DeepEqual(got, want) {
		t.Errorf("articles %+v, want %+v", got, want)
	}
}

// Gender and case are written out for participles and for nothing else, and
// the token extract reads back as it was written.
func TestOnlyParticiplesKeepGenderAndCaseInTheExtract(t *testing.T) {
	ptcp := Token{ID: "n1", Ref: "MAT 1:1", Pos: 1, Surface: "ἔχων", Lemma: "ἔχω", Class: "verb", Tense: "present", Voice: "active", Mood: "participle", Number: "singular", Gender: "masculine", Case: "nominative"}
	finite := Token{ID: "n2", Ref: "MAT 1:1", Pos: 2, Surface: "ἔχει", Lemma: "ἔχω", Class: "verb", Tense: "present", Voice: "active", Mood: "indicative", Person: "third", Number: "singular"}
	tagged := finite
	tagged.Gender, tagged.Case = "masculine", "nominative"
	noun := Token{Class: "noun", Gender: "feminine", Case: "nominative", Number: "singular"}
	if got := noun.extracted(); got.Gender != "" || got.Case != "" || got.Number != "singular" {
		t.Errorf("a noun is extracted as %+v", got)
	}
	path := filepath.Join(t.TempDir(), "tokens.tsv")
	if err := WriteVerbTokens(path, []Token{ptcp, tagged}); err != nil {
		t.Fatal(err)
	}
	got, err := ReadVerbTokens(path)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, []Token{ptcp, finite}) {
		t.Errorf("read back %+v", got)
	}
}
