package corpus

import (
	"fmt"
	"testing"
)

// Subject pronouns come from the text alone: the most frequent nominative
// spelling of ἐγώ, σύ and αὐτός per person, number and gender, with a
// contextual grave read as the citation acute. A cell the text does not have
// is absent rather than filled in.
func TestPronounsAreDerivedFromNominativeTokens(t *testing.T) {
	tok := func(ref, surface, lemma, class, kase, number, gender string) Token {
		return Token{Ref: ref, Surface: surface, Lemma: lemma, Class: class, Case: kase, Number: number, Gender: gender}
	}
	nt := &NT{Tokens: []Token{
		tok("MAT 3:11", "ἐγὼ", "ἐγώ", "pron", "nominative", "singular", ""),
		tok("MAT 5:22", "Ἐγὼ", "ἐγώ", "pron", "nominative", "singular", ""),
		tok("MAT 3:14", "ἐγώ", "ἐγώ", "pron", "nominative", "singular", ""),
		tok("MAT 3:11", "με", "ἐγώ", "pron", "accusative", "singular", ""), // not a subject
		tok("MAT 6:12", "ἡμεῖς", "ἐγώ", "pron", "nominative", "plural", ""),
		tok("MAT 2:6", "σὺ", "σύ", "pron", "nominative", "singular", ""),
		tok("MAT 5:13", "Ὑμεῖς", "σύ", "pron", "nominative", "plural", ""),
		tok("MAT 1:21", "αὐτὸς", "αὐτός", "pron", "nominative", "singular", "masculine"),
		tok("MRK 10:12", "αὐτὴ", "αὐτός", "pron", "nominative", "singular", "feminine"),
		tok("ROM 8:16", "αὐτὸ", "αὐτός", "pron", "nominative", "singular", "neuter"),
		tok("MAT 2:13", "αὐτό", "αὐτός", "pron", "accusative", "singular", "neuter"), // object
		tok("MAT 5:4", "αὐτοὶ", "αὐτός", "pron", "nominative", "plural", "masculine"),
		tok("MAT 9:9", "αὐτός", "αὐτός", "adj", "nominative", "singular", "masculine"), // not tagged as a pronoun
		tok("JHN 1:1", "λόγος", "λόγος", "noun", "nominative", "singular", "masculine"),
	}}
	var got []string
	for _, p := range nt.Pronouns() {
		got = append(got, fmt.Sprintf("%s/%s=%s×%d@%s", p.PN, p.Gender, p.Form, p.Count, p.Ref))
	}
	want := []string{
		"1sg/=ἐγώ×3@MAT 3:11", "2sg/=σύ×1@MAT 2:6",
		"3sg/masculine=αὐτός×1@MAT 1:21", "3sg/feminine=αὐτή×1@MRK 10:12", "3sg/neuter=αὐτό×1@ROM 8:16",
		"1pl/=ἡμεῖς×1@MAT 6:12", "2pl/=ὑμεῖς×1@MAT 5:13", "3pl/masculine=αὐτοί×1@MAT 5:4",
	}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("pronouns:\n got %v\nwant %v", got, want)
	}
}
