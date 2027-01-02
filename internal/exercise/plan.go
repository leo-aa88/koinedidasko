package exercise

import (
	"fmt"
	"math/rand"
	"sort"
	"strings"

	"github.com/leo-aa88/koinedidasko/internal/content"
)

// Filter narrows a review session; empty members do not filter. Tense is a
// tense of the indicative ("pres") or of the participle ("ptcp.pres").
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
	// Seen are the canonical references ("ROM 1:9") of the verses the
	// learner met most recently, newest first. A verse question prefers a
	// verse that is not in the list, then the one seen longest ago. It is an
	// input like any other: the same list gives the same session.
	Seen []string
}

// Planned is one item of a plan with the slot it fills.
type Planned struct {
	Item *Item
	Slot string // warmup, current, due, integration, capstone, reinforcement
	// target is the knowledge target the item was planned for, if any.
	target string
}

type planner struct {
	// need, when set, is a concept the next item must itself exercise
	// (a transform item tests its target form, not the form it starts from).
	need string
	// needTarget, when set, is an evidence target the next item must test.
	needTarget string
	// needAll are evidence targets the next item must all test.
	needAll []string
	e       *Engine
	v       *View
	in      PlanInput
	rng     *rand.Rand
	// avoidLexeme, when set, is a verb the next item must not be about, so
	// that a weak dimension is practised across different verbs.
	avoidLexeme string
	used        map[string]bool // item keys
	uses        map[string]int  // form id -> times used
	out         []Planned
	// verseUsed are the canonical verse references already in the session;
	// no verse is shown twice. seenAt is the place of a verse in in.Seen.
	verseUsed map[string]bool
	seenAt    map[string]int
	// allVerses are the verses a review may show, gathered once.
	allVerses []verse
}

func newPlanner(e *Engine, in PlanInput, seed int64) *planner {
	// The session's view: a lesson's own grammatical scope, or everything
	// the learner knows for a review. Everything below is planned from it.
	p := &planner{e: e, v: e.SessionView(in.Scope, in.Lesson), in: in, rng: rand.New(rand.NewSource(seed)), used: map[string]bool{}, uses: map[string]int{},
		verseUsed: map[string]bool{}, seenAt: map[string]int{}}
	for i, ref := range in.Seen {
		if _, dup := p.seenAt[ref]; !dup {
			p.seenAt[ref] = i
		}
	}
	return p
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
	for _, t := range p.needAll {
		has := false
		for _, ev := range it.Evidence {
			has = has || ev.Target == t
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
	// No verse twice in a session, whichever passage or question shows it.
	if ps := p.e.B.Passage(it.PassageID); ps != nil {
		for _, ref := range ps.Verses {
			if p.verseUsed[ref] {
				return false
			}
		}
		for _, ref := range ps.Verses {
			p.verseUsed[ref] = true
		}
	}
	p.used[it.Key] = true
	if it.PassageID == "" {
		p.uses[it.FormID]++
	}
	p.out = append(p.out, Planned{Item: it, Slot: slot, target: p.needTarget})
	return true
}

func (p *planner) shuffled(forms []*content.Form) []*content.Form {
	out := append([]*content.Form{}, forms...)
	p.rng.Shuffle(len(out), func(i, j int) { out[i], out[j] = out[j], out[i] })
	return out
}

func (f Filter) match(form *content.Form) bool {
	return (f.Tense == "" || content.PoolTense(form.Features.Mood, form.Features.Tense) == f.Tense) && (f.LexemeID == "" || form.LexemeID == f.LexemeID)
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
			kinds := kindsFor(f)
			turn := (offset + fi + added + round) % len(kinds)
			kinds = append(append([]Request{}, kinds[turn:]...), kinds[:turn]...)
			if f.Features.IsParticiple() {
				kinds = p.varied(kinds)
			}
			for _, req := range kinds {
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
		// A verb's meaning is asked only in a session that has a form of it.
		if !p.in.Scope.Lexemes[rest] || len(p.v.byLexeme[rest]) == 0 || (p.in.Filter.LexemeID != "" && p.in.Filter.LexemeID != rest) {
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
			if f.Features.Tense == rest && !f.Features.IsParticiple() {
				forms = append(forms, f)
			}
		}
		reqs = []Request{{Kind: KindGrammar, Variant: "tense"}, {Kind: KindParse}, {Kind: KindTransform}, {Kind: KindG2E}, {Kind: KindConjugate}}
	case "voice":
		for _, f := range eligible {
			if f.Features.Voice == rest && !f.Features.IsParticiple() {
				forms = append(forms, f)
			}
		}
		reqs = []Request{{Kind: KindGrammar, Variant: "voice"}, {Kind: KindParse}, {Kind: KindG2E}}
	case "ctx": // reading a shared form in context: a verse that has an editorial reading
		if target != TargetContextVoice {
			return false
		}
		return p.contextual(slot, avoidForm)
	case "pn": // one person and number, in any tense and voice taught so far
		for _, f := range eligible {
			if f.Features.PN() == rest {
				forms = append(forms, f)
			}
		}
		reqs = []Request{{Kind: KindGrammar, Variant: "pn"}, {Kind: KindEnding}, {Kind: KindParse}, {Kind: KindTransform}, {Kind: KindE2G}, {Kind: KindG2E}}
	case "mood": // telling a finite verb and a participle apart
		for _, f := range eligible {
			if f.Features.Mood == rest {
				forms = append(forms, f)
			}
		}
		reqs = []Request{{Kind: KindGrammar, Variant: VariantMood}}
	case "gender", "case", "num": // of a participle
		dim := strings.Replace(kind, "num", dimNumber, 1)
		for _, f := range eligible {
			if f.Features.IsParticiple() && dimOf(nominal(f), dim) == rest {
				forms = append(forms, f)
			}
		}
		reqs = []Request{{Kind: KindGrammar, Variant: dim}, {Kind: KindEnding}, {Kind: KindParse}, {Kind: KindTransform}}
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
	p := newPlanner(e, in, in.Seed)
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
	// The lesson that introduces participles sets them beside finite verbs the
	// learner knows; those are its contrast, not old material to drill.
	first := teaches[TargetMood(content.MoodParticiple)]
	if first {
		nPrior = 0
	}
	nCurrent := room - nPrior - nDue - nInteg
	if first {
		nCurrent += nInteg // with one form taught there is nothing to parse yet
	}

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
	if first {
		nCurrent -= p.tellApart(prior, current, 2)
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
		if l.Kind == content.LessonChallenge {
			// A challenge closes on a verse drawn from the pools its
			// grammatical scope allows, not from a short fixed list.
			ok = p.challengeVerse(focus)
		}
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

// ---- verses from the passage pools (ADR 0012) -------------------------------

// verse is one passage with the taught verb highlighted in it.
type verse struct {
	ps *content.Passage
	f  *content.Form
}

func (v verse) tokenID() string { return v.ps.TargetTokenIDs[0] }

// versesIn returns the pooled passages whose highlighted verb is a form this
// learner has been taught and that the session's filter allows, optionally
// only those of the given paradigms, in bundle order.
func (p *planner) versesIn(focus []string) []verse {
	var out []verse
	add := func(list []*content.Passage) {
		for _, ps := range list {
			if f := p.e.B.TargetForm(ps); p.v.Has(f) && p.in.Filter.match(f) {
				out = append(out, verse{ps, f})
			}
		}
	}
	if focus == nil {
		add(p.e.B.PooledPassages())
		return out
	}
	for _, k := range focus {
		add(p.e.B.VersesOf(k))
	}
	return out
}

// staleness ranks a passage by how long ago the learner met it: never is
// best, then the longest ago. A passage is as recent as its most recently
// seen verse.
func (p *planner) staleness(ps *content.Passage) int {
	const never = 1 << 30
	at := never
	for _, ref := range ps.Verses {
		if i, seen := p.seenAt[ref]; seen && i < at {
			at = i
		}
	}
	return at
}

// free reports whether none of the passage's verses is in the session yet.
func (p *planner) free(ps *content.Passage) bool {
	for _, ref := range ps.Verses {
		if p.verseUsed[ref] {
			return false
		}
	}
	return true
}

// ranked orders verses for choosing: least recently met first, then a
// person and number the session has shown least, and a seeded shuffle
// between equals. pn may be nil.
func (p *planner) ranked(vs []verse, pn map[string]int) []verse {
	out := append([]verse{}, vs...)
	p.rng.Shuffle(len(out), func(i, j int) { out[i], out[j] = out[j], out[i] })
	sort.SliceStable(out, func(i, j int) bool {
		si, sj := p.staleness(out[i].ps), p.staleness(out[j].ps)
		if si != sj {
			return si > sj
		}
		return pn[out[i].f.Features.Cell()] < pn[out[j].f.Features.Cell()]
	})
	return out
}

// verseKinds are the single-feature questions that can be asked of a verb
// in its verse; a full parse is the other verse question. What a shared
// form means in its verse (VariantUse) is asked separately, see contextual.
var verseKinds = []string{"pn", "tense", "voice"}

// tryVerse adds one question on a verse: a full parse, or one feature of the
// highlighted verb (falling back to the parse when no feature can be asked).
func (p *planner) tryVerse(v verse, parse bool, slot string) bool {
	if !parse {
		kinds := verseKindsFor(v.f)
		start := p.rng.Intn(len(kinds))
		for k := range kinds {
			if p.try(Request{Kind: KindGrammar, Variant: kinds[(start+k)%len(kinds)], PassageID: v.ps.ID, TokenID: v.tokenID()}, slot) {
				return true
			}
		}
	}
	return p.try(Request{Kind: KindNTParse, PassageID: v.ps.ID, TokenID: v.tokenID()}, slot)
}

// contextual adds one question about what a shared middle/passive form means
// in its verse. Its verses are the ones with an explicit editorial reading
// (ADR 0011): a small set of its own, sampled apart from the pools used for
// morphology, least recently met first.
func (p *planner) contextual(slot, avoidForm string, focus ...string) bool {
	var vs []verse
	inFocus := map[string]bool{}
	for _, k := range focus {
		inFocus[k] = true
	}
	for _, ps := range p.e.B.ReadingPassages() {
		f := p.e.B.TargetForm(ps)
		if !p.v.Has(f) || !p.in.Filter.match(f) || !p.free(ps) || (len(focus) > 0 && !inFocus[f.ParadigmKey()]) {
			continue
		}
		vs = append(vs, verse{ps, f})
	}
	vs = p.ranked(vs, nil)
	for pass := 0; pass < 2; pass++ { // first pass avoids the form just missed
		for _, v := range vs {
			if pass == 0 && v.f.ID == avoidForm {
				continue
			}
			if p.try(Request{Kind: KindGrammar, Variant: VariantUse, PassageID: v.ps.ID, TokenID: v.tokenID()}, slot) {
				return true
			}
		}
	}
	return false
}

// contextualShare is how many questions about contextual meaning a reading
// session has. It is the rate the lessons had when each drew on a handful of
// fixed passages (measured 2026-12-10: 1.5 a session on average where the
// lesson's own paradigm is a shared middle/passive one, 0.65 where such a
// paradigm is only part of its scope, none elsewhere), and it does not
// depend on how many verses the pools hold.
func (p *planner) contextualShare(focus []string) int {
	shared := func(k string) bool { return strings.HasSuffix(k, "."+content.VoiceMP) }
	switch {
	case len(focus) > 0 && shared(focus[0]):
		return 1 + p.rng.Intn(2)
	default:
		for _, k := range focus {
			if shared(k) {
				if p.rng.Intn(100) < 65 {
					return 1
				}
				return 0
			}
		}
	}
	return 0
}

// reading plans the lesson that closes a voice subsection, "Reading … in
// the New Testament": every question shows a real verse with one verb
// highlighted, and no verse appears twice.
//
// The verses are sampled from the pools the lesson's paradigms allow. Half
// of them come from the lesson's own paradigm (the first of its focus) and
// the rest from the others in turn, so that a large pool cannot crowd the
// lesson's subject out. Within a paradigm the verb shown least so far in the
// session comes next, so a very frequent verb does not dominate; of that
// verb's verses the one the learner met longest ago (or never), then a
// person and number the session has not shown yet. About half the questions
// ask one feature of the verb, the others a full parse; the session ends
// with a parse.
func (p *planner) reading(l *content.Lesson, n int) ([]Planned, error) {
	focus := l.Practice.FocusParadigms
	// Questions about contextual meaning take some of the single-feature
	// places; they add none.
	singles, parses := 0, 0
	for k := p.contextualShare(focus); k > 0 && singles < (n+1)/2; k-- {
		if p.contextual("reading", "", focus...) {
			singles++
		}
	}
	byKey := map[string][]verse{}
	for _, v := range p.versesIn(focus) {
		byKey[v.f.ParadigmKey()] = append(byKey[v.f.ParadigmKey()], v)
	}
	verbShown, pnShown := map[string]int{}, map[string]int{}
	for _, pl := range p.out {
		verbShown[pl.Item.LexemeID]++
	}
	// pick takes one verse of a paradigm and asks a question on it.
	pick := func(key string) bool {
		for {
			// The verbs with a verse still free: those shown least in the
			// session, and of those the ones with a verse the learner met
			// longest ago; a seeded draw between equals.
			type waiting struct{ shown, stale int }
			verbs := map[string]waiting{}
			for _, v := range byKey[key] {
				if !p.free(v.ps) {
					continue
				}
				w, ok := verbs[v.f.LexemeID]
				if st := p.staleness(v.ps); !ok || st > w.stale {
					verbs[v.f.LexemeID] = waiting{verbShown[v.f.LexemeID], st}
				}
			}
			if len(verbs) == 0 {
				return false
			}
			var names []string
			best := waiting{-1, -1}
			for id, w := range verbs {
				switch {
				case best.shown < 0 || w.shown < best.shown || (w.shown == best.shown && w.stale > best.stale):
					best, names = w, []string{id}
				case w == best:
					names = append(names, id)
				}
			}
			sort.Strings(names)
			verb := names[p.rng.Intn(len(names))]
			var cands []verse
			for _, v := range byKey[key] {
				if v.f.LexemeID == verb && p.free(v.ps) {
					cands = append(cands, v)
				}
			}
			parse := parses < singles && parses < n/2 || singles >= (n+1)/2
			for _, v := range p.ranked(cands, pnShown) {
				if !p.tryVerse(v, parse, "reading") {
					continue
				}
				if p.out[len(p.out)-1].Item.Kind == KindNTParse {
					parses++
				} else {
					singles++
				}
				verbShown[verb]++
				pnShown[v.f.Features.Cell()]++
				return true
			}
			// No question could be asked of any verse of this verb: leave
			// the verb out of this paradigm and look again.
			var rest []verse
			for _, v := range byKey[key] {
				if v.f.LexemeID != verb {
					rest = append(rest, v)
				}
			}
			byKey[key] = rest
		}
	}
	for turn := 0; len(p.out) < n; turn++ {
		// Even turns belong to the lesson's own paradigm, odd turns to the
		// others in rotation; when the paradigm whose turn it is has no
		// verse left, any paradigm of the focus will do.
		order := []string{focus[0]}
		if others := focus[1:]; turn%2 == 1 && len(others) > 0 {
			order = []string{others[(turn/2)%len(others)], focus[0]}
		}
		order = append(order, focus...)
		ok := false
		for _, k := range order {
			if ok = pick(k); ok {
				break
			}
		}
		if !ok {
			break
		}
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

// challengeVerse adds the one New Testament parse that closes a section
// challenge. The paradigm is drawn first, evenly over the challenge's whole
// scope, so that earlier sections stay as likely as the latest; then a verb
// of that paradigm, evenly; then the verse of that verb the learner met
// longest ago.
func (p *planner) challengeVerse(focus map[string]bool) bool {
	var keys []string
	for k := range focus {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	p.rng.Shuffle(len(keys), func(i, j int) { keys[i], keys[j] = keys[j], keys[i] })
	for _, key := range keys {
		byVerb := map[string][]verse{}
		var verbs []string
		for _, v := range p.versesIn([]string{key}) {
			if len(byVerb[v.f.LexemeID]) == 0 {
				verbs = append(verbs, v.f.LexemeID)
			}
			byVerb[v.f.LexemeID] = append(byVerb[v.f.LexemeID], v)
		}
		sort.Strings(verbs)
		p.rng.Shuffle(len(verbs), func(i, j int) { verbs[i], verbs[j] = verbs[j], verbs[i] })
		for _, verb := range verbs {
			for _, v := range p.ranked(byVerb[verb], nil) {
				if p.try(Request{Kind: KindNTParse, PassageID: v.ps.ID, TokenID: v.tokenID()}, "capstone") {
					return true
				}
			}
		}
	}
	return false
}

// PassageOfKey returns the id of the passage a verse question is about, read
// from its item key, or "" for a question that shows no verse.
func PassageOfKey(key string) string {
	rest := ""
	switch {
	case strings.HasPrefix(key, "nt_parse:"):
		rest = strings.TrimPrefix(key, "nt_parse:")
	case strings.HasPrefix(key, "nt:use:"):
		rest = strings.TrimPrefix(key, "nt:use:")
	case strings.HasPrefix(key, "nt:"):
		i := strings.LastIndex(key, "@")
		if i < 0 {
			return ""
		}
		rest = key[i+1:]
	default:
		return ""
	}
	if i := strings.LastIndex(rest, ":"); i > 0 {
		return rest[:i]
	}
	return ""
}

// onTarget reports whether a verse can be evidence about a knowledge target,
// so that a retry looks only at verses of the right pool.
func onTarget(v verse, target string) bool {
	kind, rest, _ := strings.Cut(target, ":")
	switch kind {
	case "":
		return true
	case "lex":
		return v.f.LexemeID == rest
	case "cell":
		return v.f.CellKey() == rest
	case "tense":
		return v.f.Features.Tense == rest && !v.f.Features.IsParticiple()
	case "voice":
		return v.f.Features.Voice == rest && !v.f.Features.IsParticiple()
	case "gender", "case", "num":
		return v.f.Features.IsParticiple() && dimOf(nominal(v.f), strings.Replace(kind, "num", dimNumber, 1)) == rest
	case "pn":
		return v.f.Features.PN() == rest
	case "ctx":
		return v.ps.Reading != nil
	}
	return false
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
	// Some of these questions are then asked in a verse (ADR 0015).
	p.reviewVerses(reviewVerseGoal(n))
	if len(p.out) == 0 {
		return nil, fmt.Errorf("no review items could be generated")
	}
	p.rng.Shuffle(len(p.out), func(i, j int) { p.out[i], p.out[j] = p.out[j], p.out[i] })
	return p.out, nil
}

// ---- verses in review (ADR 0015) ---------------------------------------------

// reviewVerseGoal is how many questions of a review or practice session aim
// to show a New Testament verse: a quarter. It is a goal, not a quota: due
// targets come first, a target a verse cannot serve keeps its bare-form
// question, and a session with too few verses in scope or in its filter has
// fewer. The contextual question of a due ctx:voice target is a verse and
// counts toward it.
func reviewVerseGoal(n int) int { return n / 4 }

// verseServes reports whether a verse question may stand in a review for a
// due target. A verse can show a tense, a voice, a person and number, a
// participle's gender, case and number, and (in a full parse) the cell. It does not stand for a verb's meaning: the
// verb field of a parse picks a dictionary form from a few, which is not
// recalling what the verb means, so a due lex: target keeps its meaning
// question. Pieces, rules and stems are asked of bare forms, and the
// contextual target has its own question (contextual).
func verseServes(target string) bool {
	kind, _, _ := strings.Cut(target, ":")
	switch kind {
	case "tense", "voice", "pn", "cell", "gender", "case", "num":
		return true
	}
	return false
}

// verseCount counts the verse questions planned so far: all of them, full
// parses, and the others (one feature, or the contextual question).
func (p *planner) verseCount() (verses, parses, singles int) {
	for _, pl := range p.out {
		if pl.Item.PassageID == "" {
			continue
		}
		verses++
		if pl.Item.Kind == KindNTParse {
			parses++
		} else {
			singles++
		}
	}
	return verses, parses, singles
}

// versesShort is how many verse questions the session still lacks.
func (p *planner) versesShort(goal int) int {
	v, _, _ := p.verseCount()
	return goal - v
}

// mustParse reports whether the next verse question must be a full parse:
// one place is kept for a parse, so that one-feature questions never use up
// every verse of the session.
func (p *planner) mustParse(goal int) bool {
	v, parses, _ := p.verseCount()
	return parses == 0 && goal-v <= 1
}

// reviewVerses asks some of a planned review's questions in a verse,
// up to goal. The review is planned first exactly as it would be without
// verses, so its length and the targets it serves are what they were; then
// a question is swapped for a verse question only when the verse shows every
// due or weak target that question alone showed.
//
// Every other question planned for a due target that a verse can show is
// swapped first, so the most urgent target keeps its bare-form question, with
// production. Then reinforcement questions, recognition before production.
// One place is kept for a full parse.
func (p *planner) reviewVerses(goal int) {
	served := 0
	for i := 0; i < len(p.out) && p.versesShort(goal) > 0; i++ {
		pl := p.out[i]
		if pl.Slot != "due" || pl.Item.PassageID != "" || !verseServes(pl.target) {
			continue
		}
		if served++; served%2 == 1 {
			continue
		}
		if p.swap(i, pl.target, goal) {
			i-- // the next question is now at i
		}
	}
	tried := map[string]bool{}
	for p.versesShort(goal) > 0 {
		i := p.replaceable(tried)
		if i < 0 {
			break
		}
		tried[p.out[i].Item.Key] = true
		p.swap(i, "", goal)
	}
	p.ensureParse()
}

// ensureParse makes sure that a review with a verse question about the form
// has a full parse among them: when the places ran out before one was
// planned, a one-feature verse question becomes the parse of the same verb in
// the same verse, which shows everything the one feature showed. The
// contextual question is about meaning and is left as it is.
func (p *planner) ensureParse() {
	for _, pl := range p.out {
		if pl.Item.Kind == KindNTParse {
			return
		}
	}
	for i, pl := range p.out {
		it := pl.Item
		if it.PassageID == "" || it.Kind != KindGrammar || strings.HasPrefix(it.Key, "nt:use:") {
			continue
		}
		ps := p.e.B.Passage(it.PassageID)
		p.out = append(p.out[:i:i], p.out[i+1:]...)
		delete(p.used, it.Key)
		for _, ref := range ps.Verses {
			delete(p.verseUsed, ref)
		}
		p.needTarget = pl.target
		ok := p.try(Request{Kind: KindNTParse, PassageID: it.PassageID, TokenID: it.TokenID}, pl.Slot)
		p.needTarget = ""
		if ok {
			return
		}
		p.out = append(p.out[:i:i], append([]Planned{pl}, p.out[i:]...)...)
		p.used[it.Key] = true
		for _, ref := range ps.Verses {
			p.verseUsed[ref] = true
		}
	}
}

// swap replaces the question at i with a verse question about target ("" for
// reinforcement), in the same slot. It declines, and changes nothing, when
// that question alone shows a due target that no verse may stand for, or
// when no verse can be asked.
func (p *planner) swap(i int, target string, goal int) bool {
	dropped := p.out[i]
	need := p.aloneTargets(i)
	for _, t := range need {
		if !verseServes(t) {
			return false
		}
	}
	p.out = append(p.out[:i:i], p.out[i+1:]...)
	delete(p.used, dropped.Item.Key)
	p.uses[dropped.Item.FormID]--
	_, parses, singles := p.verseCount()
	parse := p.mustParse(goal) || (target == "" && parses < singles)
	p.needAll = need
	ok := p.reviewVerse(target, parse, dropped.Slot)
	p.needAll = nil
	if !ok {
		p.out = append(p.out[:i:i], append([]Planned{dropped}, p.out[i:]...)...)
		p.used[dropped.Item.Key] = true
		p.uses[dropped.Item.FormID]++
	}
	return ok
}

// aloneTargets are the due or weak targets that the question at i shows and
// no other question of the session does. The verb field of a parse does not
// count as showing a verb's meaning (verseServes): a question about what a
// verb means is never given up because a parse names its dictionary form.
func (p *planner) aloneTargets(i int) []string {
	due := map[string]bool{}
	for _, t := range append(append([]string{}, p.in.Focus...), p.in.Due...) {
		due[t] = true
	}
	others := map[string]bool{}
	for j, pl := range p.out {
		if j != i {
			for _, ev := range pl.Item.Evidence {
				if ev.Field != "lemma" {
					others[ev.Target] = true
				}
			}
		}
	}
	var out []string
	seen := map[string]bool{}
	for _, ev := range p.out[i].Item.Evidence {
		if due[ev.Target] && !others[ev.Target] && !seen[ev.Target] {
			seen[ev.Target] = true
			out = append(out, ev.Target)
		}
	}
	return out
}

// replaceable returns the place of the next reinforcement question a verse
// may take, or -1: a bare-form question not tried yet that alone shows no
// due or weak target, recognition before production, the latest first.
func (p *planner) replaceable(tried map[string]bool) int {
	best := -1
	for i, pl := range p.out {
		if pl.Slot != "reinforcement" || pl.Item.PassageID != "" || tried[pl.Item.Key] || len(p.aloneTargets(i)) > 0 {
			continue
		}
		if best < 0 || pl.Item.Mode != ModeProduction || p.out[best].Item.Mode == ModeProduction {
			best = i
		}
	}
	return best
}

// reviewVerse adds one verse question to a review: on a verse of the pool of
// target (any verse when target is ""), a full parse, or else the one
// feature the target names (any feature for reinforcement), falling back to
// the parse.
//
// The verse is chosen for variety, then for novelty: a tense and voice the
// session has shown least (so the large aorist pools do not dominate), a
// verb it has shown least, the verse the learner met longest ago or never,
// a person and number it has shown least; a seeded draw between equals.
// The session's filter and the learner's acquired scope bound the verses
// (versesIn), and no verse is shown twice.
func (p *planner) reviewVerse(target string, parse bool, slot string) bool {
	if p.allVerses == nil {
		p.allVerses = p.versesIn(nil)
	}
	type cand struct {
		v                     verse
		key, verb, stale, pnN int
	}
	key, verb, pn := map[string]int{}, map[string]int{}, map[string]int{}
	for _, pl := range p.out {
		if f := p.e.B.Form(pl.Item.FormID); f != nil {
			key[f.ParadigmKey()]++
			verb[f.LexemeID]++
			pn[f.Features.Cell()]++
		}
	}
	// While the contextual target is due, the few verses with an editorial
	// reading are kept for its question.
	keep := false
	for _, t := range append(append([]string{}, p.in.Focus...), p.in.Due...) {
		keep = keep || t == TargetContextVoice
	}
	var cs []cand
	for _, v := range p.allVerses {
		ok := onTarget(v, target) && p.free(v.ps) && !(keep && v.ps.Reading != nil)
		for _, t := range p.needAll {
			ok = ok && onTarget(v, t)
		}
		if ok {
			cs = append(cs, cand{v, key[v.f.ParadigmKey()], verb[v.f.LexemeID], p.staleness(v.ps), pn[v.f.Features.Cell()]})
		}
	}
	p.rng.Shuffle(len(cs), func(i, j int) { cs[i], cs[j] = cs[j], cs[i] })
	sort.SliceStable(cs, func(i, j int) bool {
		a, b := cs[i], cs[j]
		switch {
		case a.key != b.key:
			return a.key < b.key
		case a.verb != b.verb:
			return a.verb < b.verb
		case a.stale != b.stale:
			return a.stale > b.stale
		}
		return a.pnN < b.pnN
	})
	variantsOf := func(verse) []string { return nil }
	if !parse {
		switch kind, _, _ := strings.Cut(target, ":"); kind {
		case "tense", "voice", "pn", "gender", "case", "num":
			one := []string{strings.Replace(kind, "num", dimNumber, 1)}
			variantsOf = func(verse) []string { return one }
		case "":
			start := p.rng.Intn(len(verseKinds))
			variantsOf = func(v verse) []string {
				kinds := verseKindsFor(v.f)
				return append(append([]string{}, kinds[start:]...), kinds[:start]...)
			}
		}
	}
	p.needTarget = target
	defer func() { p.needTarget = "" }()
	for _, c := range cs {
		for _, variant := range variantsOf(c.v) {
			if p.try(Request{Kind: KindGrammar, Variant: variant, PassageID: c.v.ps.ID, TokenID: c.v.tokenID()}, slot) {
				return true
			}
		}
		if p.try(Request{Kind: KindNTParse, PassageID: c.v.ps.ID, TokenID: c.v.tokenID()}, slot) {
			return true
		}
	}
	return false
}

// Remedial builds a guided retry for a missed item: a parallel item on the
// first target the learner got wrong, on a different form when one exists.
// usedKeys are the keys already in the session.
//
// lesson is the lesson the session belongs to, nil for a review: a retry is
// drawn from the same grammatical scope as the session it is part of, never
// from everything the learner knows (ADR 0013). filter is the review's
// filter, empty for a lesson: a retry stays inside it like everything else
// the session asks.
func (e *Engine) Remedial(missed *Item, wrong []string, sc Scope, lesson *content.LessonRef, filter Filter, seed int64, usedKeys []string, seen []string) (*Item, bool) {
	p := newPlanner(e, PlanInput{Scope: sc, Lesson: lesson, Filter: filter, Seed: seed, Seen: seen}, seed)
	for _, k := range usedKeys {
		p.used[k] = true
		// The verses already in the session, by canonical reference.
		if ps := e.B.Passage(PassageOfKey(k)); ps != nil {
			for _, ref := range ps.Verses {
				p.verseUsed[ref] = true
			}
		}
	}
	// A missed verse question comes back as another verse, never as a bare
	// form: a lesson read in the New Testament stays in the New Testament.
	// The verse comes from the pool of what was missed (the tense, the
	// voice, the person, the verb), the one met longest ago first; failing
	// that, any other verse.
	if missed.PassageID != "" {
		if ps := e.B.Passage(missed.PassageID); ps != nil {
			for _, ref := range ps.Verses {
				p.verseUsed[ref] = true
			}
		}
		all := p.versesIn(nil)
		for _, t := range append(append([]string{}, wrong...), "") {
			var pool []verse
			for _, v := range all {
				if onTarget(v, t) && p.free(v.ps) {
					pool = append(pool, v)
				}
			}
			p.needTarget = t
			for _, v := range p.ranked(pool, nil) {
				ok := false
				if t == TargetContextVoice {
					ok = p.try(Request{Kind: KindGrammar, Variant: VariantUse, PassageID: v.ps.ID, TokenID: v.tokenID()}, "remedial")
				} else {
					ok = p.tryVerse(v, missed.Kind == KindNTParse, "remedial")
				}
				if ok {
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
