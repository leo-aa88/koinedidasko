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

	lexemes  map[string]*Lexeme
	forms    map[string]*Form
	concepts map[string]*Concept
	passages map[string]*Passage
	lessons  map[string]*LessonRef
	order    []*LessonRef
	byLexeme map[string][]*Form
	bySpell  map[string][]*Form // LetterKey of every accepted spelling -> forms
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
		"pronouns.json": &b.Pronouns,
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
	for i := range b.Lexemes {
		b.lexemes[b.Lexemes[i].ID] = &b.Lexemes[i]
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

// CellKey is the grammatical cell "tense.voice.pn" of the form.
func (f *Form) CellKey() string {
	return f.Features.Tense + "." + f.Features.Voice + "." + f.Features.PN()
}

// ParadigmKey is the "tense.voice" of the paradigm the form belongs to. For
// almost every form that is its own tense and voice. In a paradigm of mixed
// voice (εἰμί's imperfect: ἤμην is middle among active forms) it is the
// paradigm's, so that the paradigm stays one unit for lessons and tables.
func (f *Form) ParadigmKey() string {
	key := strings.TrimPrefix(f.ParadigmID, f.LexemeID+".")
	if key == f.ParadigmID || key == "" {
		return f.Features.Tense + "." + f.Features.Voice
	}
	key, _, _ = strings.Cut(key, "~")
	return key
}

// OwnVoice reports whether the form's voice differs from its paradigm's.
func (f *Form) OwnVoice() bool {
	return f.ParadigmKey() != f.Features.Tense+"."+f.Features.Voice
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
