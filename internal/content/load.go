package content

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"sort"
	"strings"

	"github.com/leo-aa88/koinedidasko/internal/greek"
)

// Bundle is the loaded, indexed, read-only curriculum.
type Bundle struct {
	Manifest  Manifest
	Lexemes   []Lexeme
	Forms     []Form
	Concepts  []Concept
	Passages  []Passage
	Sections  []Section
	Templates []Template
	Review    Review
	// Pronouns are the subject pronouns attested in the New Testament.
	Pronouns []Pronoun
	// Articles is the definite article, cell by cell, as the text has it.
	Articles []Article
	// Pools is the editorial policy of the passage pools (ADR 0012).
	Pools PoolPolicy

	byLemma map[string]*Lexeme

	lexemes  map[string]*Lexeme
	forms    map[string]*Form
	concepts map[string]*Concept
	passages map[string]*Passage
	lessons  map[string]*LessonRef
	order    []*LessonRef
	byLexeme map[string][]*Form
	bySpell  map[string][]*Form // LetterKey of every accepted spelling -> forms
	// Passage pools (ADR 0012): every passage with one highlighted, studied
	// verb, by verb, tense and morphological voice, and by paradigm.
	pools      map[string][]*Passage
	poolKeys   []string
	byParadigm map[string][]*Passage
	readings   []*Passage
}

// LessonRef is a lesson with its place in the curriculum.
type LessonRef struct {
	Lesson     *Lesson
	Section    *Section
	Subsection *Subsection
	// Index is the 0-based position in the whole course.
	Index int
}

func readStrict(fsys fs.FS, name string, v any) ([]byte, error) {
	raw, err := fs.ReadFile(fsys, name)
	if err != nil {
		return nil, err
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	return raw, nil
}

// Load reads a bundle, verifies every file against the manifest hash and
// builds the indexes. Unknown JSON fields and hash mismatches are errors.
func Load(fsys fs.FS) (*Bundle, error) {
	b := &Bundle{}
	if _, err := readStrict(fsys, "manifest.json", &b.Manifest); err != nil {
		return nil, err
	}
	targets := map[string]any{
		"lexemes.json": &b.Lexemes, "forms.json": &b.Forms, "concepts.json": &b.Concepts,
		"passages.json": &b.Passages, "templates.json": &b.Templates, "editorial-review.json": &b.Review,
		"pronouns.json": &b.Pronouns, "pools.json": &b.Pools, "article.json": &b.Articles,
	}
	var names []string
	for name := range b.Manifest.Files {
		names = append(names, name)
	}
	sort.Strings(names)
	h := sha256.New()
	for _, name := range names {
		var raw []byte
		var err error
		switch {
		case strings.HasPrefix(name, "sections/"):
			var s Section
			raw, err = readStrict(fsys, name, &s)
			b.Sections = append(b.Sections, s)
		case targets[name] != nil:
			raw, err = readStrict(fsys, name, targets[name])
		default:
			raw, err = fs.ReadFile(fsys, name) // audit files: hashed, not interpreted
		}
		if err != nil {
			return nil, err
		}
		sum := sha256.Sum256(raw)
		if got := hex.EncodeToString(sum[:]); got != b.Manifest.Files[name] {
			return nil, fmt.Errorf("content bundle: %s does not match the manifest checksum", name)
		}
		fmt.Fprintf(h, "%s %s\n", name, b.Manifest.Files[name])
	}
	if got := hex.EncodeToString(h.Sum(nil)); got != b.Manifest.Hash {
		return nil, fmt.Errorf("content bundle: manifest hash mismatch")
	}
	sort.Slice(b.Sections, func(i, j int) bool { return b.Sections[i].Order < b.Sections[j].Order })
	b.index()
	return b, nil
}

func (b *Bundle) index() {
	b.lexemes, b.forms, b.concepts = map[string]*Lexeme{}, map[string]*Form{}, map[string]*Concept{}
	b.passages, b.lessons = map[string]*Passage{}, map[string]*LessonRef{}
	b.byLexeme, b.bySpell = map[string][]*Form{}, map[string][]*Form{}
	b.byLemma = map[string]*Lexeme{}
	for i := range b.Lexemes {
		b.lexemes[b.Lexemes[i].ID] = &b.Lexemes[i]
		b.byLemma[b.Lexemes[i].Lemma] = &b.Lexemes[i]
	}
	for i := range b.Forms {
		f := &b.Forms[i]
		b.forms[f.ID] = f
		b.byLexeme[f.LexemeID] = append(b.byLexeme[f.LexemeID], f)
		seen := map[string]bool{}
		for _, sp := range f.Spellings() {
			if k := greek.LetterKey(sp); !seen[k] {
				seen[k] = true
				b.bySpell[k] = append(b.bySpell[k], f)
			}
		}
	}
	for i := range b.Concepts {
		b.concepts[b.Concepts[i].ID] = &b.Concepts[i]
	}
	b.pools, b.byParadigm, b.poolKeys, b.readings = map[string][]*Passage{}, map[string][]*Passage{}, nil, nil
	for i := range b.Passages {
		if p := &b.Passages[i]; len(p.TargetTokenIDs) == 1 {
			if f := b.forms[p.targetFormID()]; f != nil {
				k := f.PoolKey()
				if len(b.pools[k]) == 0 {
					b.poolKeys = append(b.poolKeys, k)
				}
				b.pools[k] = append(b.pools[k], p)
				b.byParadigm[f.ParadigmKey()] = append(b.byParadigm[f.ParadigmKey()], p)
				if p.Reading != nil {
					b.readings = append(b.readings, p)
				}
			}
		}
	}
	sort.Strings(b.poolKeys)
	for i := range b.Passages {
		b.passages[b.Passages[i].ID] = &b.Passages[i]
	}
	for si := range b.Sections {
		s := &b.Sections[si]
		for ui := range s.Subsections {
			u := &s.Subsections[ui]
			for li := range u.Lessons {
				ref := &LessonRef{Lesson: &u.Lessons[li], Section: s, Subsection: u, Index: len(b.order)}
				b.order = append(b.order, ref)
				b.lessons[ref.Lesson.ID] = ref
			}
		}
	}
}

// Spellings returns every accepted real spelling of the form, displayed first.
func (f *Form) Spellings() []string {
	return append([]string{f.Surface}, f.Aliases...)
}

// Spelled reports whether s is one of the form's spellings, accents and
// breathings included.
func (f *Form) Spelled(s string) bool {
	k := greek.AccentKey(s)
	for _, sp := range f.Spellings() {
		if greek.AccentKey(sp) == k {
			return true
		}
	}
	return false
}

// CellKey is the grammatical cell "tense.voice.pn" of the form. For a
// participle it is its pattern, "ptcp.pres.act": gender, case and number are
// dimensions of their own, and the 24 cells of one pattern are too rarely met
// to be tracked one by one (ADR 0019).
func (f *Form) CellKey() string {
	if f.Features.IsParticiple() {
		return PtcpPrefix + f.Features.Tense + "." + f.Features.Voice
	}
	return f.Features.Tense + "." + f.Features.Voice + "." + f.Features.PN()
}

// ParadigmKey is the "tense.voice" of the paradigm the form belongs to. For
// almost every form that is its own tense and voice. In a paradigm of mixed
// voice (εἰμί's imperfect: ἤμην is middle among active forms) it is the
// paradigm's, so that the paradigm stays one unit for lessons and tables.
func (f *Form) ParadigmKey() string {
	key := strings.TrimPrefix(f.ParadigmID, f.LexemeID+".")
	if key == f.ParadigmID || key == "" {
		return f.Features.keyPrefix() + f.Features.Tense + "." + f.Features.Voice
	}
	key, _, _ = strings.Cut(key, "~")
	return key
}

// OwnVoice reports whether the form's voice differs from its paradigm's.
func (f *Form) OwnVoice() bool {
	return f.ParadigmKey() != f.Features.keyPrefix()+f.Features.Tense+"."+f.Features.Voice
}

// Lexeme returns the lexeme with the given id, or nil.
func (b *Bundle) Lexeme(id string) *Lexeme { return b.lexemes[id] }

// SubjectPronouns returns the nominative pronouns for a person and number
// ("3sg": αὐτός, αὐτή, αὐτό), masculine, feminine, neuter.
func (b *Bundle) SubjectPronouns(pn string) []Pronoun {
	out := []Pronoun{}
	for _, p := range b.Pronouns {
		if p.PN == pn {
			out = append(out, p)
		}
	}
	return out
}

// Form returns the form with the given id, or nil.
func (b *Bundle) Form(id string) *Form { return b.forms[id] }

// Concept returns the concept with the given id, or nil.
func (b *Bundle) Concept(id string) *Concept { return b.concepts[id] }

// Passage returns the passage with the given id, or nil.
func (b *Bundle) Passage(id string) *Passage { return b.passages[id] }

// Lesson returns the lesson reference with the given id, or nil.
func (b *Bundle) Lesson(id string) *LessonRef { return b.lessons[id] }

// Lessons returns every lesson in course order.
func (b *Bundle) Lessons() []*LessonRef { return b.order }

// FormsOf returns the forms of a lexeme in paradigm order.
func (b *Bundle) FormsOf(lexemeID string) []*Form { return b.byLexeme[lexemeID] }

// FormForToken links an indicative token of the corpus to the studied form
// it is: the same verb, tense, person and number, the same spelling (a
// second accent thrown back by an enclitic is not part of the spelling), and
// a voice the form answers to: its own, either voice for a shared
// middle/passive form, or a tag declared in an annotation override
// (ADR 0010). It returns nil when the course teaches no such form. The build
// links passage targets by the same rule.
func (b *Bundle) FormForToken(lemma, tense, voice string, person int, number, surface string) *Form {
	lx := b.byLemma[lemma]
	if lx == nil {
		return nil
	}
	key := func(s string, enclitic bool) string {
		if enclitic {
			return greek.LetterKey(s)
		}
		return greek.AccentKey(greek.DropEncliticAccent(s))
	}
	for _, f := range b.byLexeme[lx.ID] {
		if f.Features.IsParticiple() || f.Features.Tense != tense || f.Features.Person != person || f.Features.Number != number {
			continue
		}
		enc := f.Provenance.Enclitic
		for _, sp := range f.Spellings() {
			if key(sp, enc) != key(surface, enc) {
				continue
			}
			if f.Features.Voice == voice || (f.Features.Voice == VoiceMP && (voice == VoiceMiddle || voice == VoicePassive)) {
				return f
			}
			for _, o := range f.Provenance.Overrides {
				if o.CorpusVoice == voice && key(o.Spelling, enc) == key(surface, enc) {
					return f
				}
			}
		}
	}
	return nil
}

// PoolKey names a passage pool: one verb in one tense and one morphological
// voice ("poieo|impf|mp"). The voice is the form's own, so a shared
// middle/passive form is in the middle/passive pool whatever it means in a
// verse, and εἰμί's ἤμην is in a middle pool of its own. A participle's tense
// is written "ptcp.pres" (PoolTense).
func PoolKey(lexemeID, tense, voice string) string { return lexemeID + "|" + tense + "|" + voice }

// PoolKey is the pool a verse with this form highlighted belongs to.
func (f *Form) PoolKey() string {
	return PoolKey(f.LexemeID, PoolTense(f.Features.Mood, f.Features.Tense), f.Features.Voice)
}

func (p *Passage) targetFormID() string {
	if len(p.TargetTokenIDs) != 1 {
		return ""
	}
	if t := p.Token(p.TargetTokenIDs[0]); t != nil {
		return t.FormID
	}
	return ""
}

// TargetForm returns the studied form highlighted in the passage, or nil.
func (b *Bundle) TargetForm(p *Passage) *Form { return b.forms[p.targetFormID()] }

// Pool returns the passages of one pool, in bundle order.
func (b *Bundle) Pool(key string) []*Passage { return b.pools[key] }

// PoolKeys returns the keys of every pool that has a passage, sorted.
func (b *Bundle) PoolKeys() []string { return b.poolKeys }

// VersesOf returns the passages whose highlighted form belongs to a
// paradigm ("impf.mp"), in bundle order. Lessons state their grammatical
// scope in paradigms, so this is how a lesson reaches the pools.
func (b *Bundle) VersesOf(paradigmKey string) []*Passage { return b.byParadigm[paradigmKey] }

// PooledPassages returns every passage that is in a pool, in bundle order.
func (b *Bundle) PooledPassages() []*Passage {
	var out []*Passage
	for i := range b.Passages {
		if p := &b.Passages[i]; b.TargetForm(p) != nil {
			out = append(out, p)
		}
	}
	return out
}

// ReadingPassages returns the passages that carry an editorial reading of a
// shared middle/passive form (ADR 0011), in bundle order.
func (b *Bundle) ReadingPassages() []*Passage { return b.readings }

// SharesVerse reports whether two passages show any verse in common. Verses
// are compared by their canonical reference ("ROM 1:9"), never by the
// displayed reference or the passage id, so an excerpt and the whole verse
// are the same verse.
func (p *Passage) SharesVerse(o *Passage) bool {
	for _, a := range p.Verses {
		for _, b := range o.Verses {
			if a == b {
				return true
			}
		}
	}
	return false
}

// Homographs returns every form (of any verb) with a spelling that is s,
// accents included. A surface string may have several legitimate analyses.
// Forms that share only their letters (μένει and μενεῖ) are different words;
// AccentTwins returns those.
func (b *Bundle) Homographs(s string) []*Form {
	var out []*Form
	for _, f := range b.bySpell[greek.LetterKey(s)] {
		if f.Spelled(s) {
			out = append(out, f)
		}
	}
	return out
}

// AccentTwins returns the forms that have the letters of s under a different
// accent: other words that only the accent tells apart from s.
func (b *Bundle) AccentTwins(s string) []*Form {
	var out []*Form
	for _, f := range b.bySpell[greek.LetterKey(s)] {
		if !f.Spelled(s) {
			out = append(out, f)
		}
	}
	return out
}

// Token returns the token with the given id in the passage, or nil.
func (p *Passage) Token(id string) *PassageToken {
	for i := range p.Tokens {
		if p.Tokens[i].ID == id {
			return &p.Tokens[i]
		}
	}
	return nil
}

// Text renders the excerpt exactly as the corpus prints it.
func (p *Passage) Text() string {
	var sb strings.Builder
	for _, t := range p.Tokens {
		sb.WriteString(t.Surface)
		sb.WriteString(DisplayAfter(t.After))
	}
	return strings.TrimSpace(sb.String())
}

// DisplayAfter renders the corpus "after" field of a token. The corpus
// stores either a space or the punctuation that replaces it; printed text
// needs a space after that punctuation. The stored value is never changed.
func DisplayAfter(after string) string {
	if after == "" || strings.HasSuffix(after, " ") {
		return after
	}
	return after + " "
}

// TaughtThrough returns the verbs and concepts introduced by the lessons up
// to and including course position i (0-based). Progress is linear, so this
// is exactly what a learner who reached that lesson may be tested on.
func (b *Bundle) TaughtThrough(i int) (lexemes, concepts map[string]bool) {
	lexemes, concepts = map[string]bool{}, map[string]bool{}
	for j := 0; j <= i && j < len(b.order); j++ {
		for _, id := range b.order[j].Lesson.IntroLexemeIDs {
			lexemes[id] = true
		}
		for _, id := range b.order[j].Lesson.TeachesConceptIDs {
			concepts[id] = true
		}
	}
	return lexemes, concepts
}
