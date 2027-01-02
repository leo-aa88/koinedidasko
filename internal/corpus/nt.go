package corpus

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/leo-aa88/koinedidasko/internal/greek"
)

// Token is one normalized New Testament word with its contextual analysis.
// Only openly licensed morphology columns of the MACULA TSV are read; the
// sense, domain, gloss and syntax columns are never loaded (see
// sources.lock.json fieldsUsed).
type Token struct {
	ID      string `json:"id"`      // MACULA xml:id, stable corpus-token id
	Ref     string `json:"ref"`     // "JHN 3:16"
	Pos     int    `json:"pos"`     // 1-based word position in the verse
	Surface string `json:"surface"` // as printed, NFC
	After   string `json:"after"`   // punctuation/space following the word
	Lemma   string `json:"lemma"`
	Strong  string `json:"-"`
	Class   string `json:"class"`
	Tense   string `json:"tense,omitempty"`
	Voice   string `json:"voice,omitempty"`
	Mood    string `json:"mood,omitempty"`
	Person  string `json:"person,omitempty"`
	Number  string `json:"number,omitempty"`
	// Gender and Case are kept for participles alone. They are also read to
	// derive the subject pronouns (Pronouns) and the article (Articles), and
	// are not written out for any other word.
	Gender string `json:"gender,omitempty"`
	Case   string `json:"case,omitempty"`
}

// NT is the parsed New Testament.
type NT struct {
	Tokens     []Token
	NonNFC     int      // tokens whose upstream text was not NFC (normalized on import)
	NonNFCRefs []string // their verses, for the audit
	ByVerse    map[string][]int
}

var ntColumns = []string{"xml:id", "ref", "class", "text", "after", "lemma", "strong", "person", "number", "tense", "voice", "mood", "gender", "case"}

// ParseNT reads the MACULA Greek SBLGNT TSV.
func ParseNT(path string) (*NT, error) {
	fh, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer fh.Close()
	sc := bufio.NewScanner(fh)
	sc.Buffer(make([]byte, 1<<20), 1<<24)
	if !sc.Scan() {
		return nil, fmt.Errorf("%s: empty", path)
	}
	col := map[string]int{}
	for i, name := range strings.Split(sc.Text(), "\t") {
		col[name] = i
	}
	for _, c := range ntColumns {
		if _, ok := col[c]; !ok {
			return nil, fmt.Errorf("%s: missing column %q", path, c)
		}
	}
	nt := &NT{ByVerse: map[string][]int{}}
	line := 1
	seen := map[string]bool{}
	for sc.Scan() {
		line++
		f := strings.Split(sc.Text(), "\t")
		if len(f) < len(col) {
			return nil, fmt.Errorf("%s:%d: %d fields, want %d", path, line, len(f), len(col))
		}
		get := func(c string) string { return f[col[c]] }
		ref, posStr, ok := strings.Cut(get("ref"), "!")
		pos, err := strconv.Atoi(posStr)
		if !ok || err != nil {
			return nil, fmt.Errorf("%s:%d: bad ref %q", path, line, get("ref"))
		}
		t := Token{
			ID: get("xml:id"), Ref: ref, Pos: pos,
			Surface: greek.NFC(get("text")), After: get("after"), Lemma: greek.NFC(get("lemma")),
			Strong: get("strong"), Class: get("class"),
			Tense: get("tense"), Voice: get("voice"), Mood: get("mood"), Person: get("person"), Number: get("number"),
			Gender: get("gender"), Case: get("case"),
		}
		if t.ID == "" || seen[t.ID] {
			return nil, fmt.Errorf("%s:%d: missing or duplicate token id %q", path, line, t.ID)
		}
		seen[t.ID] = true
		if t.Surface != get("text") || t.Lemma != get("lemma") {
			nt.NonNFC++
			if n := len(nt.NonNFCRefs); n == 0 || nt.NonNFCRefs[n-1] != ref {
				nt.NonNFCRefs = append(nt.NonNFCRefs, ref)
			}
		}
		nt.ByVerse[ref] = append(nt.ByVerse[ref], len(nt.Tokens))
		nt.Tokens = append(nt.Tokens, t)
	}
	return nt, sc.Err()
}

// Verse returns the ordered tokens of ref, or nil.
func (nt *NT) Verse(ref string) []Token {
	idx := nt.ByVerse[ref]
	out := make([]Token, 0, len(idx))
	for _, i := range idx {
		out = append(out, nt.Tokens[i])
	}
	return out
}

// PersonNumber is the compact cell code ("1sg" … "3pl") of a finite token.
func (t Token) PersonNumber() string {
	p := map[string]string{"first": "1", "second": "2", "third": "3"}[t.Person]
	n := map[string]string{"singular": "sg", "plural": "pl"}[t.Number]
	if p == "" || n == "" {
		return ""
	}
	return p + n
}

// TenseCode is the content tense code of the token.
func (t Token) TenseCode() string {
	return map[string]string{"present": "pres", "imperfect": "impf", "future": "fut", "aorist": "aor", "perfect": "perf", "pluperfect": "plup"}[t.Tense]
}

// VoiceCode is the contextual voice code of the token (act, mid, pas).
func (t Token) VoiceCode() string {
	return map[string]string{"active": "act", "middle": "mid", "passive": "pas"}[t.Voice]
}

// NominalCell is the compact gender, case and number of a participle
// ("m.nom.sg"), as the corpus tags it; "" when any of the three is missing.
func (t Token) NominalCell() string {
	g := map[string]string{"masculine": "m", "feminine": "f", "neuter": "n"}[t.Gender]
	c := map[string]string{"nominative": "nom", "genitive": "gen", "dative": "dat", "accusative": "acc", "vocative": "voc"}[t.Case]
	n := map[string]string{"singular": "sg", "plural": "pl"}[t.Number]
	if g == "" || c == "" || n == "" {
		return ""
	}
	return g + "." + c + "." + n
}

// extracted is the token as it is written to an extract: gender and case
// stay on participles and are dropped from every other word.
func (t Token) extracted() Token {
	if t.Class != "verb" || t.Mood != "participle" {
		t.Gender, t.Case = "", ""
	}
	return t
}

// Article is one cell of the definite article as the New Testament has it.
// Like the pronouns it is derived, never typed.
type Article struct {
	Cell  string `json:"cell"` // "m.nom.sg"
	Form  string `json:"form"` // citation spelling
	Count int    `json:"count"`
	Ref   string `json:"ref"` // first occurrence of the spelling in this cell
}

// Articles derives the article: for each gender, case and number the most
// frequent spelling of ὁ in the text, with its count and first occurrence.
func (nt *NT) Articles() []Article {
	counts, first := map[string]map[string]int{}, map[string]string{}
	for _, t := range nt.Tokens {
		cell := t.NominalCell()
		if t.Class != "det" || t.Lemma != "ὁ" || cell == "" || t.Case == "vocative" {
			continue
		}
		form := greek.Citation(t.Surface)
		if counts[cell] == nil {
			counts[cell] = map[string]int{}
		}
		if counts[cell][form] == 0 {
			first[cell+"/"+form] = t.Ref
		}
		counts[cell][form]++
	}
	var out []Article
	for _, n := range []string{"sg", "pl"} {
		for _, c := range []string{"nom", "gen", "dat", "acc"} {
			for _, g := range []string{"m", "f", "n"} {
				cell, best := g+"."+c+"."+n, ""
				for form, k := range counts[cell] {
					if best == "" || k > counts[cell][best] || (k == counts[cell][best] && form < best) {
						best = form
					}
				}
				if best != "" {
					out = append(out, Article{Cell: cell, Form: best, Count: counts[cell][best], Ref: first[cell+"/"+best]})
				}
			}
		}
	}
	return out
}

// Pronoun is one personal pronoun as it stands as a subject in the New
// Testament: a nominative form of ἐγώ, σύ or αὐτός. Nothing here is typed by
// hand: the spelling, the count and the reference come from the corpus.
type Pronoun struct {
	PN     string `json:"pn"`               // 1sg … 3pl
	Gender string `json:"gender,omitempty"` // third person only: masculine, feminine, neuter
	Form   string `json:"form"`             // citation spelling (contextual grave written as acute)
	Lemma  string `json:"lemma"`
	// Count is the number of nominative tokens of this cell with this spelling.
	Count int `json:"count"`
	// Ref is its first occurrence, e.g. "MAT 3:11".
	Ref string `json:"ref"`
}

// pronounPerson maps the corpus lemma of a personal pronoun to its person.
var pronounPerson = map[string]string{"ἐγώ": "1", "σύ": "2", "αὐτός": "3"}

// Pronouns derives the subject pronouns attested in the New Testament, one
// per person, number and (for the third person) gender: the most frequent
// nominative spelling of each cell. A cell with no nominative token (the
// feminine plural of αὐτός) is simply absent.
func (nt *NT) Pronouns() []Pronoun {
	type cell struct{ pn, gender string }
	counts := map[cell]map[string]int{}
	first := map[cell]map[string]string{}
	lemma := map[cell]string{}
	for _, t := range nt.Tokens {
		p := pronounPerson[t.Lemma]
		n := map[string]string{"singular": "sg", "plural": "pl"}[t.Number]
		if p == "" || n == "" || t.Class != "pron" || t.Case != "nominative" {
			continue
		}
		c := cell{pn: p + n}
		if p == "3" {
			c.gender = t.Gender
		}
		form := greek.Citation(t.Surface)
		if counts[c] == nil {
			counts[c], first[c] = map[string]int{}, map[string]string{}
		}
		if counts[c][form] == 0 {
			first[c][form] = t.Ref
		}
		counts[c][form]++
		lemma[c] = t.Lemma
	}
	var out []Pronoun
	for _, pn := range []string{"1sg", "2sg", "3sg", "1pl", "2pl", "3pl"} {
		for _, g := range []string{"", "masculine", "feminine", "neuter"} {
			c := cell{pn, g}
			best := ""
			for form, n := range counts[c] {
				if best == "" || n > counts[c][best] || (n == counts[c][best] && form < best) {
					best = form
				}
			}
			if best != "" {
				out = append(out, Pronoun{PN: pn, Gender: g, Form: best, Lemma: lemma[c], Count: counts[c][best], Ref: first[c][best]})
			}
		}
	}
	return out
}
