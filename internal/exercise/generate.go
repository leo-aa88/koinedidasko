package exercise

import (
	"fmt"
	"math/rand"
	"slices"
	"sort"
	"strings"

	"github.com/leo-aa88/koinedidasko/internal/content"
	"github.com/leo-aa88/koinedidasko/internal/greek"
)

// Request asks for one item. Exactly one of FormID, LexemeID or
// (PassageID, TokenID) identifies the subject, depending on Kind.
type Request struct {
	Kind      string
	FormID    string
	LexemeID  string
	PassageID string
	TokenID   string
	// Variant selects a sub-type: lexical "g2e"/"e2g"; grammar "pn"/"tense"/"voice",
	// and for a verse also "use" (the contextual reading of a shared form);
	// "mood", and for a participle "gender"/"case"/"number".
	Variant string
}

// Generate builds one item, or reports false when the scope cannot support
// a fair item of that kind (too few safe distractors, an ambiguous feature,
// an irregular form that does not split…). Callers then choose another kind;
// nothing is ever padded with filler options.
func (e *Engine) Generate(req Request, sc Scope, rng *rand.Rand) (*Item, bool) {
	return e.View(sc).Generate(req, rng)
}

// Generate builds one item within this view; see Engine.Generate.
func (v *View) Generate(req Request, rng *rand.Rand) (*Item, bool) {
	g := &gen{View: v, rng: rng}
	e := v.e
	var it *Item
	switch req.Kind {
	case KindLexical:
		it = g.lexical(e.B.Lexeme(req.LexemeID), req.Variant)
	case KindNTParse:
		it = g.ntParse(e.B.Passage(req.PassageID), req.TokenID)
	case KindGrammar:
		if req.PassageID != "" { // the same question, asked of a verb in its verse
			it = g.ntGrammar(e.B.Passage(req.PassageID), req.TokenID, req.Variant)
			break
		}
		if f := e.B.Form(req.FormID); v.Has(f) {
			it = g.grammar(f, req.Variant)
		}
	default:
		f := e.B.Form(req.FormID)
		if !v.Has(f) { // outside the session's scope, or not taught
			return nil, false
		}
		switch req.Kind {
		case KindG2E:
			it = g.g2e(f)
		case KindE2G:
			it = g.e2g(f)
		case KindEnding:
			it = g.ending(f)
		case KindDecompose:
			it = g.decompose(f, req.Variant)
		case KindStem:
			it = g.stem(f)
		case KindAssemble:
			it = g.assemble(f)
		case KindTransform:
			it = g.transform(f)
		case KindConjugate:
			it = g.conjugate(f)
		case KindParse:
			it = g.parse(f)
		}
	}
	if it == nil {
		return nil, false
	}
	it.Prompt.Kind = it.Kind
	if f := e.B.Form(it.FormID); f != nil && f.VoiceConceptID != "" {
		if g.voiceTaught(f) {
			// The item exercises the concept that taught this form's voice.
			it.ConceptIDs = append(append([]string{}, it.ConceptIDs...), f.VoiceConceptID)
		} else {
			g.voiceEvidence(f, it)
		}
	}
	return it, true
}

// ---- lexical ---------------------------------------------------------------

func (g *gen) lexical(lx *content.Lexeme, variant string) *Item {
	if lx == nil || !g.sc.Lexemes[lx.ID] {
		return nil
	}
	own := map[string]bool{}
	for _, gl := range lx.Glosses {
		own[gl] = true
	}
	// Other verbs: introduced ones first, then the rest of the course (an
	// English gloss needs no Greek knowledge to rule out). A verb that shares
	// any gloss with this one (πορεύομαι and ἔρχομαι both "to go") is never a
	// wrong option: it would be an equally right answer.
	shares := func(o *content.Lexeme) bool {
		for _, gl := range o.Glosses {
			if own[gl] {
				return true
			}
		}
		return false
	}
	var known, rest []*content.Lexeme
	for i := range g.e.B.Lexemes {
		o := &g.e.B.Lexemes[i]
		if o.ID == lx.ID || shares(o) {
			continue
		}
		if g.sc.Lexemes[o.ID] {
			known = append(known, o)
		} else {
			rest = append(rest, o)
		}
	}
	g.rng.Shuffle(len(known), func(i, j int) { known[i], known[j] = known[j], known[i] })
	g.rng.Shuffle(len(rest), func(i, j int) { rest[i], rest[j] = rest[j], rest[i] })
	it := &Item{Kind: KindLexical, Mode: ModeRecognition, LexemeID: lx.ID, Evidence: []Evidence{{Target: TargetLex(lx.ID)}},
		Answer:   Answer{Diagnostics: map[string]string{}},
		Feedback: Feedback{Correct: lx.Lemma + " — " + strings.Join(lx.Glosses, ", "), Explanation: fmt.Sprintf("%s means “%s”.", lx.Lemma, strings.Join(lx.Glosses, ", "))}}
	correct := Option{ID: g.id()}
	var opts []Option
	if variant == "e2g" {
		if len(known) < 3 {
			return nil // headwords of untaught verbs are never shown as options
		}
		it.Key = "lexical:e2g:" + lx.ID
		it.Prompt = Prompt{Instruction: "Which Greek verb has this meaning?", English: lx.Glosses[0]}
		correct.Text, correct.Lang = lx.Lemma, "grc"
		for _, o := range known[:3] {
			op := Option{ID: g.id(), Text: o.Lemma, Lang: "grc"}
			it.Answer.Diagnostics[op.ID] = fmt.Sprintf("%s means “%s”.", o.Lemma, o.Glosses[0])
			opts = append(opts, op)
		}
		it.Hint = "Its first-person form means “" + lx.FirstPerson + "”."
	} else {
		pool := append(known, rest...)
		if len(pool) < 3 {
			return nil
		}
		it.Key = "lexical:g2e:" + lx.ID
		it.Prompt = Prompt{Instruction: "What does this verb mean?", Greek: lx.Lemma}
		correct.Text = lx.Glosses[0]
		seen := map[string]bool{}
		for _, o := range pool {
			if seen[o.Glosses[0]] || len(opts) == 3 {
				continue
			}
			seen[o.Glosses[0]] = true
			op := Option{ID: g.id(), Text: o.Glosses[0]}
			it.Answer.Diagnostics[op.ID] = fmt.Sprintf("“%s” is %s.", o.Glosses[0], o.Lemma)
			opts = append(opts, op)
		}
		if len(opts) < 3 {
			return nil
		}
		if p := g.e.B.Passage(lx.Intro.PassageID); p != nil {
			it.Hint = "You met it in " + p.Reference + ": " + p.Text()
		}
	}
	it.Prompt.Options = append(opts, correct)
	g.shuffle(it.Prompt.Options)
	it.Answer.Options = []string{correct.ID}
	return it
}

// ---- translation -----------------------------------------------------------

// homographs are the forms of the inventory spelled like f, f included. A
// form of a mood the learner has not met is left out (ADR 0019).
func (g *gen) homographs(f *content.Form) []*content.Form {
	var out []*content.Form
	for _, h := range g.e.B.Homographs(f.Surface) {
		if sameSpelling(f, h) && g.moodTaught(h.Features.Mood) {
			out = append(out, h)
		}
	}
	return out
}

func (g *gen) g2e(f *content.Form) *Item {
	if f.Features.IsParticiple() {
		return nil // “having” names no cell
	}
	valid := map[string]bool{}
	for _, h := range g.homographs(f) {
		for _, en := range h.English {
			valid[en] = true
		}
	}
	correct := Option{ID: g.id(), Text: f.English[0]}
	it := &Item{Kind: KindG2E, Key: "g2e:" + f.ID, Mode: ModeRecognition, FormID: f.ID, LexemeID: f.LexemeID, ConceptIDs: f.ConceptIDs,
		Prompt:   Prompt{Instruction: "What does this form mean?", Greek: f.Surface},
		Answer:   Answer{Options: []string{correct.ID}, Diagnostics: map[string]string{}, Blame: map[string][]string{}},
		Feedback: Feedback{Correct: f.English[0], Explanation: g.explain(f), FormID: f.ID},
		Hint:     hintPieces(f)}
	opts := []Option{correct}
	used := map[string]bool{f.English[0]: true}
	for _, d := range g.neighbours(f) {
		if len(opts) == 4 {
			break
		}
		en := d.English[0]
		if valid[en] || used[en] {
			continue
		}
		used[en] = true
		op := Option{ID: g.id(), Text: en}
		it.Answer.Diagnostics[op.ID] = fmt.Sprintf("“%s” would be %s (%s).", en, d.Surface, g.describe(d))
		it.Answer.Blame[op.ID] = blame(f, d)
		opts = append(opts, op)
	}
	if len(opts) < 4 {
		return nil
	}
	it.Evidence = discriminated(f, it.Answer.Blame)
	g.shuffle(opts)
	it.Prompt.Options = opts
	return it
}

func (g *gen) e2g(f *content.Form) *Item {
	if f.Features.IsParticiple() {
		return nil
	}
	correct := Option{ID: g.id(), Text: f.Surface, Lang: "grc"}
	lx := g.lexeme(f)
	it := &Item{Kind: KindE2G, Key: "e2g:" + f.ID, Mode: ModeRecognition, FormID: f.ID, LexemeID: f.LexemeID, ConceptIDs: f.ConceptIDs,
		Prompt:   Prompt{Instruction: "Which Greek form says this?", English: f.English[0], Cue: lx.Lemma + " · " + aspectCue[f.Features.Tense]},
		Answer:   Answer{Options: []string{correct.ID}, Diagnostics: map[string]string{}, Blame: map[string][]string{}},
		Feedback: Feedback{Correct: f.Surface, Explanation: g.explain(f), FormID: f.ID},
		Hint:     fmt.Sprintf("You need the %s of the %s: %s.", content.PersonNumberNames[f.Features.PN()], g.tenseVoice(f), kindsLine(f))}
	opts := []Option{correct}
	shown := []*content.Form{f}
next:
	for _, d := range g.neighbours(f) {
		if len(opts) == 4 {
			break
		}
		// A spelling that can also carry the prompted meaning (in any of its
		// readings) would be an equally right answer; so would a second
		// option spelled like one already shown.
		if g.means(d, f.English[0]) {
			continue
		}
		for _, s := range shown {
			// Nor two wrong choices that say the same thing (εἰμί's ἦμεν
			// and ἤμεθα are both “we were”): one of them teaches nothing.
			if sameSpelling(s, d) || s.English[0] == d.English[0] {
				continue next
			}
		}
		shown = append(shown, d)
		op := Option{ID: g.id(), Text: d.Surface, Lang: "grc"}
		it.Answer.Diagnostics[op.ID] = g.contrast(f, d)
		it.Answer.Blame[op.ID] = blame(f, d)
		opts = append(opts, op)
	}
	if len(opts) < 4 {
		return nil
	}
	it.Evidence = discriminated(f, it.Answer.Blame)
	g.shuffle(opts)
	it.Prompt.Options = opts
	return it
}

// means reports whether the spelling of d, in any of its readings, has the
// given English meaning.
func (g *gen) means(d *content.Form, english string) bool {
	for _, h := range g.homographs(d) {
		for _, en := range h.English {
			if en == english {
				return true
			}
		}
	}
	return false
}

func hintPieces(f *content.Form) string {
	if f.Decomposition.WholeForm {
		return "This is an irregular form, learned as a whole word rather than built from pieces."
	}
	return "Pieces: " + blocksLine(f) + "."
}

// ---- endings, grammar, pieces ----------------------------------------------

func endingOf(f *content.Form) string {
	var sb strings.Builder
	for _, b := range f.Decomposition.Blocks {
		if b.Kind == content.BlockVowel || b.Kind == content.BlockEnding {
			sb.WriteString(b.Text)
		}
	}
	return sb.String()
}

func (g *gen) paradigm(f *content.Form) []*content.Form {
	var out []*content.Form
	for _, o := range g.e.B.FormsOf(f.LexemeID) {
		if o.ParadigmID == f.ParadigmID && g.Has(o) {
			out = append(out, o)
		}
	}
	return out
}

func (g *gen) ending(f *content.Form) *Item {
	if f.Features.IsParticiple() {
		return g.participleEnding(f)
	}
	if f.Decomposition.WholeForm || endingOf(f) == "" || endingOf(f) == "–" {
		return nil
	}
	lx := g.lexeme(f)
	correct := Option{ID: g.id(), Text: "-" + endingOf(f), Lang: "grc"}
	it := &Item{Kind: KindEnding, Key: "ending:" + f.ID, Mode: ModeRecognition, FormID: f.ID, LexemeID: f.LexemeID, ConceptIDs: f.ConceptIDs,
		Prompt: Prompt{Instruction: "Which ending builds this form?", English: f.English[0],
			Cue: lx.Lemma + " · " + content.TenseNames[f.Features.Tense] + " " + content.VoiceNames[f.Features.Voice]},
		Answer:   Answer{Options: []string{correct.ID}, Diagnostics: map[string]string{}, Blame: map[string][]string{}},
		Feedback: Feedback{Correct: "-" + endingOf(f) + " → " + f.Surface, Explanation: g.explain(f), FormID: f.ID},
		Hint:     "It is the ending for “" + subjectOf(f) + "”."}
	opts := []Option{correct}
	seen := map[string]bool{endingOf(f): true}
	sisters := g.paradigm(f)
	g.rng.Shuffle(len(sisters), func(i, j int) { sisters[i], sisters[j] = sisters[j], sisters[i] })
	for _, d := range sisters {
		en := endingOf(d)
		if len(opts) == 4 || seen[en] || en == "" || en == "–" || sameSpelling(f, d) {
			continue
		}
		seen[en] = true
		op := Option{ID: g.id(), Text: "-" + en, Lang: "grc"}
		it.Answer.Diagnostics[op.ID] = fmt.Sprintf("-%s is the %s ending: %s, “%s”.", en, content.PersonNumberNames[d.Features.PN()], d.Surface, d.English[0])
		it.Answer.Blame[op.ID] = blame(f, d)
		opts = append(opts, op)
	}
	if len(opts) < 4 {
		return nil
	}
	// Choosing an ending is evidence about the ending itself, whatever the
	// wrong choice was, and about the person and number it was confused with.
	it.Evidence = append([]Evidence{{Target: TargetPiece(content.BlockEnding)}}, discriminated(f, it.Answer.Blame)...)
	g.shuffle(opts)
	it.Prompt.Options = opts
	return it
}

func subjectOf(f *content.Form) string {
	return map[string]string{"1sg": "I", "2sg": "you (one person)", "3sg": "he, she or it", "1pl": "we", "2pl": "you (several people)", "3pl": "they"}[f.Features.PN()]
}

// voices are the voice names a learner has been taught for a tense. Names
// come from everything taught, not from the session's scope: a lesson on the
// imperfect active may still ask "active or middle/passive?". A paradigm of
// mixed voice has choices of its own (mixedVoice) and lends none to the
// tense: ἤμην does not make "middle" a voice of ἐποίουν.
func (g *gen) voices(tense string) []string {
	byParadigm := map[string]map[string]bool{}
	for _, f := range g.known {
		if f.Features.Tense == tense && g.voiceTaught(f) {
			if byParadigm[f.ParadigmID] == nil {
				byParadigm[f.ParadigmID] = map[string]bool{}
			}
			byParadigm[f.ParadigmID][f.Features.Voice] = true
		}
	}
	seen := map[string]bool{}
	for _, vs := range byParadigm {
		if len(vs) > 1 && !vs[content.VoiceMP] {
			continue // mixed voice
		}
		for v := range vs {
			seen[v] = true
		}
	}
	var out []string
	for _, v := range []string{content.VoiceActive, content.VoiceMiddle, content.VoicePassive, content.VoiceMP} {
		if seen[v] {
			out = append(out, v)
		}
	}
	return out
}

func (g *gen) grammar(f *content.Form, variant string) *Item {
	switch {
	case variant == VariantMood:
		return g.mood(f)
	case f.Features.IsParticiple():
		if dimValues[variant] == nil {
			return nil
		}
		return g.nominalChoice(f, variant)
	}
	it := &Item{Kind: KindGrammar, Key: "grammar:" + variant + ":" + f.ID, Mode: ModeRecognition, FormID: f.ID, LexemeID: f.LexemeID, ConceptIDs: f.ConceptIDs,
		Prompt:   Prompt{Greek: f.Surface},
		Answer:   Answer{Diagnostics: map[string]string{}},
		Feedback: Feedback{Explanation: g.explain(f), FormID: f.ID}, Hint: hintPieces(f)}
	// A feature may be asked only when every analysis of this spelling,
	// taught or not, agrees on it.
	valid := map[string]bool{}
	for _, h := range g.homographs(f) {
		switch variant {
		case "pn":
			valid[h.Features.PN()] = true
		case "tense":
			valid[h.Features.Tense] = true
		case "voice":
			valid[h.Features.Voice] = true
		}
	}
	if len(valid) != 1 {
		return nil
	}
	var values []string
	var name func(string) string
	var own string
	switch variant {
	case "pn":
		it.Prompt.Instruction = "Who is the subject of this form?"
		values, own = append([]string{}, content.PersonNumbers...), f.Features.PN()
		name = func(v string) string { return content.PersonNumberNames[v] }
		// Person and number only: the question shows nothing about the
		// tense or the voice, so it is no evidence about the cell.
		it.Evidence = []Evidence{{Target: TargetPN(f.Features.PN())}}
	case "tense":
		it.Prompt.Instruction = "Which tense is this form?"
		values, own = g.tenses, f.Features.Tense
		name = func(v string) string { return content.TenseNames[v] }
		it.Evidence = []Evidence{{Target: TargetTense(f.Features.Tense)}}
	case "voice":
		if !g.voiceTaught(f) {
			return nil
		}
		it.Prompt.Instruction = "Which voice is this form?"
		values, own = g.voices(f.Features.Tense), f.Features.Voice
		if g.mixedVoice(f) {
			values = separateVoices
		}
		name = func(v string) string { return content.VoiceNames[v] }
		it.Evidence = []Evidence{{Target: TargetVoice(f.Features.Voice)}}
	default:
		return nil
	}
	if len(values) < 2 {
		return nil
	}
	// A label that overlaps the right one is never a wrong option:
	// "middle/passive" covers "middle" and "passive", and the reverse.
	overlaps := func(a, b string) bool {
		return variant == "voice" && ((a == content.VoiceMP && (b == content.VoiceMiddle || b == content.VoicePassive)) ||
			(b == content.VoiceMP && (a == content.VoiceMiddle || a == content.VoicePassive)))
	}
	var others []string
	for _, v := range values {
		if v != own && !overlaps(own, v) {
			others = append(others, v)
		}
	}
	if len(others) == 0 {
		return nil
	}
	g.rng.Shuffle(len(others), func(i, j int) { others[i], others[j] = others[j], others[i] })
	if len(others) > 3 {
		others = others[:3]
	}
	correct := Option{ID: g.id(), Text: name(own)}
	opts := []Option{correct}
	for _, v := range others {
		op := Option{ID: g.id(), Text: name(v)}
		it.Answer.Diagnostics[op.ID] = fmt.Sprintf("%s is %s, not %s.", f.Surface, name(own), name(v))
		opts = append(opts, op)
	}
	// Keep grammatical labels in their natural order rather than shuffled.
	rank := map[string]int{}
	for i, v := range values {
		rank[name(v)] = i
	}
	sort.SliceStable(opts, func(i, j int) bool { return rank[opts[i].Text] < rank[opts[j].Text] })
	it.Prompt.Options = opts
	it.Answer.Options = []string{correct.ID}
	it.Feedback.Correct = name(own)
	return it
}

// decompose asks what one highlighted piece is. want names the kind of piece
// to ask about (a review of that piece); "" picks any piece.
func (g *gen) decompose(f *content.Form, want string) *Item {
	if f.Features.IsParticiple() {
		return g.participlePiece(f, want)
	}
	d := f.Decomposition
	if d.WholeForm || len(d.Blocks) < 2 {
		return nil
	}
	pick := g.rng.Intn(len(d.Blocks))
	if want != "" {
		pick = -1
		for i, b := range d.Blocks {
			if b.Kind == want && pick < 0 {
				pick = i
			}
		}
		if pick < 0 {
			return nil
		}
	}
	target := d.Blocks[pick]
	if target.Text == "–" {
		return nil
	}
	it := &Item{Kind: KindDecompose, Key: fmt.Sprintf("decompose:%s:%d", f.ID, pick), Mode: ModeRecognition, FormID: f.ID, LexemeID: f.LexemeID, ConceptIDs: f.ConceptIDs,
		Prompt:   Prompt{Instruction: "What is the highlighted piece of this form?", Greek: f.Surface},
		Answer:   Answer{Diagnostics: map[string]string{}},
		Feedback: Feedback{Correct: target.Text + " is the " + target.Label, Explanation: g.explain(f) + " " + f.Surface + " = " + blocksLine(f) + ".", FormID: f.ID},
		Hint:     "Count the pieces from the left: this is piece " + fmt.Sprint(pick+1) + " of " + fmt.Sprint(len(d.Blocks)) + "."}
	for i, b := range d.Blocks {
		it.Prompt.Blocks = append(it.Prompt.Blocks, PromptBlock{Text: b.Text, Highlight: i == pick})
	}
	// Naming a piece is evidence about that kind of piece and nothing else:
	// not about the verb, the tense or the ending it happens to sit in.
	it.Evidence = []Evidence{{Target: TargetPiece(target.Kind)}}
	// Options: the generic kind labels; those present in the form first.
	labelOf := func(kind string) string { return content.BlockLabels[kind] }
	correctLabel := labelOf(target.Kind)
	var others []string
	seen := map[string]bool{correctLabel: true}
	for _, b := range d.Blocks {
		if l := labelOf(b.Kind); !seen[l] {
			seen[l] = true
			others = append(others, l)
		}
	}
	for _, k := range []string{content.BlockStem, content.BlockEnding, content.BlockVowel, content.BlockTense, content.BlockAugment, content.BlockReduplication} {
		if l := labelOf(k); !seen[l] {
			seen[l] = true
			others = append(others, l)
		}
	}
	correct := Option{ID: g.id(), Text: correctLabel}
	opts := []Option{correct}
	for _, l := range others[:3] {
		op := Option{ID: g.id(), Text: l}
		it.Answer.Diagnostics[op.ID] = fmt.Sprintf("In %s, %s is the %s.", f.Surface, target.Text, correctLabel)
		opts = append(opts, op)
	}
	g.shuffle(opts)
	it.Prompt.Options = opts
	it.Answer.Options = []string{correct.ID}
	return it
}

func stemOf(f *content.Form) string {
	for _, b := range f.Decomposition.Blocks {
		if b.Kind == content.BlockStem {
			return b.Text
		}
	}
	return ""
}

func (g *gen) stem(f *content.Form) *Item {
	st := stemOf(f)
	if f.Decomposition.WholeForm || st == "" {
		return nil
	}
	correct := Option{ID: g.id(), Text: st + "-", Lang: "grc"}
	it := &Item{Kind: KindStem, Key: "stem:" + f.ID, Mode: ModeRecognition, FormID: f.ID, LexemeID: f.LexemeID, ConceptIDs: f.ConceptIDs,
		Prompt:   Prompt{Instruction: "Which stem is this form built on?", Greek: f.Surface},
		Answer:   Answer{Options: []string{correct.ID}, Diagnostics: map[string]string{}, Blame: map[string][]string{}},
		Evidence: []Evidence{{Target: TargetPiece(content.BlockStem)}},
		Feedback: Feedback{Correct: st + "- (" + g.lexeme(f).Lemma + ")", Explanation: g.explain(f) + " " + f.Surface + " = " + blocksLine(f) + ".", FormID: f.ID},
		Hint:     "Take away the " + strings.ReplaceAll(kindsLine(f), "stem + ", "") + "."}
	// A verb-specific stem (λαβ- of λαμβάνω) is tested directly here.
	for _, ev := range g.ruleTargets(f) {
		if strings.HasPrefix(ev.Target, "stem:") {
			it.Evidence = append(it.Evidence, Evidence{Target: ev.Target})
		}
	}
	otherVerb := false
	opts := []Option{correct}
	seen := map[string]bool{greek.LetterKey(st): true}
	pool := append([]*content.Form{}, g.eligible...)
	g.rng.Shuffle(len(pool), func(i, j int) { pool[i], pool[j] = pool[j], pool[i] })
	// Prefer other tense stems of the same verb, then stems of other verbs.
	sort.SliceStable(pool, func(i, j int) bool { return (pool[i].LexemeID == f.LexemeID) && (pool[j].LexemeID != f.LexemeID) })
	for _, d := range pool {
		ds := stemOf(d)
		if len(opts) == 4 || ds == "" || seen[greek.LetterKey(ds)] {
			continue
		}
		seen[greek.LetterKey(ds)] = true
		op := Option{ID: g.id(), Text: ds + "-", Lang: "grc"}
		it.Answer.Diagnostics[op.ID] = fmt.Sprintf("%s- is the stem of %s (%s, %s).", ds, d.Surface, g.e.B.Lexeme(d.LexemeID).Lemma, content.TenseNames[d.Features.Tense])
		// Taking another verb's stem shows the verb was not recognised.
		it.Answer.Blame[op.ID] = []string{}
		if d.LexemeID != f.LexemeID {
			it.Answer.Blame[op.ID] = []string{TargetLex(f.LexemeID)}
			otherVerb = true
		}
		opts = append(opts, op)
	}
	if len(opts) < 4 {
		return nil
	}
	if otherVerb {
		it.Evidence = append(it.Evidence, Evidence{Target: TargetLex(f.LexemeID), Field: OnBlame})
	}
	g.shuffle(opts)
	it.Prompt.Options = opts
	return it
}

func (g *gen) assemble(f *content.Form) *Item {
	d := f.Decomposition
	if d.WholeForm || len(d.Blocks) < 2 {
		return nil
	}
	lx := g.lexeme(f)
	it := &Item{Kind: KindAssemble, Key: "assemble:" + f.ID, Mode: ModeProduction, FormID: f.ID, LexemeID: f.LexemeID, ConceptIDs: f.ConceptIDs,
		Prompt: Prompt{Instruction: "Build the form from its pieces, in order.", English: f.English[0],
			Cue: lx.Lemma + " · " + content.TenseNames[f.Features.Tense] + " " + content.VoiceNames[f.Features.Voice] + " · " + aspectCue[f.Features.Tense]},
		Answer:   Answer{Diagnostics: map[string]string{}},
		Feedback: Feedback{Correct: blocksLine(f) + " → " + f.Surface, Explanation: g.explain(f), FormID: f.ID},
		Hint:     "Order: " + kindsLine(f) + "."}
	if f.Features.IsParticiple() {
		it.Prompt.Cue = joinCue(lx.Lemma, paradigmName(f), nominal(f).Describe())
	}
	type key struct{ kind, text string }
	seen, texts := map[key]bool{}, map[string]bool{}
	var tray []Option
	for _, b := range d.Blocks {
		if b.Text == "–" {
			continue // "no ending" is not a brick to place
		}
		op := Option{ID: g.id(), Text: b.Text, Lang: "grc", Label: b.Label}
		seen[key{b.Kind, b.Text}], texts[b.Text] = true, true
		it.Answer.Sequence = append(it.Answer.Sequence, op.ID)
		it.Answer.SequenceKinds = append(it.Answer.SequenceKinds, b.Kind)
		tray = append(tray, op)
	}
	if len(it.Answer.Sequence) < 2 {
		return nil
	}
	// Each kind of piece is graded on its own pieces. The ending-set cell is
	// the connecting vowel and the ending; a rule or stem concept is graded
	// on the pieces that show it, or credited only by a correct build.
	it.Evidence = []Evidence{{Target: TargetCell(f), Field: OnPieces(content.BlockVowel, content.BlockEnding)}}
	if f.Features.IsParticiple() {
		it.Evidence[0].Field = OnPieces(content.BlockParticiple, content.BlockCase)
	}
	kinds := map[string]bool{}
	for _, k := range it.Answer.SequenceKinds {
		if !kinds[k] {
			kinds[k] = true
			it.Evidence = append(it.Evidence, Evidence{Target: TargetPiece(k), Field: OnPieces(k)})
		}
	}
	for _, ev := range g.ruleTargets(f) {
		if on := rulePieces(ev.Target); on != nil {
			ev.Field = OnPieces(on...)
		}
		it.Evidence = append(it.Evidence, ev)
	}
	// Distractor bricks from the nearest real forms of the same verb. Most
	// verbs have few participles in the course, so a participle also takes the
	// markers and endings (not the stems) of its pattern on other verbs.
	for _, n := range g.neighbours(f) {
		other := n.LexemeID != f.LexemeID
		if other && !f.Features.IsParticiple() || n.Decomposition.WholeForm {
			continue
		}
		for _, b := range n.Decomposition.Blocks {
			if other && b.Kind != content.BlockParticiple && b.Kind != content.BlockCase {
				continue
			}
			// -ων is a whole participle ending and also a case ending: never
			// two bricks that look the same.
			if f.Features.IsParticiple() && texts[b.Text] {
				continue
			}
			if len(tray) >= len(it.Answer.Sequence)+4 || seen[key{b.Kind, b.Text}] || b.Text == "–" {
				continue
			}
			seen[key{b.Kind, b.Text}], texts[b.Text] = true, true
			op := Option{ID: g.id(), Text: b.Text, Lang: "grc", Label: b.Label}
			it.Answer.Diagnostics[op.ID] = fmt.Sprintf("%s (%s) belongs to %s, %s.", b.Text, b.Label, n.Surface, g.describe(n))
			tray = append(tray, op)
		}
	}
	if len(tray) < len(it.Answer.Sequence)+2 {
		return nil
	}
	g.shuffle(tray)
	it.Prompt.Pieces = tray
	return it
}

func (g *gen) transform(f *content.Form) *Item {
	// Find targets that differ from f in exactly one feature.
	var targets []*content.Form
	if !g.voiceTaught(f) {
		return nil // the prompt describes the form in full, voice included
	}
	for _, c := range g.neighbours(f) {
		// A change that leaves the meaning as it was is no exercise: εἰμί's
		// ἦμεν and ἤμεθα differ in voice and both say "we were".
		if c.LexemeID == f.LexemeID && distance(f, c) == 1 && !sameSpelling(f, c) && g.voiceTaught(c) && (c.English[0] != f.English[0] || f.Features.IsParticiple()) {
			targets = append(targets, c)
		}
	}
	if len(targets) == 0 {
		return nil
	}
	t := targets[g.rng.Intn(len(targets))]
	// The instruction names the one thing that changes and spells the target
	// out in full ("1st person" alone would leave singular or plural open).
	feature := "voice"
	switch {
	case t.Features.Number != f.Features.Number:
		feature = "number"
	case t.Features.Gender != f.Features.Gender:
		feature = "gender"
	case t.Features.Case != f.Features.Case:
		feature = "case"
	case t.Features.Person != f.Features.Person:
		feature = "person"
	case t.Features.Tense != f.Features.Tense:
		feature = "tense"
	}
	change := "Change only the " + feature + ": make it " + g.describe(t) + "."
	hint := "Order of the pieces: " + kindsLine(t) + "."
	if t.Decomposition.WholeForm {
		hint = "The answer is an irregular form, learned as a whole word."
	}
	correct := Option{ID: g.id(), Text: t.Surface, Lang: "grc"}
	it := &Item{Kind: KindTransform, Key: "transform:" + f.ID + ">" + t.ID, Mode: ModeRecognition, FormID: t.ID, LexemeID: t.LexemeID, ConceptIDs: t.ConceptIDs,
		Prompt:   Prompt{Instruction: change, Greek: f.Surface, Cue: g.describe(f) + " · “" + f.English[0] + "”"},
		Answer:   Answer{Options: []string{correct.ID}, Diagnostics: map[string]string{}, Blame: map[string][]string{}},
		Feedback: Feedback{Correct: f.Surface + " → " + t.Surface, Explanation: g.explain(t), FormID: t.ID},
		Hint:     hint}
	opts := []Option{correct}
	shown := []*content.Form{t, f}
next:
	for _, d := range g.neighbours(t) {
		if len(opts) == 4 {
			break
		}
		if d.LexemeID != t.LexemeID {
			continue
		}
		// A second form with the target's own description (ἵστημι has two
		// aorists, ἔστησα and ἔστην) would be an equally right answer.
		if sameAnalysis(t, d) {
			continue
		}
		for _, s := range shown {
			if sameSpelling(s, d) {
				continue next
			}
		}
		shown = append(shown, d)
		op := Option{ID: g.id(), Text: d.Surface, Lang: "grc"}
		it.Answer.Diagnostics[op.ID] = g.contrast(t, d)
		it.Answer.Blame[op.ID] = blame(t, d)
		opts = append(opts, op)
	}
	if len(opts) < 4 {
		return nil
	}
	it.Evidence = append(discriminated(t, it.Answer.Blame), g.ruleTargets(t)...)
	g.shuffle(opts)
	it.Prompt.Options = opts
	return it
}

func (g *gen) conjugate(f *content.Form) *Item {
	lx := g.lexeme(f)
	if greek.LetterKey(f.Surface) == greek.LetterKey(lx.Lemma) {
		return nil // the cue shows the dictionary form; typing it back tests nothing
	}
	it := &Item{Kind: KindConjugate, Key: "conjugate:" + f.ID, Mode: ModeProduction, FormID: f.ID, LexemeID: f.LexemeID, ConceptIDs: f.ConceptIDs,
		Prompt: Prompt{Instruction: "Type this form in Greek.", English: f.English[0],
			Cue: lx.Lemma + " · " + g.describe(f), TypedInput: true, MaxLength: 40},
		Answer: Answer{Texts: f.Spellings(), Other: map[string]string{}, Blame: map[string][]string{}},
		// Typing the form shows every dimension of it. A wrong answer is
		// charged to the cell, and to tense, voice or person and number only
		// when what was typed is another real form that differs in them; the
		// verb itself is never charged for a misspelt ending.
		Evidence: append([]Evidence{{Target: TargetCell(f)}, {Target: TargetLex(f.LexemeID), Field: OnPositive},
			{Target: TargetTense(f.Features.Tense), Field: OnBlame}, {Target: TargetVoice(f.Features.Voice), Field: OnBlame},
			{Target: TargetPN(f.Features.PN()), Field: OnBlame}}, g.ruleTargets(f)...),
		Feedback: Feedback{Correct: f.Citation, Explanation: g.explain(f), FormID: f.ID},
		Hint:     "Order: " + kindsLine(f) + "."}
	if f.Decomposition.WholeForm {
		it.Hint = "This is an irregular form learned as a whole word."
	}
	if f.Features.IsParticiple() {
		it.Evidence = []Evidence{{Target: TargetCell(f)}, {Target: TargetLex(f.LexemeID), Field: OnPositive}}
		for _, dim := range nominalDims {
			it.Evidence = append(it.Evidence, Evidence{Target: TargetNominal(dim, dimOf(nominal(f), dim)), Field: OnBlame})
		}
		it.Evidence = append(it.Evidence, g.ruleTargets(f)...)
	}
	// Every other real spelling of the verb, to say what a wrong answer is.
	// A spelling this form accepts is never listed, whatever else it may be:
	// an accepted spelling always wins. A form that differs from this one by
	// its accent alone (μενεῖ beside μένει) is listed like any other, so that
	// typing it is not passed off as a slip of the accent (see Grade).
	for _, o := range g.e.B.FormsOf(f.LexemeID) {
		if o.ID == f.ID || !g.moodTaught(o.Features.Mood) {
			continue
		}
		for _, sp := range o.Spellings() {
			if f.Spelled(sp) {
				continue
			}
			it.Answer.Other[greek.AccentKey(sp)] = fmt.Sprintf("%s is %s: “%s”.", sp, g.describe(o), o.English[0])
			it.Answer.Blame[greek.AccentKey(sp)] = blame(f, o)
		}
	}
	return it
}

// ---- parsing ---------------------------------------------------------------

var personNames = map[string]string{"1": "1st", "2": "2nd", "3": "3rd"}

// parseForm is the choice a parse offers: its fields, the option id of each
// value, and which voices go with which verb and tense.
type parseForm struct {
	fields  []Field
	ids     map[string]map[string]string
	choices []VoiceChoice
	// voices[lexeme+"|"+tense] are the voice values offered with that verb
	// and tense; lexeme "" stands for every verb without an entry of its own.
	voices map[string][]string
}

// allows reports whether a reading can be entered: its voice is on offer
// once its verb and its tense are chosen.
func (p *parseForm) allows(r [5]string) bool {
	vs, ok := p.voices[r[0]+"|"+r[1]]
	if !ok {
		vs = p.voices["|"+r[1]]
	}
	for _, v := range vs {
		if v == r[2] {
			return true
		}
	}
	return false
}

// tenseVoices are the voices a parse offers once a tense is chosen, of the
// names the learner has been taught (ADR 0016). A parse names the form, in
// a verse as on its own: where middle and passive are one set of forms
// (present, imperfect, perfect, pluperfect) the form is named by the shared
// label alone, and what it means in a verse is a question of its own
// (ntUse, ADR 0011). Where they are separate forms (future, aorist) the
// shared label is never right and is not offered.
func (g *gen) tenseVoices(tense string, taught map[string]bool) []string {
	want := separateVoices
	if g.shared[tense] {
		want = []string{content.VoiceActive, content.VoiceMP}
	}
	var out []string
	for _, v := range want {
		if taught[v] || v == content.VoiceActive {
			out = append(out, v)
		}
	}
	return out
}

func (g *gen) parseFields(correctLexeme string) *parseForm {
	ids := map[string]map[string]string{"lemma": {}, "tense": {}, "voice": {}, "person": {}, "number": {}}
	mk := func(field, value, text, lang string) Option {
		o := Option{ID: g.id(), Text: text, Lang: lang}
		ids[field][value] = o.ID
		return o
	}
	lex := g.lemmaChoices(correctLexeme)
	lemma := Field{Name: "lemma", Label: "Verb"}
	for _, l := range lex {
		lemma.Options = append(lemma.Options, mk("lemma", l.ID, l.Lemma, "grc"))
	}
	tense := Field{Name: "tense", Label: "Tense"}
	for _, t := range g.tenses {
		tense.Options = append(tense.Options, mk("tense", t, content.TenseNames[t], ""))
	}
	// Voices go with the tense chosen, and for a paradigm of mixed voice (the
	// imperfect of εἰμί once ἤμην is taught as middle, ADR 0010) with the
	// verb chosen as well. Every verb on offer and every tense taught gets
	// its entry, the right one or not, so the choices say nothing about the
	// answer.
	taught := map[string]bool{}
	paradigms := map[string]map[string]bool{} // lexeme|tense|paradigm → voices
	for _, k := range g.known {               // names: everything taught
		if g.voiceTaught(k) {
			taught[k.Features.Voice] = true
			key := k.LexemeID + "|" + k.Features.Tense + "|" + k.ParadigmID
			if paradigms[key] == nil {
				paradigms[key] = map[string]bool{}
			}
			paradigms[key][k.Features.Voice] = true
		}
	}
	mixed := map[string]bool{} // lexeme|tense
	for key, vs := range paradigms {
		if len(vs) > 1 && !vs[content.VoiceMP] {
			mixed[key[:strings.LastIndex(key, "|")]] = true
		}
	}
	voices := map[string][]string{}
	for _, t := range g.tenses {
		voices["|"+t] = g.tenseVoices(t, taught)
		for _, l := range lex {
			if mixed[l.ID+"|"+t] {
				voices[l.ID+"|"+t] = separateVoices
			}
		}
	}
	voice := Field{Name: "voice", Label: "Voice"}
	for _, v := range []string{content.VoiceActive, content.VoiceMiddle, content.VoicePassive, content.VoiceMP} {
		for _, vs := range voices {
			if slices.Contains(vs, v) {
				voice.Options = append(voice.Options, mk("voice", v, content.VoiceNames[v], ""))
				break
			}
		}
	}
	optionIDs := func(vs []string) []string {
		out := make([]string, len(vs))
		for i, v := range vs {
			out[i] = ids["voice"][v]
		}
		return out
	}
	var choices []VoiceChoice
	for _, t := range g.tenses {
		choices = append(choices, VoiceChoice{Tense: ids["tense"][t], Options: optionIDs(voices["|"+t])})
		for _, l := range lex {
			if vs, ok := voices[l.ID+"|"+t]; ok {
				choices = append(choices, VoiceChoice{Tense: ids["tense"][t], Lemma: ids["lemma"][l.ID], Options: optionIDs(vs)})
			}
		}
	}
	person := Field{Name: "person", Label: "Person"}
	for _, p := range []string{"1", "2", "3"} {
		person.Options = append(person.Options, mk("person", p, personNames[p], ""))
	}
	number := Field{Name: "number", Label: "Number"}
	for _, n := range []string{"singular", "plural"} {
		number.Options = append(number.Options, mk("number", n, n, ""))
	}
	return &parseForm{fields: []Field{lemma, tense, voice, person, number}, ids: ids, choices: choices, voices: voices}
}

// analyses turns grammatical readings into accepted field→option-id maps.
// A reading is dropped if any of its values is not on offer, or if its voice
// is not on offer with its verb and tense.
func analyses(p *parseForm, readings [][5]string) []map[string]string {
	var out []map[string]string
	seen := map[string]bool{}
	for _, r := range readings {
		a := map[string]string{}
		ok := p.allows(r)
		for i, field := range []string{"lemma", "tense", "voice", "person", "number"} {
			id, has := p.ids[field][r[i]]
			ok = ok && has
			a[field] = id
		}
		k := strings.Join(r[:], "|")
		if ok && !seen[k] {
			seen[k] = true
			out = append(out, a)
		}
	}
	return out
}

func readingsOf(f *content.Form) [][5]string {
	p := fmt.Sprint(f.Features.Person)
	base := [5]string{f.LexemeID, f.Features.Tense, f.Features.Voice, p, f.Features.Number}
	out := [][5]string{base}
	if f.Features.Voice == content.VoiceMP {
		// Shared morphology: the shared label and both readings are right.
		for _, v := range []string{content.VoiceMiddle, content.VoicePassive} {
			r := base
			r[2] = v
			out = append(out, r)
		}
	}
	return out
}

func parseEvidence(f *content.Form) []Evidence {
	return []Evidence{
		{Target: TargetLex(f.LexemeID), Field: "lemma"},
		{Target: TargetTense(f.Features.Tense), Field: "tense"},
		{Target: TargetVoice(f.Features.Voice), Field: "voice"},
		{Target: TargetPN(f.Features.PN()), Field: "pn"},
		// The cell is tense, voice, person and number together: knowing the
		// person of ἐλύομεν while calling it a present is not knowing the
		// imperfect active "we" (ADR 0011). The verb is not part of it.
		{Target: TargetCell(f), Field: OnCell},
	}
}

func (g *gen) parse(f *content.Form) *Item {
	if f.Features.IsParticiple() {
		return g.bareParticipleParse(f)
	}
	if !g.voiceTaught(f) {
		return nil // a parse asks the voice
	}
	pf := g.parseFields(f.LexemeID)
	var readings [][5]string
	// Only spellings with the same accents are the same word.
	for _, h := range g.e.B.Homographs(f.Surface) {
		if h.Features.Mood == f.Features.Mood { // the question names the mood
			readings = append(readings, readingsOf(h)...)
		}
	}
	it := &Item{Kind: KindParse, Key: "parse:" + f.ID, Mode: ModeRecognition, FormID: f.ID, LexemeID: f.LexemeID, ConceptIDs: f.ConceptIDs,
		Prompt:   Prompt{Instruction: "Parse this form.", Greek: f.Surface, Fields: pf.fields, VoiceChoices: pf.choices, Mood: content.MoodIndicative},
		Answer:   Answer{Analyses: analyses(pf, readings)},
		Evidence: parseEvidence(f),
		Feedback: Feedback{Correct: g.lexeme(f).Lemma + " — " + g.describe(f) + " indicative", Explanation: g.explain(f), FormID: f.ID},
		Hint:     hintPieces(f)}
	if len(it.Answer.Analyses) == 0 {
		return nil
	}
	return it
}

// verseOf returns the taught form a passage token is, and the passage as the
// learner may see it before answering (no translation).
func (g *gen) verseOf(p *content.Passage, tokenID string) (*content.Form, *content.PassageToken, *PromptPassage) {
	if p == nil {
		return nil, nil, nil
	}
	tok := p.Token(tokenID)
	if tok == nil || tok.FormID == "" || tok.Analysis == nil {
		return nil, nil, nil
	}
	f := g.e.B.Form(tok.FormID)
	if !g.Has(f) {
		return nil, nil, nil
	}
	view := &PromptPassage{Reference: p.Reference, IsExcerpt: p.IsExcerpt, Credits: p.Credits}
	for _, t := range p.Tokens {
		view.Tokens = append(view.Tokens, PromptToken{Surface: t.Surface, After: content.DisplayAfter(t.After), Target: t.ID == tokenID, Gloss: t.Gloss})
	}
	return f, tok, view
}

var ntGrammarInstruction = map[string]string{
	"pn":    "Who is the subject of the highlighted verb?",
	"tense": "Which tense is the highlighted verb?",
	"voice": "Which voice is the highlighted verb?",

	dimGender: "Which gender is the highlighted participle?",
	dimCase:   "Which case is the highlighted participle?",
	dimNumber: "Which number is the highlighted participle?",
}

// ntGrammar asks one feature (person and number, tense or voice) of a verb
// as it stands in a New Testament verse. It is the grammar question with the
// verse in place of the bare form; the translation is shown after answering.
func (g *gen) ntGrammar(p *content.Passage, tokenID, variant string) *Item {
	if variant == VariantUse {
		return g.ntUse(p, tokenID)
	}
	f, tok, view := g.verseOf(p, tokenID)
	if f == nil || ntGrammarInstruction[variant] == "" {
		return nil
	}
	// A shared middle/passive form has one label; its form is asked inside a
	// full parse, and how it is used in the verse by ntUse.
	if variant == "voice" && (f.Features.Voice == content.VoiceMP || tok.Analysis.Voice != f.Features.Voice) {
		return nil
	}
	it := g.grammar(f, variant)
	if it == nil {
		return nil
	}
	it.Key = "nt:" + it.Key + "@" + p.ID + ":" + tokenID
	it.PassageID, it.TokenID = p.ID, tokenID
	it.Prompt.Instruction, it.Prompt.Greek, it.Prompt.Passage = ntGrammarInstruction[variant], "", view
	it.Feedback.Translation, it.Feedback.Note = p.Translation, p.TranslationNote
	return it
}

// VariantUse is the verse question about meaning: is this shared
// middle/passive form middle or passive here?
const VariantUse = "use"

var readingNames = map[string]string{content.ReadingMiddle: "middle", content.ReadingPassive: "passive"}

// ntUse asks how a shared middle/passive form is used in its verse. This is
// interpretation, a competence of its own: the form was recognised (or not)
// elsewhere, and an answer here says nothing about the morphology, so it is
// evidence about TargetContextVoice alone (ADR 0011).
//
// It is asked only where the course has an explicit editorial reading of the
// verse, with its reason. The corpus tag alone never makes a question, and a
// verse recorded as open to both readings is not graded at all.
func (g *gen) ntUse(p *content.Passage, tokenID string) *Item {
	f, _, view := g.verseOf(p, tokenID)
	if f == nil || p.Reading == nil || readingNames[p.Reading.Voice] == "" || len(p.TargetTokenIDs) != 1 || p.TargetTokenIDs[0] != tokenID {
		return nil
	}
	if f.Features.Voice != content.VoiceMP || !g.voiceTaught(f) || !g.sc.Concepts[TargetVoice(content.VoiceMP)] {
		return nil
	}
	mid := Option{ID: g.id(), Text: "Middle: the subject acts, for itself or with a special involvement in the action"}
	pas := Option{ID: g.id(), Text: "Passive: the subject receives the action"}
	right, wrong := mid, pas
	if p.Reading.Voice == content.ReadingPassive {
		right, wrong = pas, mid
	}
	name := readingNames[p.Reading.Voice]
	return &Item{Kind: KindGrammar, Key: "nt:use:" + p.ID + ":" + tokenID, Mode: ModeRecognition, FormID: f.ID, LexemeID: f.LexemeID,
		PassageID: p.ID, TokenID: tokenID, ConceptIDs: f.ConceptIDs,
		Prompt: Prompt{Instruction: "The highlighted verb is middle/passive in form. In this verse, is its meaning middle or passive?",
			Passage: view, Options: []Option{mid, pas}},
		Answer:   Answer{Options: []string{right.ID}, Diagnostics: map[string]string{wrong.ID: "Here it is " + name + ". " + p.Reading.Reason}},
		Evidence: []Evidence{{Target: TargetContextVoice}},
		Feedback: Feedback{Correct: name + " in this verse",
			Explanation: p.Reading.Reason + " The spelling is the same for both; the verse decides.", FormID: f.ID,
			Translation: p.Translation, Note: p.TranslationNote},
		Hint: "Who does the action, and who is affected by it? Look for an object of the verb, or for someone else who acts."}
}

func (g *gen) ntParse(p *content.Passage, tokenID string) *Item {
	f, tok, view := g.verseOf(p, tokenID)
	if f == nil || !g.voiceTaught(f) {
		return nil
	}
	if f.Features.IsParticiple() {
		return g.verseParticipleParse(p, tokenID, f, view)
	}
	pf := g.parseFields(f.LexemeID)
	// A parse names the form. A shared middle/passive form is named by the
	// shared label, whatever the verse: what the form means here is another
	// question (ntUse) and is not graded in the parse (ADR 0016). The
	// corpus's analysis of this exact token is accepted where it is on offer.
	a := tok.Analysis
	readings := readingsOf(f)
	readings = append(readings, [5]string{f.LexemeID, a.Tense, a.Voice, fmt.Sprint(a.Person), a.Number})
	ctx := ""
	if f.Features.Voice == content.VoiceMP && f.Applicability != "deponent" {
		ctx = " A parse names the form, and as a form this is middle/passive."
		if r := p.Reading; r != nil && len(p.TargetTokenIDs) == 1 && tokenID == p.TargetTokenIDs[0] {
			switch r.Voice {
			case content.ReadingEither:
				ctx += " In this verse both readings can be defended. " + r.Reason
			default:
				ctx += " In this verse its meaning is " + readingNames[r.Voice] + ". " + r.Reason
			}
		}
	}
	it := &Item{Kind: KindNTParse, Key: "nt_parse:" + p.ID + ":" + tokenID, Mode: ModeRecognition, FormID: f.ID, LexemeID: f.LexemeID,
		PassageID: p.ID, TokenID: tokenID, ConceptIDs: f.ConceptIDs,
		Prompt: Prompt{Instruction: "Parse the form of the highlighted word.", Fields: pf.fields, VoiceChoices: pf.choices,
			Mood: content.MoodIndicative, Passage: view},
		Answer:   Answer{Analyses: analyses(pf, readings)},
		Evidence: parseEvidence(f),
		Feedback: Feedback{Correct: g.lexeme(f).Lemma + " — " + g.describe(f) + " indicative", Explanation: g.explain(f) + ctx, FormID: f.ID,
			Translation: p.Translation, Note: p.TranslationNote},
		Hint: hintPieces(f)}
	if len(it.Answer.Analyses) == 0 {
		return nil
	}
	return it
}
