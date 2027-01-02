package main

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"

	"github.com/leo-aa88/koinedidasko/internal/authoring"
	"github.com/leo-aa88/koinedidasko/internal/corpus"
)

// lexiconEntry is content/authoring/lexicon.json: the editorial lexicon
// mapping from a curriculum lexeme to the exact lemma of each corpus.
type lexiconEntry struct {
	ID          string   `json:"id"`
	Lemma       string   `json:"lemma"`
	Section     int      `json:"section"`
	Order       int      `json:"order"`
	NTLemma     string   `json:"ntLemma"`
	LXXLemmas   []string `json:"lxxLemmas"`
	MappingNote string   `json:"mappingNote,omitempty"`
}

func readJSON(path string, v any) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(raw, v)
}

func runFetch(pin bool) error {
	lock, err := corpus.LoadLock(lockPath)
	if err != nil {
		return err
	}
	if err := lock.Fetch(cacheDir, pin, logf); err != nil {
		return err
	}
	if pin {
		if err := lock.Save(lockPath); err != nil {
			return err
		}
	}
	return lock.Verify(cacheDir)
}

func runImport() error {
	lock, err := corpus.LoadLock(lockPath)
	if err != nil {
		return err
	}
	var lexicon []lexiconEntry
	if err := readJSON(lexiconPath, &lexicon); err != nil {
		return err
	}
	queries := make([]corpus.LexemeQuery, 0, len(lexicon))
	for _, e := range lexicon {
		queries = append(queries, corpus.LexemeQuery{ID: e.ID, Lemma: e.Lemma, NTLemma: e.NTLemma, LXXLemmas: e.LXXLemmas})
	}
	// Verses requested by the authored passages (may not exist yet).
	var passages []struct {
		Verses []string `json:"verses"`
	}
	if err := readJSON(authorDir+"/passages.json", &passages); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	seen := map[string]bool{}
	var refs []string
	for _, p := range passages {
		for _, r := range p.Verses {
			if !seen[r] {
				seen[r] = true
				refs = append(refs, r)
			}
		}
	}
	// And by the verses authored for the passage pools.
	poolVerses, err := authoring.PoolVerses(authorDir)
	if err != nil {
		return err
	}
	for _, r := range poolVerses {
		if !seen[r] {
			seen[r] = true
			refs = append(refs, r)
		}
	}
	res, err := corpus.Import(lock, cacheDir, queries, refs, logf)
	if err != nil {
		return err
	}
	if err := corpus.WriteJSON(corpusDir+"/frequency.json", res.Frequencies); err != nil {
		return err
	}
	if err := corpus.WriteJSON(corpusDir+"/lexical-candidates.json", res.Candidates); err != nil {
		return err
	}
	if err := corpus.WriteJSON(corpusDir+"/nt-verses.json", res.Verses); err != nil {
		return err
	}
	if err := corpus.WriteJSON(corpusDir+"/import-audit.json", res.Audit); err != nil {
		return err
	}
	if err := corpus.WriteVerbTokens(corpusDir+"/nt-verb-tokens.tsv", res.VerbTokens); err != nil {
		return err
	}
	if err := corpus.WriteJSON(corpusDir+"/pronouns.json", res.Pronouns); err != nil {
		return err
	}
	if err := corpus.WriteJSON(corpusDir+"/article.json", res.Articles); err != nil {
		return err
	}
	logf("import: %d lexemes, %d verb tokens, %d verses, %d audit flags", len(res.Frequencies), len(res.VerbTokens), len(res.Verses), len(res.Audit.Flags))
	return nil
}
