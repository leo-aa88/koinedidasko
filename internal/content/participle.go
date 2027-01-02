package content

import (
	"strings"

	"github.com/leo-aa88/koinedidasko/internal/greek"
)

// Participles (ADR 0019). A participle has no person. It has gender, case
// and number, written together as its cell: "m.nom.sg".

const (
	MoodParticiple = "participle"

	// PtcpPrefix opens every key of a participle: "ptcp.pres.act".
	PtcpPrefix = "ptcp."

	// ConceptAgreement explains why a participle has gender, case and number.
	// It is taught with the article as a reference table.
	ConceptAgreement = "gram:agreement"

	// LabelParticipleEnding names the one piece that is marker and case
	// ending together (-ων, -ον, -ουσι).
	LabelParticipleEnding = "participle ending"
)

// Moods in the order they are taught, and MoodNames for learners. A
// participle is not a mood; the field tells the two kinds of form apart.
var (
	Moods     = []string{MoodIndicative, MoodParticiple}
	MoodNames = map[string]string{MoodIndicative: "finite verb (indicative)", MoodParticiple: "participle"}
)

// Genders, Cases and Numbers in the order of a paradigm table.
var (
	Genders = []string{"masculine", "feminine", "neuter"}
	Cases   = []string{"nominative", "genitive", "dative", "accusative"}
	Numbers = []string{"singular", "plural"}
)

var (
	genderCode = map[string]string{"masculine": "m", "feminine": "f", "neuter": "n"}
	caseCode   = map[string]string{"nominative": "nom", "genitive": "gen", "dative": "dat", "accusative": "acc"}
	numberCode = map[string]string{"singular": "sg", "plural": "pl"}
)

// NominalCells are the 24 cells of a participle in paradigm order. The
// vocative is not one: its forms here are the nominative's.
var NominalCells = nominalCells()

func nominalCells() []string {
	var out []string
	for _, n := range Numbers {
		for _, c := range Cases {
			for _, g := range Genders {
				out = append(out, genderCode[g]+"."+caseCode[c]+"."+numberCode[n])
			}
		}
	}
	return out
}

// Nominal is a gender, case and number.
type Nominal struct{ Gender, Case, Number string }

// Describe names a cell for learners: "feminine nominative singular".
func (n Nominal) Describe() string { return n.Gender + " " + n.Case + " " + n.Number }

// ParseNominal reads a cell code; ok is false for anything that is not one
// of NominalCells.
func ParseNominal(cell string) (n Nominal, ok bool) {
	p := strings.Split(cell, ".")
	if len(p) != 3 {
		return n, false
	}
	find := func(codes map[string]string, want string) string {
		for name, code := range codes {
			if code == want {
				return name
			}
		}
		return ""
	}
	n = Nominal{find(genderCode, p[0]), find(caseCode, p[1]), find(numberCode, p[2])}
	return n, n.Gender != "" && n.Case != "" && n.Number != ""
}

// IsParticiple reports whether the features are a participle's.
func (f Features) IsParticiple() bool { return f.Mood == MoodParticiple }

// Cell is the place of a form in its paradigm: person and number of a finite
// verb ("3pl"), gender, case and number of a participle ("m.nom.sg").
func (f Features) Cell() string {
	if f.IsParticiple() {
		return genderCode[f.Gender] + "." + caseCode[f.Case] + "." + numberCode[f.Number]
	}
	return f.PN()
}

// Valid reports whether the features fit together: a person for a finite verb
// and for nothing else, a gender and case for a participle and for nothing
// else, and a tense and voice the category has.
func (f Features) Valid() bool {
	if numberCode[f.Number] == "" || TenseNames[f.Tense] == "" || VoiceNames[f.Voice] == "" {
		return false
	}
	shared := f.Tense != TenseFuture && f.Tense != TenseAorist
	switch f.Mood {
	case MoodIndicative:
		return f.Person >= 1 && f.Person <= 3 && f.Gender == "" && f.Case == ""
	case MoodParticiple:
		return f.Person == 0 && genderCode[f.Gender] != "" && caseCode[f.Case] != "" &&
			f.Tense != TenseImperfect && f.Tense != TensePluperfect &&
			(f.Voice == VoiceActive || shared == (f.Voice == VoiceMP))
	}
	return false
}

// keyPrefix is what opens the keys of the form's mood: nothing for the
// indicative, whose keys are as they always were, "ptcp." for a participle.
func (f Features) keyPrefix() string {
	if f.IsParticiple() {
		return PtcpPrefix
	}
	return ""
}

// ParadigmTitle names a paradigm key for learners: "present active" for
// "pres.act", "present active participle" for "ptcp.pres.act".
func ParadigmTitle(key string) string {
	bare, participle := strings.CutPrefix(key, PtcpPrefix)
	tense, voice, _ := strings.Cut(bare, ".")
	title := TenseNames[tense] + " " + VoiceNames[voice]
	if participle {
		title += " participle"
	}
	return title
}

// SplitKey separates a paradigm key into mood, tense and voice.
func SplitKey(key string) (mood, tense, voice string, ok bool) {
	bare, participle := strings.CutPrefix(key, PtcpPrefix)
	mood = MoodIndicative
	if participle {
		mood = MoodParticiple
	}
	tense, voice, ok = strings.Cut(bare, ".")
	return mood, tense, voice, ok && TenseNames[tense] != "" && VoiceNames[voice] != ""
}

// Participial reports whether the section teaches participles.
func (s *Section) Participial() bool { return s.Mood == MoodParticiple }

// Owns reports whether a paradigm ("pres.act", "ptcp.pres.act") is the
// section's own material: its tense in its mood. The present participle is
// not the present indicative's, nor the reverse.
func (s *Section) Owns(key string) bool {
	prefix := s.Tense + "."
	if s.Participial() {
		prefix = PtcpPrefix + prefix
	}
	return strings.HasPrefix(key, prefix)
}

// PoolTense is the tense part of a pool key and the name of the file its
// verses are authored in: "pres", "ptcp.pres".
func PoolTense(mood, tense string) string {
	if mood == MoodParticiple {
		return PtcpPrefix + tense
	}
	return tense
}

// KnownPoolTense reports whether name is the tense part of a pool key.
func KnownPoolTense(name string) bool { return TenseNames[strings.TrimPrefix(name, PtcpPrefix)] != "" }

// Readings are the cells the form's spelling can be: its own, then the others
// its endings serve (AlsoCells). Only its own is a form the course teaches.
func (f *Form) Readings() []Nominal {
	var out []Nominal
	for _, c := range append([]string{f.Features.Cell()}, f.AlsoCells...) {
		if n, ok := ParseNominal(c); ok {
			out = append(out, n)
		}
	}
	return out
}

// ParticipleForToken links a participle of the corpus to the studied form it
// is: the same verb, tense, gender, case and number, a voice the form answers
// to, and the same spelling. A vocative is the nominative form.
func (b *Bundle) ParticipleForToken(lemma, tense, voice, gender, kase, number, surface string) *Form {
	lx := b.byLemma[lemma]
	if lx == nil {
		return nil
	}
	if kase == "vocative" {
		kase = "nominative"
	}
	want := greek.AccentKey(greek.DropEncliticAccent(surface))
	for _, f := range b.byLexeme[lx.ID] {
		x := f.Features
		if !x.IsParticiple() || x.Tense != tense || x.Gender != gender || x.Case != kase || x.Number != number {
			continue
		}
		if x.Voice != voice && (x.Voice != VoiceMP || voice == VoiceActive) {
			continue
		}
		for _, sp := range f.Spellings() {
			if greek.AccentKey(sp) == want {
				return f
			}
		}
	}
	return nil
}

// Article is one cell of the definite article, derived from the pinned text.
type Article struct {
	Cell  string `json:"cell"`
	Form  string `json:"form"`
	Count int    `json:"count"`
	Ref   string `json:"ref"`
}
