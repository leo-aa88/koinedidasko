package corpus

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/leo-aa88/koinedidasko/internal/greek"
)

// Source ids used by the lock file and by every count in the bundle.
const (
	SourceNT  = "macula-greek-sblgnt"
	SourceLXX = "lxx-morph-rahlfs1935"
)

// LexemeQuery is the editorial lexicon mapping for one curriculum lemma: the
// exact lemma string each corpus uses for it. No prefix or root-family
// merging ever happens; a different spelling is counted only when listed.
type LexemeQuery struct {
	ID        string
	Lemma     string
	NTLemma   string
	LXXLemmas []string
}

// Frequency is the verified lemma-token count of one lexeme in both corpora.
type Frequency struct {
	LexemeID string  `json:"lexemeId"`
	Lemma    string  `json:"lemma"`
	NT       NTFreq  `json:"nt"`
	LXX      LXXFreq `json:"lxx"`
}

// NTFreq counts every token of the lemma, all moods and inflections.
type NTFreq struct {
	SourceID string         `json:"sourceId"`
	Lemma    string         `json:"lemma"`
	Count    int            `json:"count"`
	ByMood   map[string]int `json:"byMood"`
	// IndependentCount recounts through Strong's-number grouping: every token
	// carrying one of the numbers seen under this lemma, minus tokens the
	// corpus files under another lemma. It must equal Count.
	IndependentCount int            `json:"independentCount"`
	StrongNumbers    map[string]int `json:"strongNumbers"`
	Complete         bool           `json:"complete"`
}

// LXXFreq counts verb and participle tokens of the lemma in the counted
// books only. Excluded parallel recensions are reported, never added.
type LXXFreq struct {
	SourceID         string         `json:"sourceId"`
	Lemmas           []string       `json:"lemmas"`
	Count            int            `json:"count"`
	ByPos            map[string]int `json:"byPos"`
	ByConfidence     map[string]int `json:"byConfidence"`
	OtherPos         map[string]int `json:"otherPos,omitempty"`
	ExcludedVariants int            `json:"excludedVariantTokens"`
	BooksCounted     int            `json:"booksCounted"`
	BooksWithLemma   int            `json:"booksWithLemma"`
	IndependentCount int            `json:"independentCount"`
	Complete         bool           `json:"complete"`
}

// Attestation is one distinct attested spelling of an indicative cell.
type Attestation struct {
	Surface string   `json:"surface"`
	Count   int      `json:"count"`
	Refs    []string `json:"refs"`
	TokenID string   `json:"tokenId"`
}

// Candidate is the lexical candidate report of one lexeme (TDD §5.2 step 3).
type Candidate struct {
	LexemeID string `json:"lexemeId"`
	Lemma    string `json:"lemma"`
	// Headword lists every token spelled like the dictionary form (case and
	// contextual grave/acute folded) with its analysis. An empty list is a
	// recorded negative query over the complete corpus.
	Headword []HeadwordHit `json:"headword"`
	// Indicative maps "tense.voice.pn" (contextual voice) to the attested
	// spellings of that cell.
	Indicative map[string][]Attestation `json:"indicative"`
	// Participle maps "tense.voice.gender.case.number" ("pres.act.m.nom.sg",
	// contextual voice, vocatives under "voc") to the attested spellings.
	Participle map[string][]Attestation `json:"participle"`
}

// HeadwordHit is one exact dictionary-form occurrence.
type HeadwordHit struct {
	TokenID  string `json:"tokenId"`
	Ref      string `json:"ref"`
	Surface  string `json:"surface"`
	Analysis string `json:"analysis"`
}

// Verse is an extracted NT verse with a checksum of its exact token text.
type Verse struct {
	Ref    string  `json:"ref"`
	Tokens []Token `json:"tokens"`
	SHA256 string  `json:"sha256"`
}

// Audit is the machine-readable import report.
type Audit struct {
	MappingVersion int                 `json:"mappingVersion"`
	NT             NTAudit             `json:"nt"`
	LXX            LXXAudit            `json:"lxx"`
	Neighbors      map[string][]string `json:"lemmaNeighbors"`
	Flags          []string            `json:"flags"`
}

// NTAudit summarises the NT snapshot actually read.
type NTAudit struct {
	SourceID       string         `json:"sourceId"`
	Revision       string         `json:"revision"`
	Tokens         int            `json:"tokens"`
	Verses         int            `json:"verses"`
	Books          int            `json:"books"`
	VerbTokens     int            `json:"verbTokens"`
	Indicative     int            `json:"indicativeTokens"`
	ByTense        map[string]int `json:"indicativeByTense"`
	Participles    int            `json:"participleTokens"`
	PtcpByTense    map[string]int `json:"participleByTense"`
	NonNFCTokens   int            `json:"nonNfcTokensNormalized"`
	NonNFCVerses   []string       `json:"nonNfcVerses"`
	PericopeTokens int            `json:"pericopeAdulteraeTokens"`
}

// LXXAudit summarises the LXX snapshot and book policy actually applied.
type LXXAudit struct {
	SourceID      string         `json:"sourceId"`
	Revision      string         `json:"revision"`
	Counted       []LXXBookAudit `json:"countedBooks"`
	Excluded      []LXXBookAudit `json:"excludedBooks"`
	CountedTokens int            `json:"countedTokens"`
	ByConfidence  map[string]int `json:"countedTokensByConfidence"`
}

// LXXBookAudit is one book file of the policy.
type LXXBookAudit struct {
	Book   string `json:"book"`
	Verses int    `json:"verses"`
	Tokens int    `json:"tokens"`
	Reason string `json:"reason,omitempty"`
}

// Result is everything the import derives.
type Result struct {
	Frequencies []Frequency
	Candidates  []Candidate
	Verses      []Verse
	VerbTokens  []Token
	Pronouns    []Pronoun
	Articles    []Article
	Audit       Audit
}

// Import verifies the cache and derives counts, candidates, verb tokens and
// the requested verses. verseRefs are the NT verses the authored passages use.
func Import(lock *Lock, cacheDir string, lexemes []LexemeQuery, verseRefs []string, logf func(string, ...any)) (*Result, error) {
	if err := lock.Verify(cacheDir); err != nil {
		return nil, err
	}
	ntSrc, err := lock.Source(SourceNT)
	if err != nil {
		return nil, err
	}
	lxxSrc, err := lock.Source(SourceLXX)
	if err != nil {
		return nil, err
	}
	res := &Result{Audit: Audit{MappingVersion: lock.MappingVersion, Neighbors: map[string][]string{}}}

	// ---- New Testament ----
	var ntFile File
	for _, f := range ntSrc.Files {
		if f.Role == "counted" {
			ntFile = f
		}
	}
	nt, err := ParseNT(CachePath(cacheDir, ntSrc, ntFile))
	if err != nil {
		return nil, err
	}
	logf("NT: %d tokens", len(nt.Tokens))
	res.Pronouns, res.Articles = nt.Pronouns(), nt.Articles()
	na := NTAudit{SourceID: SourceNT, Revision: ntSrc.Revision, Tokens: len(nt.Tokens), Verses: len(nt.ByVerse),
		ByTense: map[string]int{}, PtcpByTense: map[string]int{}, NonNFCTokens: nt.NonNFC, NonNFCVerses: nt.NonNFCRefs}
	books := map[string]bool{}
	lemmaTokens := map[string][]int{}
	strongLemma := map[string]map[string]int{} // strong -> lemma -> count (verbs)
	for i, t := range nt.Tokens {
		books[strings.Fields(t.Ref)[0]] = true
		if inPericope(t.Ref) {
			na.PericopeTokens++
		}
		if t.Class != "verb" {
			continue
		}
		na.VerbTokens++
		if t.Mood == "indicative" {
			na.Indicative++
			na.ByTense[t.Tense]++
		}
		if t.Mood == "participle" {
			if t.NominalCell() == "" || t.Person != "" || t.TenseCode() == "" || t.VoiceCode() == "" {
				return nil, fmt.Errorf("%s %s: a participle tagged tense %q, voice %q, gender %q, case %q, number %q, person %q", t.Ref, t.Surface, t.Tense, t.Voice, t.Gender, t.Case, t.Number, t.Person)
			}
			na.Participles++
			na.PtcpByTense[t.Tense]++
		}
		lemmaTokens[t.Lemma] = append(lemmaTokens[t.Lemma], i)
		if strongLemma[t.Strong] == nil {
			strongLemma[t.Strong] = map[string]int{}
		}
		strongLemma[t.Strong][t.Lemma]++
	}
	na.Books = len(books)
	res.Audit.NT = na
	allNTLemmas := map[string]int{}
	for _, t := range nt.Tokens {
		allNTLemmas[t.Lemma]++
	}

	// ---- Septuagint ----
	la := LXXAudit{SourceID: SourceLXX, Revision: lxxSrc.Revision, ByConfidence: map[string]int{}}
	var counted, excluded []*LXXBook
	for _, f := range lxxSrc.Files {
		if f.Role != "counted" && f.Role != "excluded-variant" {
			continue
		}
		b, err := ParseLXXBook(CachePath(cacheDir, lxxSrc, f), f)
		if err != nil {
			return nil, err
		}
		ba := LXXBookAudit{Book: f.Book, Verses: b.Verses, Tokens: b.Tokens, Reason: f.Reason}
		if f.Role == "counted" {
			counted = append(counted, b)
			la.Counted = append(la.Counted, ba)
			la.CountedTokens += b.Tokens
			for _, byPos := range b.Counts {
				for _, byConf := range byPos {
					for c, n := range byConf {
						la.ByConfidence[c] += n
					}
				}
			}
		} else {
			excluded = append(excluded, b)
			la.Excluded = append(la.Excluded, ba)
		}
	}
	logf("LXX: %d counted books, %d tokens; %d excluded files", len(counted), la.CountedTokens, len(excluded))
	res.Audit.LXX = la
	allLXXLemmas := map[string]int{}
	for _, b := range counted {
		for l, byPos := range b.Counts {
			for _, byConf := range byPos {
				for _, n := range byConf {
					allLXXLemmas[l] += n
				}
			}
		}
	}

	// ---- per lexeme ----
	wantVerse := map[string]bool{}
	for _, r := range verseRefs {
		wantVerse[r] = true
	}
	for _, lx := range lexemes {
		fr := Frequency{LexemeID: lx.ID, Lemma: lx.Lemma}
		idx, ok := lemmaTokens[lx.NTLemma]
		if !ok {
			return nil, fmt.Errorf("lexeme %s: NT lemma %q has no verb tokens in %s; a missing count is an error, not zero", lx.ID, lx.NTLemma, SourceNT)
		}
		fr.NT = NTFreq{SourceID: SourceNT, Lemma: lx.NTLemma, Count: len(idx), ByMood: map[string]int{}, StrongNumbers: map[string]int{}, Complete: true}
		cand := Candidate{LexemeID: lx.ID, Lemma: lx.Lemma, Headword: []HeadwordHit{}, Indicative: map[string][]Attestation{}, Participle: map[string][]Attestation{}}
		headKey := greek.AccentKey(lx.Lemma)
		att, ptcp := map[string]map[string]*Attestation{}, map[string]map[string]*Attestation{}
		for _, i := range idx {
			t := nt.Tokens[i]
			fr.NT.ByMood[t.Mood]++
			fr.NT.StrongNumbers[t.Strong]++
			res.VerbTokens = append(res.VerbTokens, t)
			if greek.AccentKey(t.Surface) == headKey {
				cand.Headword = append(cand.Headword, HeadwordHit{TokenID: t.ID, Ref: t.Ref, Surface: t.Surface,
					Analysis: strings.TrimSpace(strings.Join([]string{t.Tense, t.Voice, t.Mood, t.Person, t.Number}, " "))})
			}
			into, key := att, t.TenseCode()+"."+t.VoiceCode()+"."+t.PersonNumber()
			switch t.Mood {
			case "indicative":
			case "participle":
				into, key = ptcp, t.TenseCode()+"."+t.VoiceCode()+"."+t.NominalCell()
			default:
				continue
			}
			if into[key] == nil {
				into[key] = map[string]*Attestation{}
			}
			sk := greek.AccentKey(t.Surface)
			a := into[key][sk]
			if a == nil {
				a = &Attestation{Surface: strings.ToLower(greek.NFC(t.Surface)), TokenID: t.ID}
				a.Surface = greek.AccentKey(t.Surface)
				into[key][sk] = a
			}
			a.Count++
			if len(a.Refs) < 3 {
				a.Refs = append(a.Refs, t.Ref)
			}
		}
		collect := func(from map[string]map[string]*Attestation, to map[string][]Attestation) {
			for key, m := range from {
				for _, a := range m {
					to[key] = append(to[key], *a)
				}
				sort.Slice(to[key], func(i, j int) bool {
					x, y := to[key][i], to[key][j]
					if x.Count != y.Count {
						return x.Count > y.Count
					}
					return x.Surface < y.Surface
				})
			}
		}
		collect(att, cand.Indicative)
		collect(ptcp, cand.Participle)
		// Independent recount through Strong's grouping.
		for s := range fr.NT.StrongNumbers {
			for lemma, n := range strongLemma[s] {
				if lemma == lx.NTLemma {
					fr.NT.IndependentCount += n
				} else {
					res.Audit.Flags = append(res.Audit.Flags, fmt.Sprintf("NT %s: Strong's %s is shared with lemma %s (%d tokens, not counted)", lx.Lemma, s, lemma, n))
				}
			}
		}
		if fr.NT.IndependentCount != fr.NT.Count {
			return nil, fmt.Errorf("lexeme %s: NT recount %d != count %d", lx.ID, fr.NT.IndependentCount, fr.NT.Count)
		}

		lf := LXXFreq{SourceID: SourceLXX, Lemmas: lx.LXXLemmas, ByPos: map[string]int{}, ByConfidence: map[string]int{}, BooksCounted: len(counted), Complete: true}
		want := map[string]bool{}
		for _, l := range lx.LXXLemmas {
			want[greek.NFC(l)] = true
		}
		tally := func(b *LXXBook) (n int) {
			for l := range want {
				for pos, byConf := range b.Counts[l] {
					for conf, c := range byConf {
						if pos != "verb" && pos != "participle" {
							if b.File.Role == "counted" {
								if lf.OtherPos == nil {
									lf.OtherPos = map[string]int{}
								}
								lf.OtherPos[pos] += c
							}
							continue
						}
						n += c
						if b.File.Role == "counted" {
							lf.ByPos[pos] += c
							lf.ByConfidence[conf] += c
						}
					}
				}
			}
			return n
		}
		for _, b := range counted {
			if n := tally(b); n > 0 {
				lf.Count += n
				lf.BooksWithLemma++
			}
		}
		for _, b := range excluded {
			lf.ExcludedVariants += tally(b)
		}
		for _, n := range lf.ByPos {
			lf.IndependentCount += n
		}
		if lf.IndependentCount != lf.Count {
			return nil, fmt.Errorf("lexeme %s: LXX recount %d != count %d", lx.ID, lf.IndependentCount, lf.Count)
		}
		if lf.Count == 0 {
			res.Audit.Flags = append(res.Audit.Flags, fmt.Sprintf("LXX %s: zero tokens under %v after a complete query of %d books; check the lemma crosswalk", lx.Lemma, lx.LXXLemmas, len(counted)))
		}
		if n := lf.ByConfidence["low"]; n > 0 {
			res.Audit.Flags = append(res.Audit.Flags, fmt.Sprintf("LXX %s: %d of %d tokens carry low tagging confidence", lx.Lemma, n, lf.Count))
		}
		for pos, n := range lf.OtherPos {
			res.Audit.Flags = append(res.Audit.Flags, fmt.Sprintf("LXX %s: %d tokens tagged pos=%q are not counted", lx.Lemma, n, pos))
		}
		fr.LXX = lf
		res.Frequencies = append(res.Frequencies, fr)
		res.Candidates = append(res.Candidates, cand)

		// Neighbor lemmas: same letters, different diacritics/subscript, which
		// an editor must consciously keep apart or map.
		nk := neighborKey(lx.Lemma)
		var nb []string
		for l, n := range allNTLemmas {
			if l != lx.NTLemma && neighborKey(l) == nk {
				nb = append(nb, fmt.Sprintf("NT %s (%d)", l, n))
			}
		}
		for l, n := range allLXXLemmas {
			if !want[l] && neighborKey(l) == nk {
				nb = append(nb, fmt.Sprintf("LXX %s (%d)", l, n))
			}
		}
		if len(nb) > 0 {
			sort.Strings(nb)
			res.Audit.Neighbors[lx.Lemma] = nb
		}
	}

	// ---- verses ----
	sort.Strings(verseRefs)
	for _, r := range verseRefs {
		toks := nt.Verse(r)
		if len(toks) == 0 {
			return nil, fmt.Errorf("passage verse %q does not exist in %s", r, SourceNT)
		}
		for i := range toks {
			toks[i] = toks[i].extracted()
		}
		res.Verses = append(res.Verses, Verse{Ref: r, Tokens: toks, SHA256: VerseSHA(toks)})
	}
	sort.Strings(res.Audit.Flags)
	return res, nil
}

// VerseSHA hashes the exact ordered token text of a verse, so a passage can
// be proven unchanged against the corpus later.
func VerseSHA(toks []Token) string {
	h := sha256.New()
	for _, t := range toks {
		fmt.Fprintf(h, "%s\x1f%s\x1f%s\x1e", t.ID, t.Surface, t.After)
	}
	return hex.EncodeToString(h.Sum(nil))
}

// neighborKey folds accents, breathings AND iota subscript, to surface
// spelling variants such as ἀποθνῄσκω / ἀποθνήσκω for editorial review.
func neighborKey(s string) string {
	return strings.ReplaceAll(greek.NFC(strings.Map(func(r rune) rune {
		if r == 'ͅ' {
			return -1
		}
		return r
	}, greek.NFD(greek.LetterKey(s)))), "γιγν", "γιν")
}

// InPericope reports whether a verse belongs to John 7:53–8:11, which the
// edition prints in double brackets. Its tokens are counted separately by
// the import and its verses are never drawn for a passage pool.
func InPericope(ref string) bool { return inPericope(ref) }

func inPericope(ref string) bool {
	if !strings.HasPrefix(ref, "JHN ") {
		return false
	}
	var c, v int
	if _, err := fmt.Sscanf(strings.TrimPrefix(ref, "JHN "), "%d:%d", &c, &v); err != nil {
		return false
	}
	return (c == 7 && v == 53) || (c == 8 && v <= 11)
}

// WriteVerbTokens writes the per-lexeme token extract as TSV.
func WriteVerbTokens(path string, toks []Token) error {
	var b strings.Builder
	b.WriteString("id\tref\tpos\tsurface\tlemma\ttense\tvoice\tmood\tperson\tnumber\tgender\tcase\n")
	for _, t := range toks {
		t = t.extracted()
		fmt.Fprintf(&b, "%s\t%s\t%d\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\n", t.ID, t.Ref, t.Pos, t.Surface, t.Lemma, t.Tense, t.Voice, t.Mood, t.Person, t.Number, t.Gender, t.Case)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(b.String()), 0o644)
}

// ReadVerbTokens reads the per-lexeme token extract written by
// WriteVerbTokens: every token of the course's verbs in the pinned text.
func ReadVerbTokens(path string) ([]Token, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	lines := strings.Split(strings.TrimRight(string(raw), "\n"), "\n")
	if len(lines) == 0 || lines[0] != "id\tref\tpos\tsurface\tlemma\ttense\tvoice\tmood\tperson\tnumber\tgender\tcase" {
		return nil, fmt.Errorf("%s: unexpected header", path)
	}
	out := make([]Token, 0, len(lines)-1)
	for i, line := range lines[1:] {
		f := strings.Split(line, "\t")
		if len(f) != 12 {
			return nil, fmt.Errorf("%s: line %d has %d fields", path, i+2, len(f))
		}
		pos, err := strconv.Atoi(f[2])
		if err != nil {
			return nil, fmt.Errorf("%s: line %d: %v", path, i+2, err)
		}
		out = append(out, Token{ID: f[0], Ref: f[1], Pos: pos, Surface: f[3], Lemma: f[4], Class: "verb", Tense: f[5], Voice: f[6], Mood: f[7], Person: f[8], Number: f[9], Gender: f[10], Case: f[11]})
	}
	return out, nil
}
