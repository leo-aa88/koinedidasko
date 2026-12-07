package corpus

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/leo-aa88/koinedidasko/internal/greek"
)

// LXXWord is the subset of an lxx-morph token that the import reads.
type LXXWord struct {
	Surface    string `json:"surface"`
	Lemma      string `json:"lemma"`
	Parsing    string `json:"parsing"`
	Pos        string `json:"pos"`
	Confidence string `json:"confidence"`
}

type lxxVerse struct {
	Ref   string    `json:"ref"`
	Words []LXXWord `json:"words"`
}

// LXXBook is one counted or excluded book file.
type LXXBook struct {
	File   File
	Verses int
	Tokens int
	// Lemma -> pos -> confidence -> count
	Counts map[string]map[string]map[string]int
}

// ParseLXXBook streams one lxx-morph <book>.json file.
func ParseLXXBook(path string, f File) (*LXXBook, error) {
	fh, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer fh.Close()
	dec := json.NewDecoder(fh)
	if tok, err := dec.Token(); err != nil || tok != json.Delim('[') {
		return nil, fmt.Errorf("%s: expected a JSON array of verses", path)
	}
	b := &LXXBook{File: f, Counts: map[string]map[string]map[string]int{}}
	for dec.More() {
		var v lxxVerse
		if err := dec.Decode(&v); err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		if v.Ref == "" {
			return nil, fmt.Errorf("%s: verse without ref", path)
		}
		b.Verses++
		for _, w := range v.Words {
			b.Tokens++
			lemma := greek.NFC(w.Lemma)
			byPos := b.Counts[lemma]
			if byPos == nil {
				byPos = map[string]map[string]int{}
				b.Counts[lemma] = byPos
			}
			if byPos[w.Pos] == nil {
				byPos[w.Pos] = map[string]int{}
			}
			byPos[w.Pos][w.Confidence]++
		}
	}
	return b, nil
}
