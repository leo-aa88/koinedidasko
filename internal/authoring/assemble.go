package authoring

import (
	"fmt"
	"strings"

	"github.com/leo-aa88/koinedidasko/internal/content"
)

// ruleConcept maps a rule used in a decomposition to the concept that must
// be taught before a form using it may be tested. Rules that are mere
// presentation (accent, joining) need no concept.
var ruleConcept = map[string]string{
	RuleContractE: "rule:contract-e", RuleContractA: "rule:contract-a", RuleContractO: "rule:contract-o",
	RuleLabialSigma: "rule:stop-sigma", RuleVelarSigma: "rule:stop-sigma", RuleDentalSigma: "rule:stop-sigma",
	RuleStopTheta: "rule:stop-theta", RuleLengthen: "rule:contract-lengthening",
	RuleLiquidFuture: "rule:liquid-future", RuleLiquidAorist: "rule:liquid-aorist", RuleAor2Alpha: "rule:aor2-alpha", RuleAugSyllabic: "rule:augment-syllabic",
	RuleAugTemporal: "rule:augment-temporal", RuleCompoundAug: "rule:compound-augment",
	RuleRedup: "rule:reduplication", RuleRedupVocalic: "rule:reduplication-vocalic",
	RuleStopAssimilate: "rule:stop-assimilation",
}

var stemRuleWhy = map[string]string{
	RuleLengthen: "The short vowel at the end of the stem lengthens before the tense marker.",
	RuleStem:     "This tense is built on a different stem, which has to be learned with the verb.",
}

func block(kind, text string) content.Block {
	return content.Block{Kind: kind, Text: text, Label: content.BlockLabels[kind]}
}

// assemble builds and proves the decomposition of cell i of a paradigm.
// citation is the authored spelling (with "(ν)" notation if any).
//
// alpha selects the α endings of the first aorist for a second-aorist cell,
// as the New Testament often does (εἶπαν, ἦλθαν, εἶπας).
func assemble(p pattern, ps ParadigmSpec, i int, citation, surface string, alpha bool) (content.Decomposition, []string, error) {
	d := content.Decomposition{Surface: surface, Note: ps.Note}
	if p.Whole {
		d.WholeForm = true
		d.Blocks = []content.Block{block(content.BlockWhole, surface)}
		why := ps.Note
		if why == "" {
			why = "This form does not split into regular pieces; learn it as a unit."
		}
		d.Steps = []content.Step{{Input: surface, Output: surface, Explanation: why}}
		return d, nil, nil
	}
	c := p.Cells[i]
	if alpha {
		switch p.ID {
		case "aor2.act":
			c = alphaAct[i]
		case "aor2.mid":
			c = alphaMid[i]
		default:
			return d, nil, fmt.Errorf("@a (α endings) is only for second-aorist cells")
		}
	}
	stem, head := ps.Stem, ps.Head
	if i >= 3 {
		if ps.StemPl != "" {
			stem = ps.StemPl
		}
		if ps.HeadPl != "" {
			head = ps.HeadPl
		}
	}
	if stem == "" {
		return d, nil, fmt.Errorf("no stem")
	}
	marker := p.Marker
	if ps.Marker != nil {
		marker = *ps.Marker
	}
	var rules []string
	use := func(in, out, rule, why string) {
		d.Steps = append(d.Steps, content.Step{Input: in, Output: out, RuleID: rule, Explanation: why})
		if rule != "" {
			rules = append(rules, rule)
		}
	}

	// Blocks, in order.
	if ps.Pre != "" {
		pre := ps.Pre
		if ps.PreFrom != "" {
			pre = ps.PreFrom
		}
		d.Blocks = append(d.Blocks, block(content.BlockPreverb, pre))
	}
	if ps.Aug != "" {
		d.Blocks = append(d.Blocks, block(content.BlockAugment, ps.Aug))
	}
	if ps.Redup != "" {
		d.Blocks = append(d.Blocks, block(content.BlockReduplication, ps.Redup))
	}
	d.Blocks = append(d.Blocks, block(content.BlockStem, stem))
	if marker != "" {
		d.Blocks = append(d.Blocks, block(content.BlockTense, marker))
	}
	switch {
	case c.Fused != "":
		b := block(content.BlockEnding, c.Fused)
		b.Label = "ending"
		if c.Vowel == "" {
			b.Label = "personal ending"
		}
		d.Blocks = append(d.Blocks, b)
	default:
		if c.Vowel != "" {
			d.Blocks = append(d.Blocks, block(content.BlockVowel, c.Vowel))
		}
		if c.Ending != "" {
			d.Blocks = append(d.Blocks, block(content.BlockEnding, c.Ending))
		} else if c.Vowel == "" {
			b := block(content.BlockEnding, "–")
			b.Label = "no personal ending"
			d.Blocks = append(d.Blocks, b)
		}
	}

	if alpha {
		use("second-aorist stem + first-aorist endings", "-"+strings.ReplaceAll(c.tail(), "(ν)", ""), RuleAor2Alpha,
			"A second aorist stem, but with the α endings of the first aorist. The New Testament often prefers these; the meaning is the same.")
	}
	// 1. stem change, shown before anything is joined.
	if ps.StemFrom != "" {
		rule := ps.StemRule
		if rule == "" {
			rule = RuleStem
		}
		why := ps.StemNote
		if why == "" {
			why = stemRuleWhy[rule]
		}
		if why == "" {
			return d, nil, fmt.Errorf("stemFrom needs stemNote for rule %q", rule)
		}
		if rule == RuleLengthen {
			if err := checkLengthening(ps.StemFrom, ps.Stem); err != nil {
				return d, nil, err
			}
		}
		use(ps.StemFrom, ps.Stem, rule, why)
	}
	// 2. fused ending.
	if c.Fused != "" && c.FusedWhy != "" {
		in := c.Vowel
		if c.Ending != "" {
			if in != "" {
				in += " + "
			}
			in += c.Ending
		}
		use(in, c.Fused, "", c.FusedWhy)
	}
	// 3. augment / reduplication + stem.
	cur := ps.Aug + ps.Redup + stem
	switch {
	case head != "":
		first := ps.Aug
		rule, why := RuleAugTemporal, "A verb that begins with a vowel takes no separate ἐ: the augment lengthens that first vowel instead (temporal augment)."
		if ps.Aug == "" {
			first, rule, why = ps.Redup, RuleRedupVocalic, "A verb that begins with a vowel cannot repeat a consonant, so its reduplication lengthens the first vowel instead."
		}
		if ps.Aug != "" && ps.Redup != "" {
			first = ps.Aug + " + " + ps.Redup
		}
		if ps.HeadNote != "" {
			why = ps.HeadNote
		}
		use(first+" + "+stem, head, rule, why)
		cur = head
	default:
		if ps.Aug != "" {
			rules = append(rules, RuleAugSyllabic)
		}
		if ps.Redup != "" {
			rules = append(rules, RuleRedup)
		}
	}
	// 4. tense marker.
	switch {
	case marker == "εσ":
		use(cur+" + εσ", cur+"ε", RuleLiquidFuture, "After a liquid or nasal (λ, μ, ν, ρ) the future marker is εσ, not σ. Its σ then drops between vowels, leaving ε to contract with the ending.")
		cur += "ε"
	case marker != "":
		out, rule, why := joinMarker(cur, marker)
		if rule != "" {
			use(cur+" + "+marker, out, rule, why)
		}
		cur = out
	}
	// 5. ending.
	tail := c.tail()
	switch {
	case p.Contract && (marker == "" || marker == "εσ"):
		out, rule, why, ok := contract(cur, tail)
		if ok {
			use(cur+" + "+strings.ReplaceAll(tail, "(ν)", ""), out, rule, why)
		}
		cur = out
	case p.Athematic:
		out, rule, why, ok := assimilate(cur, c.Ending)
		if !ok {
			return d, nil, fmt.Errorf("the ending -%s cannot follow the consonant stem %s (this cell is expressed periphrastically); leave it as a gap", c.Ending, cur)
		}
		if rule != "" {
			use(cur+" + "+c.Ending, out, rule, why)
		}
		cur = out
	default:
		cur += tail
	}
	// 6. prefix.
	full := ps.Pre + cur
	if ps.Pre != "" {
		if ps.PreFrom != "" && ps.PreFrom != ps.Pre {
			why := ps.PreNote
			if why == "" {
				why = fmt.Sprintf("The prefix %s loses its final vowel before the vowel of the augment; the augment sits between prefix and stem.", ps.PreFrom)
			}
			use(ps.PreFrom+" + "+stripAccents(cur), stripAccents(full), RuleCompoundAug, why)
		} else if ps.Aug != "" || head != "" && ps.Redup == "" {
			rules = append(rules, RuleCompoundAug)
		}
	}
	// Proof: the pieces and rules must spell the authored form.
	if letters(full) != letters(citation) {
		return d, nil, fmt.Errorf("pieces assemble to %q but the authored form is %q", full, citation)
	}
	// 7. accent.
	why := "Finite verbs have a recessive accent: it sits as far from the end of the word as the length of the last syllable allows."
	for _, r := range rules {
		if r == RuleContractE || r == RuleContractA || r == RuleContractO || r == RuleLiquidFuture {
			why = "The accent is placed on the uncontracted form; when one of the two contracting vowels carried it, the accent stays on the contracted syllable."
		}
	}
	use(stripAccents(surface), surface, RuleAccent, why)
	return d, rules, nil
}

func checkLengthening(from, to string) error {
	a, ra := lastRune(from)
	b, rb := lastRune(to)
	want := map[rune]rune{'ε': 'η', 'α': 'η', 'ο': 'ω'}[a]
	if want == 0 || want != b || ra != rb {
		return fmt.Errorf("contract-lengthening %q → %q is not ε→η, α→η or ο→ω on the stem's last vowel", from, to)
	}
	return nil
}
