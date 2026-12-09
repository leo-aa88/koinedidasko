package exercise

import (
	"fmt"
	"math/rand"
	"strings"

	"github.com/leo-aa88/koinedidasko/internal/content"
)

// Filter narrows a review session; empty members do not filter.
type Filter struct {
	Tense    string `json:"tense,omitempty"`
	LexemeID string `json:"lexemeId,omitempty"`
}

// PlanInput is everything a session plan is a deterministic function of:
// the content bundle, the session type, the learner's scope and due targets,
// and a seed.
type PlanInput struct {
	Lesson *content.LessonRef // nil for review and practice
	Scope  Scope
	Seed   int64
	// Due are due or weak target ids, most urgent first.
	Due []string
	// Focus are the dimensions the learner is struggling with (a piece, a
	// person and number, a tense, a voice). A review drills each of them on
	// more than one verb; it never becomes a session of its own.
	Focus  []string
	Filter Filter
	Size   int
	// Attempt counts earlier sessions of this lesson, so a retry draws a
	// parallel capstone instead of repeating the same one.
	Attempt int
}

// Planned is one item of a plan with the slot it fills.
type Planned struct {
	Item *Item
	Slot string // warmup, current, due, integration, capstone, reinforcement
}

type planner struct {
	// need, when set, is a concept the next item must itself exercise
	// (a transform item tests its target form, not the form it starts from).
	need string
	// needTarget, when set, is an evidence target the next item must test.
	needTarget string
	e          *Engine
	v          *View
	in         PlanInput
	rng        *rand.Rand
	// avoidLexeme, when set, is a verb the next item must not be about, so
	// that a weak dimension is practised across different verbs.
	avoidLexeme string
	used        map[string]bool // item keys
	uses        map[string]int  // form id -> times used
	out         []Planned
}

func (p *planner) try(req Request, slot string) bool {
	it, ok := p.v.Generate(req, p.rng)
	if !ok || p.used[it.Key] {
		return false
	}
	// A form is drilled at most twice on its own. Meeting it again in a verse
	// is a different task and is not counted against that.
	if it.FormID != "" && it.PassageID == "" && p.uses[it.FormID] >= 2 {
		return false
	}
	if p.need != "" {
		has := false
		for _, c := range it.ConceptIDs {
			has = has || c == p.need
		}
		if !has {
			return false
		}
	}
	if p.needTarget != "" {
		has := false
		for _, ev := range it.Evidence {
			has = has || ev.Target == p.needTarget
		}
		if !has {
			return false
		}
	}
	if p.avoidLexeme != "" && it.LexemeID == p.avoidLexeme {
		return false
	}
	// A filter applies to the form the item actually tests.
	if f := p.e.B.Form(it.FormID); f != nil && !p.in.Filter.match(f) {
		return false
	}
	p.used[it.Key] = true
	if it.PassageID == "" {
		p.uses[it.FormID]++
	}
	p.out = append(p.out, Planned{Item: it, Slot: slot})
	return true
}

func (p *planner) shuffled(forms []*content.Form) []*content.Form {
	out := append([]*content.Form{}, forms...)
	p.rng.Shuffle(len(out), func(i, j int) { out[i], out[j] = out[j], out[i] })
	return out
}

func (f Filter) match(form *content.Form) bool {
	return (f.Tense == "" || form.Features.Tense == f.Tense) && (f.LexemeID == "" || form.LexemeID == f.LexemeID)
}

// formKinds is the rotation of kinds used to drill a form; it alternates
// recognition and production and never leans on one exercise type.
var formKinds = []Request{
	{Kind: KindG2E}, {Kind: KindEnding}, {Kind: KindE2G}, {Kind: KindAssemble}, {Kind: KindGrammar, Variant: "pn"},
	{Kind: KindTransform}, {Kind: KindConjugate}, {Kind: KindDecompose}, {Kind: KindStem},
	{Kind: KindGrammar, Variant: "tense"}, {Kind: KindGrammar, Variant: "voice"},
}

// fill adds up to n items drawn from forms, rotating kinds from offset.
func (p *planner) fill(forms []*content.Form, n int, slot string, offset int) int {
	added := 0
	if len(forms) == 0 {
		return 0
	}
	pool := p.shuffled(forms)
	for round := 0; added < n && round < 3; round++ {
		for fi, f := range pool {
			if added >= n {
				break
			}
			for k := 0; k < len(formKinds); k++ {
				req := formKinds[(offset+fi+added+k+round)%len(formKinds)]
				req.FormID = f.ID
				if p.try(req, slot) {
					added++
					break
				}
			}
		}
	}
	return added
}

// forTarget adds one item that tests a specific knowledge target.
func (p *planner) forTarget(target, slot string, avoidForm string) bool {
	p.needTarget = target
	defer func() { p.needTarget = "" }()
	kind, rest, _ := strings.Cut(target, ":")
	eligible := p.v.eligible
	var forms []*content.Form
	var reqs []Request
	switch kind {
	case "lex":
		if !p.in.Scope.Lexemes[rest] || (p.in.Filter.LexemeID != "" && p.in.Filter.LexemeID != rest) {
			return false
		}
		variants := []Request{{Kind: KindLexical, LexemeID: rest, Variant: "g2e"}, {Kind: KindLexical, LexemeID: rest, Variant: "e2g"}}
		p.rng.Shuffle(len(variants), func(i, j int) { variants[i], variants[j] = variants[j], variants[i] })
		for _, r := range variants {
			if p.try(r, slot) {
				return true
			}
		}
		for _, f := range eligible {
			if f.LexemeID == rest {
				forms = append(forms, f)
			}
		}
		reqs = []Request{{Kind: KindG2E}, {Kind: KindStem}}
	case "cell":
		for _, f := range eligible {
			if f.CellKey() == rest {
				forms = append(forms, f)
			}
		}
		reqs = []Request{{Kind: KindE2G}, {Kind: KindEnding}, {Kind: KindConjugate}, {Kind: KindParse}, {Kind: KindTransform}, {Kind: KindG2E}}
	case "tense":
		for _, f := range eligible {
			if f.Features.Tense == rest {
				forms = append(forms, f)
			}
		}
		reqs = []Request{{Kind: KindGrammar, Variant: "tense"}, {Kind: KindParse}, {Kind: KindTransform}, {Kind: KindG2E}, {Kind: KindConjugate}}
	case "voice":
		for _, f := range eligible {
			if f.Features.Voice == rest {
				forms = append(forms, f)
			}
		}
		reqs = []Request{{Kind: KindGrammar, Variant: "voice"}, {Kind: KindParse}, {Kind: KindG2E}}
	case "ctx": // reading a shared form in context: a verse that has an editorial reading
		if target != TargetContextVoice {
			return false
		}
		vs := p.verses(nil)
		p.rng.Shuffle(len(vs), func(i, j int) { vs[i], vs[j] = vs[j], vs[i] })
		for pass := 0; pass < 2; pass++ { // first pass avoids the form just missed
			for _, v := range vs {
				ps := p.e.B.Passage(v.passageID)
				if f := p.e.B.Form(ps.Token(v.tokenID).FormID); (pass == 0 && f.ID == avoidForm) || !p.in.Filter.match(f) {
					continue
				}
				if p.try(Request{Kind: KindGrammar, Variant: VariantUse, PassageID: v.passageID, TokenID: v.tokenID}, slot) {
					return true
				}
			}
		}
		return false
	case "pn": // one person and number, in any tense and voice taught so far
		for _, f := range eligible {
			if f.Features.PN() == rest {
				forms = append(forms, f)
			}
		}
		reqs = []Request{{Kind: KindGrammar, Variant: "pn"}, {Kind: KindEnding}, {Kind: KindParse}, {Kind: KindTransform}, {Kind: KindE2G}, {Kind: KindG2E}}
	case "piece": // one kind of piece, on any verb and tense taught so far that has it
		for _, f := range eligible {
			for _, b := range f.Decomposition.Blocks {
				if b.Kind == rest && b.Text != "–" && !f.Decomposition.WholeForm {
					forms = append(forms, f)
					break
				}
			}
		}
		reqs = []Request{{Kind: KindDecompose, Variant: rest}, {Kind: KindAssemble}}
		switch rest {
		case content.BlockEnding:
			reqs = append(reqs, Request{Kind: KindEnding})
		case content.BlockStem:
			reqs = append(reqs, Request{Kind: KindStem})
		}
	default: // a rule, stem or irregular-paradigm concept id
		for _, f := range eligible {
			for _, c := range f.ConceptIDs {
				if c == target {
					forms = append(forms, f)
				}
			}
		}
		reqs = []Request{{Kind: KindAssemble}, {Kind: KindTransform}, {Kind: KindConjugate}, {Kind: KindE2G}, {Kind: KindG2E}}
	}
	var filtered []*content.Form
	for _, f := range forms {
		if p.in.Filter.match(f) {
			filtered = append(filtered, f)
		}
	}
	pool := p.shuffled(filtered)
	start := p.rng.Intn(len(reqs))
	for pass := 0; pass < 2; pass++ { // first pass avoids the form just missed
		for _, f := range pool {
			if pass == 0 && f.ID == avoidForm {
				continue
			}
			for k := range reqs {
				r := reqs[(start+k)%len(reqs)]
				r.FormID = f.ID
				if p.try(r, slot) {
					return true
				}
			}
		}
	}
	return false
}

// Plan composes a session (TDD §7.2). The result depends only on its input.
func (e *Engine) Plan(in PlanInput) ([]Planned, error) {
	p := &planner{e: e, v: e.View(in.Scope), in: in, rng: rand.New(rand.NewSource(in.Seed)), used: map[string]bool{}, uses: map[string]int{}}
	eligible := p.v.eligible
	if in.Lesson == nil {
		return p.review(eligible)
	}
	l := in.Lesson.Lesson
	n := in.Size
	if n == 0 {
		n = l.Practice.Items
	}
	if l.Kind == content.LessonCapstone {
		return p.reading(l, n)
	}
	teaches, intro, focus := map[string]bool{}, map[string]bool{}, map[string]bool{}
	for _, c := range l.TeachesConceptIDs {
		teaches[c] = true
	}
	for _, x := range l.IntroLexemeIDs {
		intro[x] = true
	}
	for _, k := range l.Practice.FocusParadigms {
		focus[k] = true
	}
	inFocus := func(f *content.Form) bool { return len(focus) == 0 || focus[f.ParadigmKey()] }
	var current, prior, focusAll []*content.Form
	// ownVoice are this lesson's forms whose voice differs from their
	// paradigm's (εἰμί: ἤμην, ἤμεθα).
	var ownVoice []*content.Form
	for _, f := range eligible {
		isNew := intro[f.LexemeID] && inFocus(f)
		for _, c := range f.ConceptIDs {
			isNew = isNew || teaches[c]
		}
		// A form whose voice this lesson teaches is this lesson's material.
		isNew = isNew || (f.VoiceConceptID != "" && teaches[f.VoiceConceptID])
		if isNew && f.OwnVoice() {
			ownVoice = append(ownVoice, f)
		}
		if inFocus(f) {
			focusAll = append(focusAll, f)
		}
		if isNew {
			current = append(current, f)
		} else {
			prior = append(prior, f)
		}
	}
	// A lesson on the forms of a mixed paradigm that have a voice of their own
	// (εἰμί: ἤμην and ἤμεθα) is about the contrast inside that paradigm, so
	// the paradigm's other forms are its material too, not old material.
	mixed := map[string]bool{}
	for _, f := range current {
		if f.OwnVoice() {
			mixed[f.ParadigmID] = true
		}
	}
	if len(mixed) > 0 {
		var rest []*content.Form
		for _, f := range prior {
			if mixed[f.ParadigmID] {
				current = append(current, f)
			} else {
				rest = append(rest, f)
			}
		}
		prior = rest
	}
	if len(current) == 0 { // consolidation, capstone and challenge lessons
		current = focusAll
		prior = nil
		for _, f := range eligible {
			if !inFocus(f) {
				prior = append(prior, f)
			}
		}
	}
	if len(current) == 0 {
		return nil, fmt.Errorf("lesson %s: no eligible forms to practise", l.ID)
	}
	capstone := 0
	if len(l.Practice.Capstones) > 0 {
		capstone = 1
	}
	room := n - capstone
	nPrior, nDue, nInteg := room/4, room/6, 1
	if len(prior) == 0 {
		nPrior = 0
	}
	if len(in.Due) == 0 && len(in.Focus) == 0 {
		nDue = 0
	}
	nCurrent := room - nPrior - nDue - nInteg

	// Warm-up: what the learner is struggling with, then due or weak earlier
	// targets, then prior grammar. It stays inside the lesson's own session.
	seenDue := map[string]bool{}
	var due []string
	for _, t := range append(append([]string{}, in.Focus...), in.Due...) {
		if !seenDue[t] {
			seenDue[t] = true
			due = append(due, t)
		}
	}
	for _, t := range due {
		if nDue == 0 {
			break
		}
		if p.forTarget(t, "due", "") {
			nDue--
		}
	}
	nCurrent += nDue
	nCurrent += nPrior - p.fill(prior, nPrior, "warmup", p.rng.Intn(len(formKinds)))

	// Current material. Coverage first: every new verb gets a meaning item,
	// every required concept two items on forms that use it.
	start := len(p.out)
	for _, id := range l.IntroLexemeIDs {
		if p.try(Request{Kind: KindLexical, LexemeID: id, Variant: "g2e"}, "current") {
			nCurrent--
		}
	}
	// What such a lesson teaches is the voice of those forms: each is asked
	// for its voice and parsed in full. (Before their voice is taught the
	// generator declines both, and nothing is added.)
	for _, f := range ownVoice {
		if p.try(Request{Kind: KindGrammar, Variant: "voice", FormID: f.ID}, "current") {
			nCurrent--
		}
		if p.try(Request{Kind: KindParse, FormID: f.ID}, "current") {
			nCurrent--
		}
	}
	for _, c := range l.Practice.RequiredConceptIDs {
		var with []*content.Form
		for _, f := range current {
			for _, fc := range append(append([]string{}, f.ConceptIDs...), f.VoiceConceptID) {
				if fc == c {
					with = append(with, f)
				}
			}
		}
		p.need = c
		nCurrent -= p.fill(with, 2, "current", p.rng.Intn(len(formKinds)))
		p.need = ""
	}
	if nCurrent > 0 {
		p.fill(current, nCurrent, "current", p.rng.Intn(len(formKinds)))
	}
	// A lesson must contain construction as well as recognition.
	hasProd := false
	for _, pl := range p.out {
		hasProd = hasProd || pl.Item.Mode == ModeProduction
	}
	if !hasProd {
		for _, f := range p.shuffled(current) {
			if p.try(Request{Kind: KindAssemble, FormID: f.ID}, "current") || p.try(Request{Kind: KindConjugate, FormID: f.ID}, "current") {
				break
			}
		}
	}
	// Recognition before production inside the current block.
	cur := p.out[start:]
	p.rng.Shuffle(len(cur), func(i, j int) { cur[i], cur[j] = cur[j], cur[i] })
	stableByMode(cur)

	// Integration: one full parse.
	for _, f := range p.shuffled(current) {
		if p.try(Request{Kind: KindParse, FormID: f.ID}, "integration") {
			break
		}
	}
	// Contextual capstone: always the last planned item.
	if capstone == 1 {
		ok := false
		for i := 0; i < len(l.Practice.Capstones) && !ok; i++ {
			c := l.Practice.Capstones[(in.Attempt+i)%len(l.Practice.Capstones)]
			ok = p.try(Request{Kind: KindNTParse, PassageID: c.PassageID, TokenID: c.TokenID}, "capstone")
		}
		if !ok {
			return nil, fmt.Errorf("lesson %s: no capstone passage is usable", l.ID)
		}
	}
	if len(p.out) < 4 {
		return nil, fmt.Errorf("lesson %s: only %d items could be generated", l.ID, len(p.out))
	}
	return p.out, nil
}

// verse is one passage with the taught verb highlighted in it.
type verse struct{ passageID, tokenID string }

// verses returns every passage of the bundle whose highlighted verb is a
// form this learner has been taught, optionally only those in the given
// paradigms, in bundle order.
func (p *planner) verses(focus map[string]bool) []verse {
	var out []verse
	for i := range p.e.B.Passages {
		ps := &p.e.B.Passages[i]
		if len(ps.TargetTokenIDs) != 1 {
			continue
		}
		tok := ps.Token(ps.TargetTokenIDs[0])
		if tok == nil || tok.FormID == "" || tok.Analysis == nil {
			continue
		}
		f := p.e.B.Form(tok.FormID)
		if f == nil || !p.in.Scope.Eligible(f) || (len(focus) > 0 && !focus[f.ParadigmKey()]) {
			continue
		}
		out = append(out, verse{ps.ID, tok.ID})
	}
	return out
}

// verseKinds are the single-feature questions that can be asked of a verb
// in its verse; a full parse is the other verse question.
var verseKinds = []string{"pn", "tense", "voice", VariantUse}

// tryVerse adds one question on a verse: a full parse, or one feature of the
// highlighted verb (falling back to the parse when no feature can be asked).
func (p *planner) tryVerse(v verse, parse bool, slot string) bool {
	if !parse {
		start := p.rng.Intn(len(verseKinds))
		for k := range verseKinds {
			if p.try(Request{Kind: KindGrammar, Variant: verseKinds[(start+k)%len(verseKinds)], PassageID: v.passageID, TokenID: v.tokenID}, slot) {
				return true
			}
		}
	}
	return p.try(Request{Kind: KindNTParse, PassageID: v.passageID, TokenID: v.tokenID}, slot)
}

// reading plans the lesson that closes a voice subsection, "Reading … in
// the New Testament": every question shows a real verse with one verb
// highlighted, and no verse appears twice. The lesson's own passages come
// first (rotated on a retry), then other verses of the course whose verb is
// in the lesson's focus. About half the questions ask one feature of the
// verb, the others a full parse; the session ends with a parse.
func (p *planner) reading(l *content.Lesson, n int) ([]Planned, error) {
	focus := map[string]bool{}
	for _, k := range l.Practice.FocusParadigms {
		focus[k] = true
	}
	seenRef := map[string]bool{}
	add := func(v verse) {
		ps := p.e.B.Passage(v.passageID)
		if ps == nil || seenRef[ps.Reference] || len(p.out) >= n {
			return
		}
		if p.tryVerse(v, len(p.out)%2 == 1, "reading") {
			seenRef[ps.Reference] = true
		}
	}
	caps := l.Practice.Capstones
	for i := range caps {
		c := caps[(p.in.Attempt+i)%len(caps)]
		add(verse{c.PassageID, c.TokenID})
	}
	others := p.verses(focus)
	p.rng.Shuffle(len(others), func(i, j int) { others[i], others[j] = others[j], others[i] })
	for _, v := range others {
		add(v)
	}
	p.rng.Shuffle(len(p.out), func(i, j int) { p.out[i], p.out[j] = p.out[j], p.out[i] })
	if len(p.out) < 4 {
		return nil, fmt.Errorf("lesson %s: only %d verse questions could be generated", l.ID, len(p.out))
	}
	// One-feature questions first, full parses after, so the session ends
	// with a parse.
	for i := 1; i < len(p.out); i++ {
		for j := i; j > 0 && p.out[j-1].Item.Kind == KindNTParse && p.out[j].Item.Kind != KindNTParse; j-- {
			p.out[j-1], p.out[j] = p.out[j], p.out[j-1]
		}
	}
	if p.out[len(p.out)-1].Item.Kind != KindNTParse {
		return nil, fmt.Errorf("lesson %s: no verse could be parsed in full", l.ID)
	}
	return p.out, nil
}

func stableByMode(items []Planned) {
	// insertion sort: recognition first, order otherwise preserved
	for i := 1; i < len(items); i++ {
		for j := i; j > 0 && items[j-1].Item.Mode == ModeProduction && items[j].Item.Mode != ModeProduction; j-- {
			items[j-1], items[j] = items[j], items[j-1]
		}
	}
}

func (p *planner) review(eligible []*content.Form) ([]Planned, error) {
	n := p.in.Size
	if n == 0 {
		n = 12
	}
	var pool []*content.Form
	for _, f := range eligible {
		if p.in.Filter.match(f) {
			pool = append(pool, f)
		}
	}
	if len(pool) == 0 {
		return nil, fmt.Errorf("nothing you have learned matches this filter yet")
	}
	// About two thirds due or weak targets, the rest mixed reinforcement.
	want := (n*2 + 2) / 3
	// First, what the learner is struggling with: each such dimension gets
	// two questions on different verbs. At most half of the due share, so one
	// weak point never crowds out everything else that is due.
	drilled := map[string]bool{}
	for _, t := range p.in.Focus {
		if want <= 1 || len(p.out) >= ((n*2+2)/3)/2 {
			break
		}
		if !p.forTarget(t, "focus", "") {
			continue
		}
		drilled[t] = true
		want--
		p.avoidLexeme = p.out[len(p.out)-1].Item.LexemeID
		if p.forTarget(t, "focus", "") {
			want--
		}
		p.avoidLexeme = ""
	}
	for _, t := range p.in.Due {
		if want == 0 {
			break
		}
		if drilled[t] {
			continue
		}
		if p.forTarget(t, "due", "") {
			want--
		}
	}
	p.fill(pool, n-len(p.out), "reinforcement", p.rng.Intn(len(formKinds)))
	if len(p.out) == 0 {
		return nil, fmt.Errorf("no review items could be generated")
	}
	p.rng.Shuffle(len(p.out), func(i, j int) { p.out[i], p.out[j] = p.out[j], p.out[i] })
	return p.out, nil
}

// Remedial builds a guided retry for a missed item: a parallel item on the
// first target the learner got wrong, on a different form when one exists.
// usedKeys are the keys already in the session.
func (e *Engine) Remedial(missed *Item, wrong []string, sc Scope, seed int64, usedKeys []string) (*Item, bool) {
	p := &planner{e: e, v: e.View(sc), in: PlanInput{Scope: sc}, rng: rand.New(rand.NewSource(seed)), used: map[string]bool{}, uses: map[string]int{}}
	for _, k := range usedKeys {
		p.used[k] = true
	}
	// A missed verse question comes back as another verse, never as a bare
	// form: a lesson read in the New Testament stays in the New Testament.
	if missed.PassageID != "" {
		inSession := func(passageID string) bool {
			for _, k := range usedKeys {
				if strings.Contains(k, passageID+":") {
					return true
				}
			}
			return false
		}
		pool := p.verses(nil)
		p.rng.Shuffle(len(pool), func(i, j int) { pool[i], pool[j] = pool[j], pool[i] })
		targets := append(append([]string{}, wrong...), "")
		for _, t := range targets { // first a verse that tests what was missed, then any other verse
			p.needTarget = t
			for _, v := range pool {
				if v.passageID == missed.PassageID || inSession(v.passageID) {
					continue
				}
				if p.tryVerse(v, missed.Kind == KindNTParse, "remedial") {
					p.needTarget = ""
					return p.out[0].Item, true
				}
			}
		}
		p.needTarget = ""
		return nil, false
	}
	for _, t := range wrong {
		if p.forTarget(t, "remedial", missed.FormID) {
			return p.out[0].Item, true
		}
	}
	// No parallel question exists on exactly what was missed (early in the
	// course there may be too few verbs): fall back to anything else the
	// missed question tested, so that a miss still comes back once.
	tried := map[string]bool{}
	for _, t := range wrong {
		tried[t] = true
	}
	for _, ev := range missed.Evidence {
		if !tried[ev.Target] {
			tried[ev.Target] = true
			if p.forTarget(ev.Target, "remedial", missed.FormID) {
				return p.out[0].Item, true
			}
		}
	}
	return nil, false
}
