package authoring

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/leo-aa88/koinedidasko/internal/content"
	"github.com/leo-aa88/koinedidasko/internal/corpus"
	"github.com/leo-aa88/koinedidasko/internal/greek"
)

// Participles (ADR 0019). As for finite verbs, every spelling is authored;
// the pattern only supplies the labelled pieces, and the build proves that
// they give the authored spelling and checks each one against the text.

// ParticipleSpec is one verb of content/authoring/participles/<key>.json.
// The stem and prefix are those of the verb's own paradigm of the same tense
// and voice, which the build has already proved; they are not stated twice.
type ParticipleSpec struct {
	Verb string `json:"verb"`
	// Model marks the one verb of the pattern that has its whole paradigm.
	Model bool `json:"model,omitempty"`
	// Cells maps "m.nom.sg" to its spelling; "(ν)" marks movable nu. Every
	// cell the text attests must be here; only the model has any other.
	Cells map[string]string `json:"cells"`
}

// ncell is one gender, case and number slot of a participle pattern: the
// participle marker and the case ending, or the two as one piece (Fused).
type ncell struct {
	Marker, Ending string
	Fused, Why     string
}

func (c ncell) tail() string {
	if c.Fused != "" {
		return c.Fused
	}
	return c.Marker + c.Ending
}

// cellGroup is a set of cells taught by one concept, "pat:ptcp.pres.act:pl".
type cellGroup struct {
	ID    string
	Cells []string
}

type nominalPattern struct {
	Key, Title, Reference string
	Cells                 map[string]ncell
	Groups                []cellGroup
}

// alsoCells are the other cells spelled alike in every verb of the pattern.
func (p nominalPattern) alsoCells(cell string) []string {
	var out []string
	for _, c := range content.NominalCells {
		if c != cell && p.Cells[c].tail() == p.Cells[cell].tail() {
			out = append(out, c)
		}
	}
	return out
}

func (p nominalPattern) group(cell string) *cellGroup {
	for i := range p.Groups {
		for _, c := range p.Groups[i].Cells {
			if c == cell {
				return &p.Groups[i]
			}
		}
	}
	return nil
}

const (
	whyOn    = "The marker is -οντ-. Here it stands without an ending: the τ at the end drops, and ο lengthens to ω."
	whyOnN   = "The marker is -οντ-. Here it stands without an ending, and the τ at the end drops: no Greek word ends in τ."
	whyOusi  = "Underlying οντ + σι: ντ drops before σ and ο lengthens to ου. A movable ν may follow."
	whyPtcpA = "The accent of a participle is persistent: it stays on the syllable that has it in the masculine nominative singular, as long as the last syllable allows."
)

var nominalPatterns = map[string]nominalPattern{
	"ptcp.pres.act": {
		Key: "ptcp.pres.act", Title: "Present active participle",
		Reference: "Standard Koine paradigm; see H. W. Smyth, Greek Grammar (1920), Part II “Inflection”, on the declension of participles. Not attested forms are regular members of this pattern.",
		Cells: map[string]ncell{
			"m.nom.sg": {Fused: "ων", Why: whyOn}, "f.nom.sg": {Marker: "ουσ", Ending: "α"}, "n.nom.sg": {Fused: "ον", Why: whyOnN},
			"m.gen.sg": {Marker: "οντ", Ending: "ος"}, "f.gen.sg": {Marker: "ουσ", Ending: "ης"}, "n.gen.sg": {Marker: "οντ", Ending: "ος"},
			"m.dat.sg": {Marker: "οντ", Ending: "ι"}, "f.dat.sg": {Marker: "ουσ", Ending: "ῃ"}, "n.dat.sg": {Marker: "οντ", Ending: "ι"},
			"m.acc.sg": {Marker: "οντ", Ending: "α"}, "f.acc.sg": {Marker: "ουσ", Ending: "αν"}, "n.acc.sg": {Fused: "ον", Why: whyOnN},
			"m.nom.pl": {Marker: "οντ", Ending: "ες"}, "f.nom.pl": {Marker: "ουσ", Ending: "αι"}, "n.nom.pl": {Marker: "οντ", Ending: "α"},
			"m.gen.pl": {Marker: "οντ", Ending: "ων"}, "f.gen.pl": {Marker: "ουσ", Ending: "ων"}, "n.gen.pl": {Marker: "οντ", Ending: "ων"},
			"m.dat.pl": {Fused: "ουσι(ν)", Why: whyOusi}, "f.dat.pl": {Marker: "ουσ", Ending: "αις"}, "n.dat.pl": {Fused: "ουσι(ν)", Why: whyOusi},
			"m.acc.pl": {Marker: "οντ", Ending: "ας"}, "f.acc.pl": {Marker: "ουσ", Ending: "ας"}, "n.acc.pl": {Marker: "οντ", Ending: "α"},
		},
		Groups: []cellGroup{
			{"m", []string{"m.nom.sg"}},
			{"fn", []string{"f.nom.sg", "n.nom.sg"}},
			{"pl", []string{"m.nom.pl", "f.nom.pl", "n.nom.pl"}},
			{"acc", []string{"m.acc.sg", "f.acc.sg", "n.acc.sg", "m.acc.pl", "f.acc.pl", "n.acc.pl"}},
			{"gendat", []string{"m.gen.sg", "f.gen.sg", "n.gen.sg", "m.dat.sg", "f.dat.sg", "n.dat.sg",
				"m.gen.pl", "f.gen.pl", "n.gen.pl", "m.dat.pl", "f.dat.pl", "n.dat.pl"}},
		},
	},
}

const moodConcept = "mood:participle"

// patternGroup reads a concept id "pat:ptcp.pres.act:pl".
func patternGroup(conceptID string) (p nominalPattern, g *cellGroup, ok bool) {
	rest, ok := strings.CutPrefix(conceptID, "pat:")
	if !ok {
		return p, nil, false
	}
	key, group, _ := strings.Cut(rest, ":")
	if p, ok = nominalPatterns[key]; !ok {
		return p, nil, false
	}
	for i := range p.Groups {
		if p.Groups[i].ID == group {
			return p, &p.Groups[i], true
		}
	}
	return p, nil, false
}

// buildParticiples appends the participle forms after every indicative one.
func (b *builder) buildParticiples() {
	files, _ := filepath.Glob(filepath.Join(b.opt.AuthoringDir, "participles", "*.json"))
	sort.Strings(files)
	for _, path := range files {
		key := content.PtcpPrefix + strings.TrimSuffix(filepath.Base(path), ".json")
		p, ok := nominalPatterns[key]
		if !ok {
			b.errf("participles/%s: no such pattern", filepath.Base(path))
			continue
		}
		var specs []ParticipleSpec
		if err := decodeStrict(path, &specs); err != nil {
			b.errf("%v", err)
			continue
		}
		models, seen := 0, map[string]bool{}
		for _, ps := range specs {
			if seen[ps.Verb] {
				b.errf("%s %s: authored twice", ps.Verb, key)
				continue
			}
			seen[ps.Verb] = true
			if ps.Model {
				models++
			}
			b.participleParadigm(p, ps)
		}
		if models != 1 {
			b.errf("participles/%s: %d model verbs; a pattern has exactly one, with its whole paradigm", filepath.Base(path), models)
		}
	}
}

func (b *builder) participleParadigm(p nominalPattern, ps ParticipleSpec) {
	_, tense, voice, _ := content.SplitKey(p.Key)
	spec, la := b.specs[ps.Verb], b.audit.Lexemes[ps.Verb]
	var finite *ParadigmSpec
	for i := range spec.Paradigms {
		if spec.Paradigms[i].Key == tense+"."+voice && spec.Paradigms[i].Variant == "" {
			finite = &spec.Paradigms[i]
		}
	}
	if la == nil || finite == nil || finite.Stem == "" {
		b.errf("%s %s: the verb has no %s.%s paradigm with a stem to build on", ps.Verb, p.Key, tense, voice)
		return
	}
	id := ps.Verb + "." + p.Key
	la.Paradigms = append(la.Paradigms, p.Key)
	cand := b.cand[ps.Verb].Participle
	for c := range ps.Cells {
		if _, ok := p.Cells[c]; !ok {
			b.errf("%s: no cell %q", id, c)
		}
	}
	start := len(b.forms)
	var anchors []string
	for _, cell := range content.NominalCells {
		// The attested spellings of the cell. A vocative is spelled like the
		// nominative and counts as it.
		var attested []corpus.Attestation
		for _, cv := range defaultCorpusVoices(voice) {
			attested = append(attested, cand[tense+"."+cv+"."+cell]...)
			if strings.Contains(cell, ".nom.") {
				attested = append(attested, cand[tense+"."+cv+"."+strings.Replace(cell, ".nom.", ".voc.", 1)]...)
			}
		}
		citation, authored := ps.Cells[cell]
		if !authored {
			for _, a := range attested {
				b.errf("%s: the NT attests %s as %s (%d×, %s) but the cell is not authored", id, a.Surface, cell, a.Count, strings.Join(a.Refs, ", "))
			}
			if ps.Model {
				b.errf("%s: the model verb needs its whole paradigm; %s is missing", id, cell)
			}
			continue
		}
		sl := parseSlot(citation)
		keys := map[string]bool{}
		for _, sp := range sl.spellings {
			if !greek.IsNFC(sp) || !greek.IsGreekWord(sp) || greek.AccentCount(sp) != 1 {
				b.errf("%s.%s: %q is not one NFC Greek word with one accent", id, cell, sp)
			}
			keys[matchKey(sp, false)] = true
		}
		n, _ := content.ParseNominal(cell)
		f := content.Form{ID: id + "." + cell, LexemeID: ps.Verb, ParadigmID: id,
			Surface: sl.spellings[0], Citation: sl.citation, Aliases: sl.spellings[1:], Sense: "active", Applicability: "regular",
			English:   []string{spec.English.Ing},
			Features:  content.Features{Tense: tense, Mood: content.MoodParticiple, Voice: voice, Number: n.Number, Gender: n.Gender, Case: n.Case},
			AlsoCells: p.alsoCells(cell), Provenance: content.Provenance{Kind: "paradigm", Source: corpus.SourceNT, Pattern: p.Title}}
		for _, a := range attested {
			if !keys[matchKey(a.Surface, false)] {
				b.errf("%s.%s: the NT attests %q (%d×, %s) but the authored form is %q", id, cell, a.Surface, a.Count, strings.Join(a.Refs, ", "), citation)
				continue
			}
			pr := &f.Provenance
			pr.Kind = "attested"
			pr.Count += a.Count
			if pr.TokenID == "" {
				pr.TokenID = a.TokenID
			}
			for _, r := range a.Refs {
				if len(pr.Refs) < 3 {
					pr.Refs = append(pr.Refs, r)
				}
			}
		}
		switch {
		case f.Provenance.Kind == "attested":
			if !slices.Contains(anchors, f.Surface) {
				anchors = append(anchors, f.Surface)
			}
			la.Attested++
		case !ps.Model:
			b.errf("%s: %s (%s) is not attested; only the model verb has unattested cells", id, citation, cell)
		default:
			la.Paradigm++
		}
		d, err := assembleParticiple(p, *finite, cell, sl.citation, f.Surface)
		if err != nil {
			b.errf("%s.%s (%s): %v", id, cell, citation, err)
			continue
		}
		f.Decomposition = d
		f.ConceptIDs = []string{moodConcept, "pat:" + p.Key + ":" + p.group(cell).ID}
		if finite.StemConcept != "" {
			f.ConceptIDs = append(f.ConceptIDs, finite.StemConcept)
		}
		f.ConceptIDs = append(f.ConceptIDs, finite.Concepts...)
		b.forms = append(b.forms, f)
	}
	for i := start; i < len(b.forms); i++ {
		if f := &b.forms[i]; f.Provenance.Kind == "paradigm" {
			f.Provenance.Anchors, f.Provenance.Pattern = anchors, p.Title+". "+p.Reference
		}
	}
}

// assembleParticiple builds and proves the pieces of one participle.
func assembleParticiple(p nominalPattern, finite ParadigmSpec, cell, citation, surface string) (content.Decomposition, error) {
	d := content.Decomposition{Surface: surface}
	c := p.Cells[cell]
	if finite.Pre != "" {
		d.Blocks = append(d.Blocks, block(content.BlockPreverb, finite.Pre))
	}
	d.Blocks = append(d.Blocks, block(content.BlockStem, finite.Stem))
	if c.Fused != "" {
		bl := block(content.BlockParticiple, c.Fused)
		bl.Label = content.LabelParticipleEnding
		d.Blocks = append(d.Blocks, bl)
		d.Steps = append(d.Steps, content.Step{Input: "οντ" + map[bool]string{true: " + σι"}[strings.HasPrefix(c.Fused, "ουσι")], Output: c.Fused, Explanation: c.Why})
	} else {
		d.Blocks = append(d.Blocks, block(content.BlockParticiple, c.Marker), block(content.BlockCase, c.Ending))
	}
	full := finite.Pre + finite.Stem + c.tail()
	if letters(full) != letters(citation) {
		return d, fmt.Errorf("pieces assemble to %q but the authored form is %q", full, citation)
	}
	why := whyPtcpA
	if cell == "f.gen.pl" {
		why = "The feminine genitive plural always has a circumflex on its ending: -ῶν."
	}
	d.Steps = append(d.Steps, content.Step{Input: stripAccents(surface), Output: surface, RuleID: RuleAccent, Explanation: why})
	return d, nil
}

// describeForm names a participle's cell in lesson text.
func describeForm(f *content.Form) string {
	n, _ := content.ParseNominal(f.Features.Cell())
	return n.Describe()
}

// loadArticle reads the definite article derived by the import.
func (b *builder) loadArticle() error {
	var cells []corpus.Article
	if err := decodeStrict(filepath.Join(b.opt.CorpusDir, "article.json"), &cells); err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("%w (run `content import`)", err)
		}
		return err
	}
	have := map[string]bool{}
	for _, a := range cells {
		have[a.Cell] = true
		b.articles = append(b.articles, content.Article(a))
	}
	for _, c := range content.NominalCells {
		if !have[c] {
			b.errf("article: the corpus extract has no form for %s", c)
		}
	}
	return nil
}

// participleForToken links a participle of the text to the form it is.
func (b *builder) participleForToken(lexID string, t corpus.Token) string {
	cell := strings.Replace(t.NominalCell(), ".voc.", ".nom.", 1)
	for i := range b.forms {
		f := &b.forms[i]
		if f.LexemeID != lexID || !f.Features.IsParticiple() || f.Features.Tense != t.TenseCode() || f.Features.Cell() != cell {
			continue
		}
		for _, cv := range defaultCorpusVoices(f.Features.Voice) {
			if cv != t.VoiceCode() {
				continue
			}
			for _, sp := range f.Spellings() {
				if matchKey(sp, false) == matchKey(t.Surface, false) {
					return f.ID
				}
			}
		}
	}
	return ""
}
