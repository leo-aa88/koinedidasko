// Package exercise generates and grades exercise items (TDD §4). Items are
// produced by a small, fixed set of templates over reviewed form records; no
// template ever creates a Greek spelling or a verse. The server keeps the
// whole Item; the client only ever receives its Prompt before answering.
package exercise

import (
	"fmt"
	"math/rand"
	"sort"
	"strings"

	"github.com/leo-aa88/koinedidasko/internal/content"
	"github.com/leo-aa88/koinedidasko/internal/greek"
)

// Kinds, as in the exercise contract.
const (
	KindLexical   = "lexical_choice"
	KindG2E       = "greek_to_english"
	KindE2G       = "english_to_greek"
	KindAssemble  = "assemble"
	KindDecompose = "decompose"
	KindStem      = "stem_choice"
	KindEnding    = "ending_choice"
	KindGrammar   = "grammar_choice"
	KindTransform = "transform"
	KindConjugate = "conjugate"
	KindParse     = "parse"
	KindNTParse   = "nt_parse"

	ModeRecognition = "recognition"
	ModeProduction  = "production"
)

// Option is one selectable choice with an opaque, per-item random id.
type Option struct {
	ID    string `json:"id"`
	Text  string `json:"text"`
	Lang  string `json:"lang,omitempty"`
	Label string `json:"label,omitempty"`
}

// Field is one dimension of a parse question.
type Field struct {
	Name    string   `json:"name"`
	Label   string   `json:"label"`
	Options []Option `json:"options"`
}

// PromptToken is one passage word as shown to the learner.
type PromptToken struct {
	Surface string `json:"surface"`
	After   string `json:"after"`
	Target  bool   `json:"target,omitempty"`
	Gloss   string `json:"gloss,omitempty"`
}

// PromptPassage is a passage as shown before answering (no translation).
type PromptPassage struct {
	Reference string        `json:"reference"`
	Tokens    []PromptToken `json:"tokens"`
	IsExcerpt bool          `json:"isExcerpt"`
	Credits   string        `json:"credits"`
}

// PromptBlock is an unlabelled piece shown in a decompose question.
type PromptBlock struct {
	Text      string `json:"text"`
	Highlight bool   `json:"highlight,omitempty"`
}

// Prompt is everything the client may see before answering. It contains no
// answer key, no diagnostics and no accepted set.
type Prompt struct {
	Kind        string         `json:"kind"`
	Instruction string         `json:"instruction"`
	Greek       string         `json:"greek,omitempty"`
	English     string         `json:"english,omitempty"`
	Cue         string         `json:"cue,omitempty"`
	Options     []Option       `json:"options,omitempty"`
	Pieces      []Option       `json:"pieces,omitempty"`
	Blocks      []PromptBlock  `json:"blocks,omitempty"`
	Fields      []Field        `json:"fields,omitempty"`
	Mood        string         `json:"mood,omitempty"`
	Passage     *PromptPassage `json:"passage,omitempty"`
	TypedInput  bool           `json:"typedInput,omitempty"`
	MaxLength   int            `json:"maxLength,omitempty"`
}

// Answer is the server-only key.
type Answer struct {
	Options  []string            `json:"options,omitempty"`
	Sequence []string            `json:"sequence,omitempty"`
	Texts    []string            `json:"texts,omitempty"`
	Analyses []map[string]string `json:"analyses,omitempty"`
	// Diagnostics explains, per wrong option or piece id, what that choice
	// actually is.
	Diagnostics map[string]string `json:"diagnostics,omitempty"`
	// Other maps the AccentKey of other real spellings to what they are, to
	// diagnose a typed answer that is a different real form.
	Other map[string]string `json:"other,omitempty"`
}

// Evidence binds a knowledge target to the part of the item that tests it.
// Field is "" for the whole item, or a parse field ("lemma", "tense",
// "voice", "pn").
type Evidence struct {
	Target string `json:"target"`
	Field  string `json:"field,omitempty"`
}

// Feedback is revealed after grading.
type Feedback struct {
	Correct     string `json:"correct"`
	Explanation string `json:"explanation"`
	FormID      string `json:"formId,omitempty"`
	Translation string `json:"translation,omitempty"`
	Note        string `json:"note,omitempty"`
}

// Item is the immutable server-side snapshot of one generated exercise.
type Item struct {
	Kind       string     `json:"kind"`
	Key        string     `json:"key"`
	Mode       string     `json:"mode"`
	FormID     string     `json:"formId,omitempty"`
	LexemeID   string     `json:"lexemeId,omitempty"`
	PassageID  string     `json:"passageId,omitempty"`
	TokenID    string     `json:"tokenId,omitempty"`
	ConceptIDs []string   `json:"conceptIds,omitempty"`
	Prompt     Prompt     `json:"prompt"`
	Answer     Answer     `json:"answer"`
	Evidence   []Evidence `json:"evidence"`
	Feedback   Feedback   `json:"feedback"`
	Hint       string     `json:"hint"`
}

// Scope is what one learner has been taught: introduced verbs and concepts.
type Scope struct {
	Lexemes  map[string]bool
	Concepts map[string]bool
}

// Engine generates items from a bundle.
type Engine struct {
	B *content.Bundle
}

// Eligible reports whether every prerequisite of f has been taught.
func (sc Scope) Eligible(f *content.Form) bool {
	if !sc.Lexemes[f.LexemeID] {
		return false
	}
	for _, c := range f.ConceptIDs {
		if !sc.Concepts[c] {
			return false
		}
	}
	return true
}

// EligibleForms returns every form the scope may be tested on, in stable order.
func (e *Engine) EligibleForms(sc Scope) []*content.Form { return e.View(sc).eligible }

// Tenses returns the tenses with at least one eligible form, in course order.
func (e *Engine) Tenses(sc Scope) []string { return e.View(sc).tenses }

// ---- helpers ---------------------------------------------------------------

// View is a scope indexed once, so that many items can be generated for the
// same learner without rescanning the bundle.
type View struct {
	e        *Engine
	sc       Scope
	eligible []*content.Form
	byLexeme map[string][]*content.Form
	byCell   map[string][]*content.Form
	tenses   []string
}

// View indexes a scope.
func (e *Engine) View(sc Scope) *View {
	v := &View{e: e, sc: sc, byLexeme: map[string][]*content.Form{}, byCell: map[string][]*content.Form{}}
	seen := map[string]bool{}
	for i := range e.B.Forms {
		f := &e.B.Forms[i]
		if !sc.Eligible(f) {
			continue
		}
		v.eligible = append(v.eligible, f)
		v.byLexeme[f.LexemeID] = append(v.byLexeme[f.LexemeID], f)
		v.byCell[f.CellKey()] = append(v.byCell[f.CellKey()], f)
		seen[f.Features.Tense] = true
	}
	for _, t := range content.Tenses {
		if seen[t] {
			v.tenses = append(v.tenses, t)
		}
	}
	return v
}

// Forms returns the eligible forms in stable order.
func (v *View) Forms() []*content.Form { return v.eligible }

type gen struct {
	*View
	rng *rand.Rand
}

func (g *gen) id() string {
	const hexd = "0123456789abcdef"
	b := make([]byte, 10)
	for i := range b {
		b[i] = hexd[g.rng.Intn(16)]
	}
	return string(b)
}

func (g *gen) shuffle(o []Option) {
	g.rng.Shuffle(len(o), func(i, j int) { o[i], o[j] = o[j], o[i] })
}

// Describe names a form's grammar for learners: "present active, 1st person plural".
func Describe(f *content.Form) string {
	return content.TenseNames[f.Features.Tense] + " " + content.VoiceNames[f.Features.Voice] + ", " + content.PersonNumberNames[f.Features.PN()]
}

// TargetLex, TargetCell, TargetTense and TargetVoice build knowledge-target ids.
func TargetLex(lexemeID string) string { return "lex:" + lexemeID }

// TargetCell is the grammatical-cell target of a form.
func TargetCell(f *content.Form) string { return "cell:" + f.CellKey() }

// TargetTense is the tense-recognition target.
func TargetTense(t string) string { return "tense:" + t }

// TargetVoice is the voice-recognition target.
func TargetVoice(v string) string { return "voice:" + v }

// ruleTargets are the rule/stem concepts a form exercises.
func (g *gen) ruleTargets(f *content.Form) []Evidence {
	var out []Evidence
	for _, c := range f.ConceptIDs {
		if !strings.HasPrefix(c, "pat:") {
			out = append(out, Evidence{Target: c})
		}
	}
	return out
}

var aspectCue = map[string]string{
	content.TensePresent:    "present",
	content.TenseImperfect:  "past, action in progress",
	content.TenseFuture:     "future",
	content.TenseAorist:     "past, simply stated",
	content.TensePerfect:    "completed, with a lasting result",
	content.TensePluperfect: "a state already complete in the past",
}

func distance(a, b *content.Form) int {
	d := 0
	if a.Features.Tense != b.Features.Tense {
		d++
	}
	if a.Features.Voice != b.Features.Voice {
		d++
	}
	if a.Features.Person != b.Features.Person {
		d++
	}
	if a.Features.Number != b.Features.Number {
		d++
	}
	if a.LexemeID != b.LexemeID {
		d += 2
	}
	return d
}

func sameSpelling(a, b *content.Form) bool {
	for _, x := range a.Spellings() {
		for _, y := range b.Spellings() {
			if greek.LetterKey(x) == greek.LetterKey(y) {
				return true
			}
		}
	}
	return false
}

// neighbours returns eligible forms other than f, nearest first: same verb
// with one feature changed, then two, …, then the same cell of other verbs.
func (g *gen) neighbours(f *content.Form) []*content.Form {
	var out []*content.Form
	for _, c := range g.byLexeme[f.LexemeID] {
		if c.ID != f.ID {
			out = append(out, c)
		}
	}
	for _, c := range g.byCell[f.CellKey()] {
		if c.LexemeID != f.LexemeID {
			out = append(out, c)
		}
	}
	g.rng.Shuffle(len(out), func(i, j int) { out[i], out[j] = out[j], out[i] })
	sort.SliceStable(out, func(i, j int) bool { return distance(f, out[i]) < distance(f, out[j]) })
	return out
}

func contrast(f, d *content.Form) string {
	return fmt.Sprintf("%s is %s: “%s”.", d.Surface, Describe(d), d.English[0])
}

func (g *gen) lexeme(f *content.Form) *content.Lexeme { return g.e.B.Lexeme(f.LexemeID) }

func blocksLine(f *content.Form) string {
	var parts []string
	for _, b := range f.Decomposition.Blocks {
		parts = append(parts, b.Text+" ("+b.Label+")")
	}
	return strings.Join(parts, " + ")
}

func kindsLine(f *content.Form) string {
	var parts []string
	for _, b := range f.Decomposition.Blocks {
		parts = append(parts, b.Label)
	}
	return strings.Join(parts, " + ")
}

func explain(f *content.Form) string {
	s := fmt.Sprintf("%s = %s: “%s”.", f.Surface, Describe(f), f.English[0])
	if f.Applicability == "deponent" {
		s += " The form is " + content.VoiceNames[f.Features.Voice] + ", but this verb uses it with an active meaning."
	}
	if f.Features.Voice == content.VoiceMP && f.Sense == "passive" {
		s += " The same spelling also serves as the middle; context decides."
	}
	return s
}
