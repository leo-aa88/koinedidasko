package exercise

import (
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/leo-aa88/koinedidasko/internal/content"
)

// Questions on participles (ADR 0019). A participle is asked about its
// gender, case and number, never about a person, and never about its English:
// “having” is the same for all its forms and would show nothing.

// Nominal dimensions, which are also the names of the fields of a parse and
// of the variants of a one-feature question.
const (
	dimGender = "gender"
	dimCase   = "case"
	dimNumber = "number"

	// VariantMood asks whether a form is finite or a participle.
	VariantMood = "mood"
)

var nominalDims = []string{dimGender, dimCase, dimNumber}

var dimValues = map[string][]string{dimGender: content.Genders, dimCase: content.Cases, dimNumber: content.Numbers}

var dimLabels = map[string]string{dimGender: "Gender", dimCase: "Case", dimNumber: "Number"}

func dimOf(n content.Nominal, dim string) string {
	switch dim {
	case dimGender:
		return n.Gender
	case dimCase:
		return n.Case
	}
	return n.Number
}

// TargetMood is the target of telling finite verbs and participles apart.
func TargetMood(mood string) string { return "mood:" + mood }

// TargetNominal is the target of one gender, case or number of a participle:
// "gender:feminine", "case:dative", "num:plural". Number here is number
// without person, another skill than a finite verb's (TargetPN).
func TargetNominal(dim, value string) string {
	if dim == dimNumber {
		dim = "num"
	}
	return dim + ":" + value
}

// nominal is the gender, case and number of a participle form.
func nominal(f *content.Form) content.Nominal {
	return content.Nominal{Gender: f.Features.Gender, Case: f.Features.Case, Number: f.Features.Number}
}

// formTargets are the dimensions of a form that a choice among forms can
// show confusion about, in the order they are reported.
func formTargets(f *content.Form) []string {
	if !f.Features.IsParticiple() {
		return []string{TargetLex(f.LexemeID), TargetTense(f.Features.Tense), TargetVoice(f.Features.Voice), TargetPN(f.Features.PN()), TargetCell(f)}
	}
	out := []string{TargetLex(f.LexemeID)}
	for _, dim := range nominalDims {
		out = append(out, TargetNominal(dim, dimOf(nominal(f), dim)))
	}
	return append(out, TargetCell(f))
}

// blameAcross is blame for a pair in which at least one is a participle.
func blameAcross(f, d *content.Form) []string {
	out := []string{}
	if d.LexemeID != f.LexemeID {
		out = append(out, TargetLex(f.LexemeID))
	}
	if f.Features.Mood != d.Features.Mood {
		return append(out, TargetMood(f.Features.Mood), TargetCell(f))
	}
	n := len(out)
	for _, dim := range nominalDims {
		if v := dimOf(nominal(f), dim); v != dimOf(nominal(d), dim) {
			out = append(out, TargetNominal(dim, v))
		}
	}
	if len(out) > n || f.CellKey() != d.CellKey() {
		out = append(out, TargetCell(f))
	}
	return out
}

// moodTaught reports whether the learner knows forms of a mood. Another
// mood's analysis of a spelling (πιστεύουσιν, “they believe” or “to those
// believing”) counts only once that mood is taught.
func (v *View) moodTaught(mood string) bool {
	return mood != content.MoodParticiple || v.sc.Concepts[TargetMood(content.MoodParticiple)]
}

// met lists the values of a dimension among the participles the learner
// knows, in paradigm order. A parse offers a field once two are known.
func (v *View) met(dim string) []string {
	var out []string
	for _, val := range dimValues[dim] {
		if v.nominal[val] {
			out = append(out, val)
		}
	}
	return out
}

// stated names what the learner cannot yet be asked because only one value
// of it is known ("nominative" before the accusative is taught). The question
// says it, so that it is fair, and only readings that agree with it count.
func (g *gen) stated(f *content.Form) (text string, readings []content.Nominal) {
	var words []string
	readings = f.Readings()
	for _, dim := range []string{dimGender, dimCase, dimNumber} {
		if len(g.met(dim)) > 1 {
			continue
		}
		own := dimOf(nominal(f), dim)
		words = append(words, own)
		readings = slices.DeleteFunc(readings, func(n content.Nominal) bool { return dimOf(n, dim) != own })
	}
	return strings.Join(words, " "), readings
}

// settled reports whether a spelling leaves no doubt about a dimension. Only
// then is an answer evidence about it: ἔχοντι is masculine or neuter, and
// neither answer shows that the learner knows the one from the other.
func settled(readings []content.Nominal, dim string) bool {
	for _, n := range readings {
		if dimOf(n, dim) != dimOf(readings[0], dim) {
			return false
		}
	}
	return len(readings) > 0
}

// paradigmName is "present active participle".
func paradigmName(f *content.Form) string { return content.ParadigmTitle(f.CellKey()) }

func joinCue(parts ...string) string {
	return strings.Join(slices.DeleteFunc(parts, func(s string) bool { return s == "" }), " · ")
}

// otherReadings says what else the spelling can be, of the genders, cases
// and numbers the learner has met.
func (g *gen) otherReadings(f *content.Form) string {
	var names []string
	for _, n := range f.Readings()[1:] {
		if g.nominal[n.Gender] && g.nominal[n.Case] && g.nominal[n.Number] {
			names = append(names, n.Describe())
		}
	}
	if len(names) == 0 {
		return ""
	}
	return " The same spelling is also " + strings.Join(names, " and ") + "."
}

// mood asks whether a form is finite or a participle.
func (g *gen) mood(f *content.Form) *Item {
	if !g.moodTaught(content.MoodParticiple) {
		return nil
	}
	for _, h := range g.homographs(f) {
		if h.Features.Mood != f.Features.Mood {
			return nil
		}
	}
	names := map[string]string{content.MoodIndicative: "A finite verb: it says who acts", content.MoodParticiple: "A participle: it describes someone or something"}
	why := "a finite verb. Its ending tells you who acts"
	if f.Features.IsParticiple() {
		why = "a participle. Nothing in it says “I”, “you” or “he”"
	}
	it := &Item{Kind: KindGrammar, Key: "grammar:mood:" + f.ID, Mode: ModeRecognition, FormID: f.ID, LexemeID: f.LexemeID, ConceptIDs: f.ConceptIDs,
		Prompt:   Prompt{Instruction: "What kind of form is this?", Greek: f.Surface},
		Answer:   Answer{Diagnostics: map[string]string{}},
		Evidence: []Evidence{{Target: TargetMood(f.Features.Mood)}},
		Feedback: Feedback{Correct: map[bool]string{true: "a participle", false: "a finite verb"}[f.Features.IsParticiple()], Explanation: g.explain(f), FormID: f.ID},
		Hint:     "Does the end of the word tell you who acts: I, you, he, we, they?"}
	for _, m := range content.Moods {
		op := Option{ID: g.id(), Text: names[m]}
		it.Prompt.Options = append(it.Prompt.Options, op)
		if m == f.Features.Mood {
			it.Answer.Options = []string{op.ID}
		} else {
			it.Answer.Diagnostics[op.ID] = f.Surface + " is " + why + "."
		}
	}
	return it
}

// nominalChoice asks the gender, case or number of a participle, bare or as
// it stands in a verse. It is asked only where the spelling settles it.
func (g *gen) nominalChoice(f *content.Form, dim string) *Item {
	values := g.met(dim)
	if !f.Features.IsParticiple() || len(values) < 2 {
		return nil
	}
	stated, readings := g.stated(f)
	if !settled(readings, dim) {
		return nil
	}
	own := dimOf(nominal(f), dim)
	it := &Item{Kind: KindGrammar, Key: "grammar:" + dim + ":" + f.ID, Mode: ModeRecognition, FormID: f.ID, LexemeID: f.LexemeID, ConceptIDs: f.ConceptIDs,
		Prompt:   Prompt{Instruction: "Which " + dim + " is this participle?", Greek: f.Surface, Cue: stated},
		Answer:   Answer{Diagnostics: map[string]string{}},
		Evidence: []Evidence{{Target: TargetNominal(dim, own)}},
		Feedback: Feedback{Correct: own, Explanation: g.explain(f), FormID: f.ID}, Hint: hintPieces(f)}
	for _, v := range values {
		op := Option{ID: g.id(), Text: v}
		it.Prompt.Options = append(it.Prompt.Options, op)
		if v == own {
			it.Answer.Options = []string{op.ID}
		} else {
			it.Answer.Diagnostics[op.ID] = fmt.Sprintf("%s is %s, not %s.", f.Surface, own, v)
		}
	}
	return it
}

// tailOf is what follows the stem of a participle: "οντες".
func tailOf(f *content.Form) string {
	var sb strings.Builder
	for _, b := range f.Decomposition.Blocks {
		if b.Kind == content.BlockParticiple || b.Kind == content.BlockCase {
			sb.WriteString(b.Text)
		}
	}
	return sb.String()
}

// participleEnding asks which ending a described participle has. The wrong
// choices are endings of the same pattern the learner has met, on this verb
// or another: most verbs have only a few of their forms in the course.
func (g *gen) participleEnding(f *content.Form) *Item {
	correct := Option{ID: g.id(), Text: "-" + tailOf(f), Lang: "grc"}
	it := &Item{Kind: KindEnding, Key: "ending:" + f.ID, Mode: ModeRecognition, FormID: f.ID, LexemeID: f.LexemeID, ConceptIDs: f.ConceptIDs,
		Prompt: Prompt{Instruction: "Which ending builds this participle?", English: f.English[0],
			Cue: joinCue(g.lexeme(f).Lemma, paradigmName(f), nominal(f).Describe())},
		Answer:   Answer{Options: []string{correct.ID}, Diagnostics: map[string]string{}, Blame: map[string][]string{}},
		Feedback: Feedback{Correct: "-" + tailOf(f) + " → " + f.Surface, Explanation: g.explain(f), FormID: f.ID},
		Hint:     "Pieces: " + kindsLine(f) + "."}
	opts := []Option{correct}
	seen := map[string]bool{tailOf(f): true}
	for _, d := range g.neighbours(f) {
		t := tailOf(d)
		if len(opts) == 4 || seen[t] || d.CellKey() != f.CellKey() {
			continue
		}
		seen[t] = true
		op := Option{ID: g.id(), Text: "-" + t, Lang: "grc"}
		it.Answer.Diagnostics[op.ID] = fmt.Sprintf("-%s is %s: %s.", t, nominal(d).Describe(), d.Surface)
		// Only the ending was in question, not the verb it was seen on.
		same := *d
		same.LexemeID = f.LexemeID
		it.Answer.Blame[op.ID] = blame(f, &same)
		opts = append(opts, op)
	}
	if len(opts) < 3 {
		return nil
	}
	it.Evidence = discriminated(f, it.Answer.Blame)
	g.shuffle(opts)
	it.Prompt.Options = opts
	return it
}

// participlePiece asks what one highlighted piece of a participle is.
func (g *gen) participlePiece(f *content.Form, want string) *Item {
	blocks := f.Decomposition.Blocks
	var picks []int
	caseMet := false
	for i, b := range blocks {
		if want == "" || b.Kind == want {
			picks = append(picks, i)
		}
	}
	for _, k := range g.known {
		for _, b := range k.Decomposition.Blocks {
			caseMet = caseMet || b.Kind == content.BlockCase
		}
	}
	if len(picks) == 0 {
		return nil
	}
	pick := picks[g.rng.Intn(len(picks))]
	target := blocks[pick]
	it := &Item{Kind: KindDecompose, Key: fmt.Sprintf("decompose:%s:%d", f.ID, pick), Mode: ModeRecognition, FormID: f.ID, LexemeID: f.LexemeID, ConceptIDs: f.ConceptIDs,
		Prompt:   Prompt{Instruction: "What is the highlighted piece of this form?", Greek: f.Surface},
		Answer:   Answer{Diagnostics: map[string]string{}},
		Evidence: []Evidence{{Target: TargetPiece(target.Kind)}},
		Feedback: Feedback{Correct: target.Text + " is the " + target.Label, Explanation: g.explain(f) + " " + f.Surface + " = " + blocksLine(f) + ".", FormID: f.ID},
		Hint:     fmt.Sprintf("Count the pieces from the left: this is piece %d of %d.", pick+1, len(blocks))}
	for i, b := range blocks {
		it.Prompt.Blocks = append(it.Prompt.Blocks, PromptBlock{Text: b.Text, Highlight: i == pick})
	}
	labels := []string{target.Label}
	add := func(l string) {
		if len(labels) < 4 && !slices.Contains(labels, l) {
			labels = append(labels, l)
		}
	}
	// A piece that is marker and case ending in one (-ων) is a right answer
	// to neither name alone, so neither is offered beside it.
	fused := tailOf(f) != "" && blocks[len(blocks)-1].Label == content.LabelParticipleEnding
	for _, b := range blocks {
		add(b.Label)
	}
	if !fused {
		add(content.BlockLabels[content.BlockParticiple])
		if caseMet {
			add(content.BlockLabels[content.BlockCase])
		}
	}
	add(content.BlockLabels[content.BlockStem])
	add(content.BlockLabels[content.BlockEnding])
	add(content.BlockLabels[content.BlockTense])
	add(content.BlockLabels[content.BlockAugment])
	for _, l := range labels {
		op := Option{ID: g.id(), Text: l}
		it.Prompt.Options = append(it.Prompt.Options, op)
		if l == target.Label {
			it.Answer.Options = []string{op.ID}
		} else {
			it.Answer.Diagnostics[op.ID] = fmt.Sprintf("In %s, %s is the %s.", f.Surface, target.Text, target.Label)
		}
	}
	g.shuffle(it.Prompt.Options)
	return it
}

// participleParse builds the fields and accepted answers of a parse: the
// verb, and gender, case and number as far as the learner can tell two of
// each apart. Everything else is stated in the prompt. Whether a field is
// offered depends on what has been taught, never on the answer.
//
// A parse names the form, in a verse as on its own (ADR 0016), so every
// analysis the spelling allows is right. What the verse makes of it is said
// in the feedback; grading that would be grading syntax.
func (g *gen) participleParse(f *content.Form) (*Item, []content.Nominal) {
	stated, readings := g.stated(f)
	ids := map[string]string{}
	mk := func(field, value, text, lang string) Option {
		o := Option{ID: g.id(), Text: text, Lang: lang}
		ids[field+"|"+value] = o.ID
		return o
	}
	lemma := Field{Name: "lemma", Label: "Verb"}
	for _, l := range g.lemmaChoices(f.LexemeID) {
		lemma.Options = append(lemma.Options, mk("lemma", l.ID, l.Lemma, "grc"))
	}
	fields, asked := []Field{lemma}, []string{}
	for _, dim := range nominalDims {
		values := g.met(dim)
		if len(values) < 2 {
			continue
		}
		asked = append(asked, dim)
		fd := Field{Name: dim, Label: dimLabels[dim]}
		for _, v := range values {
			fd.Options = append(fd.Options, mk(dim, v, v, ""))
		}
		fields = append(fields, fd)
	}
	if len(asked) == 0 {
		return nil, nil
	}
	it := &Item{Mode: ModeRecognition, FormID: f.ID, LexemeID: f.LexemeID, ConceptIDs: f.ConceptIDs,
		Prompt:   Prompt{Fields: fields, Mood: content.MoodParticiple, Cue: joinCue(paradigmName(f), stated)},
		Evidence: []Evidence{{Target: TargetLex(f.LexemeID), Field: "lemma"}},
		Feedback: Feedback{Correct: g.lexeme(f).Lemma + " — " + Describe(f), Explanation: g.explain(f), FormID: f.ID},
		Hint:     hintPieces(f)}
	var offered []content.Nominal
	for _, n := range readings {
		a := map[string]string{"lemma": ids["lemma|"+f.LexemeID]}
		ok := true
		for _, dim := range asked {
			a[dim] = ids[dim+"|"+dimOf(n, dim)]
			ok = ok && a[dim] != ""
		}
		if ok {
			offered = append(offered, n)
			it.Answer.Analyses = append(it.Answer.Analyses, a)
		}
	}
	for _, dim := range asked {
		if settled(offered, dim) {
			it.Evidence = append(it.Evidence, Evidence{Target: TargetNominal(dim, dimOf(nominal(f), dim)), Field: dim})
		}
	}
	it.Evidence = append(it.Evidence, Evidence{Target: TargetCell(f), Field: OnCell})
	return it, offered
}

// lemmaChoices are the verbs of a parse's verb field: the right one and up
// to five others the learner has been introduced to, in course order.
func (g *gen) lemmaChoices(correct string) []*content.Lexeme {
	var lex []*content.Lexeme
	for i := range g.e.B.Lexemes {
		if l := &g.e.B.Lexemes[i]; g.sc.Lexemes[l.ID] && l.ID != correct {
			lex = append(lex, l)
		}
	}
	g.rng.Shuffle(len(lex), func(i, j int) { lex[i], lex[j] = lex[j], lex[i] })
	if len(lex) > 5 {
		lex = lex[:5]
	}
	lex = append(lex, g.e.B.Lexeme(correct))
	sort.Slice(lex, func(i, j int) bool { return lex[i].Section*100+lex[i].Order < lex[j].Section*100+lex[j].Order })
	return lex
}

// bareParticipleParse asks for a full parse of a participle on its own.
func (g *gen) bareParticipleParse(f *content.Form) *Item {
	it, _ := g.participleParse(f)
	if it == nil {
		return nil
	}
	it.Kind, it.Key = KindParse, "parse:"+f.ID
	it.Prompt.Instruction, it.Prompt.Greek = "Parse this participle.", f.Surface
	return it
}

// verseParticipleParse asks for a full parse of a participle in its verse.
func (g *gen) verseParticipleParse(p *content.Passage, tokenID string, f *content.Form, view *PromptPassage) *Item {
	it, readings := g.participleParse(f)
	if it == nil {
		return nil
	}
	it.Kind, it.Key = KindNTParse, "nt_parse:"+p.ID+":"+tokenID
	it.PassageID, it.TokenID = p.ID, tokenID
	it.Prompt.Instruction, it.Prompt.Passage = "Parse the highlighted participle.", view
	if len(readings) > 1 {
		it.Feedback.Explanation += " In this verse it is " + nominal(f).Describe() + "."
	}
	it.Feedback.Translation, it.Feedback.Note = p.Translation, p.TranslationNote
	return it
}

// participleKinds is the rotation of questions for a participle, as
// formKinds is for a finite form.
var participleKinds = []Request{
	{Kind: KindGrammar, Variant: dimGender}, {Kind: KindEnding}, {Kind: KindAssemble}, {Kind: KindGrammar, Variant: dimCase},
	{Kind: KindTransform}, {Kind: KindConjugate}, {Kind: KindGrammar, Variant: dimNumber}, {Kind: KindDecompose},
	{Kind: KindStem}, {Kind: KindGrammar, Variant: VariantMood},
}

// kindsFor is the rotation of questions for a form.
func kindsFor(f *content.Form) []Request {
	if f.Features.IsParticiple() {
		return participleKinds
	}
	return formKinds
}

// varied puts the kinds of question a participle has had least in this
// session first, keeping the rotation between equals. A few verbs carry most
// of the forms, so the rotation alone would often land on the same kind.
func (p *planner) varied(kinds []Request) []Request {
	asked := map[string]int{}
	for _, pl := range p.out {
		asked[pl.Item.Kind]++
	}
	out := append([]Request{}, kinds...)
	sort.SliceStable(out, func(i, j int) bool { return asked[out[i].Kind] < asked[out[j].Kind] })
	return out
}

// verseKindsFor are the one-feature questions that can be asked of a word in
// its verse. Both lists have three, so a seeded start serves either.
func verseKindsFor(f *content.Form) []string {
	if f.Features.IsParticiple() {
		return nominalDims
	}
	return verseKinds
}

// tellApart opens the lesson that introduces participles: the same question
// of finite forms the learner knows and of participles, n of each.
func (p *planner) tellApart(finite, participles []*content.Form, n int) int {
	added := 0
	for _, forms := range [][]*content.Form{finite, participles} {
		got := 0
		for _, f := range p.shuffled(forms) {
			if got < n && p.try(Request{Kind: KindGrammar, Variant: VariantMood, FormID: f.ID}, "current") {
				got++
			}
		}
		added += got
	}
	return added
}
