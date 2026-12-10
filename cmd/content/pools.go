package main

import (
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/leo-aa88/koinedidasko/internal/content"
	"github.com/leo-aa88/koinedidasko/internal/corpus"
	"github.com/leo-aa88/koinedidasko/internal/validate"
)

// poolTarget is one word to highlight for a pool.
type poolTarget struct {
	At      string `json:"at"`
	Surface string `json:"surface"`
	Form    string `json:"form"`
	Pool    string `json:"pool"`
}

// poolSheet is one verse of the worksheet `content pools` writes: the verse
// as the pinned text prints it, word by word with positions, and the words
// to highlight. An editor adds the translation (and excerpt bounds for a
// long verse) and moves the entry to content/authoring/pools/<tense>.json.
type poolSheet struct {
	Verse    string       `json:"verse"`
	Words    int          `json:"words"`
	Text     string       `json:"text"`
	Targets  []poolTarget `json:"targets"`
	Existing []string     `json:"existing,omitempty"`
}

// runPools proposes the verses that fill the pools of one tense: for every
// pool (verb, tense, morphological voice) the passages it already has, then
// eligible verses of the pinned text up to twenty, chosen for variety of
// person and number, of spelling and of book, and preferring a verse that
// already serves another pool. The proposal is a function of the bundle, the
// policy and the corpus alone: the same inputs give the same worksheet.
// Nothing is written to the content; translations are authored by an editor.
func runPools(tense, out string) error {
	if content.TenseNames[tense] == "" {
		return fmt.Errorf("unknown tense %q", tense)
	}
	b, err := content.Load(os.DirFS(bundleDir))
	if err != nil {
		return err
	}
	el, err := validate.Eligible(b, corpusDir)
	if err != nil {
		return err
	}
	lock, err := corpus.LoadLock(lockPath)
	if err != nil {
		return err
	}
	src, err := lock.Source(corpus.SourceNT)
	if err != nil {
		return err
	}
	var file corpus.File
	for _, f := range src.Files {
		if f.Role == "counted" {
			file = f
		}
	}
	nt, err := corpus.ParseNT(corpus.CachePath(cacheDir, src, file))
	if err != nil {
		return err
	}
	excluded := map[string]bool{}
	for _, x := range b.Pools.Exclusions {
		excluded[x.Pool+"\x00"+x.Verse] = true
	}
	// What the bundle has: by pool the verses, by verse the passages.
	have := map[string]map[string]bool{}
	onVerse := map[string][]string{}
	for _, k := range b.PoolKeys() {
		have[k] = map[string]bool{}
		for _, ps := range b.Pool(k) {
			for _, ref := range ps.Verses {
				have[k][ref] = true
			}
		}
	}
	for _, ps := range b.PooledPassages() {
		for _, ref := range ps.Verses {
			onVerse[ref] = append(onVerse[ref], ps.ID)
		}
	}
	var keys []string
	for k := range el.Verses {
		if strings.Split(k, "|")[1] == tense {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	pnOf := func(t corpus.Token) string { return t.PersonNumber() }
	picked := map[string][]poolTarget{} // verse -> new targets
	reuse := map[string]int{}           // verse -> pools it serves in this proposal
	want, got := 0, 0
	for _, k := range keys {
		var refs []string
		for ref := range el.Verses[k] {
			if !excluded[k+"\x00"+ref] {
				refs = append(refs, ref)
			}
		}
		sort.Strings(refs)
		quota := min(len(refs), content.MaxPool)
		want += quota
		pn, spell, book := map[string]int{}, map[string]int{}, map[string]int{}
		count := func(ref string) {
			t := el.Verses[k][ref][0]
			pn[pnOf(t)]++
			spell[t.Surface]++
			book[strings.Fields(ref)[0]]++
		}
		n := 0
		for _, ref := range refs {
			if have[k][ref] {
				count(ref)
				n++
			}
		}
		got += min(n, quota)
		left := map[string]bool{}
		for _, ref := range refs {
			if !have[k][ref] {
				left[ref] = true
			}
		}
		for n < quota && len(left) > 0 {
			best := ""
			var bestScore [6]int
			for ref := range left {
				t := el.Verses[k][ref][0]
				known := 1
				if reuse[ref] > 0 || len(onVerse[ref]) > 0 {
					known = 0
				}
				// εἰμί with a participle may be a periphrastic construction,
				// which the course leaves to a later module: such a verse is
				// taken only when the pool has nothing else.
				participle := 0
				if strings.HasPrefix(k, "eimi|") {
					for _, w := range nt.Verse(ref) {
						if w.Mood == "participle" {
							participle = 1
						}
					}
				}
				s := [6]int{participle, pn[pnOf(t)], spell[t.Surface], known, book[strings.Fields(ref)[0]], len(nt.Verse(ref))}
				if best == "" || less(s, bestScore) || (s == bestScore && ref < best) {
					best, bestScore = ref, s
				}
			}
			delete(left, best)
			count(best)
			reuse[best]++
			t := el.Verses[k][best][0]
			picked[best] = append(picked[best], poolTarget{At: fmt.Sprintf("%s!%d", t.Ref, t.Pos), Surface: t.Surface, Form: el.Form[t.ID].ID, Pool: k})
			n++
		}
	}
	var sheets []poolSheet
	for ref, targets := range picked {
		toks := nt.Verse(ref)
		var words []string
		for _, t := range toks {
			words = append(words, fmt.Sprintf("%d:%s%s", t.Pos, t.Surface, strings.TrimSpace(t.After)))
		}
		sort.Slice(targets, func(i, j int) bool { return targets[i].At < targets[j].At })
		sheets = append(sheets, poolSheet{Verse: ref, Words: len(toks), Text: strings.Join(words, " "), Targets: targets, Existing: onVerse[ref]})
	}
	order := map[string]string{}
	for _, s := range sheets {
		order[s.Verse] = nt.Verse(s.Verse)[0].ID
	}
	sort.Slice(sheets, func(i, j int) bool { return order[sheets[i].Verse] < order[sheets[j].Verse] })
	newTargets := 0
	for _, s := range sheets {
		newTargets += len(s.Targets)
	}
	logf("%s: %d pools; %d of %d pool places are filled; proposing %d more on %d verses", content.TenseNames[tense], len(keys), got, want, newTargets, len(sheets))
	if out == "" {
		return nil
	}
	return corpus.WriteJSON(out, sheets)
}

func less(a, b [6]int) bool {
	for i := range a {
		if a[i] != b[i] {
			return a[i] < b[i]
		}
	}
	return false
}
