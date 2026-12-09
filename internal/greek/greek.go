// Package greek holds the explicit polytonic-Greek comparison policy used for
// content validation and for grading typed answers (TDD §4).
//
// The policy is deliberately not "strip everything": three distinct keys are
// derived from a string, from strictest to most tolerant.
//
//   - Canonical: NFC, as displayed. Content is stored in this form.
//   - AccentKey: NFC, lowercase, final sigma folded, contextual grave folded to
//     acute, surrounding space and punctuation trimmed. Two spellings with the
//     same AccentKey are the same word with the same accents.
//   - LetterKey: additionally drops accents (acute, grave, circumflex) and
//     breathings and diaeresis, but KEEPS the iota subscript, every letter and
//     the elision mark. Two spellings that differ only by LetterKey-invisible
//     marks are "accent/breathing-only" differences, accepted with corrective
//     feedback unless an item teaches them.
package greek

import (
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

const (
	combGrave      = '̀'
	combAcute      = '́'
	combCircumflex = '͂'
	combSmooth     = '̓'
	combRough      = '̔'
	combDiaeresis  = '̈'
	combIotaSub    = 'ͅ'
	combMacron     = '̄'
	combBreve      = '̆'
)

// NFC returns s in Unicode Normalization Form C, the stored/displayed form.
func NFC(s string) string { return norm.NFC.String(s) }

// IsNFC reports whether s is already NFC.
func IsNFC(s string) bool { return norm.NFC.IsNormalString(s) }

// trimSet is punctuation that may surround a typed or corpus word.
const trimSet = " \t\r\n.,;·:!?()[]\"“”‘«»—–⸀⸁⸂⸃⸄⸅"

// AccentKey folds presentation-only variation and keeps every accent,
// breathing, subscript and letter. The elision mark (’ or ') is preserved and
// unified to U+2019.
func AccentKey(s string) string {
	s = strings.Trim(norm.NFC.String(s), trimSet)
	s = strings.NewReplacer("'", "’", "ʼ", "’", "᾽", "’").Replace(s)
	var b strings.Builder
	for _, r := range norm.NFD.String(strings.ToLower(s)) {
		switch r {
		case combGrave:
			r = combAcute // contextual grave is the same accent as acute
		case 'ς':
			r = 'σ'
		case combMacron, combBreve:
			continue // editorial length marks are never part of a spelling
		}
		b.WriteRune(r)
	}
	return norm.NFC.String(b.String())
}

// LetterKey drops accents, breathings and diaeresis on top of AccentKey. Iota
// subscript, letters and elision are kept: they are never silently discarded.
func LetterKey(s string) string {
	var b strings.Builder
	for _, r := range norm.NFD.String(AccentKey(s)) {
		switch r {
		case combAcute, combCircumflex, combSmooth, combRough, combDiaeresis:
			continue
		}
		b.WriteRune(r)
	}
	return norm.NFC.String(b.String())
}

// StressKey keeps the letters and which vowel carries the accent, and drops
// everything else: the kind of accent (acute or circumflex), breathings and
// diaeresis. Two spellings with the same LetterKey and different StressKeys
// are accented on different syllables, which in a few verbs is the whole
// difference between two forms: μένει, “he remains”, and μενεῖ, “he will
// remain”. Someone typing with a keyboard that has only one accent mark still
// says which of the two they mean.
func StressKey(s string) string {
	var b strings.Builder
	for _, r := range norm.NFD.String(AccentKey(s)) {
		switch r {
		case combSmooth, combRough, combDiaeresis:
			continue
		case combCircumflex:
			r = combAcute
		}
		b.WriteRune(r)
	}
	return norm.NFC.String(b.String())
}

// Match is the outcome of comparing a typed answer with an accepted spelling.
type Match int

const (
	// NoMatch means the answer differs in letters, subscript or elision.
	NoMatch Match = iota
	// AccentOnly means only accents/breathings differ: accepted with
	// corrective feedback under the MVP policy.
	AccentOnly
	// Exact means identical including accents and breathings.
	Exact
)

// Compare grades answer against one accepted spelling.
func Compare(answer, accepted string) Match {
	if AccentKey(answer) == AccentKey(accepted) {
		return Exact
	}
	if LetterKey(answer) == LetterKey(accepted) {
		return AccentOnly
	}
	return NoMatch
}

// Best grades answer against several accepted spellings and returns the best
// outcome together with the accepted spelling that produced it.
func Best(answer string, accepted []string) (Match, string) {
	best, which := NoMatch, ""
	for _, a := range accepted {
		if m := Compare(answer, a); m > best {
			best, which = m, a
		}
	}
	return best, which
}

// ExpandMovableNu expands the authoring notation "ἔλυσε(ν)" into its two real
// spellings, the form without and with movable nu. A string without the
// notation is returned unchanged as the only element.
func ExpandMovableNu(s string) []string {
	if !strings.Contains(s, "(ν)") {
		return []string{s}
	}
	return []string{strings.ReplaceAll(s, "(ν)", ""), strings.ReplaceAll(s, "(ν)", "ν")}
}

// IsGreekWord reports whether s is non-empty and made only of Greek letters,
// combining marks and the elision mark. It rejects Latin look-alikes.
func IsGreekWord(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range norm.NFD.String(s) {
		switch {
		case unicode.Is(unicode.Greek, r), unicode.Is(unicode.Mn, r), r == '’':
		default:
			return false
		}
	}
	return true
}

// AccentCount returns how many accent marks (acute, grave, circumflex) s has.
func AccentCount(s string) int {
	n := 0
	for _, r := range norm.NFD.String(s) {
		if r == combAcute || r == combGrave || r == combCircumflex {
			n++
		}
	}
	return n
}

// NFD returns s in Unicode Normalization Form D.
func NFD(s string) string { return norm.NFD.String(s) }

// DropEncliticAccent removes the second accent a word receives from a
// following enclitic (ἤκουσάς με → ἤκουσας), so corpus spellings can be
// compared with citation forms.
func DropEncliticAccent(s string) string {
	if AccentCount(s) < 2 {
		return s
	}
	rs := []rune(norm.NFD.String(s))
	for i := len(rs) - 1; i >= 0; i-- {
		if rs[i] == combAcute || rs[i] == combGrave || rs[i] == combCircumflex {
			rs = append(rs[:i], rs[i+1:]...)
			break
		}
	}
	return norm.NFC.String(string(rs))
}

// Citation is the display spelling of a corpus token as a citation form:
// punctuation trimmed, lowercased, contextual grave written as acute and any
// enclitic-induced second accent removed. Final sigma is kept.
func Citation(s string) string {
	s = strings.ToLower(strings.Trim(norm.NFC.String(s), trimSet))
	var b strings.Builder
	for _, r := range norm.NFD.String(s) {
		if r == combGrave {
			r = combAcute
		}
		b.WriteRune(r)
	}
	return DropEncliticAccent(norm.NFC.String(b.String()))
}
