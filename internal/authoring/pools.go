package authoring

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/leo-aa88/koinedidasko/internal/content"
)

// Passage pools (ADR 0012). Verses for the pools are authored by verse in
// content/authoring/pools/<tense>.json; the passages of passages.json are in
// the pools too, under the ids they have always had.

// PoolPassageID is the stable id of a pool passage: its verse and the place
// of the highlighted word, "nt-rom-1-9-23" for word 23 of Romans 1:9.
func PoolPassageID(target string) (string, error) {
	ref, n, err := splitPos(target)
	if err != nil {
		return "", err
	}
	book, cv, ok := strings.Cut(ref, " ")
	c, v, ok2 := strings.Cut(cv, ":")
	if !ok || !ok2 || BookNames[book] == "" {
		return "", fmt.Errorf("bad verse reference %q", ref)
	}
	return fmt.Sprintf("nt-%s-%s-%s-%d", strings.ToLower(book), c, v, n), nil
}

// BookNames are the English names of the New Testament books by the corpus's
// book code, for the reference shown with a pool passage.
var BookNames = map[string]string{
	"MAT": "Matthew", "MRK": "Mark", "LUK": "Luke", "JHN": "John", "ACT": "Acts", "ROM": "Romans",
	"1CO": "1 Corinthians", "2CO": "2 Corinthians", "GAL": "Galatians", "EPH": "Ephesians", "PHP": "Philippians",
	"COL": "Colossians", "1TH": "1 Thessalonians", "2TH": "2 Thessalonians", "1TI": "1 Timothy", "2TI": "2 Timothy",
	"TIT": "Titus", "PHM": "Philemon", "HEB": "Hebrews", "JAS": "James", "1PE": "1 Peter", "2PE": "2 Peter",
	"1JN": "1 John", "2JN": "2 John", "3JN": "3 John", "JUD": "Jude", "REV": "Revelation",
}

// DisplayReference turns "ROM 1:9" into "Romans 1:9".
func DisplayReference(ref string) string {
	book, cv, _ := strings.Cut(ref, " ")
	return BookNames[book] + " " + cv
}

// poolSpecs reads the pool verses and turns each highlighted word into a
// passage spec. It also reads the policy.
func (b *builder) poolSpecs() []PassageSpec {
	dir := filepath.Join(b.opt.AuthoringDir, "pools")
	b.pools = content.PoolPolicy{Complete: []string{}, Exclusions: []content.PoolExclusion{}, Unlinked: []content.UnlinkedToken{}}
	var policy PoolPolicySpec
	switch err := decodeStrict(filepath.Join(dir, "policy.json"), &policy); {
	case err == nil:
		b.pools.Complete = append(b.pools.Complete, policy.Complete...)
		b.pools.Exclusions = append(b.pools.Exclusions, policy.Exclusions...)
		b.pools.Unlinked = append(b.pools.Unlinked, policy.Unlinked...)
	case !os.IsNotExist(err):
		b.errf("%v", err)
	}
	files, _ := filepath.Glob(filepath.Join(dir, "*.json"))
	sort.Strings(files)
	var out []PassageSpec
	for _, path := range files {
		name := strings.TrimSuffix(filepath.Base(path), ".json")
		if name == "policy" {
			continue
		}
		if content.TenseNames[name] == "" {
			b.errf("pools: %s is not named after a tense", filepath.Base(path))
			continue
		}
		var groups []PoolGroupSpec
		if err := decodeStrict(path, &groups); err != nil {
			b.errf("%v", err)
			continue
		}
		for _, g := range groups {
			if len(g.Targets) == 0 || strings.TrimSpace(g.Translation) == "" || g.Verse == "" {
				b.errf("pools/%s: %s needs a verse, a translation and at least one target", filepath.Base(path), g.Verse)
				continue
			}
			for _, target := range g.Targets {
				id, err := PoolPassageID(target)
				if ref, _, _ := splitPos(target); err != nil || ref != g.Verse {
					b.errf("pools/%s: target %s is not a word of %s", filepath.Base(path), target, g.Verse)
					continue
				}
				out = append(out, PassageSpec{ID: id, Use: content.UsePool, Reference: DisplayReference(g.Verse), Verses: []string{g.Verse},
					From: g.From, To: g.To, Target: target, Translation: g.Translation, Note: g.Note, Glosses: g.Glosses})
			}
		}
	}
	return out
}

// PoolVerses returns the verses named by the pool files of an authoring
// directory, for the import to extract.
func PoolVerses(authoringDir string) ([]string, error) {
	files, _ := filepath.Glob(filepath.Join(authoringDir, "pools", "*.json"))
	sort.Strings(files)
	var out []string
	for _, path := range files {
		if filepath.Base(path) == "policy.json" {
			continue
		}
		var groups []PoolGroupSpec
		if err := decodeStrict(path, &groups); err != nil {
			return nil, err
		}
		for _, g := range groups {
			out = append(out, g.Verse)
		}
	}
	return out, nil
}
