// Package validate is the strict content gate (TDD §14). It proves internal
// and corpus consistency of a compiled bundle and, separately, enforces the
// editorial release gate. Passing it does not prove the Greek is right: that
// is what the named-reviewer ledger is for.
package validate

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/leo-aa88/koinedidasko/internal/content"
	"github.com/leo-aa88/koinedidasko/internal/corpus"
	"github.com/leo-aa88/koinedidasko/internal/exercise"
	"github.com/leo-aa88/koinedidasko/internal/greek"
)

// Problem is one finding.
type Problem struct {
	Code    string `json:"code"`
	Subject string `json:"subject"`
	Message string `json:"message"`
}

// Report is the machine-readable validation report.
type Report struct {
	ContentVersion string `json:"contentVersion"`
	Hash           string `json:"hash"`
	// Valid: the bundle is internally and corpus-consistent as a candidate.
	Valid bool `json:"valid"`
	// ReleaseReady: Valid and every release-gate condition holds.
	ReleaseReady    bool           `json:"releaseReady"`
	Errors          []Problem      `json:"errors"`
	Warnings        []Problem      `json:"warnings"`
	ReleaseBlockers []Problem      `json:"releaseBlockers"`
	Stats           map[string]int `json:"stats"`
}

type validator struct {
	b   *content.Bundle
	rep *Report
	eng *exercise.Engine
}

func (v *validator) err(code, subject, format string, a ...any) {
	v.rep.Errors = append(v.rep.Errors, Problem{code, subject, fmt.Sprintf(format, a...)})
}
func (v *validator) warn(code, subject, format string, a ...any) {
	v.rep.Warnings = append(v.rep.Warnings, Problem{code, subject, fmt.Sprintf(format, a...)})
}
func (v *validator) block(code, subject, format string, a ...any) {
	v.rep.ReleaseBlockers = append(v.rep.ReleaseBlockers, Problem{code, subject, fmt.Sprintf(format, a...)})
}

func readJSON(path string, out any) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(raw, out)
}

// Options locate the evidence the bundle is checked against.
type Options struct {
	CorpusDir string
	LockPath  string
	// Quick limits the exhaustive item sweep (used by the server at start).
	Quick bool
}

// Run validates a loaded bundle.
func Run(b *content.Bundle, opt Options) *Report {
	v := &validator{b: b, eng: &exercise.Engine{B: b}, rep: &Report{ContentVersion: b.Manifest.ContentVersion, Hash: b.Manifest.Hash,
		Stats: map[string]int{}, Errors: []Problem{}, Warnings: []Problem{}, ReleaseBlockers: []Problem{}}}
	v.structure()
	v.forms()
	v.corpus(opt)
	v.annotation(opt)
	v.passages(opt)
	v.pools(opt)
	v.participles(opt)
	v.curriculum()
	v.focus()
	v.models()
	if !opt.Quick {
		v.items()
	}
	v.release()
	v.rep.Valid = len(v.rep.Errors) == 0
	v.rep.ReleaseReady = v.rep.Valid && len(v.rep.ReleaseBlockers) == 0
	return v.rep
}

// ---- structure -------------------------------------------------------------

func (v *validator) structure() {
	b := v.b
	v.rep.Stats["sections"], v.rep.Stats["lexemes"], v.rep.Stats["forms"] = len(b.Sections), len(b.Lexemes), len(b.Forms)
	v.rep.Stats["concepts"], v.rep.Stats["passages"], v.rep.Stats["lessons"] = len(b.Concepts), len(b.Passages), len(b.Lessons())
	// Six sections on the tenses of the indicative, then the sections on
	// participles (ADR 0019). The six introduce ten verbs each; a section on
	// participles may be taught before its verbs and its challenge are written.
	if len(b.Sections) < len(content.Tenses) {
		v.err("sections", "curriculum", "%d sections, want the %d of the indicative at least", len(b.Sections), len(content.Tenses))
	}
	want := 0
	for _, s := range b.Sections {
		if !s.Participial() {
			want += 10
		} else {
			want += len(s.IntroLexemeIDs)
		}
	}
	if len(b.Lexemes) != want {
		v.err("lexemes", "curriculum", "%d verb lemmas, want exactly %d", len(b.Lexemes), want)
	}
	lemmas, ids := map[string]string{}, map[string]bool{}
	perSection := map[int]int{}
	for _, lx := range b.Lexemes {
		k := greek.AccentKey(lx.Lemma)
		if other, dup := lemmas[k]; dup {
			v.err("lexemes", lx.ID, "lemma %s duplicates %s", lx.Lemma, other)
		}
		lemmas[k] = lx.ID
		if ids[lx.ID] {
			v.err("ids", lx.ID, "duplicate lexeme id")
		}
		ids[lx.ID] = true
		perSection[lx.Section]++
		if !greek.IsNFC(lx.Lemma) || !greek.IsGreekWord(lx.Lemma) {
			v.err("greek", lx.ID, "lemma %q is not an NFC Greek word", lx.Lemma)
		}
		if len(lx.Glosses) == 0 || lx.FirstPerson == "" {
			v.err("lexemes", lx.ID, "glosses and first-person gloss are required")
		}
	}
	for i, s := range b.Sections {
		switch {
		case i < len(content.Tenses):
			if s.Order != i+1 || s.Tense != content.Tenses[i] || s.Mood != "" {
				v.err("sections", s.ID, "section %d must be order %d teaching the %s", s.Order, i+1, content.TenseNames[content.Tenses[i]])
			}
		case s.Order != i+1 || !s.Participial() || content.TenseNames[s.Tense] == "":
			v.err("sections", s.ID, "section %d must be order %d teaching the participles of a tense", s.Order, i+1)
		}
		n := len(s.IntroLexemeIDs)
		switch {
		case n == 10 && perSection[s.Order] == 10:
		case s.Participial() && n < 10 && perSection[s.Order] == n:
			v.warn("sections", s.ID, "introduces %d of its ten verbs", n)
		default:
			v.err("sections", s.ID, "introduces %d verbs, want exactly 10", perSection[s.Order])
		}
	}
	// Concepts: unique, prerequisites exist, no cycles.
	state := map[string]int{}
	var visit func(id string, path []string)
	visit = func(id string, path []string) {
		switch state[id] {
		case 1:
			v.err("concepts", id, "prerequisite cycle: %s", strings.Join(append(path, id), " → "))
			return
		case 2:
			return
		}
		state[id] = 1
		c := b.Concept(id)
		for _, p := range c.Prereqs {
			if b.Concept(p) == nil {
				v.err("concepts", id, "prerequisite %q does not exist", p)
				continue
			}
			visit(p, append(path, id))
		}
		state[id] = 2
	}
	seen := map[string]bool{}
	for _, c := range b.Concepts {
		if seen[c.ID] {
			v.err("ids", c.ID, "duplicate concept id")
		}
		seen[c.ID] = true
		if len(c.Explanation) == 0 || c.Title == "" {
			v.err("concepts", c.ID, "missing title or explanation")
		}
		for _, ex := range c.ExampleFormIDs {
			if b.Form(ex) == nil {
				v.err("concepts", c.ID, "example form %q does not exist", ex)
			}
		}
		visit(c.ID, nil)
	}
	if len(b.Templates) != 12 {
		v.err("templates", "templates.json", "%d exercise kinds documented, want 12", len(b.Templates))
	}
	for _, c := range b.Manifest.Corpora {
		if c.License == "" || c.LicenseURL == "" || c.Attribution == "" || c.PinnedRevision == "" || c.Checksum == "" || c.InclusionPolicy == "" {
			v.err("sources", c.ID, "corpus manifest is missing license, attribution, revision, checksum or inclusion policy")
		}
	}
	if len(b.Manifest.Corpora) < 2 {
		v.err("sources", "manifest", "both corpora must be pinned in the manifest")
	}
}

// ---- forms -----------------------------------------------------------------

func (v *validator) forms() {
	b := v.b
	ids := map[string]bool{}
	for i := range b.Forms {
		f := &b.Forms[i]
		if ids[f.ID] {
			v.err("ids", f.ID, "duplicate form id")
		}
		ids[f.ID] = true
		if b.Lexeme(f.LexemeID) == nil {
			v.err("forms", f.ID, "unknown lexeme %q", f.LexemeID)
		}
		if !f.Features.Valid() {
			v.err("mood", f.ID, "only indicative forms and participles may be practised, each with its own features; this one is %+v", f.Features)
		}
		for _, sp := range f.Spellings() {
			if !greek.IsNFC(sp) || !greek.IsGreekWord(sp) {
				v.err("greek", f.ID, "%q is not an NFC Greek word", sp)
			}
		}
		if len(f.English) == 0 {
			v.err("forms", f.ID, "no English gloss")
		}
		d := f.Decomposition
		if d.Surface != f.Surface || len(d.Blocks) == 0 || len(d.Steps) == 0 {
			v.err("decomposition", f.ID, "decomposition is empty or for a different spelling")
		} else if last := d.Steps[len(d.Steps)-1].Output; last != f.Surface {
			v.err("decomposition", f.ID, "the steps end in %q, not in the displayed form %q", last, f.Surface)
		}
		for _, s := range d.Steps {
			if s.Explanation == "" {
				v.err("decomposition", f.ID, "a step has no explanation")
			}
		}
		for _, c := range f.ConceptIDs {
			if b.Concept(c) == nil {
				v.err("forms", f.ID, "requires unknown concept %q", c)
			}
		}
		switch f.Provenance.Kind {
		case "attested":
			v.rep.Stats["forms.attested"]++
			if f.Provenance.TokenID == "" || len(f.Provenance.Refs) == 0 {
				v.err("provenance", f.ID, "attested form without a corpus token reference")
			}
		case "paradigm":
			v.rep.Stats["forms.unattested"]++
			if f.Provenance.Pattern == "" || len(f.Provenance.Anchors) == 0 {
				v.err("provenance", f.ID, "unattested form without a pattern reference and anchor")
			}
		default:
			v.err("provenance", f.ID, "unknown provenance kind %q", f.Provenance.Kind)
		}
	}
}

// ---- corpus ----------------------------------------------------------------

func (v *validator) corpus(opt Options) {
	var freqs []corpus.Frequency
	if err := readJSON(filepath.Join(opt.CorpusDir, "frequency.json"), &freqs); err != nil {
		v.err("counts", "frequency.json", "%v", err)
		return
	}
	var audit corpus.Audit
	if err := readJSON(filepath.Join(opt.CorpusDir, "import-audit.json"), &audit); err != nil {
		v.err("counts", "import-audit.json", "%v", err)
		return
	}
	lock, err := corpus.LoadLock(opt.LockPath)
	if err != nil {
		v.err("sources", "sources.lock.json", "%v", err)
		return
	}
	for _, s := range lock.Sources {
		rev := audit.NT.Revision
		if s.ID == corpus.SourceLXX {
			rev = audit.LXX.Revision
		}
		if rev != s.Revision {
			v.err("counts", s.ID, "counts were imported from revision %s but the lock pins %s; rerun `content import`", rev, s.Revision)
		}
		found := false
		for _, m := range v.b.Manifest.Corpora {
			found = found || (m.ID == s.ID && m.PinnedRevision == s.Revision)
		}
		if !found {
			v.err("sources", s.ID, "the bundle manifest does not pin revision %s", s.Revision)
		}
		for _, f := range s.Files {
			if f.SHA256 == "" {
				v.err("sources", s.ID, "%s has no pinned checksum", f.Path)
			}
			if f.Role == "excluded-variant" && f.Reason == "" {
				v.err("sources", s.ID, "%s is excluded without a documented reason", f.Path)
			}
		}
	}
	by := map[string]corpus.Frequency{}
	for _, f := range freqs {
		by[f.LexemeID] = f
	}
	for _, lx := range v.b.Lexemes {
		f, ok := by[lx.ID]
		switch {
		case !ok:
			v.err("counts", lx.ID, "no computed count; a missing count is an error, not zero")
		case !f.NT.Complete || !f.LXX.Complete:
			v.err("counts", lx.ID, "counts were not computed over the complete corpus")
		case f.NT.Count != lx.Frequency.NT.Count || f.LXX.Count != lx.Frequency.LXX.Count:
			v.err("counts", lx.ID, "bundle shows NT %d / LXX %d but the corpus import computed %d / %d", lx.Frequency.NT.Count, lx.Frequency.LXX.Count, f.NT.Count, f.LXX.Count)
		case f.NT.IndependentCount != f.NT.Count || f.LXX.IndependentCount != f.LXX.Count:
			v.err("counts", lx.ID, "independent recount disagrees")
		case lx.Frequency.NT.SourceID != corpus.SourceNT || lx.Frequency.LXX.SourceID != corpus.SourceLXX:
			v.err("counts", lx.ID, "count is not labelled with its source corpus")
		}
		if ok && f.LXX.Count == 0 {
			v.warn("counts", lx.ID, "LXX count is zero after a complete query; confirm the lemma crosswalk")
		}
		if ok && f.LXX.ByConfidence["low"]*10 >= f.LXX.Count && f.LXX.Count > 0 {
			v.warn("counts", lx.ID, "%d of %d LXX tokens carry low tagging confidence", f.LXX.ByConfidence["low"], f.LXX.Count)
		}
	}
	for _, fl := range audit.Flags {
		if strings.HasPrefix(fl, "NT ") {
			v.warn("mapping", "import", "%s", fl)
		}
	}
}

// ---- attestation and annotation -----------------------------------------------

// compatibleVoice reports whether a corpus voice tag agrees with the voice
// the course gives a form. The shared label middle/passive answers to both.
func compatibleVoice(course, corpusVoice string) bool {
	if course == content.VoiceMP {
		return corpusVoice == content.VoiceMiddle || corpusVoice == content.VoicePassive
	}
	return course == corpusVoice
}

// annotation keeps two questions apart for every form. Attestation: does this
// spelling of this verb, tense, person and number occur in the New Testament?
// That is a fact about the text. Annotation: does the corpus's voice tag
// agree with the voice the course teaches? That is an analysis, and a few
// tags are open to correction. A form is attested whatever its tag; a tag the
// course does not follow must be declared, spelling by spelling, with a
// reason (Provenance.Overrides), and is reported here, never absorbed.
func (v *validator) annotation(opt Options) {
	var cands []corpus.Candidate
	if err := readJSON(filepath.Join(opt.CorpusDir, "lexical-candidates.json"), &cands); err != nil {
		v.err("annotation", "lexical-candidates.json", "%v", err)
		return
	}
	cells, participles := map[string]map[string][]corpus.Attestation{}, map[string]map[string][]corpus.Attestation{}
	for _, c := range cands {
		cells[c.LexemeID], participles[c.LexemeID] = c.Indicative, c.Participle
	}
	// attested are the corpus's spellings of a form's cell under one voice. A
	// vocative participle is counted with the nominative, whose form it is.
	attested := func(f *content.Form, voice string) []corpus.Attestation {
		if !f.Features.IsParticiple() {
			return cells[f.LexemeID][f.Features.Tense+"."+voice+"."+f.Features.PN()]
		}
		key := f.Features.Tense + "." + voice + "." + f.Features.Cell()
		out := append([]corpus.Attestation{}, participles[f.LexemeID][key]...)
		if f.Features.Case == "nominative" {
			out = append(out, participles[f.LexemeID][strings.Replace(key, ".nom.", ".voc.", 1)]...)
		}
		return out
	}
	b := v.b
	// A spelling is compared as the build compares it: by accents, except
	// where enclisis moves them.
	matchKey := func(s string, enclitic bool) string {
		if enclitic {
			return greek.LetterKey(s)
		}
		return greek.AccentKey(greek.DropEncliticAccent(s))
	}
	// Which voices the course itself gives each spelling of a cell, so that a
	// token belonging to a sister form is not counted against this one.
	taught := map[string][]string{}
	for i := range b.Forms {
		f := &b.Forms[i]
		for _, sp := range f.Spellings() {
			k := f.LexemeID + "|" + f.Features.Tense + "|" + f.Features.Cell() + "|" + matchKey(sp, f.Provenance.Enclitic)
			taught[k] = append(taught[k], f.Features.Voice)
		}
	}
	for i := range b.Forms {
		f := &b.Forms[i]
		agree, total := 0, 0
		disagree := map[string]int{} // "spelling key|corpus voice" -> tokens
		for _, cv := range []string{content.VoiceActive, content.VoiceMiddle, content.VoicePassive} {
			for _, a := range attested(f, cv) {
				key := matchKey(a.Surface, f.Provenance.Enclitic)
				mine := false
				for _, sp := range f.Spellings() {
					mine = mine || matchKey(sp, f.Provenance.Enclitic) == key
				}
				if !mine {
					continue
				}
				if compatibleVoice(f.Features.Voice, cv) {
					agree += a.Count
					total += a.Count
					continue
				}
				sister := false
				for _, tv := range taught[f.LexemeID+"|"+f.Features.Tense+"|"+f.Features.Cell()+"|"+key] {
					sister = sister || compatibleVoice(tv, cv)
				}
				if !sister {
					disagree[key+"|"+cv] += a.Count
					total += a.Count
				}
			}
		}
		// Attestation.
		switch {
		case f.Provenance.Kind == "attested" && total == 0:
			v.err("attestation", f.ID, "is recorded as attested but the corpus has no token of %s for this verb, tense, person and number", f.Surface)
		case f.Provenance.Kind == "attested" && f.Provenance.Count != total:
			v.err("attestation", f.ID, "records %d tokens; the corpus has %d", f.Provenance.Count, total)
		case f.Provenance.Kind != "attested" && total > 0:
			v.err("attestation", f.ID, "%s occurs %d× in the New Testament but is recorded as unattested; the corpus tags it with a voice the course does not give it, which needs an annotation override, not silence", f.Surface, total)
		}
		if total > 0 {
			v.rep.Stats["annotation.attestedForms"]++
		}
		// Annotation.
		declared := map[string]int{}
		for _, o := range f.Provenance.Overrides {
			declared[matchKey(o.Spelling, f.Provenance.Enclitic)+"|"+o.CorpusVoice] += o.Count
			switch {
			case o.Reason == "" || o.Count < 1:
				v.err("annotation", f.ID, "the override for %s needs a reason and a token count", o.Spelling)
			case compatibleVoice(f.Features.Voice, o.CorpusVoice):
				v.err("annotation", f.ID, "the override for %s is not one: the corpus tag %s agrees with the course", o.Spelling, content.VoiceNames[o.CorpusVoice])
			default:
				v.rep.Stats["annotation.overrides"]++
				v.warn("annotation", f.ID, "%s is attested (%d×) and tagged %s by the corpus; the course teaches it as %s. The corpus is unchanged. Reason: %s",
					o.Spelling, o.Count, content.VoiceNames[o.CorpusVoice], content.VoiceNames[f.Features.Voice], o.Reason)
			}
		}
		for k, n := range disagree {
			if declared[k] != n {
				_, cv, _ := strings.Cut(k, "|")
				v.err("annotation", f.ID, "the corpus tags %d token(s) of this form as %s and the course teaches it as %s; correct the paradigm or declare an annotation override with a reason (%d declared)",
					n, content.VoiceNames[cv], content.VoiceNames[f.Features.Voice], declared[k])
			}
		}
		for k, n := range declared {
			if disagree[k] != n {
				v.err("annotation", f.ID, "an override declares %d token(s) the corpus does not have under that tag (%d found)", n, disagree[k])
			}
		}
		if len(disagree) == 0 && agree > 0 {
			v.rep.Stats["annotation.agree"]++
		}
	}
}

// ---- passages --------------------------------------------------------------

func (v *validator) passages(opt Options) {
	var verses []corpus.Verse
	// Subject pronouns are corpus data: the bundle must carry exactly what the
	// import derived, and one for every person and number.
	b := v.b
	var pronouns []corpus.Pronoun
	if err := readJSON(filepath.Join(opt.CorpusDir, "pronouns.json"), &pronouns); err != nil {
		v.err("pronouns", "pronouns.json", "%v", err)
	} else {
		inCorpus := map[string]corpus.Pronoun{}
		for _, p := range pronouns {
			inCorpus[p.PN+"/"+p.Gender] = p
		}
		attested := 0
		for _, p := range b.Pronouns {
			c, found := inCorpus[p.PN+"/"+p.Gender]
			if !greek.IsNFC(p.Form) || !greek.IsGreekWord(p.Form) || p.Form != greek.Citation(p.Form) {
				v.err("pronouns", p.Form, "is not an NFC Greek word in its citation spelling")
			}
			switch {
			case p.Attested:
				attested++
				if !found || c.Form != p.Form || c.Count != p.Count || c.Ref != p.Ref || c.Lemma != p.Lemma || p.Count < 1 || p.Ref == "" {
					v.err("pronouns", p.Form, "is marked attested but does not match the corpus extract")
				}
			case found:
				v.err("pronouns", p.Form, "is authored as unattested although the corpus attests %s for that person, number and gender", c.Form)
			case p.Note == "" || p.Count != 0 || p.Ref != "":
				v.err("pronouns", p.Form, "an unattested pronoun needs a note and carries no count or reference")
			default:
				v.warn("pronouns", p.Form, "is a regular form with no subject token in the pinned New Testament; it is shown marked as such")
			}
		}
		if attested != len(pronouns) {
			v.err("pronouns", "pronouns.json", "the bundle carries %d of the %d pronouns of the corpus extract", attested, len(pronouns))
		}
		for _, pn := range content.PersonNumbers {
			ok := false
			for _, p := range b.SubjectPronouns(pn) {
				ok = ok || p.Attested
			}
			if !ok {
				v.err("pronouns", pn, "no subject pronoun is attested for this person and number")
			}
		}
	}
	if err := readJSON(filepath.Join(opt.CorpusDir, "nt-verses.json"), &verses); err != nil {
		v.err("passages", "nt-verses.json", "%v", err)
		return
	}
	by := map[string]corpus.Verse{}
	for _, vs := range verses {
		if corpus.VerseSHA(vs.Tokens) != vs.SHA256 {
			v.err("passages", vs.Ref, "verse extract does not match its own checksum")
		}
		by[vs.Ref] = vs
	}
	ids := map[string]bool{}
	for i := range v.b.Passages {
		p := &v.b.Passages[i]
		if ids[p.ID] {
			v.err("ids", p.ID, "duplicate passage id")
		}
		ids[p.ID] = true
		if strings.TrimSpace(p.Translation) == "" {
			v.err("translations", p.ID, "missing English translation")
		}
		if p.CorpusID != corpus.SourceNT || p.Credits == "" || p.Reference == "" {
			v.err("passages", p.ID, "missing corpus id, reference or credits")
		}
		// Every displayed token must be the exact corpus token, in order and contiguous.
		var src []corpus.Token
		for _, r := range p.Verses {
			vs, ok := by[r]
			if !ok {
				v.err("passages", p.ID, "verse %s is not in the corpus extract", r)
				continue
			}
			if p.VerseSHA256[r] != vs.SHA256 {
				v.err("passages", p.ID, "verse %s changed since the passage was built", r)
			}
			src = append(src, vs.Tokens...)
		}
		start := -1
		for j, t := range src {
			if len(p.Tokens) > 0 && t.ID == p.Tokens[0].ID {
				start = j
			}
		}
		if start < 0 || start+len(p.Tokens) > len(src) {
			v.err("passages", p.ID, "excerpt is not found in its source verse")
			continue
		}
		for j, t := range p.Tokens {
			s := src[start+j]
			if t.ID != s.ID || t.Surface != s.Surface || t.After != s.After {
				v.err("passages", p.ID, "token %d (%q) differs from the corpus (%q); never edit scripture text", j+1, t.Surface, s.Surface)
			}
			if (t.Analysis != nil) != (s.Class == "verb") {
				v.err("passages", p.ID, "token %q: analysis presence disagrees with the corpus", t.Surface)
			} else if t.Analysis != nil && (t.Analysis.Lemma != s.Lemma || t.Analysis.Tense != s.TenseCode() || t.Analysis.Voice != s.VoiceCode() || t.Analysis.Mood != s.Mood || t.Analysis.Gender != s.Gender || t.Analysis.Case != s.Case) {
				v.err("passages", p.ID, "token %q: analysis differs from the corpus", t.Surface)
			}
		}
		if p.IsExcerpt != (start > 0 || start+len(p.Tokens) < len(src)) {
			v.err("passages", p.ID, "excerpt flag does not match the displayed range")
		}
		if p.IsExcerpt && !strings.Contains(p.Reference, "excerpt") {
			v.err("passages", p.ID, "a partial verse must be marked “(excerpt)” in its reference")
		}
		if len(p.TargetTokenIDs) != 1 || p.Token(p.TargetTokenIDs[0]) == nil {
			v.err("passages", p.ID, "needs exactly one target token inside the excerpt")
			continue
		}
		t := p.Token(p.TargetTokenIDs[0])
		if t.Analysis == nil {
			v.err("passages", p.ID, "target is not a verb")
			continue
		}
		// An editorial reading of the verse: an explicit, reasoned judgement
		// about a shared form that has both readings. It is checked for what
		// it is; whether it agrees with the corpus tag is reported, never
		// required, because the tag is an analysis and the reading is the
		// course's own interpretation.
		if r := p.Reading; r != nil {
			f := v.b.Form(t.FormID)
			v.rep.Stats["readings"]++
			switch {
			case f == nil || f.Features.Voice != content.VoiceMP || f.Applicability == "deponent":
				v.err("reading", p.ID, "a contextual reading is only for a shared middle/passive form with both readings; %s is not", t.Surface)
			case r.Voice != content.ReadingMiddle && r.Voice != content.ReadingPassive && r.Voice != content.ReadingEither:
				v.err("reading", p.ID, "unknown reading %q", r.Voice)
			case len(strings.TrimSpace(r.Reason)) < 20:
				v.err("reading", p.ID, "a contextual reading without its reason; the corpus tag alone is not one")
			case r.CorpusVoice != t.Analysis.Voice:
				v.err("reading", p.ID, "records the corpus tag as %s; the corpus has %s", content.VoiceNames[r.CorpusVoice], content.VoiceNames[t.Analysis.Voice])
			case r.Voice == content.ReadingEither:
				v.rep.Stats["readings.open"]++
				v.warn("reading", p.ID, "%s (%s) is recorded as open to both readings; nothing is graded on it. %s", t.Surface, p.Reference, r.Reason)
			case r.Voice != t.Analysis.Voice:
				v.rep.Stats["readings.differ"]++
				v.warn("reading", p.ID, "the course reads %s (%s) as %s; the corpus tags the token %s. %s", t.Surface, p.Reference, content.VoiceNames[r.Voice], content.VoiceNames[t.Analysis.Voice], r.Reason)
			}
		}
		if p.Use == "capstone" || p.Use == content.UsePool {
			f := v.b.Form(t.FormID)
			switch {
			case t.Analysis.Mood != content.MoodIndicative && t.Analysis.Mood != content.MoodParticiple:
				v.err("mood", p.ID, "capstone target %s is %s; only indicative forms and participles are tested", t.Surface, t.Analysis.Mood)
			case f == nil:
				v.err("passages", p.ID, "capstone target %s is not a studied form", t.Surface)
			case f.Features.Mood != t.Analysis.Mood:
				v.err("mood", p.ID, "capstone target %s is %s in the corpus and recorded as %s", t.Surface, t.Analysis.Mood, f.Features.Mood)
			case f.Features.Voice != t.Analysis.Voice && f.Features.Voice != content.VoiceMP:
				v.warn("parse-disagreement", p.ID, "corpus analyses %s as %s; the course labels the form %s", t.Surface, content.VoiceNames[t.Analysis.Voice], content.VoiceNames[f.Features.Voice])
			}
		}
	}
	// Lexical cards.
	for _, lx := range v.b.Lexemes {
		p := v.b.Passage(lx.Intro.PassageID)
		if p == nil || p.Use != "intro" {
			v.err("intro", lx.ID, "no introduction passage")
			continue
		}
		t := p.Token(lx.Intro.TargetTokenID)
		if t == nil || t.Analysis == nil || t.Analysis.Lemma != lx.Frequency.NT.Lemma {
			v.err("intro", lx.ID, "the highlighted token is not a token of this lemma")
			continue
		}
		exact := greek.AccentKey(t.Surface) == greek.AccentKey(lx.Lemma) && t.Analysis.Mood == content.MoodIndicative && t.Analysis.Person == 1 && t.Analysis.Number == "singular"
		switch {
		case exact != lx.Intro.ExactHeadword:
			v.err("intro", lx.ID, "exact-headword flag is wrong")
		case exact:
			v.rep.Stats["intros.exactHeadword"]++
			if lx.Intro.Exception != nil {
				v.err("intro", lx.ID, "an exact headword needs no exception")
			}
		default:
			v.rep.Stats["intros.exception"]++
			e := lx.Intro.Exception
			if e == nil || e.NegativeQuery == "" || e.Difference == "" || e.Explanation == "" || e.ShownForm == "" {
				v.err("intro", lx.ID, "the highlighted form %s is not the dictionary form and no documented exception exists", t.Surface)
			}
		}
		if f := v.b.Form(lx.Intro.WorkedFormID); f == nil || f.LexemeID != lx.ID {
			v.err("intro", lx.ID, "worked example is not a form of this verb")
		}
	}
}

// ---- curriculum ------------------------------------------------------------

func (v *validator) curriculum() {
	b := v.b
	introduced, taught := map[string]string{}, map[string]string{}
	lessonIDs := map[string]bool{}
	for _, ref := range b.Lessons() {
		l := ref.Lesson
		if lessonIDs[l.ID] {
			v.err("ids", l.ID, "duplicate lesson id")
		}
		lessonIDs[l.ID] = true
		if len(l.IntroLexemeIDs) > 2 {
			v.warn("pacing", l.ID, "introduces %d verbs in one lesson", len(l.IntroLexemeIDs))
		}
		for _, id := range l.IntroLexemeIDs {
			lx := b.Lexeme(id)
			switch {
			case lx == nil:
				v.err("curriculum", l.ID, "introduces unknown verb %q", id)
			case introduced[id] != "":
				v.err("curriculum", l.ID, "%s is already introduced in %s", id, introduced[id])
			case lx.Section != ref.Section.Order:
				v.err("curriculum", l.ID, "%s belongs to section %d", id, lx.Section)
			}
			introduced[id] = l.ID
		}
		for _, id := range l.TeachesConceptIDs {
			c := b.Concept(id)
			if c == nil {
				v.err("curriculum", l.ID, "teaches unknown concept %q", id)
				continue
			}
			if taught[id] != "" {
				v.err("curriculum", l.ID, "concept %s is already taught in %s", id, taught[id])
			}
			taught[id] = l.ID
			for _, p := range c.Prereqs {
				if taught[p] == "" {
					v.err("order", l.ID, "teaches %s before its prerequisite %s", id, p)
				}
			}
		}
		for _, st := range l.Steps {
			if st.Kind == content.StepGuided && (st.Guided == nil || st.Guided.Answer < 0 || st.Guided.Answer >= len(st.Guided.Options)) {
				v.err("curriculum", l.ID, "guided step %s is malformed", st.ID)
			}
			if st.Kind == content.StepWorked {
				f := b.Form(st.FormID)
				lexemes, concepts := b.TaughtThrough(ref.Index)
				if f == nil || !(exercise.Scope{Lexemes: lexemes, Concepts: concepts}).Eligible(f) {
					v.err("order", l.ID, "worked example %s uses a verb or rule not yet taught", st.FormID)
				}
			}
		}
	}
	for _, lx := range b.Lexemes {
		if introduced[lx.ID] == "" {
			v.err("curriculum", lx.ID, "is never introduced by a lesson")
		}
	}
	// Every form must become testable at some point, and never before its tense's section.
	unreachable := 0
	reported := map[string]bool{}
	for i := range b.Forms {
		f := &b.Forms[i]
		for _, c := range f.ConceptIDs {
			if taught[c] == "" && b.Concept(c) != nil {
				unreachable++
				if !reported[c] {
					reported[c] = true
					v.err("reachability", c, "no lesson teaches this concept, so forms such as %s can never be practised", f.ID)
				}
				break
			}
		}
	}
	v.rep.Stats["forms.unreachable"] = unreachable
	for _, s := range b.Sections {
		hasChallenge := false
		for _, sub := range s.Subsections {
			if len(sub.Lessons) == 0 {
				v.err("curriculum", sub.ID, "subsection has no lessons")
				continue
			}
			last := sub.Lessons[len(sub.Lessons)-1]
			if sub.Voice == content.SubChallenge {
				hasChallenge = true
				continue
			}
			if len(last.Practice.Capstones) == 0 {
				v.err("capstone", sub.ID, "voice subsection does not end in a contextual NT capstone")
			} else if len(last.Practice.Capstones) < 2 {
				v.err("capstone", sub.ID, "needs at least two capstone passages so a retry gets a parallel item")
			}
			if (sub.Voice == content.VoiceMP) != (sub.SharedNote != "") {
				v.err("curriculum", sub.ID, "a shared middle/passive subsection must explain why the forms are shared (and only it)")
			}
		}
		switch {
		case hasChallenge:
		case s.Participial():
			v.warn("curriculum", s.ID, "section has no cumulative challenge yet")
		default:
			v.err("curriculum", s.ID, "section has no cumulative challenge")
		}
	}
}

// ---- items -----------------------------------------------------------------

var minOptions = map[string]int{exercise.KindLexical: 4, exercise.KindG2E: 4, exercise.KindE2G: 4, exercise.KindStem: 4,
	exercise.KindEnding: 4, exercise.KindTransform: 4, exercise.KindDecompose: 4, exercise.KindGrammar: 2}

func normOpt(o exercise.Option) string {
	if o.Lang == "grc" {
		// With accents: μένει and μενεῖ are different words.
		return "grc:" + greek.AccentKey(strings.Trim(o.Text, "-"))
	}
	return "en:" + strings.ToLower(strings.TrimSpace(o.Text))
}

func (v *validator) checkItem(it *exercise.Item, where string) {
	bad := func(format string, a ...any) {
		v.err("item", where+" "+it.Key, format, a...)
	}
	if it.Prompt.Instruction == "" || it.Prompt.Kind != it.Kind || len(it.Evidence) == 0 || it.Hint == "" || it.Feedback.Explanation == "" {
		bad("missing instruction, evidence, hint or explanation")
	}
	for _, s := range []string{it.Prompt.Greek, it.Feedback.Correct} {
		if !greek.IsNFC(s) {
			bad("non-NFC text %q", s)
		}
	}
	correct := map[string]bool{}
	for _, id := range it.Answer.Options {
		correct[id] = true
	}
	if n := len(it.Prompt.Options); n > 0 {
		want := minOptions[it.Kind]
		if f := v.b.Form(it.FormID); it.Kind == exercise.KindEnding && f != nil && f.Features.IsParticiple() {
			want = 3 // the three genders are the first endings a learner meets
		}
		if n < want {
			bad("%d options, want at least %d", n, want)
		}
		ids, texts, hit := map[string]bool{}, map[string]bool{}, 0
		for _, o := range it.Prompt.Options {
			if ids[o.ID] || texts[normOpt(o)] {
				bad("duplicate visible option %q", o.Text)
			}
			ids[o.ID], texts[normOpt(o)] = true, true
			if correct[o.ID] {
				hit++
			} else if it.Answer.Diagnostics[o.ID] == "" {
				bad("distractor %q has no diagnostic", o.Text)
			}
		}
		if hit != 1 || len(correct) != 1 {
			bad("needs exactly one correct option, has %d", hit)
		}
	}
	prompt := v.b.Form(it.FormID)
	switch it.Kind {
	case exercise.KindG2E:
		// No distractor may be a true reading of the displayed spelling.
		for _, o := range it.Prompt.Options {
			if correct[o.ID] {
				continue
			}
			for _, h := range v.b.Homographs(it.Prompt.Greek) {
				for _, en := range h.English {
					if strings.EqualFold(en, o.Text) {
						bad("distractor %q is also a correct meaning of %s (%s)", o.Text, it.Prompt.Greek, h.ID)
					}
				}
			}
		}
	case exercise.KindE2G:
		for _, o := range it.Prompt.Options {
			if correct[o.ID] {
				continue
			}
			for _, h := range v.b.Homographs(o.Text) {
				for _, en := range h.English {
					if h.LexemeID == prompt.LexemeID && en == it.Prompt.English {
						bad("distractor %s also means “%s” (%s)", o.Text, en, h.ID)
					}
				}
			}
		}
	case exercise.KindAssemble:
		tray := map[string]bool{}
		for _, p := range it.Prompt.Pieces {
			if tray[p.ID] {
				bad("duplicate piece id")
			}
			tray[p.ID] = true
		}
		for _, id := range it.Answer.Sequence {
			if !tray[id] {
				bad("answer piece is not in the tray")
			}
		}
		if len(it.Prompt.Pieces) <= len(it.Answer.Sequence) {
			bad("tray has no distractor pieces")
		}
	case exercise.KindConjugate:
		if len(it.Answer.Texts) == 0 || !it.Prompt.TypedInput {
			bad("typed item without accepted spellings")
		}
		// Accents are forgiven only while they do not make another form: every
		// accepted spelling is right as written, and no other real form of
		// the verb is accepted in its place (μενεῖ for μένει).
		for _, t := range it.Answer.Texts {
			if _, clash := it.Answer.Other[greek.AccentKey(t)]; clash {
				bad("accepted spelling %s is also listed as another form", t)
			}
			if res := exercise.Grade(it, exercise.Response{Text: t}); !res.Correct || res.AccentOnly {
				bad("accepted spelling %s is not graded as exactly right", t)
			}
		}
		for k := range it.Answer.Other {
			if res := exercise.Grade(it, exercise.Response{Text: k}); res.Correct {
				bad("typing %s, another form of the verb, is accepted", k)
			}
		}
	case exercise.KindParse, exercise.KindNTParse:
		switch n := len(it.Prompt.Fields); {
		case len(it.Answer.Analyses) == 0:
			bad("parse item without an accepted analysis")
		case prompt == nil || it.Prompt.Mood != prompt.Features.Mood:
			bad("parse item does not state the mood of its form")
		case it.Prompt.Mood == content.MoodIndicative && n != 5:
			bad("parse item needs five fields and the fixed indicative mood")
		case it.Prompt.Mood == content.MoodParticiple && (n < 2 || n > 4 || it.Prompt.Cue == ""):
			bad("parse of a participle needs the verb, at least one of gender, case and number, and the rest stated")
		}
		for _, a := range it.Answer.Analyses {
			for _, f := range it.Prompt.Fields {
				ok := false
				for _, o := range f.Options {
					ok = ok || o.ID == a[f.Name]
				}
				if !ok {
					bad("accepted analysis uses an option that is not offered for %s", f.Name)
				}
			}
		}
		if it.Kind == exercise.KindNTParse && (it.Feedback.Translation == "" || it.Prompt.Passage == nil) {
			bad("contextual parse without passage or translation")
		}
	}
	// A correct response must grade correct, and the prompt must not leak the key.
	raw, _ := json.Marshal(it.Prompt)
	for _, w := range it.Answer.Diagnostics {
		if w != "" && strings.Contains(string(raw), w) {
			bad("prompt leaks a diagnostic")
		}
	}
	var r exercise.Response
	switch {
	case len(it.Answer.Sequence) > 0:
		r.PieceIDs = it.Answer.Sequence
	case it.Prompt.TypedInput:
		r.Text = it.Answer.Texts[0]
	case len(it.Answer.Analyses) > 0:
		r.Fields = it.Answer.Analyses[0]
	default:
		r.OptionID = it.Answer.Options[0]
	}
	if err := exercise.Validate(it, r); err != nil {
		bad("the correct response is rejected as malformed: %v", err)
	} else if res := exercise.Grade(it, r); !res.Correct {
		bad("the correct response is graded wrong")
	}
}

var allRequests = []exercise.Request{
	{Kind: exercise.KindG2E}, {Kind: exercise.KindE2G}, {Kind: exercise.KindEnding}, {Kind: exercise.KindAssemble},
	{Kind: exercise.KindDecompose}, {Kind: exercise.KindStem}, {Kind: exercise.KindTransform}, {Kind: exercise.KindConjugate},
	{Kind: exercise.KindParse}, {Kind: exercise.KindGrammar, Variant: "pn"}, {Kind: exercise.KindGrammar, Variant: "tense"},
	{Kind: exercise.KindGrammar, Variant: "voice"}, {Kind: exercise.KindGrammar, Variant: exercise.VariantMood},
	{Kind: exercise.KindGrammar, Variant: "gender"}, {Kind: exercise.KindGrammar, Variant: "case"}, {Kind: exercise.KindGrammar, Variant: "number"},
}

func (v *validator) items() {
	b := v.b
	kindsSeen := map[string]bool{}
	refs := b.Lessons()
	for _, ref := range refs {
		l := ref.Lesson
		lexemes, concepts := b.TaughtThrough(ref.Index)
		sc := exercise.Scope{Lexemes: lexemes, Concepts: concepts}
		view := v.eng.View(sc)
		// Exhaustive sweep of every template over every eligible form at the
		// end of each subsection (a bounded, finite set for this corpus).
		lastOfSub := ref.Subsection.Lessons[len(ref.Subsection.Lessons)-1].ID == l.ID
		if lastOfSub {
			for _, f := range view.Forms() {
				for _, req := range allRequests {
					req.FormID = f.ID
					for seed := int64(1); seed <= 2; seed++ {
						if it, ok := view.Generate(req, rand.New(rand.NewSource(seed))); ok {
							v.rep.Stats["items.checked"]++
							kindsSeen[it.Kind] = true
							v.checkItem(it, l.ID)
						}
					}
				}
			}
			for id := range lexemes {
				for _, variant := range []string{"g2e", "e2g"} {
					if it, ok := view.Generate(exercise.Request{Kind: exercise.KindLexical, LexemeID: id, Variant: variant}, rand.New(rand.NewSource(1))); ok {
						v.rep.Stats["items.checked"]++
						kindsSeen[it.Kind] = true
						v.checkItem(it, l.ID)
					}
				}
			}
		}
		// Capstones must be generable for a learner at this point.
		for _, c := range l.Practice.Capstones {
			it, ok := view.Generate(exercise.Request{Kind: exercise.KindNTParse, PassageID: c.PassageID, TokenID: c.TokenID}, rand.New(rand.NewSource(1)))
			if !ok {
				v.err("capstone", l.ID, "capstone %s tests a form the learner has not been taught at this point", c.PassageID)
				continue
			}
			kindsSeen[it.Kind] = true
			v.checkItem(it, l.ID)
			// A verse with an editorial reading must yield its question about
			// meaning, and one that leaves the morphology alone.
			if ps := b.Passage(c.PassageID); ps != nil && ps.Reading != nil && ps.Reading.Voice != content.ReadingEither {
				use, ok := view.Generate(exercise.Request{Kind: exercise.KindGrammar, Variant: exercise.VariantUse, PassageID: c.PassageID, TokenID: c.TokenID}, rand.New(rand.NewSource(1)))
				if !ok {
					v.err("reading", l.ID, "%s has a reading but no question about it can be asked here", c.PassageID)
					continue
				}
				v.rep.Stats["items.checked"]++
				v.checkItem(use, l.ID)
				for _, ev := range use.Evidence {
					if ev.Target != exercise.TargetContextVoice {
						v.err("reading", l.ID, "the question about the meaning of %s gives evidence about %s", c.PassageID, ev.Target)
					}
				}
			}
		}
		// Session plans: several seeds and retry attempts.
		variety := map[string]bool{}
		session := v.eng.SessionView(sc, ref)
		for seed := int64(1); seed <= 8; seed++ {
			in := exercise.PlanInput{Lesson: ref, Scope: sc, Seed: seed, Attempt: int(seed) % 3}
			plan, err := v.eng.Plan(in)
			if err != nil {
				v.err("plan", l.ID, "%v", err)
				break
			}
			v.rep.Stats["plans.checked"]++
			v.sessionScope(session, ref, in, plan)
			keys := map[string]bool{}
			var sig []string
			cover, lexCover := map[string]int{}, map[string]int{}
			prod, recog := 0, 0
			// The lesson that closes a voice subsection is read entirely in
			// the New Testament: every question shows a verse, none twice.
			reading := l.Kind == content.LessonCapstone
			versesUsed := map[string]bool{}
			for i, pl := range plan {
				it := pl.Item
				v.checkItem(it, l.ID)
				if reading {
					ps := b.Passage(it.PassageID)
					switch {
					case it.Prompt.Passage == nil || ps == nil:
						v.err("plan", l.ID, "item %s of a New Testament reading lesson shows no verse", it.Key)
					case versesUsed[ps.Reference]:
						v.err("plan", l.ID, "the verse %s appears twice in one reading session", ps.Reference)
					default:
						versesUsed[ps.Reference] = true
					}
				}
				if keys[it.Key] {
					v.err("plan", l.ID, "repeats item %s within one session", it.Key)
				}
				keys[it.Key] = true
				sig = append(sig, it.Key)
				for _, c := range it.ConceptIDs {
					cover[c]++
				}
				for _, ev := range it.Evidence {
					if strings.HasPrefix(ev.Target, "lex:") {
						lexCover[strings.TrimPrefix(ev.Target, "lex:")]++
					}
				}
				if it.Mode == exercise.ModeProduction {
					prod++
				} else {
					recog++
				}
				if !reading && it.Kind == exercise.KindNTParse && i != len(plan)-1 {
					v.err("plan", l.ID, "the contextual capstone is not the last planned item")
				}
				if f := b.Form(it.FormID); f != nil && !sc.Eligible(f) {
					v.err("order", l.ID, "item %s tests a form before it is taught", it.Key)
				}
			}
			if len(l.Practice.Capstones) > 0 && plan[len(plan)-1].Item.Kind != exercise.KindNTParse {
				v.err("plan", l.ID, "session does not end with the contextual capstone")
			}
			if len(plan) < l.Practice.Items-2 {
				v.err("plan", l.ID, "only %d of %d items could be generated (seed %d)", len(plan), l.Practice.Items, seed)
			} else if len(plan) < l.Practice.Items {
				v.warn("plan", l.ID, "session shortened to %d of %d items (seed %d)", len(plan), l.Practice.Items, seed)
			}
			for _, c := range l.Practice.RequiredConceptIDs {
				if cover[c] < 2 {
					v.err("coverage", l.ID, "required concept %s has %d independent items in a session (seed %d); need 2 so a retry has a parallel item", c, cover[c], seed)
				}
			}
			for _, id := range l.IntroLexemeIDs {
				if lexCover[id] == 0 {
					v.err("coverage", l.ID, "new verb %s is never tested for meaning (seed %d)", id, seed)
				}
			}
			if !reading && (prod == 0 || recog == 0) {
				v.err("coverage", l.ID, "session lacks %s items (seed %d)", map[bool]string{true: "production", false: "recognition"}[prod == 0], seed)
			}
			sort.Strings(sig)
			variety[strings.Join(sig, "|")] = true
		}
		if len(variety) < 2 {
			v.err("plan", l.ID, "every seed yields the same session; a failed checkpoint needs a fresh parallel session")
		}
	}
	for _, t := range b.Templates {
		if len(refs) > 0 && !kindsSeen[t.Kind] {
			v.err("templates", t.Kind, "no item of this kind can be generated from the bundle")
		}
	}
}

// ---- release gate ----------------------------------------------------------

func (v *validator) release() {
	b := v.b
	if b.Manifest.ReleaseStatus != "released" {
		v.block("status", "manifest", "bundle is marked %q, not released", b.Manifest.ReleaseStatus)
	}
	byKind := map[string][]string{}
	for _, u := range b.Review.Units {
		switch {
		case u.Status == "approved" && (strings.TrimSpace(u.Reviewer) == "" || u.Date == ""):
			v.err("review", u.ID, "marked approved without a named reviewer and date")
		case u.Status != "approved":
			byKind[u.Kind] = append(byKind[u.Kind], u.ID)
		}
	}
	v.rep.Stats["review.units"] = len(b.Review.Units)
	var kinds []string
	for k := range byKind {
		kinds = append(kinds, k)
	}
	sort.Strings(kinds)
	for _, k := range kinds {
		ids := byKind[k]
		v.rep.Stats["review.pending."+k] = len(ids)
		v.block("editorial-review", k, "%d %s unit(s) not approved by a qualified reviewer: %s", len(ids), k, strings.Join(ids, ", "))
	}
	if len(b.Review.Units) == 0 {
		v.block("editorial-review", "ledger", "the review ledger is empty")
	}
	for _, q := range b.Review.OpenQuestions {
		if q.Status != "closed" {
			v.block("open-question", q.ID, "%s: %s", q.Subject, q.Question)
		}
	}
	for i := range b.Forms {
		if f := &b.Forms[i]; f.Provenance.Kind == "paradigm" && len(f.Provenance.Anchors) == 1 && strings.HasPrefix(f.Provenance.Anchors[0], "unanchored:") {
			v.rep.Stats["forms.unanchored"]++
		}
	}
	if n := v.rep.Stats["forms.unanchored"]; n > 0 {
		v.block("unverified-forms", "forms", "%d taught form(s) belong to paradigms with no attested cell and need explicit reviewer sign-off", n)
	}
}

// sessionScope checks a planned session against the grammatical scope of its
// lesson (ADR 0013): every form a question is on, every Greek form offered as
// a choice, and every highlighted verb of a verse belongs to the lesson, and
// so does the retry of each question. It also checks that a learner who has
// finished the course gets the very same session: what was learned after a
// lesson never changes the lesson.
func (v *validator) sessionScope(session *exercise.View, ref *content.LessonRef, in exercise.PlanInput, plan []exercise.Planned) {
	l := ref.Lesson
	inScope := func(greek string) bool {
		forms := v.b.Homographs(greek)
		if len(forms) == 0 {
			return true // a piece or a stem, not a whole form
		}
		for _, f := range forms {
			if session.Has(f) {
				return true
			}
		}
		return false
	}
	check := func(it *exercise.Item, what string) {
		if f := v.b.Form(it.FormID); f != nil && !session.Has(f) {
			v.err("scope", l.ID, "%s %s is on %s (%s), outside the lesson's grammatical scope", what, it.Key, f.Surface, f.ParadigmKey())
		}
		if it.Kind == exercise.KindLexical {
			return // dictionary forms and glosses, not inflected forms
		}
		if it.Prompt.Greek != "" && !inScope(it.Prompt.Greek) {
			v.err("scope", l.ID, "%s %s shows %s, outside the lesson's grammatical scope", what, it.Key, it.Prompt.Greek)
		}
		for _, o := range it.Prompt.Options {
			if o.Lang == "grc" && !strings.HasPrefix(o.Text, "-") && !strings.HasSuffix(o.Text, "-") && !inScope(o.Text) {
				v.err("scope", l.ID, "%s %s offers %s, outside the lesson's grammatical scope", what, it.Key, o.Text)
			}
		}
	}
	var keys []string
	for _, pl := range plan {
		keys = append(keys, pl.Item.Key)
	}
	for _, pl := range plan {
		check(pl.Item, "question")
		var wrong []string
		for _, ev := range pl.Item.Evidence {
			wrong = append(wrong, ev.Target)
		}
		if rem, ok := v.eng.Remedial(pl.Item, wrong, in.Scope, ref, in.Filter, in.Seed+1, keys, nil); ok {
			check(rem, "the retry of "+pl.Item.Key+",")
		}
	}
	// The same lesson for a learner who has since finished the course.
	refs := v.b.Lessons()
	lex, con := v.b.TaughtThrough(refs[len(refs)-1].Index)
	later := in
	later.Scope = exercise.Scope{Lexemes: lex, Concepts: con}
	again, err := v.eng.Plan(later)
	if err != nil || len(again) != len(plan) {
		v.err("scope", l.ID, "a learner who has finished the course gets a different session (seed %d): %d questions for %d, %v", in.Seed, len(again), len(plan), err)
		return
	}
	for i := range plan {
		if again[i].Item.Key != plan[i].Item.Key {
			v.err("scope", l.ID, "a learner who has finished the course gets a different session (seed %d): question %d is %s, not %s", in.Seed, i+1, again[i].Item.Key, plan[i].Item.Key)
			return
		}
	}
}

// minTaughtVerbs is the least number of verbs a lesson that practises every
// verb taught so far should have to ask about, when more are known.
const minTaughtVerbs = 4

// focus holds every lesson's focus to its own tense (ADR 0013): a paradigm
// of another tense is declared as an explicit comparison, or belongs to a
// lesson that introduces verbs, which it then covers in every tense listed.
// And the focus names every paradigm the lesson teaches (ADR 0017). A regular
// lesson declares which verbs it practises (ADR 0018).
func (v *validator) focus() {
	for _, ref := range v.b.Lessons() {
		l := ref.Lesson
		focus, compare := map[string]bool{}, map[string]bool{}
		for _, k := range l.Practice.FocusParadigms {
			focus[k] = true
		}
		for _, k := range l.Practice.CompareParadigms {
			compare[k] = true
			if !focus[k] || ref.Section.Owns(k) {
				v.err("scope", l.ID, "compares %s, which is not a paradigm of another tense in its focus", k)
			}
		}
		introduces := l.Kind == content.LessonOrdinary && len(l.IntroLexemeIDs) > 0
		own := false
		for _, k := range l.Practice.FocusParadigms {
			if ref.Section.Owns(k) {
				own = true
			} else if !compare[k] && !introduces {
				v.err("scope", l.ID, "focus reaches into another tense (%s) without declaring the comparison", k)
			}
		}
		if l.Kind == content.LessonChallenge && !own {
			v.err("scope", l.ID, "a challenge without a paradigm of its own tense")
		}
		// Only the last challenge of the indicative, and the last of the
		// participles, is cumulative.
		last := ""
		for _, r := range v.b.Lessons() {
			if r.Lesson.Kind == content.LessonChallenge && r.Section.Mood == ref.Section.Mood {
				last = r.Lesson.ID
			}
		}
		if l.Kind == content.LessonChallenge && l.ID != last && len(compare) > 0 {
			v.err("scope", l.ID, "a section challenge keeps to its own tense; only the course challenge is cumulative")
		}
		// Whatever a lesson teaches it can practise (ADR 0017). A concept
		// brings no paradigm into a lesson that the focus does not declare,
		// so a concept whose forms all lie outside the focus would be taught
		// and never asked: the focus has to name the paradigm.
		lex, con := v.b.TaughtThrough(ref.Index)
		at := exercise.Scope{Lexemes: lex, Concepts: con}
		session := v.eng.SessionView(at, ref)
		switch verbs := l.Practice.Verbs; {
		case l.Kind != content.LessonOrdinary:
			if verbs != "" {
				v.err("scope", l.ID, "declares verbs %q; only a regular lesson does", verbs)
			}
		case verbs != content.VerbsOwn && verbs != content.VerbsTaught:
			v.err("scope", l.ID, "does not declare which verbs it practises: verbs is %q, not %q or %q", verbs, content.VerbsOwn, content.VerbsTaught)
			continue // nothing is in its scope
		case verbs == content.VerbsTaught:
			asked := map[string]bool{}
			for _, f := range session.Forms() {
				asked[f.LexemeID] = true
			}
			if len(asked) < minTaughtVerbs && len(asked) < len(lex) {
				v.warn("variety", l.ID, "practises every verb taught so far, and only %d of the %d have a form it can ask; what it teaches may hold the others back", len(asked), len(lex))
			}
		}
		for _, c := range l.TeachesConceptIDs {
			taught, in := 0, 0
			for i := range v.b.Forms {
				f := &v.b.Forms[i]
				has := f.VoiceConceptID == c
				for _, fc := range f.ConceptIDs {
					has = has || fc == c
				}
				if has && at.Eligible(f) {
					taught++
					if session.Has(f) {
						in++
					}
				}
			}
			if taught > 0 && in == 0 {
				v.err("scope", l.ID, "teaches %s, and none of its %d forms is in a paradigm of the lesson's focus", c, taught)
			}
		}
	}
}
