package authoring

import (
	"fmt"
	"strings"

	"github.com/leo-aa88/koinedidasko/internal/content"
	"github.com/leo-aa88/koinedidasko/internal/greek"
)

// A cell is one person/number slot of an ending set. When Fused is set the
// connecting vowel and the personal ending have merged into one visible
// piece, which is shown as a single block with FusedWhy as its explanation
// instead of pretending the two can be pulled apart on the surface.
type cell struct {
	Vowel, Ending string
	Fused         string
	FusedWhy      string
}

func (c cell) tail() string {
	if c.Fused != "" {
		return c.Fused
	}
	return c.Vowel + c.Ending
}

// pattern is one explicit paradigm pattern. This is a finite table of the
// patterns the sixty curriculum verbs actually use, not a conjugation engine:
// it never produces a spelling. Every surface is authored; the pattern only
// supplies the labelled pieces and the named sound changes, and Build proves
// that those pieces really yield the authored spelling.
type pattern struct {
	ID     string
	Tense  string
	Voice  string
	Marker string
	Cells  [6]cell
	// Contract: a stem-final ε/α/ο contracts with the ending (present system).
	Contract bool
	// Athematic: endings attach straight to the stem, so a stem-final stop
	// assimilates to the ending (perfect and pluperfect middle/passive).
	Athematic bool
	// Whole: an irregular paradigm honestly taught form by form.
	Whole bool
	Title string
	// Reference names where the pattern is described, for unattested cells.
	Reference string
}

const refGrammar = "Standard Koine paradigm; see H. W. Smyth, Greek Grammar (1920), Part II “Inflection”, and BDF §§65–101. Not attested forms are regular members of this pattern."

var (
	primaryAct = [6]cell{
		{Vowel: "ο", Fused: "ω", FusedWhy: "The connecting vowel ο lengthens to ω and no separate ending is added."},
		{Vowel: "ε", Ending: "ς", Fused: "εις", FusedWhy: "Connecting vowel ε and the ending ς appear together as εις."},
		{Vowel: "ε", Ending: "ι", Fused: "ει", FusedWhy: "Connecting vowel ε and the ending ι join as the diphthong ει."},
		{Vowel: "ο", Ending: "μεν"},
		{Vowel: "ε", Ending: "τε"},
		{Vowel: "ο", Ending: "νσι", Fused: "ουσι(ν)", FusedWhy: "Underlying ο + νσι: ν drops before σ and ο lengthens to ου. A movable ν may follow."},
	}
	primaryMP = [6]cell{
		{Vowel: "ο", Ending: "μαι"},
		{Vowel: "ε", Ending: "σαι", Fused: "ῃ", FusedWhy: "Underlying ε + σαι: σ drops between vowels and ε + αι contract to ῃ."},
		{Vowel: "ε", Ending: "ται"},
		{Vowel: "ο", Ending: "μεθα"},
		{Vowel: "ε", Ending: "σθε"},
		{Vowel: "ο", Ending: "νται"},
	}
	secondaryAct = [6]cell{
		{Vowel: "ο", Ending: "ν"},
		{Vowel: "ε", Ending: "ς"},
		{Vowel: "ε", Fused: "ε(ν)", FusedWhy: "Only the connecting vowel ε appears; there is no ending. A movable ν may follow."},
		{Vowel: "ο", Ending: "μεν"},
		{Vowel: "ε", Ending: "τε"},
		{Vowel: "ο", Ending: "ν"},
	}
	secondaryMP = [6]cell{
		{Vowel: "ο", Ending: "μην"},
		{Vowel: "ε", Ending: "σο", Fused: "ου", FusedWhy: "Underlying ε + σο: σ drops between vowels and ε + ο contract to ου."},
		{Vowel: "ε", Ending: "το"},
		{Vowel: "ο", Ending: "μεθα"},
		{Vowel: "ε", Ending: "σθε"},
		{Vowel: "ο", Ending: "ντο"},
	}
	alphaAct = [6]cell{{Ending: "α"}, {Ending: "ας"}, {Ending: "ε(ν)"}, {Ending: "αμεν"}, {Ending: "ατε"}, {Ending: "αν"}}
	alphaMid = [6]cell{
		{Ending: "αμην"},
		{Ending: "ασο", Fused: "ω", FusedWhy: "Underlying α + σο: σ drops between vowels and α + ο contract to ω."},
		{Ending: "ατο"}, {Ending: "αμεθα"}, {Ending: "ασθε"}, {Ending: "αντο"},
	}
	perfectAct = [6]cell{{Ending: "α"}, {Ending: "ας"}, {Ending: "ε(ν)"}, {Ending: "αμεν"}, {Ending: "ατε"}, {Ending: "ασι(ν)"}}
	rootAct    = [6]cell{{Ending: "ν"}, {Ending: "ς"}, {Ending: ""}, {Ending: "μεν"}, {Ending: "τε"}, {Ending: "σαν"}}
	perfectMP  = [6]cell{{Ending: "μαι"}, {Ending: "σαι"}, {Ending: "ται"}, {Ending: "μεθα"}, {Ending: "σθε"}, {Ending: "νται"}}
	plupAct    = [6]cell{{Ending: "ειν"}, {Ending: "εις"}, {Ending: "ει"}, {Ending: "ειμεν"}, {Ending: "ειτε"}, {Ending: "εισαν"}}
	plupMP     = [6]cell{{Ending: "μην"}, {Ending: "σο"}, {Ending: "το"}, {Ending: "μεθα"}, {Ending: "σθε"}, {Ending: "ντο"}}
	miAct      = [6]cell{{Ending: "μι"}, {Ending: "ς"}, {Ending: "σι(ν)"}, {Ending: "μεν"}, {Ending: "τε"}, {Ending: "ασι(ν)"}}
)

// patterns is the complete pattern table.
var patterns = map[string]pattern{}

func init() {
	add := func(p pattern) {
		if p.Reference == "" {
			p.Reference = refGrammar
		}
		patterns[p.ID] = p
	}
	const (
		pr, im, fu, ao, pf, pp = content.TensePresent, content.TenseImperfect, content.TenseFuture, content.TenseAorist, content.TensePerfect, content.TensePluperfect
		act, mid, pas, mp      = content.VoiceActive, content.VoiceMiddle, content.VoicePassive, content.VoiceMP
	)
	add(pattern{ID: "pres.act", Tense: pr, Voice: act, Cells: primaryAct, Contract: true, Title: "Present active"})
	add(pattern{ID: "pres.mp", Tense: pr, Voice: mp, Cells: primaryMP, Contract: true, Title: "Present middle/passive"})
	add(pattern{ID: "pres.mi.act", Tense: pr, Voice: act, Cells: miAct, Title: "Present active of μι-verbs"})
	add(pattern{ID: "pres.mi.mp", Tense: pr, Voice: mp, Cells: perfectMP, Title: "Present middle/passive without a connecting vowel"})
	add(pattern{ID: "impf.act", Tense: im, Voice: act, Cells: secondaryAct, Contract: true, Title: "Imperfect active"})
	add(pattern{ID: "impf.mp", Tense: im, Voice: mp, Cells: secondaryMP, Contract: true, Title: "Imperfect middle/passive"})
	add(pattern{ID: "impf.mi.mp", Tense: im, Voice: mp, Cells: plupMP, Title: "Imperfect middle/passive without a connecting vowel"})
	add(pattern{ID: "fut.act", Tense: fu, Voice: act, Marker: "σ", Cells: primaryAct, Title: "Future active"})
	add(pattern{ID: "fut.mid", Tense: fu, Voice: mid, Marker: "σ", Cells: primaryMP, Title: "Future middle"})
	add(pattern{ID: "fut.liq.act", Tense: fu, Voice: act, Marker: "εσ", Cells: primaryAct, Contract: true, Title: "Liquid future active"})
	add(pattern{ID: "fut.liq.mid", Tense: fu, Voice: mid, Marker: "εσ", Cells: primaryMP, Contract: true, Title: "Liquid future middle"})
	add(pattern{ID: "fut.pas", Tense: fu, Voice: pas, Marker: "θησ", Cells: primaryMP, Title: "Future passive"})
	add(pattern{ID: "fut2.pas", Tense: fu, Voice: pas, Marker: "ησ", Cells: primaryMP, Title: "Second future passive"})
	add(pattern{ID: "aor1.act", Tense: ao, Voice: act, Marker: "σ", Cells: alphaAct, Title: "First (sigmatic) aorist active"})
	add(pattern{ID: "aor.liq.act", Tense: ao, Voice: act, Cells: alphaAct, Title: "Liquid aorist active"})
	add(pattern{ID: "aor.k.act", Tense: ao, Voice: act, Marker: "κ", Cells: alphaAct, Title: "Kappa aorist active"})
	add(pattern{ID: "aor2.act", Tense: ao, Voice: act, Cells: secondaryAct, Title: "Second aorist active"})
	add(pattern{ID: "aor.root.act", Tense: ao, Voice: act, Cells: rootAct, Title: "Root aorist active"})
	add(pattern{ID: "aor1.mid", Tense: ao, Voice: mid, Marker: "σ", Cells: alphaMid, Title: "First aorist middle"})
	add(pattern{ID: "aor.liq.mid", Tense: ao, Voice: mid, Cells: alphaMid, Title: "Liquid aorist middle"})
	add(pattern{ID: "aor2.mid", Tense: ao, Voice: mid, Cells: secondaryMP, Title: "Second aorist middle"})
	add(pattern{ID: "aor.pas", Tense: ao, Voice: pas, Marker: "θη", Cells: rootAct, Title: "Aorist passive"})
	add(pattern{ID: "aor2.pas", Tense: ao, Voice: pas, Marker: "η", Cells: rootAct, Title: "Second aorist passive"})
	add(pattern{ID: "perf.act", Tense: pf, Voice: act, Marker: "κ", Cells: perfectAct, Title: "Perfect active"})
	add(pattern{ID: "perf2.act", Tense: pf, Voice: act, Cells: perfectAct, Title: "Second perfect active"})
	add(pattern{ID: "perf.mp", Tense: pf, Voice: mp, Cells: perfectMP, Athematic: true, Title: "Perfect middle/passive"})
	add(pattern{ID: "plup.act", Tense: pp, Voice: act, Marker: "κ", Cells: plupAct, Title: "Pluperfect active"})
	add(pattern{ID: "plup2.act", Tense: pp, Voice: act, Cells: plupAct, Title: "Second pluperfect active"})
	add(pattern{ID: "plup.mp", Tense: pp, Voice: mp, Cells: plupMP, Athematic: true, Title: "Pluperfect middle/passive"})
	for _, t := range content.Tenses {
		for _, v := range []string{act, mid, pas, mp} {
			add(pattern{ID: "whole." + t + "." + v, Tense: t, Voice: v, Whole: true, Title: "Irregular " + content.TenseNames[t] + " " + content.VoiceNames[v],
				Reference: "Irregular paradigm taught form by form; see H. W. Smyth, Greek Grammar (1920), Part II, and BDF §§92–101."})
		}
	}
}

// ---- sound-change rules -------------------------------------------------

// Rule ids. Each is also a teachable concept "rule:<id>".
const (
	RuleContractE      = "contract-e"
	RuleContractA      = "contract-a"
	RuleContractO      = "contract-o"
	RuleLabialSigma    = "labial-sigma"
	RuleVelarSigma     = "velar-sigma"
	RuleDentalSigma    = "dental-sigma"
	RuleStopTheta      = "stop-theta"
	RuleLengthen       = "contract-lengthening"
	RuleLiquidFuture   = "liquid-future"
	RuleLiquidAorist   = "liquid-aorist"
	RuleAor2Alpha      = "aor2-alpha"
	RuleAugSyllabic    = "augment-syllabic"
	RuleAugTemporal    = "augment-temporal"
	RuleCompoundAug    = "compound-augment"
	RuleRedup          = "reduplication"
	RuleRedupVocalic   = "reduplication-vocalic"
	RuleStopAssimilate = "stop-assimilation"
	RuleStem           = "stem-change"
	RuleAccent         = "accent"
)

func classOf(r rune) string {
	switch r {
	case 'π', 'β', 'φ':
		return "labial"
	case 'κ', 'γ', 'χ':
		return "velar"
	case 'τ', 'δ', 'θ', 'ζ':
		return "dental"
	}
	return ""
}

func lastRune(s string) (rune, string) {
	rs := []rune(s)
	if len(rs) == 0 {
		return 0, ""
	}
	return rs[len(rs)-1], string(rs[:len(rs)-1])
}

// joinMarker attaches a tense marker to a stem, applying the stop + σ and
// stop + θ fusions. It returns the joined string and the rule used ("" when
// the two simply stand side by side).
func joinMarker(stem, marker string) (out, rule, why string) {
	last, rest := lastRune(stem)
	switch {
	case strings.HasPrefix(marker, "σ"):
		switch classOf(last) {
		case "labial":
			return rest + "ψ" + marker[len("σ"):], RuleLabialSigma, fmt.Sprintf("%c + σ are written as the double consonant ψ.", last)
		case "velar":
			return rest + "ξ" + marker[len("σ"):], RuleVelarSigma, fmt.Sprintf("%c + σ are written as the double consonant ξ.", last)
		case "dental":
			return rest + marker, RuleDentalSigma, fmt.Sprintf("%c drops out before σ.", last)
		}
	case strings.HasPrefix(marker, "θ"):
		switch classOf(last) {
		case "labial":
			return rest + "φ" + marker, RuleStopTheta, fmt.Sprintf("%c becomes φ before θ (both are breathed out together).", last)
		case "velar":
			return rest + "χ" + marker, RuleStopTheta, fmt.Sprintf("%c becomes χ before θ (both are breathed out together).", last)
		case "dental":
			return rest + "σ" + marker, RuleStopTheta, fmt.Sprintf("%c becomes σ before θ.", last)
		}
	}
	return stem + marker, "", ""
}

var contraction = map[rune]map[string]string{
	'ε': {"ω": "ω", "ει": "ει", "ου": "ου", "ῃ": "ῃ", "ο": "ου", "ε": "ει"},
	'α': {"ω": "ω", "ει": "ᾳ", "ου": "ω", "ῃ": "ᾳ", "ο": "ω", "ε": "α"},
	'ο': {"ω": "ω", "ει": "οι", "ου": "ου", "ῃ": "οι", "ο": "ου", "ε": "ου"},
}

var contractRule = map[rune]string{'ε': RuleContractE, 'α': RuleContractA, 'ο': RuleContractO}

// contract fuses a stem-final ε/α/ο with the vowel that begins tail.
func contract(stem, tail string) (out, rule, why string, ok bool) {
	last, rest := lastRune(stem)
	table, isContract := contraction[last]
	if !isContract {
		return stem + tail, "", "", false
	}
	if tail == "ε(ν)" {
		tail = "ε" // a contracted 3rd singular never takes movable ν
	}
	for _, lead := range []string{"ου", "ει", "ῃ", "ω", "ο", "ε"} {
		if strings.HasPrefix(tail, lead) {
			res := table[lead]
			return rest + res + tail[len(lead):], contractRule[last], fmt.Sprintf("%c + %s contract to %s.", last, lead, res), true
		}
	}
	return stem + tail, "", "", false
}

var assimilation = map[string]map[string]string{
	"labial": {"μ": "μμ", "σθ": "φθ", "σ": "ψ", "τ": "πτ"},
	"velar":  {"μ": "γμ", "σθ": "χθ", "σ": "ξ", "τ": "κτ"},
	"dental": {"μ": "σμ", "σθ": "σθ", "σ": "σ", "τ": "στ"},
}

// assimilate attaches an ending directly to a stem-final stop. A stem-final
// σ behaves like a dental before σ and σθ (σσ is written σ).
func assimilate(stem, ending string) (out, rule, why string, ok bool) {
	last, rest := lastRune(stem)
	class := classOf(last)
	if last == 'σ' {
		class = "dental"
	}
	if class == "" {
		return stem + ending, "", "", true
	}
	for _, lead := range []string{"σθ", "μ", "σ", "τ"} {
		if strings.HasPrefix(ending, lead) {
			res := assimilation[class][lead]
			out = rest + res + ending[len(lead):]
			if out == stem+ending {
				return out, "", "", true // nothing changed: no rule to show
			}
			return out, RuleStopAssimilate, fmt.Sprintf("With no connecting vowel, %c meets %s: together they are written %s.", last, lead, res), true
		}
	}
	return "", "", "", false // e.g. -νται after a consonant: not formed
}

// stripAccents removes accents but keeps breathings, subscripts and letters:
// the "joined, before the accent is written" spelling shown in steps.
func stripAccents(s string) string {
	var b strings.Builder
	for _, r := range greek.NFD(s) {
		if r == '́' || r == '̀' || r == '͂' {
			continue
		}
		b.WriteRune(r)
	}
	return greek.NFC(b.String())
}

// letters is the comparison key used to prove an assembly: letters and iota
// subscript only (breathings on interior pieces would be artefacts).
func letters(s string) string {
	return greek.LetterKey(strings.ReplaceAll(s, "(ν)", ""))
}
