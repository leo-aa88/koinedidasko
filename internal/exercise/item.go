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
	// SequenceKinds is the piece kind of each member of Sequence, so that a
	// built form can be graded piece by piece.
	SequenceKinds []string `json:"sequenceKinds,omitempty"`
	// Blame maps a wrong choice (an option id, or the AccentKey of a typed
	// real form) to the targets that choice shows confusion about: the
	// dimensions in which it differs from the right answer.
	Blame map[string][]string `json:"blame,omitempty"`
}

// Evidence binds a knowledge target to the part of the item that tests it,
// so that one mistake is charged to the thing that was actually wrong and
// not to every dimension of the form (TDD §7.4). Field is one of:
//
//	""            the whole item: right or wrong with it
//	lemma, tense, voice, pn   one field of a parse
//	cell          a parse: right only when tense, voice, person and number
//	              are all right
//	pieces:<kinds>  a built form: right when every piece of those kinds
//	              (comma-separated) is in its place
//	blame         a choice among real forms: credited when the item is right;
//	              charged only when the wrong choice differs from the right
//	              answer in this dimension (Answer.Blame)
//	positive      credited when the item is right; a miss cannot be
//	              attributed to it, so a miss records nothing
type Evidence struct {
	Target string `json:"target"`
	Field  string `json:"field,omitempty"`
}

// Evidence selectors.
const (
	OnBlame    = "blame"
	OnCell     = "cell"
	OnPositive = "positive"
	onPieces   = "pieces:"
)

// OnPieces grades a target on the pieces of the given kinds in a built form.
func OnPieces(kinds ...string) string { return onPieces + strings.Join(kinds, ",") }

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

// TargetPN is the person-and-number target ("pn:2pl"), independent of tense
// and voice.
func TargetPN(pn string) string { return "pn:" + pn }

// TargetPiece is the target of one kind of morphological piece
// ("piece:augment"), independent of the verb and tense it appears in.
func TargetPiece(kind string) string { return "piece:" + kind }

// TargetContextVoice is the target for reading a shared middle/passive form
// in context: deciding from a verse whether it is middle or passive in
// meaning. It is separate from TargetVoice, which is about recognising the
// form, so that a mistake of interpretation never counts against morphology.
const TargetContextVoice = "ctx:voice"

// PieceKinds are the piece kinds that have a mastery target, in word order.
var PieceKinds = []string{content.BlockPreverb, content.BlockAugment, content.BlockReduplication, content.BlockStem,
	content.BlockTense, content.BlockVowel, content.BlockEnding}

// blame lists the targets of f that choosing d instead of f shows confusion
// about: every dimension in which d differs.
func blame(f, d *content.Form) []string {
	out := []string{}
	if d.LexemeID != f.LexemeID {
		out = append(out, TargetLex(f.LexemeID))
	}
	t, v, p := d.Features.Tense != f.Features.Tense, d.Features.Voice != f.Features.Voice, d.Features.PN() != f.Features.PN()
	if t {
		out = append(out, TargetTense(f.Features.Tense))
	}
	if v {
		out = append(out, TargetVoice(f.Features.Voice))
	}
	if p {
		out = append(out, TargetPN(f.Features.PN()))
	}
	if t || v || p {
		out = append(out, TargetCell(f))
	}
	// Two different forms with one and the same description (ἵστημι has two
	// aorists, “I made stand” and “I stood”): what was confused is what the
	// word means.
	if len(out) == 0 && d.ID != f.ID {
		out = append(out, TargetLex(f.LexemeID))
	}
	return out
}

// sameAnalysis reports whether two forms of a verb share tense, voice, person
// and number.
func sameAnalysis(f, d *content.Form) bool {
	return f.LexemeID == d.LexemeID && f.Features.Tense == d.Features.Tense && f.Features.Voice == d.Features.Voice && f.Features.PN() == d.Features.PN()
}

// discriminated turns the blame of an item's wrong choices into its evidence:
// a dimension is tested only if getting the item right meant telling the
// answer apart from a choice that differs in it.
func discriminated(f *content.Form, blames map[string][]string) []Evidence {
	has := map[string]bool{}
	for _, targets := range blames {
		for _, t := range targets {
			has[t] = true
		}
	}
	var out []Evidence
	for _, t := range []string{TargetLex(f.LexemeID), TargetTense(f.Features.Tense), TargetVoice(f.Features.Voice), TargetPN(f.Features.PN()), TargetCell(f)} {
		if has[t] {
			out = append(out, Evidence{Target: t, Field: OnBlame})
		}
	}
	return out
}

// TargetVoice is the voice-recognition target.
func TargetVoice(v string) string { return "voice:" + v }

// voiceTaught reports whether the learner has been taught the form's voice.
// A form of a mixed paradigm (εἰμί's ἤμην, middle among active forms) is
// practised as a word from its paradigm's own lesson; its voice is asked,
// named in a prompt and counted as evidence only after the lesson that
// teaches it.
func (g *gen) voiceTaught(f *content.Form) bool {
	return f.VoiceConceptID == "" || g.sc.Concepts[f.VoiceConceptID]
}

// describe names a form's grammar for a prompt, leaving out a voice the
// learner has not been taught yet.
func (g *gen) describe(f *content.Form) string {
	if g.voiceTaught(f) {
		return Describe(f)
	}
	return content.TenseNames[f.Features.Tense] + ", " + content.PersonNumberNames[f.Features.PN()]
}

// voiceEvidence drops the voice target from an item's evidence, and the
// charge for it from a wrong choice, while the form's voice is untaught.
func (g *gen) voiceEvidence(f *content.Form, it *Item) {
	if g.voiceTaught(f) {
		return
	}
	target := TargetVoice(f.Features.Voice)
	kept := it.Evidence[:0]
	for _, ev := range it.Evidence {
		if ev.Target != target {
			kept = append(kept, ev)
		}
	}
	it.Evidence = kept
}

// ruleTargets are the rule/stem concepts a form exercises. Producing the
// form correctly credits them; a miss is not charged to them, because a
// wrong form does not say which rule, if any, went wrong.
func (g *gen) ruleTargets(f *content.Form) []Evidence {
	var out []Evidence
	for _, c := range f.ConceptIDs {
		if !strings.HasPrefix(c, "pat:") {
			out = append(out, Evidence{Target: c, Field: OnPositive})
		}
	}
	return out
}

// rulePieces says which pieces of a built form show a rule or stem concept.
// Concepts not listed here are about the finished spelling, not one piece.
func rulePieces(concept string) []string {
	switch {
	case strings.HasPrefix(concept, "stem:"):
		return []string{content.BlockStem}
	case concept == "rule:augment-syllabic", concept == "rule:augment-temporal":
		return []string{content.BlockAugment}
	case concept == "rule:compound-augment":
		return []string{content.BlockPreverb, content.BlockAugment}
	case strings.HasPrefix(concept, "rule:reduplication"):
		return []string{content.BlockReduplication}
	}
	return nil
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

// sameSpelling reports whether two forms share a spelling, accents included.
// Forms with the same letters and different accents (μένει, “he remains”;
// μενεῖ, “he will remain”) are different words and may stand side by side.
func sameSpelling(a, b *content.Form) bool {
	for _, x := range a.Spellings() {
		if b.Spelled(x) {
			return true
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
	if f.Features.Voice == content.VoiceMP {
		switch f.Sense {
		case "passive":
			s += " The same spelling also serves as the middle; context decides."
		case "middle":
			s += " The gloss gives the middle reading; the same spelling also serves as the passive, and context decides."
		}
	}
	return s
}
