package authoring

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/leo-aa88/koinedidasko/internal/content"
	"github.com/leo-aa88/koinedidasko/internal/corpus"
	"github.com/leo-aa88/koinedidasko/internal/greek"
)

// LexiconEntry is content/authoring/lexicon.json.
type LexiconEntry struct {
	ID          string   `json:"id"`
	Lemma       string   `json:"lemma"`
	Section     int      `json:"section"`
	Order       int      `json:"order"`
	NTLemma     string   `json:"ntLemma"`
	LXXLemmas   []string `json:"lxxLemmas"`
	MappingNote string   `json:"mappingNote,omitempty"`
}

// Audit is bundle/build-audit.json: what was built and from what evidence.
// AnnotationOverrideAudit is one disagreement between the course's
// classification of a form and the corpus's tag.
type AnnotationOverrideAudit struct {
	FormID      string `json:"formId"`
	CourseVoice string `json:"courseVoice"`
	content.AnnotationOverride
}

type Audit struct {
	Lexemes map[string]*LexemeAudit `json:"lexemes"`
	Totals  map[string]int          `json:"totals"`
	// ExactHeadwordIntros and ExceptionIntros partition the sixty cards.
	ExactHeadwordIntros []string `json:"exactHeadwordIntros"`
	ExceptionIntros     []string `json:"exceptionIntros"`
	// AnnotationOverrides lists every form the course classifies otherwise
	// than the corpus tags it, with the reason.
	AnnotationOverrides []AnnotationOverrideAudit `json:"annotationOverrides"`
	// ContextReadings lists every editorial reading of a shared
	// middle/passive form in a verse, beside the corpus's tag for the token.
	ContextReadings []ContextReadingAudit `json:"contextReadings"`
}

// ContextReadingAudit is one editorial reading, for the reviewer.
type ContextReadingAudit struct {
	PassageID string `json:"passageId"`
	Reference string `json:"reference"`
	Surface   string `json:"surface"`
	content.ContextReading
}

// LexemeAudit records the corpus coverage of one lexeme.
type LexemeAudit struct {
	Lemma     string   `json:"lemma"`
	Paradigms []string `json:"paradigms"`
	Attested  int      `json:"attestedForms"`
	Paradigm  int      `json:"paradigmForms"`
	// NotTaught are attested indicative cells with no authored paradigm.
	NotTaught map[string][]string `json:"attestedNotTaught,omitempty"`
	// Ignored are attested spellings deliberately left out, with reasons.
	Ignored map[string]string `json:"ignoredVariants,omitempty"`
	// Gaps are deliberate empty cells of authored paradigms, with status.
	Gaps map[string]string `json:"gaps,omitempty"`
}

// Options locate inputs and outputs.
type Options struct {
	AuthoringDir string
	CorpusDir    string
	LockPath     string
	OutDir       string
}

func decodeStrict(path string, v any) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	return nil
}

type builder struct {
	opt        Options
	lexicon    []LexiconEntry
	freq       map[string]corpus.Frequency
	cand       map[string]corpus.Candidate
	verses     map[string]corpus.Verse
	pronouns   []content.Pronoun
	articles   []content.Article
	pools      content.PoolPolicy
	lexemes    []content.Lexeme
	lexByID    map[string]*content.Lexeme
	lexByLemma map[string]string
	specs      map[string]VerbSpec
	forms      []content.Form
	formByID   map[string]*content.Form
	concepts   []content.Concept
	conceptIdx map[string]bool
	passages   []content.Passage
	passByID   map[string]*content.Passage
	sections   []content.Section
	audit      Audit
	errs       []string
	warns      []string
}

func (b *builder) errf(format string, args ...any) {
	b.errs = append(b.errs, fmt.Sprintf(format, args...))
}

// Build compiles the bundle. It returns every problem found, not just the
// first, so an author can fix a whole section in one pass.
func Build(opt Options) ([]string, error) {
	b := &builder{opt: opt, freq: map[string]corpus.Frequency{}, cand: map[string]corpus.Candidate{}, verses: map[string]corpus.Verse{},
		lexByID: map[string]*content.Lexeme{}, lexByLemma: map[string]string{}, specs: map[string]VerbSpec{},
		formByID: map[string]*content.Form{}, conceptIdx: map[string]bool{}, passByID: map[string]*content.Passage{},
		audit: Audit{Lexemes: map[string]*LexemeAudit{}, Totals: map[string]int{}}}
	if err := b.load(); err != nil {
		return nil, err
	}
	b.buildForms()
	b.buildConcepts()
	b.buildPassages()
	b.buildIntros()
	b.buildSections()
	b.assignModels()
	if len(b.errs) > 0 {
		return b.warns, fmt.Errorf("%d authoring problem(s):\n  - %s", len(b.errs), strings.Join(b.errs, "\n  - "))
	}
	return b.warns, b.write()
}

func (b *builder) load() error {
	if err := decodeStrict(filepath.Join(b.opt.AuthoringDir, "lexicon.json"), &b.lexicon); err != nil {
		return err
	}
	var freqs []corpus.Frequency
	if err := decodeStrict(filepath.Join(b.opt.CorpusDir, "frequency.json"), &freqs); err != nil {
		return err
	}
	for _, f := range freqs {
		b.freq[f.LexemeID] = f
	}
	var cands []corpus.Candidate
	if err := decodeStrict(filepath.Join(b.opt.CorpusDir, "lexical-candidates.json"), &cands); err != nil {
		return err
	}
	for _, c := range cands {
		b.cand[c.LexemeID] = c
	}
	var verses []corpus.Verse
	if err := decodeStrict(filepath.Join(b.opt.CorpusDir, "nt-verses.json"), &verses); err != nil {
		return err
	}
	for _, v := range verses {
		b.verses[v.Ref] = v
	}
	// Subject pronouns, derived by the import from the pinned New Testament.
	var pronouns []corpus.Pronoun
	if err := decodeStrict(filepath.Join(b.opt.CorpusDir, "pronouns.json"), &pronouns); err != nil {
		return fmt.Errorf("%w (run `content import`)", err)
	}
	cells, taken := map[string]bool{}, map[string]bool{}
	for _, p := range pronouns {
		cells[p.PN], taken[p.PN+"/"+p.Gender] = true, true
		b.pronouns = append(b.pronouns, content.Pronoun{PN: p.PN, Gender: p.Gender, Form: p.Form, Lemma: p.Lemma, Attested: true, Count: p.Count, Ref: p.Ref})
	}
	for _, pn := range content.PersonNumbers {
		if !cells[pn] {
			b.errf("pronouns: the corpus extract has no subject pronoun for %s", pn)
		}
	}
	// Regular forms the New Testament does not have as a subject, authored
	// with a note. An authored form can only fill a cell the corpus leaves
	// empty: where the text has the pronoun, the text is used.
	var extra []content.Pronoun
	if err := decodeStrict(filepath.Join(b.opt.AuthoringDir, "pronouns.json"), &extra); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	for _, p := range extra {
		switch {
		case taken[p.PN+"/"+p.Gender]:
			b.errf("pronouns: %s (%s %s) is authored although the corpus attests that cell; remove it", p.Form, p.PN, p.Gender)
		case p.Note == "" || p.Form == "" || p.Lemma == "" || p.Attested || p.Count != 0 || p.Ref != "" || !greek.IsGreekWord(p.Form):
			b.errf("pronouns: authored form %q needs pn, gender, form, lemma and a note saying it is not attested; it carries no count or reference", p.Form)
		default:
			taken[p.PN+"/"+p.Gender] = true
			b.pronouns = append(b.pronouns, content.Pronoun{PN: p.PN, Gender: p.Gender, Form: greek.NFC(p.Form), Lemma: p.Lemma, Note: p.Note})
		}
	}
	rank := func(p content.Pronoun) int {
		r := 0
		for i, pn := range content.PersonNumbers {
			if pn == p.PN {
				r = i * 10
			}
		}
		return r + map[string]int{"": 0, "masculine": 1, "feminine": 2, "neuter": 3}[p.Gender]
	}
	sort.SliceStable(b.pronouns, func(i, j int) bool { return rank(b.pronouns[i]) < rank(b.pronouns[j]) })
	if err := b.loadArticle(); err != nil {
		return err
	}
	files, err := filepath.Glob(filepath.Join(b.opt.AuthoringDir, "verbs", "*.json"))
	if err != nil {
		return err
	}
	sort.Strings(files)
	for _, f := range files {
		var vs []VerbSpec
		if err := decodeStrict(f, &vs); err != nil {
			return err
		}
		for _, v := range vs {
			if _, dup := b.specs[v.ID]; dup {
				return fmt.Errorf("%s: duplicate verb %q", f, v.ID)
			}
			b.specs[v.ID] = v
		}
	}
	return nil
}

// ---- forms ---------------------------------------------------------------

type slot struct {
	citation  string
	spellings []string // every accepted real spelling, displayed one first
	alpha     bool     // "@a": second-aorist stem with α endings
	voice     string   // the voice of this form (slotGroups)
	variants  []string // the authored variants, as written
}

// slotGroups splits a slot into its forms. All variants of a slot are one
// form unless formVoices gives some of them a voice of their own; then each
// voice is its own form, in the order the voices first appear.
func slotGroups(raw, paradigmVoice string, formVoices map[string]string) []slot {
	variants := strings.Split(raw, "/")
	alpha := strings.HasSuffix(variants[0], "@a")
	variants[0] = strings.TrimSuffix(variants[0], "@a")
	var order []string
	by := map[string][]string{}
	for _, v := range variants {
		voice := paradigmVoice
		if fv, ok := formVoices[v]; ok {
			voice = fv
		}
		if _, seen := by[voice]; !seen {
			order = append(order, voice)
		}
		by[voice] = append(by[voice], v)
	}
	var out []slot
	for gi, voice := range order {
		sl := parseSlot(strings.Join(by[voice], "/"))
		sl.voice, sl.variants, sl.alpha = voice, by[voice], alpha && gi == 0
		out = append(out, sl)
	}
	return out
}

func parseSlot(s string) slot {
	var sl slot
	variants := strings.Split(s, "/")
	if strings.HasSuffix(variants[0], "@a") {
		sl.alpha = true
		variants[0] = strings.TrimSuffix(variants[0], "@a")
	}
	sl.citation = variants[0]
	for vi, v := range variants {
		ex := greek.ExpandMovableNu(v)
		if len(ex) == 2 && vi == 0 {
			ex[0], ex[1] = ex[1], ex[0] // display the spelling with ν, the usual NT form
		}
		sl.spellings = append(sl.spellings, ex...)
	}
	return sl
}

// pkey is the paradigm's key within its verb, including any variant.
func pkey(ps ParadigmSpec) string {
	if ps.Variant != "" {
		return ps.Key + "~" + ps.Variant
	}
	return ps.Key
}

func defaultCorpusVoices(v string) []string {
	if v == content.VoiceMP {
		return []string{content.VoiceMiddle, content.VoicePassive}
	}
	return []string{v}
}

func matchKey(s string, enclitic bool) string {
	if enclitic {
		return greek.LetterKey(s)
	}
	return greek.AccentKey(greek.DropEncliticAccent(s))
}

func (b *builder) buildForms() {
	for _, le := range b.lexicon {
		spec, ok := b.specs[le.ID]
		if !ok {
			b.warns = append(b.warns, fmt.Sprintf("lexeme %s (%s) has no authored verb spec yet", le.ID, le.Lemma))
			continue
		}
		fr, ok := b.freq[le.ID]
		if !ok || !fr.NT.Complete || !fr.LXX.Complete {
			b.errf("lexeme %s: missing or incomplete corpus counts; run `content import`", le.ID)
			continue
		}
		lx := content.Lexeme{ID: le.ID, Lemma: le.Lemma, Section: le.Section, Order: le.Order, Glosses: spec.Glosses,
			FirstPerson: spec.FirstPerson, HeadwordNote: spec.HeadwordNote, SenseNote: spec.SenseNote, MorphClass: spec.MorphClass,
			Frequency: content.Frequency{
				NT:  content.Count{SourceID: fr.NT.SourceID, Lemma: fr.NT.Lemma, Count: fr.NT.Count},
				LXX: content.Count{SourceID: fr.LXX.SourceID, Lemma: strings.Join(fr.LXX.Lemmas, ", "), Count: fr.LXX.Count, Note: le.MappingNote},
			}}
		la := &LexemeAudit{Lemma: le.Lemma, NotTaught: map[string][]string{}, Ignored: map[string]string{}, Gaps: map[string]string{}}
		b.audit.Lexemes[le.ID] = la
		cand := b.cand[le.ID]
		// authored spellings per corpus cell, across all paradigms.
		type claim struct {
			keys     map[string]bool
			enclitic bool
			formID   string
		}
		claims := map[string][]*claim{} // corpus cell key -> claims
		claimedTV := map[string]bool{}
		for _, ps := range spec.Paradigms {
			tense, voice, ok := strings.Cut(ps.Key, ".")
			p, pok := patterns[ps.Pattern]
			if !ok || !pok {
				b.errf("%s %s: unknown key or pattern %q", le.ID, ps.Key, ps.Pattern)
				continue
			}
			if p.Tense != tense || p.Voice != voice {
				b.errf("%s %s: pattern %s is %s.%s", le.ID, ps.Key, ps.Pattern, p.Tense, p.Voice)
				continue
			}
			slots := strings.Fields(ps.Forms)
			if len(slots) != 6 {
				b.errf("%s %s: %d form slots, want 6", le.ID, ps.Key, len(slots))
				continue
			}
			sense := ps.Sense
			if sense == "" {
				sense = map[string]string{content.VoiceActive: "active", content.VoiceMiddle: "active", content.VoicePassive: "passive", content.VoiceMP: "passive"}[voice]
			}
			if len(ps.En) != 0 && len(ps.En) != 6 {
				b.errf("%s %s: \"en\" needs 6 glosses", le.ID, ps.Key)
				continue
			}
			// A form answers to the corpus cells of its own voice (act→act,
			// mid→mid, pas→pas, mp→mid+pas). A spelling the corpus tags
			// otherwise needs an explicit annotation override.
			cvs := defaultCorpusVoices(voice)
			la.Paradigms = append(la.Paradigms, pkey(ps))
			anchors := []string{}
			var made []*content.Form
			usedVoices, usedOverrides := map[string]bool{}, map[int]bool{}
			for i, raw := range slots {
				pn := content.PersonNumbers[i]
				var cellKeys []string
				for _, cv := range cvs {
					cellKeys = append(cellKeys, tense+"."+cv+"."+pn)
					claimedTV[tense+"."+cv] = true
				}
				if raw == "-" {
					status := "unattested: not taught"
					for _, ck := range cellKeys {
						if len(cand.Indicative[ck]) > 0 {
							reason, ok := ps.Gaps[pn]
							if !ok {
								b.errf("%s %s %s: the NT attests %s but the slot is a gap; author the form or give a \"gaps\" reason", le.ID, ps.Key, pn, cand.Indicative[ck][0].Surface)
							}
							status = "attested, deliberately not taught: " + reason
						}
					}
					if r, ok := ps.Gaps[pn]; ok && !strings.HasPrefix(status, "attested") {
						status = r
					}
					la.Gaps[pkey(ps)+"."+pn] = status
					continue
				}
				// A slot is normally one form. Where a spelling carries a voice
				// of its own (formVoices: εἰμί's ἤμην and ἤμεθα are middle in an
				// otherwise active imperfect), each voice is a form of its own
				// inside this same paradigm, never a second paradigm.
				for gi, sl := range slotGroups(raw, voice, ps.FormVoices) {
					gv := sl.voice
					own := gv != voice
					for _, v := range sl.variants {
						usedVoices[v] = true
					}
					if own && content.VoiceNames[gv] == "" {
						b.errf("%s %s %s: formVoices gives %q the unknown voice %q", le.ID, ps.Key, pn, sl.citation, gv)
						continue
					}
					for _, sp := range sl.spellings {
						if !greek.IsNFC(sp) || !greek.IsGreekWord(sp) {
							b.errf("%s %s %s: %q is not an NFC Greek word", le.ID, ps.Key, pn, sp)
						}
						if n := greek.AccentCount(sp); n != 1 && !ps.Enclitic {
							b.errf("%s %s %s: %q has %d accents, want 1", le.ID, ps.Key, pn, sp, n)
						}
					}
					id, gsense := le.ID+"."+pkey(ps)+"."+pn, sense
					if own {
						id = le.ID + "." + strings.Replace(pkey(ps), ps.Key, tense+"."+gv, 1) + "." + pn
						if ps.Sense == "" {
							gsense = map[string]string{content.VoiceActive: "active", content.VoiceMiddle: "active", content.VoicePassive: "passive", content.VoiceMP: "passive"}[gv]
						}
					}
					f := content.Form{ID: id, LexemeID: le.ID, ParadigmID: le.ID + "." + pkey(ps),
						Surface: sl.spellings[0], Citation: sl.citation, Aliases: sl.spellings[1:], Sense: gsense,
						Features:   content.Features{Tense: tense, Mood: content.MoodIndicative, Voice: gv, Number: map[bool]string{true: "singular", false: "plural"}[i < 3]},
						Provenance: content.Provenance{Kind: "paradigm", Source: corpus.SourceNT, Pattern: p.Title, Enclitic: ps.Enclitic}}
					f.Features.Person = i%3 + 1
					switch {
					case p.Whole:
						f.Applicability = "irregular"
					case gv != content.VoiceActive && gsense == "active":
						f.Applicability = "deponent"
					default:
						f.Applicability = "regular"
					}
					// English.
					if len(ps.En) == 6 {
						f.English = splitGlosses(ps.En[i])
					} else if en, err := english(spec.English, tense, gsense, i); err != nil {
						b.errf("%s %s %s: %v", le.ID, ps.Key, pn, err)
					} else {
						f.English = en
					}
					// Decomposition, proven against the authored spelling.
					d, rules, err := assemble(p, ps, i, sl.citation, f.Surface, sl.alpha)
					if err != nil {
						b.errf("%s %s %s (%s): %v", le.ID, ps.Key, pn, sl.citation, err)
						continue
					}
					f.Decomposition = d
					seen := map[string]bool{}
					addC := func(c string) {
						if c != "" && !seen[c] {
							seen[c] = true
							f.ConceptIDs = append(f.ConceptIDs, c)
						}
					}
					if !p.Whole {
						addC("pat:" + p.ID + ":" + pn[1:])
					} else if ps.StemConcept == "" {
						b.errf("%s %s: an irregular (whole) paradigm needs a stemConcept that a lesson teaches", le.ID, ps.Key)
					}
					for _, r := range rules {
						addC(ruleConcept[r])
					}
					addC(ps.StemConcept)
					for _, c := range ps.Concepts {
						addC(c)
					}
					if own {
						if ps.VoiceConcept == "" {
							b.errf("%s %s: formVoices needs a voiceConcept that a lesson teaches", le.ID, ps.Key)
						}
						if gi == 0 {
							// The only form of its cell: the paradigm's own lesson
							// teaches it as a word; its voice waits for the concept.
							f.VoiceConceptID = ps.VoiceConcept
						} else {
							// A second form of the cell is introduced with its voice.
							addC(ps.VoiceConcept)
						}
					}
					// Corpus evidence for this form: attestation in the cells
					// its own voice answers to.
					gcells := cellKeys
					if own {
						gcells = nil
						for _, cv := range defaultCorpusVoices(gv) {
							gcells = append(gcells, tense+"."+cv+"."+pn)
							claimedTV[tense+"."+cv] = true
						}
					}
					keys := map[string]bool{}
					for _, sp := range sl.spellings {
						keys[matchKey(sp, ps.Enclitic)] = true
					}
					attest := func(ck string, keys map[string]bool) int {
						n := 0
						for _, a := range cand.Indicative[ck] {
							if keys[matchKey(a.Surface, ps.Enclitic)] {
								n += a.Count
								f.Provenance.Kind = "attested"
								f.Provenance.Count += a.Count
								if f.Provenance.TokenID == "" {
									f.Provenance.TokenID = a.TokenID
								}
								for _, r := range a.Refs {
									if len(f.Provenance.Refs) < 3 {
										f.Provenance.Refs = append(f.Provenance.Refs, r)
									}
								}
							}
						}
						claims[ck] = append(claims[ck], &claim{keys: keys, enclitic: ps.Enclitic, formID: f.ID})
						return n
					}
					for _, ck := range gcells {
						attest(ck, keys)
					}
					// Annotation overrides: the corpus attests the spelling but
					// tags it with a voice the course does not give it. The
					// attestation counts; the disagreement is recorded, with its
					// reason, and never silently absorbed.
					for oi, o := range ps.AnnotationOverrides {
						mine := false
						for _, v := range sl.variants {
							mine = mine || v == o.Spelling
						}
						if !mine {
							continue
						}
						usedOverrides[oi] = true
						compatible := false
						for _, cv := range defaultCorpusVoices(gv) {
							compatible = compatible || cv == o.CorpusVoice
						}
						switch {
						case o.Reason == "" || content.VoiceNames[o.CorpusVoice] == "":
							b.errf("%s %s %s: the annotation override for %s needs a corpus voice and a reason", le.ID, ps.Key, pn, o.Spelling)
							continue
						case compatible:
							b.errf("%s %s %s: the annotation override for %s is not needed: the course already teaches it as %s", le.ID, ps.Key, pn, o.Spelling, content.VoiceNames[gv])
							continue
						}
						ck := tense + "." + o.CorpusVoice + "." + pn
						claimedTV[tense+"."+o.CorpusVoice] = true
						n := attest(ck, map[string]bool{matchKey(o.Spelling, ps.Enclitic): true})
						if n == 0 {
							b.errf("%s %s %s: the annotation override for %s is stale: the corpus has no %s token with that spelling", le.ID, ps.Key, pn, o.Spelling, content.VoiceNames[o.CorpusVoice])
							continue
						}
						ov := content.AnnotationOverride{Spelling: o.Spelling, CorpusVoice: o.CorpusVoice, Count: n, Reason: o.Reason}
						f.Provenance.Overrides = append(f.Provenance.Overrides, ov)
						b.audit.AnnotationOverrides = append(b.audit.AnnotationOverrides, AnnotationOverrideAudit{FormID: f.ID, CourseVoice: gv, AnnotationOverride: ov})
					}
					if f.Provenance.Kind == "attested" {
						anchors = append(anchors, f.Surface)
						la.Attested++
					} else {
						la.Paradigm++
					}
					b.forms = append(b.forms, f)
					made = append(made, &b.forms[len(b.forms)-1])
				}
			}
			for v := range ps.FormVoices {
				if !usedVoices[v] {
					b.errf("%s %s: formVoices names %q, which is not a spelling of this paradigm", le.ID, ps.Key, v)
				}
			}
			for oi, o := range ps.AnnotationOverrides {
				if !usedOverrides[oi] {
					b.errf("%s %s: the annotation override names %q, which is not a spelling of this paradigm", le.ID, ps.Key, o.Spelling)
				}
			}
			if len(anchors) == 0 && ps.Unanchored == "" {
				b.errf("%s %s: no cell of this paradigm is attested in the NT; drop it or justify it with \"unanchored\"", le.ID, ps.Key)
			}
			// Unattested cells cite the attested sister forms that anchor the stem.
			start := len(b.forms) - len(made)
			for j := start; j < len(b.forms); j++ {
				if b.forms[j].Provenance.Kind == "paradigm" {
					b.forms[j].Provenance.Anchors = anchors
					if len(anchors) == 0 {
						b.forms[j].Provenance.Anchors = []string{"unanchored: " + ps.Unanchored}
					}
					b.forms[j].Provenance.Pattern = p.Title + ". " + p.Reference
				}
			}
			for k, why := range ps.Ignore {
				la.Ignored[ps.Key+"."+k] = why
			}
		}
		// Reverse check: every attested spelling of a claimed cell must be authored.
		var keys []string
		for k := range cand.Indicative {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, ck := range keys {
			parts := strings.Split(ck, ".")
			tv := parts[0] + "." + parts[1]
			if !claimedTV[tv] {
				for _, a := range cand.Indicative[ck] {
					la.NotTaught[ck] = append(la.NotTaught[ck], a.Surface)
				}
				continue
			}
			for _, a := range cand.Indicative[ck] {
				found := false
				for _, c := range claims[ck] {
					if c.keys[matchKey(a.Surface, c.enclitic)] {
						found = true
					}
				}
				if found {
					continue
				}
				ignored := false
				for _, ps := range spec.Paradigms {
					if _, ok := ps.Ignore[parts[2]+":"+a.Surface]; ok && strings.HasPrefix(ps.Key, parts[0]+".") {
						ignored = true
					}
				}
				if !ignored {
					b.errf("%s %s: the NT attests %q (%d×, %s) but no authored form matches; fix the paradigm, add it as a variant (a/b) or record it under \"ignore\"", le.ID, ck, a.Surface, a.Count, strings.Join(a.Refs, ", "))
				}
			}
		}
		if len(la.NotTaught) == 0 {
			la.NotTaught = nil
		}
		b.lexemes = append(b.lexemes, lx)
	}
	b.buildParticiples()
	for i := range b.lexemes {
		b.lexByID[b.lexemes[i].ID] = &b.lexemes[i]
		b.lexByLemma[b.lexemes[i].Lemma] = b.lexemes[i].ID
	}
	for i := range b.forms {
		if _, dup := b.formByID[b.forms[i].ID]; dup {
			b.errf("duplicate form id %s", b.forms[i].ID)
		}
		b.formByID[b.forms[i].ID] = &b.forms[i]
	}
	// Principal parts, from forms that exist.
	kinds := []struct {
		kind string
		keys []string
	}{
		{"present", []string{"pres.act", "pres.mp"}}, {"future", []string{"fut.act", "fut.mid"}},
		{"aorist", []string{"aor.act", "aor.mid"}}, {"perfect active", []string{"perf.act"}},
		{"perfect middle/passive", []string{"perf.mp"}}, {"aorist passive", []string{"aor.pas"}},
	}
	for i := range b.lexemes {
		lx := &b.lexemes[i]
		lx.Parts = []content.PrincipalPart{}
		for _, k := range kinds {
			for _, key := range k.keys {
				if f, ok := b.formByID[lx.ID+"."+key+".1sg"]; ok {
					lx.Parts = append(lx.Parts, content.PrincipalPart{Kind: k.kind, Surface: f.Surface, FormID: f.ID, Status: f.Provenance.Kind})
					break
				}
			}
		}
	}
}

func splitGlosses(s string) []string {
	var out []string
	for _, g := range strings.Split(s, "|") {
		if g = strings.TrimSpace(g); g != "" {
			out = append(out, g)
		}
	}
	return out
}

// ---- concepts ------------------------------------------------------------

func (b *builder) buildConcepts() {
	var specs []ConceptSpec
	if err := decodeStrict(filepath.Join(b.opt.AuthoringDir, "concepts.json"), &specs); err != nil {
		b.errf("%v", err)
		return
	}
	reviewable := map[string]bool{"pattern": true, "rule": true, "stem": true}
	for _, cs := range specs {
		if len(cs.Explanation) == 0 || cs.Title == "" {
			b.errf("concept %s: needs a title and an explanation", cs.ID)
		}
		var examples []string
		for _, ex := range cs.Examples {
			lexID, _, _ := strings.Cut(ex, ".")
			switch _, authored := b.specs[lexID]; {
			case b.formByID[ex] != nil:
				examples = append(examples, ex)
			case !authored:
				b.warns = append(b.warns, fmt.Sprintf("concept %s: example %s skipped until its verb is authored", cs.ID, ex))
			default:
				b.errf("concept %s: example form %q does not exist", cs.ID, ex)
			}
		}
		cs.Examples = examples
		if p, g, ok := patternGroup(cs.ID); ok {
			// The last line lists the forms, as a finite pattern's lists its
			// endings; the lesson shows the table instead.
			var ends []string
			for _, c := range g.Cells {
				n, _ := content.ParseNominal(c)
				ends = append(ends, "-"+p.Cells[c].tail()+" ("+n.Describe()+")")
			}
			b.addConcept(content.Concept{ID: cs.ID, Type: cs.Type, Title: cs.Title, Prereqs: cs.Prereqs,
				Explanation: append(append([]string{}, cs.Explanation...), "Endings: "+strings.Join(ends, ", ")+"."), ExampleFormIDs: cs.Examples, ReviewEligible: true})
			continue
		}
		if cs.Type == "pattern" {
			p, ok := patterns[strings.TrimPrefix(cs.ID, "pat:")]
			if !ok {
				b.errf("concept %s: no such pattern", cs.ID)
				continue
			}
			for h, half := range []string{"sg", "pl"} {
				var ends []string
				for i := h * 3; i < h*3+3; i++ {
					ends = append(ends, "-"+p.Marker+p.Cells[i].tail()+" ("+subjects[i]+")")
				}
				expl := append([]string{}, cs.Explanation...)
				if half == "pl" {
					expl = cs.ExplanationPl
					if len(expl) == 0 {
						expl = []string{"The same pattern, now with the plural endings."}
					}
				}
				expl = append(expl, map[string]string{"sg": "Singular", "pl": "Plural"}[half]+" endings: "+strings.Join(ends, ", ")+".")
				var ex []string
				for _, e := range cs.Examples {
					if f := b.formByID[e]; f != nil && (f.Features.Number == "plural") == (half == "pl") {
						ex = append(ex, e)
					}
				}
				pre := append([]string{}, cs.Prereqs...)
				if half == "pl" {
					pre = append(pre, cs.ID+":sg")
				}
				b.addConcept(content.Concept{ID: cs.ID + ":" + half, Type: "pattern", Title: cs.Title + " — " + map[string]string{"sg": "singular", "pl": "plural"}[half],
					Prereqs: pre, Explanation: expl, ExampleFormIDs: ex, ReviewEligible: true})
			}
			continue
		}
		b.addConcept(content.Concept{ID: cs.ID, Type: cs.Type, Title: cs.Title, Prereqs: cs.Prereqs, Explanation: cs.Explanation,
			ExampleFormIDs: cs.Examples, ReviewEligible: reviewable[cs.Type]})
	}
	// A verb-specific stem or irregular paradigm is its own small concept:
	// its explanation is the paradigm's authored note, shown with the forms.
	for _, le := range b.lexicon {
		for _, ps := range b.specs[le.ID].Paradigms {
			id := ps.StemConcept
			if id == "" || b.conceptIdx[id] || !(strings.HasPrefix(id, "stem:") || strings.HasPrefix(id, "irr:")) {
				continue
			}
			note := ps.Note
			if note == "" {
				note = ps.StemNote
			}
			if note == "" {
				note = ps.HeadNote
			}
			var first *content.Form
			for _, pn := range content.PersonNumbers {
				if first == nil {
					first = b.formByID[le.ID+"."+pkey(ps)+"."+pn]
				}
			}
			if note == "" || first == nil {
				b.errf("%s %s: stemConcept %s needs a note and at least one form to be explained", le.ID, ps.Key, id)
				continue
			}
			tense, _, _ := strings.Cut(ps.Key, ".")
			b.addConcept(content.Concept{ID: id, Type: "stem", Title: le.Lemma + ": " + content.TenseNames[tense] + " " + first.Surface,
				Explanation: []string{note}, ExampleFormIDs: []string{first.ID}, ReviewEligible: true})
		}
	}
	for _, f := range b.forms {
		for _, c := range f.ConceptIDs {
			if !b.conceptIdx[c] {
				b.errf("form %s requires concept %q, which concepts.json does not define", f.ID, c)
				b.conceptIdx[c] = true // report once
			}
		}
	}
}

func (b *builder) addConcept(c content.Concept) {
	if b.conceptIdx[c.ID] {
		b.errf("duplicate concept %s", c.ID)
		return
	}
	b.conceptIdx[c.ID] = true
	b.concepts = append(b.concepts, c)
}

// ---- passages ------------------------------------------------------------

func splitPos(s string) (ref string, pos int, err error) {
	r, p, ok := strings.Cut(s, "!")
	if !ok {
		return "", 0, fmt.Errorf("position %q is not REF!n", s)
	}
	pos, err = strconv.Atoi(p)
	return r, pos, err
}

var personNum = map[string]int{"first": 1, "second": 2, "third": 3}

func (b *builder) buildPassages() {
	var specs []PassageSpec
	if err := decodeStrict(filepath.Join(b.opt.AuthoringDir, "passages.json"), &specs); err != nil {
		b.errf("%v", err)
		return
	}
	specs = append(specs, b.poolSpecs()...)
	byTarget := map[string]string{} // highlighted token -> passage
	for _, ps := range specs {
		p := content.Passage{ID: ps.ID, CorpusID: corpus.SourceNT, Reference: ps.Reference, Verses: ps.Verses, Use: ps.Use,
			VerseSHA256: map[string]string{}, Translation: strings.TrimSpace(ps.Translation), TranslationNote: ps.Note,
			Credits: "Greek text: SBLGNT via MACULA Greek (CC BY 4.0). English: original teaching translation."}
		if p.Translation == "" || p.Reference == "" || len(ps.Verses) == 0 {
			b.errf("passage %s: reference, verses and translation are required", ps.ID)
			continue
		}
		var all []corpus.Token
		missing := false
		for _, r := range ps.Verses {
			v, ok := b.verses[r]
			if !ok {
				b.errf("passage %s: verse %s is not in content/corpus/nt-verses.json; run `content import`", ps.ID, r)
				missing = true
				continue
			}
			p.VerseSHA256[r] = v.SHA256
			all = append(all, v.Tokens...)
		}
		if missing {
			continue
		}
		index := func(pos string) int {
			r, n, err := splitPos(pos)
			if err != nil {
				b.errf("passage %s: %v", ps.ID, err)
				return -1
			}
			for i, t := range all {
				if t.Ref == r && t.Pos == n {
					return i
				}
			}
			b.errf("passage %s: no token at %s", ps.ID, pos)
			return -1
		}
		from, to := 0, len(all)-1
		if ps.From != "" {
			from = index(ps.From)
		}
		if ps.To != "" {
			to = index(ps.To)
		}
		ti := index(ps.Target)
		if from < 0 || to < 0 || ti < 0 || from > to || ti < from || ti > to {
			b.errf("passage %s: bad excerpt bounds or target outside the excerpt", ps.ID)
			continue
		}
		p.IsExcerpt = from > 0 || to < len(all)-1
		if ps.Use == content.UsePool && p.IsExcerpt {
			p.Reference += " (excerpt)"
		}
		// One passage per highlighted word: a verse already in the course
		// with this word highlighted is reused, never authored again.
		if other, dup := byTarget[all[ti].ID]; dup {
			b.errf("passage %s: %s already highlights the same word; reuse it", ps.ID, other)
			continue
		}
		byTarget[all[ti].ID] = ps.ID
		glossAt := map[int]string{}
		for pos, g := range ps.Glosses {
			if gi := index(pos); gi >= 0 {
				glossAt[gi] = g
			}
		}
		for i := from; i <= to; i++ {
			t := all[i]
			pt := content.PassageToken{ID: t.ID, Surface: t.Surface, After: t.After, Verse: t.Ref, Gloss: glossAt[i]}
			if t.Class == "verb" {
				pt.Analysis = &content.Analysis{Lemma: t.Lemma, Tense: t.TenseCode(), Voice: t.VoiceCode(), Mood: t.Mood, Person: personNum[t.Person], Number: t.Number, Gender: t.Gender, Case: t.Case}
			}
			if i == ti {
				p.TargetTokenIDs = []string{t.ID}
				if t.Class != "verb" {
					b.errf("passage %s: target %s is not a verb", ps.ID, t.Surface)
				} else {
					pt.FormID = b.formForToken(t)
				}
			}
			p.Tokens = append(p.Tokens, pt)
		}
		if ps.Reading != nil {
			b.contextReading(&p, ps.Reading)
		}
		if _, dup := b.passByID[p.ID]; dup {
			b.errf("duplicate passage %s", p.ID)
			continue
		}
		b.passages = append(b.passages, p)
	}
	for i := range b.passages {
		b.passByID[b.passages[i].ID] = &b.passages[i]
	}
}

// contextReading attaches an editorial reading to a passage. It is accepted
// only for a target that is a shared middle/passive form of a verb that has
// both readings, and only with a reason: an interpretation question is graded
// against it, so it must be someone's stated judgement and never a default.
func (b *builder) contextReading(p *content.Passage, rs *ReadingSpec) {
	tok := p.Token(p.TargetTokenIDs[0])
	var f *content.Form
	for i := range b.forms {
		if b.forms[i].ID == tok.FormID {
			f = &b.forms[i]
		}
	}
	reason := strings.TrimSpace(rs.Reason)
	switch {
	case f == nil || tok.Analysis == nil:
		b.errf("passage %s: a reading needs a target that is a studied form", p.ID)
	case f.Features.Voice != content.VoiceMP:
		b.errf("passage %s: %s is %s in form; a reading is only for a shared middle/passive form", p.ID, tok.Surface, content.VoiceNames[f.Features.Voice])
	case f.Applicability == "deponent":
		b.errf("passage %s: %s has no passive reading to weigh (middle in form, active in meaning)", p.ID, tok.Surface)
	case rs.Voice != content.ReadingMiddle && rs.Voice != content.ReadingPassive && rs.Voice != content.ReadingEither:
		b.errf("passage %s: reading voice %q; want \"mid\", \"pas\" or \"either\"", p.ID, rs.Voice)
	case len(reason) < 20:
		b.errf("passage %s: a reading needs its reason, in a sentence a learner can follow", p.ID)
	default:
		p.Reading = &content.ContextReading{Voice: rs.Voice, Reason: reason, CorpusVoice: tok.Analysis.Voice}
		b.audit.ContextReadings = append(b.audit.ContextReadings, ContextReadingAudit{PassageID: p.ID, Reference: p.Reference, Surface: tok.Surface, ContextReading: *p.Reading})
	}
}

// checkScope holds a lesson's focus to its own tense (ADR 0013). A paradigm
// of another tense may be in the focus only if the lesson declares it as an
// explicit comparison, or if the lesson introduces verbs, whose forms it then
// covers in every tense listed. A reading lesson or a challenge has no verbs
// of its own, so every other tense it reaches into is declared.
//
// It also requires a regular lesson to declare which verbs it practises
// (ADR 0018). There is no default.
func (b *builder) checkScope(sec *content.Section, l *content.Lesson) {
	switch v := l.Practice.Verbs; {
	case l.Kind != content.LessonOrdinary && v != "":
		b.errf("lesson %s: \"verbs\" is for regular lessons; the scope of a reading lesson or a challenge is its focus", l.ID)
	case l.Kind == content.LessonOrdinary && v != content.VerbsOwn && v != content.VerbsTaught:
		b.errf("lesson %s: \"verbs\" is %q; declare %q (the lesson's own verbs) or %q (every verb taught so far)", l.ID, v, content.VerbsOwn, content.VerbsTaught)
	}
	focus, compare := map[string]bool{}, map[string]bool{}
	for _, k := range l.Practice.FocusParadigms {
		focus[k] = true
	}
	for _, k := range l.Practice.CompareParadigms {
		compare[k] = true
		switch {
		case !focus[k]:
			b.errf("lesson %s: compares %s, which is not in its focus", l.ID, k)
		case sec.Owns(k):
			b.errf("lesson %s: %s is the lesson's own tense, not a comparison", l.ID, k)
		}
	}
	introduces := l.Kind == content.LessonOrdinary && len(l.IntroLexemeIDs) > 0
	for _, k := range l.Practice.FocusParadigms {
		if !sec.Owns(k) && !compare[k] && !introduces {
			b.errf("lesson %s: focus reaches into another tense (%s) without declaring the comparison; list it under \"compare\" if the lesson teaches it, or remove it", l.ID, k)
		}
	}
}

// formForToken links a corpus token to the studied form it instantiates:
// same lexeme, same tense, person and number, a compatible voice and the
// same spelling. It returns "" when the inventory has no such form.
func (b *builder) formForToken(t corpus.Token) string {
	lexID, ok := b.lexByLemma[t.Lemma]
	if ok && t.Mood == content.MoodParticiple {
		return b.participleForToken(lexID, t)
	}
	if !ok || t.Mood != content.MoodIndicative {
		return ""
	}
	for i := range b.forms {
		f := &b.forms[i]
		if f.LexemeID != lexID || f.Features.IsParticiple() || f.Features.Tense != t.TenseCode() || f.Features.PN() != t.PersonNumber() {
			continue
		}
		for _, ps := range b.specs[lexID].Paradigms {
			if lexID+"."+pkey(ps) != f.ParadigmID {
				continue
			}
			cvs := defaultCorpusVoices(f.Features.Voice)
			voiceOK := false
			for _, cv := range cvs {
				voiceOK = voiceOK || cv == t.VoiceCode()
			}
			for _, sp := range append([]string{f.Surface}, f.Aliases...) {
				if matchKey(sp, ps.Enclitic) != matchKey(t.Surface, ps.Enclitic) {
					continue
				}
				if voiceOK {
					return f.ID
				}
				// The corpus tags this spelling with a voice the course
				// deliberately does not follow (an annotation override).
				for _, o := range f.Provenance.Overrides {
					if o.CorpusVoice == t.VoiceCode() && matchKey(o.Spelling, ps.Enclitic) == matchKey(t.Surface, ps.Enclitic) {
						return f.ID
					}
				}
			}
		}
	}
	return ""
}

func (b *builder) buildIntros() {
	for i := range b.lexemes {
		lx := &b.lexemes[i]
		spec := b.specs[lx.ID]
		p := b.passByID[spec.Intro.Passage]
		if p == nil {
			b.errf("lexeme %s: intro passage %q does not exist", lx.ID, spec.Intro.Passage)
			continue
		}
		if p.Use != "intro" {
			b.errf("lexeme %s: passage %s is not marked use=intro", lx.ID, p.ID)
		}
		var target *content.PassageToken
		for j := range p.Tokens {
			if p.Tokens[j].ID == p.TargetTokenIDs[0] {
				target = &p.Tokens[j]
			}
		}
		if target.Analysis == nil || target.Analysis.Lemma != b.freq[lx.ID].NT.Lemma {
			b.errf("lexeme %s: intro target %s is not a token of this lemma", lx.ID, target.Surface)
			continue
		}
		if b.formByID[spec.Intro.Worked] == nil || b.formByID[spec.Intro.Worked].LexemeID != lx.ID {
			b.errf("lexeme %s: intro worked form %q is not a form of this verb", lx.ID, spec.Intro.Worked)
		}
		lx.Intro = content.LexemeIntro{PassageID: p.ID, TargetTokenID: target.ID, WorkedFormID: spec.Intro.Worked}
		a := target.Analysis
		exact := greek.AccentKey(target.Surface) == greek.AccentKey(lx.Lemma) && a.Mood == "indicative" && a.Person == 1 && a.Number == "singular"
		// Every indicative token spelled like the headword, over the whole corpus.
		var hits []corpus.HeadwordHit
		var homographs []string
		for _, h := range b.cand[lx.ID].Headword {
			if strings.Contains(h.Analysis, "indicative first singular") {
				hits = append(hits, h)
			} else {
				homographs = append(homographs, h.Ref+" ("+h.Analysis+")")
			}
		}
		switch {
		case exact:
			lx.Intro.ExactHeadword = true
			b.audit.ExactHeadwordIntros = append(b.audit.ExactHeadwordIntros, lx.ID)
		case len(hits) > 0:
			b.errf("lexeme %s: the dictionary form %s is attested (%s …) but the intro passage highlights %s; use an exact-headword passage", lx.ID, lx.Lemma, hits[0].Ref, target.Surface)
		default:
			if spec.Intro.Difference == "" || spec.Intro.Explanation == "" {
				b.errf("lexeme %s: no indicative token spelled %s exists in the NT; the closest-form exception needs intro.difference and intro.explanation", lx.ID, lx.Lemma)
			}
			nq := fmt.Sprintf("Queried all %d tokens of the lemma %s in %s for the spelling %s (case and contextual grave/acute folded): 0 indicative first-person-singular tokens.",
				b.freq[lx.ID].NT.Count, b.freq[lx.ID].NT.Lemma, corpus.SourceNT, lx.Lemma)
			if len(homographs) > 0 {
				nq += " Same-spelled tokens with a different analysis exist and were not used: " + strings.Join(homographs, "; ") + "."
			}
			an := strings.TrimSpace(fmt.Sprintf("%s %s %s", content.TenseNames[a.Tense], content.VoiceNames[a.Voice], a.Mood))
			if a.Person > 0 {
				an += fmt.Sprintf(", %s", content.PersonNumberNames[fmt.Sprintf("%d%s", a.Person, map[string]string{"singular": "sg", "plural": "pl"}[a.Number])])
			}
			lx.Intro.Exception = &content.HeadwordException{NegativeQuery: nq, ShownForm: greek.Citation(target.Surface), ShownAnalysis: an,
				Difference: spec.Intro.Difference, Explanation: spec.Intro.Explanation}
			b.audit.ExceptionIntros = append(b.audit.ExceptionIntros, lx.ID)
		}
	}
}

// ---- sections ------------------------------------------------------------

func (b *builder) buildSections() {
	conceptByID := map[string]*content.Concept{}
	for i := range b.concepts {
		conceptByID[b.concepts[i].ID] = &b.concepts[i]
	}
	for n := 1; ; n++ {
		var ss SectionSpec
		path := filepath.Join(b.opt.AuthoringDir, "curriculum", fmt.Sprintf("s%d.json", n))
		if _, err := os.Stat(path); os.IsNotExist(err) {
			if n > len(content.Tenses) {
				break // the sections after the six are written one by one
			}
			b.warns = append(b.warns, fmt.Sprintf("section %d has no curriculum file yet", n))
			continue
		}
		if err := decodeStrict(path, &ss); err != nil {
			b.errf("%v", err)
			continue
		}
		sec := content.Section{ID: ss.ID, Order: n, Tense: ss.Tense, Mood: ss.Mood, Draft: ss.Draft, Title: ss.Title, Summary: ss.Summary}
		switch {
		case n <= len(content.Tenses) && (ss.Tense != "" || ss.Mood != "" || ss.Draft):
			b.errf("section %d: tense, mood and draft are for the sections after the six of the indicative", n)
		case n <= len(content.Tenses):
			sec.Tense = content.Tenses[n-1]
		case ss.Mood != content.MoodParticiple || content.TenseNames[ss.Tense] == "":
			b.errf("section %d: declare its mood (%q) and tense", n, content.MoodParticiple)
		}
		for _, le := range b.lexicon {
			if le.Section == n {
				sec.IntroLexemeIDs = append(sec.IntroLexemeIDs, le.ID)
			}
		}
		pos := 0
		for _, sub := range ss.Subsections {
			cs := content.Subsection{ID: sub.ID, Title: sub.Title, Voice: sub.Voice, SharedNote: sub.SharedNote}
			for _, ls := range sub.Lessons {
				pos++
				l := content.Lesson{ID: ls.ID, Position: pos, Kind: content.LessonOrdinary, Title: ls.Title, Summary: ls.Summary,
					IntroLexemeIDs: ls.Lexemes, TeachesConceptIDs: ls.Teaches}
				switch {
				case sub.Voice == content.SubChallenge:
					l.Kind = content.LessonChallenge
				case len(ls.Capstones) > 0 && len(ls.Teaches) == 0 && len(ls.Lexemes) == 0:
					// A lesson that teaches nothing new and has verses is the
					// subsection's reading lesson. A teaching lesson may also
					// carry verses: its practice then ends on one of them.
					l.Kind = content.LessonCapstone
				}
				for _, id := range ls.Lexemes {
					lx := b.lexByID[id]
					if lx == nil {
						b.errf("lesson %s: unknown lexeme %q", ls.ID, id)
						continue
					}
					l.Steps = append(l.Steps, content.LessonStep{ID: ls.ID + ":lex:" + id, Kind: content.StepLexeme, Title: "New verb: " + lx.Lemma, LexemeID: id})
				}
				for _, id := range ls.Teaches {
					c := conceptByID[id]
					if c == nil {
						b.errf("lesson %s: unknown concept %q", ls.ID, id)
						continue
					}
					// A pattern's last line lists its endings in a sentence; in
					// the lesson a table shows them instead (assignModels).
					body := c.Explanation
					if c.Type == "pattern" && len(body) > 1 {
						body = body[:len(body)-1]
					}
					l.Steps = append(l.Steps, content.LessonStep{ID: ls.ID + ":concept:" + id, Kind: content.StepExplain, Title: c.Title, Body: body, ConceptID: id})
					if c.Type == "pattern" || c.Type == "rule" {
						l.Practice.RequiredConceptIDs = append(l.Practice.RequiredConceptIDs, id)
					}
				}
				for wi, id := range ls.Worked {
					f := b.formByID[id]
					if f == nil {
						b.errf("lesson %s: unknown worked form %q", ls.ID, id)
						continue
					}
					body := f.Surface + " — “" + f.English[0] + "”"
					if f.Features.IsParticiple() {
						body += ", " + describeForm(f)
					}
					l.Steps = append(l.Steps, content.LessonStep{ID: fmt.Sprintf("%s:worked:%d", ls.ID, wi), Kind: content.StepWorked,
						Title: "Worked example: " + f.Surface, FormID: id, Body: []string{body}})
					if g := autoGuided(f); g != nil && wi < 2 {
						l.Steps = append(l.Steps, content.LessonStep{ID: fmt.Sprintf("%s:guided:auto%d", ls.ID, wi), Kind: content.StepGuided, Title: "Try it", FormID: id, Guided: g})
					}
				}
				for gi, g := range ls.Guided {
					if g.Answer < 0 || g.Answer >= len(g.Options) || len(g.Options) < 2 {
						b.errf("lesson %s: guided question %d has a bad answer index", ls.ID, gi)
						continue
					}
					l.Steps = append(l.Steps, content.LessonStep{ID: fmt.Sprintf("%s:guided:%d", ls.ID, gi), Kind: content.StepGuided, Title: "Try it",
						Guided: &content.Guided{Prompt: g.Prompt, Options: g.Options, Answer: g.Answer, Why: g.Why}})
				}
				l.Practice.Items = ls.Items
				if l.Practice.Items == 0 {
					l.Practice.Items = 10
					if l.Kind == content.LessonChallenge {
						l.Practice.Items = 14
					}
				}
				l.Practice.FocusParadigms = ls.Focus
				l.Practice.CompareParadigms = ls.Compare
				l.Practice.Verbs = ls.Verbs
				b.checkScope(&sec, &l)
				for _, c := range ls.Capstones {
					p := b.passByID[c.Passage]
					if p == nil {
						b.errf("lesson %s: unknown capstone passage %q", ls.ID, c.Passage)
						continue
					}
					l.Practice.Capstones = append(l.Practice.Capstones, content.Capstone{PassageID: p.ID, TokenID: p.TargetTokenIDs[0]})
				}
				cs.Lessons = append(cs.Lessons, l)
			}
			sec.Subsections = append(sec.Subsections, cs)
		}
		b.sections = append(b.sections, sec)
	}
}

// autoGuided makes an unscored "which piece is the …?" question from a
// worked form's own blocks.
func autoGuided(f *content.Form) *content.Guided {
	if f.Decomposition.WholeForm || len(f.Decomposition.Blocks) < 2 {
		return nil
	}
	blocks := f.Decomposition.Blocks
	last := blocks[len(blocks)-1]
	g := &content.Guided{Prompt: fmt.Sprintf("In %s, which piece is the %s?", f.Surface, last.Label)}
	seen := map[string]bool{}
	for _, bl := range blocks {
		if seen[bl.Text] {
			return nil
		}
		seen[bl.Text] = true
		g.Options = append(g.Options, bl.Text)
	}
	g.Answer = len(g.Options) - 1
	g.Why = fmt.Sprintf("%s is the %s; with it the form means “%s”.", last.Text, last.Label, f.English[0])
	if f.Features.IsParticiple() {
		g.Why = fmt.Sprintf("%s is the %s; it makes the form %s.", last.Text, last.Label, describeForm(f))
	}
	return g
}

// ---- output --------------------------------------------------------------

func (b *builder) write() error {
	var rel ReleaseSpec
	if err := decodeStrict(filepath.Join(b.opt.AuthoringDir, "release.json"), &rel); err != nil {
		return err
	}
	lock, err := corpus.LoadLock(b.opt.LockPath)
	if err != nil {
		return err
	}
	var templates []content.Template
	if err := decodeStrict(filepath.Join(b.opt.AuthoringDir, "templates.json"), &templates); err != nil {
		return err
	}
	var review content.Review
	if err := decodeStrict(filepath.Join(b.opt.AuthoringDir, "editorial-review.json"), &review); err != nil {
		return err
	}
	review.Units = b.reviewUnits(review.Units)
	sort.Strings(b.audit.ExactHeadwordIntros)
	if b.audit.ContextReadings == nil {
		b.audit.ContextReadings = []ContextReadingAudit{}
	}
	if b.audit.AnnotationOverrides == nil {
		b.audit.AnnotationOverrides = []AnnotationOverrideAudit{}
	}
	sort.Strings(b.audit.ExceptionIntros)
	for _, f := range b.forms {
		b.audit.Totals["forms"]++
		b.audit.Totals["forms."+f.Provenance.Kind]++
		b.audit.Totals["forms.tense."+content.PoolTense(f.Features.Mood, f.Features.Tense)]++
	}
	lessons := 0
	for _, s := range b.sections {
		for _, sub := range s.Subsections {
			lessons += len(sub.Lessons)
		}
	}
	out := b.opt.OutDir
	if err := os.RemoveAll(out); err != nil {
		return err
	}
	files := map[string]any{
		"lexemes.json": b.lexemes, "forms.json": b.forms, "concepts.json": b.concepts, "passages.json": b.passages,
		"templates.json": templates, "editorial-review.json": review, "build-audit.json": b.audit,
		"pronouns.json": b.pronouns, "pools.json": b.pools, "article.json": b.articles,
	}
	for _, s := range b.sections {
		files[fmt.Sprintf("sections/s%02d.json", s.Order)] = s
	}
	m := content.Manifest{SchemaVersion: 1, ContentVersion: rel.ContentVersion, ReleaseStatus: rel.ReleaseStatus, Files: map[string]string{},
		Conventions: rel.Conventions,
		Counts: map[string]int{"sections": len(b.sections), "lexemes": len(b.lexemes), "forms": len(b.forms), "concepts": len(b.concepts),
			"passages": len(b.passages), "lessons": lessons}}
	for _, s := range lock.Sources {
		h := sha256.New()
		for _, f := range s.Files {
			fmt.Fprintf(h, "%s %s\n", f.Path, f.SHA256)
		}
		m.Corpora = append(m.Corpora, content.CorpusManifest{ID: s.ID, Name: s.Name, Edition: s.Edition, Repository: s.Repository,
			PinnedRevision: s.Revision, Checksum: "sha256-of-pinned-file-list:" + hex.EncodeToString(h.Sum(nil)), License: s.License, LicenseURL: s.LicenseURL,
			Attribution: s.Attribution, InclusionPolicy: s.InclusionPolicy, Modifications: s.Modifications, MappingVersion: lock.MappingVersion})
	}
	var names []string
	for name := range files {
		names = append(names, name)
	}
	sort.Strings(names)
	h := sha256.New()
	for _, name := range names {
		path := filepath.Join(out, filepath.FromSlash(name))
		if err := corpus.WriteJSON(path, files[name]); err != nil {
			return err
		}
		sum, _, err := corpus.FileSHA256(path)
		if err != nil {
			return err
		}
		m.Files[name] = sum
		fmt.Fprintf(h, "%s %s\n", name, sum)
	}
	m.Hash = hex.EncodeToString(h.Sum(nil))
	return corpus.WriteJSON(filepath.Join(out, "manifest.json"), m)
}

// reviewUnits enumerates every reviewable unit of the bundle. A unit is
// "unreviewed" unless the authored ledger carries a complete entry for it;
// the build never marks anything approved by itself.
func (b *builder) reviewUnits(ledger []content.ReviewUnit) []content.ReviewUnit {
	byID := map[string]content.ReviewUnit{}
	for _, u := range ledger {
		byID[u.ID] = u
	}
	var out []content.ReviewUnit
	add := func(kind, id string) {
		u := content.ReviewUnit{ID: kind + ":" + id, Kind: kind, Status: "unreviewed"}
		if l, ok := byID[u.ID]; ok {
			l.Kind = kind
			u = l
		}
		out = append(out, u)
	}
	seen := map[string]bool{}
	for _, lx := range b.lexemes {
		add("lexeme", lx.ID)
	}
	for _, f := range b.forms {
		if !seen[f.ParadigmID] {
			seen[f.ParadigmID] = true
			add("paradigm", f.ParadigmID)
		}
	}
	for _, p := range b.passages {
		add("passage", p.ID)
	}
	for _, c := range b.concepts {
		add("concept", c.ID)
	}
	for _, s := range b.sections {
		for _, sub := range s.Subsections {
			for _, l := range sub.Lessons {
				add("lesson", l.ID)
			}
		}
	}
	return out
}
