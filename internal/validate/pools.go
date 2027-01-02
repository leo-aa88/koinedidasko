package validate

import (
	"fmt"
	"math/rand"
	"path/filepath"
	"sort"
	"strings"

	"github.com/leo-aa88/koinedidasko/internal/content"
	"github.com/leo-aa88/koinedidasko/internal/corpus"
	"github.com/leo-aa88/koinedidasko/internal/exercise"
)

var corpusPerson = map[string]int{"first": 1, "second": 2, "third": 3}

// Eligibility is what the pinned text offers the passage pools: for every
// pool (verb, tense, morphological voice) the verses with an attested
// indicative form the course teaches, and the tokens that are no such form.
type Eligibility struct {
	Verses   map[string]map[string][]corpus.Token // pool -> canonical verse -> linked tokens
	Form     map[string]*content.Form             // token id -> studied form
	Unlinked []corpus.Token
	Tokens   int // indicative
	// Participles counts the participle tokens of the course's verbs, and
	// NotTaught those of a verb, tense and voice the course has no
	// participles of (yet); these need no classification.
	Participles, NotTaught int
}

// Eligible recounts, from the token extract, which verses each pool may draw
// on. A verse is eligible for a pool when it has an indicative token or a
// participle of the verb that links to a studied form of that tense and voice
// (Bundle.FormForToken, ParticipleForToken). A participle used as an address
// (vocative) links to the nominative form but is not drawn. The two bracketed passages are left out (Bracketed).
func Eligible(b *content.Bundle, corpusDir string) (*Eligibility, error) {
	toks, err := corpus.ReadVerbTokens(filepath.Join(corpusDir, "nt-verb-tokens.tsv"))
	if err != nil {
		return nil, err
	}
	e := &Eligibility{Verses: map[string]map[string][]corpus.Token{}, Form: map[string]*content.Form{}}
	taught := map[string]bool{} // lemma|tense|voice with participles in the course
	for i := range b.Forms {
		if f := &b.Forms[i]; f.Features.IsParticiple() {
			if lx := b.Lexeme(f.LexemeID); lx != nil {
				taught[lx.Lemma+"|"+f.Features.Tense+"|"+f.Features.Voice] = true
			}
		}
	}
	for _, t := range toks {
		var f *content.Form
		switch t.Mood {
		case content.MoodIndicative:
			e.Tokens++
			f = b.FormForToken(t.Lemma, t.TenseCode(), t.VoiceCode(), corpusPerson[t.Person], t.Number, t.Surface)
		case content.MoodParticiple:
			e.Participles++
			f = b.ParticipleForToken(t.Lemma, t.TenseCode(), t.VoiceCode(), t.Gender, t.Case, t.Number, t.Surface)
			shared := t.VoiceCode() != content.VoiceActive && taught[t.Lemma+"|"+t.TenseCode()+"|"+content.VoiceMP]
			if f == nil && !shared && !taught[t.Lemma+"|"+t.TenseCode()+"|"+t.VoiceCode()] {
				e.NotTaught++
				continue
			}
		default:
			continue
		}
		if f == nil {
			e.Unlinked = append(e.Unlinked, t)
			continue
		}
		e.Form[t.ID] = f
		if Bracketed(t.Ref) || t.Case == "vocative" {
			continue
		}
		k := f.PoolKey()
		if e.Verses[k] == nil {
			e.Verses[k] = map[string][]corpus.Token{}
		}
		e.Verses[k][t.Ref] = append(e.Verses[k][t.Ref], t)
	}
	return e, nil
}

// Bracketed reports whether a verse belongs to one of the two long passages
// the edition prints in double brackets as later additions: John 7:53–8:11
// and the longer ending of Mark, 16:9–20. Their tokens are part of the text
// and of the counts, but no verse of theirs is drawn for a passage pool.
func Bracketed(ref string) bool {
	if corpus.InPericope(ref) {
		return true
	}
	var v int
	if _, err := fmt.Sscanf(ref, "MRK 16:%d", &v); err == nil {
		return v >= 9
	}
	return false
}

// pools checks the passage pools against the pinned text (ADR 0012).
func (v *validator) pools(opt Options) {
	b := v.b
	el, err := Eligible(b, opt.CorpusDir)
	if err != nil {
		v.err("pools", "nt-verb-tokens.tsv", "%v", err)
		return
	}
	v.rep.Stats["pools.tokens.indicative"], v.rep.Stats["pools.tokens.unlinked"] = el.Tokens, len(el.Unlinked)
	v.rep.Stats["pools.tokens.participles"], v.rep.Stats["pools.tokens.participlesNotTaught"] = el.Participles, el.NotTaught

	// Every indicative token that is no studied form is accounted for: a
	// real variant the course does not list, a question about the corpus, or
	// a paradigm deliberately not taught. None falls out unnoticed, and
	// nothing is added to a paradigm on the strength of this list.
	known := map[string]content.UnlinkedToken{}
	for _, u := range b.Pools.Unlinked {
		if u.Class != content.UnlinkedVariant && u.Class != content.UnlinkedCorpus && u.Class != content.UnlinkedExcluded {
			v.err("pools", u.Token, "unlinked token has unknown class %q", u.Class)
		}
		if len(strings.TrimSpace(u.Note)) < 15 {
			v.err("pools", u.Token, "unlinked token %s (%s) needs a note saying what it is", u.Surface, u.Ref)
		}
		if _, dup := known[u.Token]; dup {
			v.err("pools", u.Token, "unlinked token listed twice")
		}
		known[u.Token] = u
	}
	for _, t := range el.Unlinked {
		u, ok := known[t.ID]
		switch {
		case !ok:
			v.err("pools", t.ID, "%s (%s, %s %s %s) is an %s token of %s that is no studied form and is not classified in pools/policy.json", t.Surface, t.Ref, t.Tense, t.Voice, strings.TrimSpace(strings.Join([]string{t.Person, t.Gender, t.Case, t.Number}, " ")), t.Mood, t.Lemma)
		case u.Ref != t.Ref || u.Surface != t.Surface:
			v.err("pools", t.ID, "policy records %s (%s); the corpus has %s (%s)", u.Surface, u.Ref, t.Surface, t.Ref)
		default:
			v.rep.Stats["pools.unlinked."+u.Class]++
		}
		delete(known, t.ID)
	}
	for id, u := range known {
		v.err("pools", id, "%s (%s) is classified as unlinked but links to a studied form, or is not in the corpus", u.Surface, u.Ref)
	}

	// Exclusions: an eligible verse left out of its pool, with the reason.
	excluded := map[string]map[string]bool{}
	for _, x := range b.Pools.Exclusions {
		switch {
		case el.Verses[x.Pool][x.Verse] == nil:
			v.err("pools", x.Pool, "excludes %s, which is not an eligible verse of this pool", x.Verse)
		case len(strings.TrimSpace(x.Reason)) < 15:
			v.err("pools", x.Pool, "excludes %s without a reason", x.Verse)
		default:
			if excluded[x.Pool] == nil {
				excluded[x.Pool] = map[string]bool{}
			}
			excluded[x.Pool][x.Verse] = true
		}
	}

	// What the bundle holds.
	have := map[string]map[string]bool{}
	entries := 0
	for _, k := range b.PoolKeys() {
		have[k] = map[string]bool{}
		for _, ps := range b.Pool(k) {
			entries++
			tok := ps.Token(ps.TargetTokenIDs[0])
			f := b.TargetForm(ps)
			switch linked := el.Form[tok.ID]; {
			case linked == nil:
				v.err("pools", ps.ID, "the highlighted %s is not an attested indicative token or participle of a studied form in the pinned text", tok.Surface)
			case linked != f:
				v.err("pools", ps.ID, "the highlighted %s is recorded as %s; the pinned text makes it %s", tok.Surface, f.ID, linked.ID)
			}
			for _, ref := range ps.Verses {
				if ps.Use == content.UsePool && el.Verses[k][ref] == nil {
					v.err("pools", ps.ID, "%s is not an eligible verse of pool %s (a bracketed passage, or no linked token)", ref, k)
				}
				if have[k][ref] && ps.Use == content.UsePool {
					v.err("pools", ps.ID, "pool %s already has the verse %s", k, ref)
				}
				have[k][ref] = true
				if excluded[k][ref] {
					v.err("pools", ps.ID, "%s is excluded from pool %s and is in it", ref, k)
				}
			}
		}
		if len(have[k]) > content.MaxPool {
			v.err("pools", k, "holds %d distinct verses; a pool holds at most %d", len(have[k]), content.MaxPool)
		}
	}
	v.rep.Stats["pools"], v.rep.Stats["pools.passages"] = len(b.PoolKeys()), entries

	// Completeness, tense by tense. A pool is complete with twenty verses,
	// or with every eligible verse when the text has fewer. It is enforced
	// for the tenses the policy declares complete and reported for the rest.
	complete := map[string]bool{}
	for _, t := range b.Pools.Complete {
		if !content.KnownPoolTense(t) {
			v.err("pools", t, "policy declares an unknown tense complete")
		}
		complete[t] = true
	}
	var keys []string
	for k := range el.Verses {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		tense := strings.Split(k, "|")[1]
		eligible := 0
		var missing []string
		for ref := range el.Verses[k] {
			if excluded[k][ref] {
				continue
			}
			eligible++
			if !have[k][ref] {
				missing = append(missing, ref)
			}
		}
		want := min(eligible, content.MaxPool)
		v.rep.Stats["pools."+tense+".want"] += want
		v.rep.Stats["pools."+tense+".have"] += min(len(have[k]), want)
		v.rep.Stats["pools.eligible"] += eligible
		if !complete[tense] || len(have[k]) >= want {
			continue
		}
		sort.Strings(missing)
		if len(missing) > 4 {
			missing = append(missing[:4], fmt.Sprintf("… %d more", len(missing)-4))
		}
		v.err("pools", k, "has %d of %d verses (%d eligible in the text); missing %s", len(have[k]), want, eligible, strings.Join(missing, ", "))
	}
	for k := range have {
		if len(have[k]) > 0 && el.Verses[k] == nil {
			v.err("pools", k, "has passages but the pinned text has no eligible verse for it")
		}
	}

	// Every pooled verse yields its questions for a learner who has finished
	// the course: a full parse always, and each single feature that can be
	// asked of it, every one a valid item with its feedback.
	// (Skipped in a quick run, like the other generated items.)
	if opt.Quick {
		return
	}
	lessons := b.Lessons()
	lex, con := b.TaughtThrough(lessons[len(lessons)-1].Index)
	view := v.eng.View(exercise.Scope{Lexemes: lex, Concepts: con})
	for _, ps := range b.PooledPassages() {
		tok := ps.TargetTokenIDs[0]
		it, ok := view.Generate(exercise.Request{Kind: exercise.KindNTParse, PassageID: ps.ID, TokenID: tok}, rand.New(rand.NewSource(1)))
		if !ok {
			v.err("pools", ps.ID, "no parse question can be asked of this verse")
			continue
		}
		v.rep.Stats["items.checked"]++
		v.checkItem(it, "pool")
		for _, variant := range []string{"pn", "tense", "voice", "gender", "case", "number"} {
			if it, ok := view.Generate(exercise.Request{Kind: exercise.KindGrammar, Variant: variant, PassageID: ps.ID, TokenID: tok}, rand.New(rand.NewSource(1))); ok {
				v.rep.Stats["items.checked"]++
				v.checkItem(it, "pool")
			}
		}
	}
}
