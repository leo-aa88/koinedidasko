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
}

// NT is the parsed New Testament.
type NT struct {
	Tokens     []Token
	NonNFC     int      // tokens whose upstream text was not NFC (normalized on import)
	NonNFCRefs []string // their verses, for the audit
	ByVerse    map[string][]int
}

var ntColumns = []string{"xml:id", "ref", "class", "text", "after", "lemma", "strong", "person", "number", "tense", "voice", "mood"}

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
