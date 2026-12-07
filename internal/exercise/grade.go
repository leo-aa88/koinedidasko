package exercise

import (
	"errors"
	"fmt"
	"unicode/utf8"

	"github.com/leo-aa88/koinedidasko/internal/greek"
)

// Response is a learner's answer. Which member is used depends on the kind.
type Response struct {
	OptionID string            `json:"optionId,omitempty"`
	PieceIDs []string          `json:"pieceIds,omitempty"`
	Text     string            `json:"text,omitempty"`
	Fields   map[string]string `json:"fields,omitempty"`
}

// Outcome is the evidence one response gives about one knowledge target.
type Outcome struct {
	Target  string `json:"target"`
	Correct bool   `json:"correct"`
}

// Result is the grade of one response.
type Result struct {
	Correct bool `json:"correct"`
	// AccentOnly: a typed answer with the right letters whose accents or
	// breathings differ. Accepted, with corrective feedback.
	AccentOnly bool `json:"accentOnly,omitempty"`
	// Fields reports each parse field separately.
	Fields     map[string]bool `json:"fields,omitempty"`
	Diagnostic string          `json:"diagnostic,omitempty"`
	Outcomes   []Outcome       `json:"outcomes"`
}

// ErrFormat marks a response whose shape does not fit the item (HTTP 422).
var ErrFormat = errors.New("response does not match the question format")

var parseFieldNames = []string{"lemma", "tense", "voice", "person", "number"}

// Validate checks that the response has exactly the shape the item allows:
// only ids that were offered, no extra members, bounded text.
func Validate(it *Item, r Response) error {
	bad := func(msg string) error { return fmt.Errorf("%w: %s", ErrFormat, msg) }
	switch {
	case len(it.Answer.Sequence) > 0:
		if r.OptionID != "" || r.Text != "" || len(r.Fields) > 0 {
			return bad("only pieceIds is allowed")
		}
		if len(r.PieceIDs) == 0 || len(r.PieceIDs) > len(it.Prompt.Pieces) {
			return bad("choose between 1 and all of the pieces")
		}
		offered, seen := map[string]bool{}, map[string]bool{}
		for _, p := range it.Prompt.Pieces {
			offered[p.ID] = true
		}
		for _, id := range r.PieceIDs {
			if !offered[id] || seen[id] {
				return bad("unknown or repeated piece")
			}
			seen[id] = true
		}
	case it.Prompt.TypedInput:
		if r.OptionID != "" || len(r.PieceIDs) > 0 || len(r.Fields) > 0 {
			return bad("only text is allowed")
		}
		if n := utf8.RuneCountInString(r.Text); n == 0 || n > it.Prompt.MaxLength || !utf8.ValidString(r.Text) {
			return bad("text is empty, invalid or too long")
		}
	case len(it.Prompt.Fields) > 0:
		if r.OptionID != "" || r.Text != "" || len(r.PieceIDs) > 0 {
			return bad("only fields is allowed")
		}
		if len(r.Fields) != len(it.Prompt.Fields) {
			return bad("every field must be answered")
		}
		for _, f := range it.Prompt.Fields {
			ok := false
			for _, o := range f.Options {
				ok = ok || o.ID == r.Fields[f.Name]
			}
			if !ok {
				return bad("unknown option for " + f.Name)
			}
		}
	default:
		if r.Text != "" || len(r.PieceIDs) > 0 || len(r.Fields) > 0 {
			return bad("only optionId is allowed")
		}
		ok := false
		for _, o := range it.Prompt.Options {
			ok = ok || o.ID == r.OptionID
		}
		if !ok {
			return bad("unknown option")
		}
	}
	return nil
}

// Grade grades a validated response against the server-side snapshot.
func Grade(it *Item, r Response) Result {
	var res Result
	switch {
	case len(it.Answer.Sequence) > 0:
		res.Correct = len(r.PieceIDs) == len(it.Answer.Sequence)
		for i, id := range r.PieceIDs {
			if i >= len(it.Answer.Sequence) || id != it.Answer.Sequence[i] {
				res.Correct = false
				if res.Diagnostic == "" {
					res.Diagnostic = it.Answer.Diagnostics[id]
				}
			}
		}
		if !res.Correct && res.Diagnostic == "" {
			res.Diagnostic = "The pieces are right but not in the right order or number."
		}
	case it.Prompt.TypedInput:
		switch m, _ := greek.Best(r.Text, it.Answer.Texts); m {
		case greek.Exact:
			res.Correct = true
		case greek.AccentOnly:
			res.Correct, res.AccentOnly = true, true
			res.Diagnostic = "The letters are right. Check the accent and breathing against the correct spelling."
		default:
			res.Diagnostic = it.Answer.Other[greek.AccentKey(r.Text)]
		}
	case len(it.Prompt.Fields) > 0:
		best, bestN := map[string]bool{}, -1
		for _, a := range it.Answer.Analyses {
			m, n := map[string]bool{}, 0
			for _, name := range parseFieldNames {
				m[name] = r.Fields[name] == a[name]
				if m[name] {
					n++
				}
			}
			if n > bestN {
				best, bestN = m, n
			}
		}
		res.Fields = best
		res.Correct = bestN == len(parseFieldNames)
	default:
		for _, id := range it.Answer.Options {
			res.Correct = res.Correct || id == r.OptionID
		}
		if !res.Correct {
			res.Diagnostic = it.Answer.Diagnostics[r.OptionID]
		}
	}
	for _, ev := range it.Evidence {
		ok := res.Correct
		switch ev.Field {
		case "lemma", "tense", "voice":
			ok = res.Fields[ev.Field]
		case "pn":
			ok = res.Fields["person"] && res.Fields["number"]
		}
		res.Outcomes = append(res.Outcomes, Outcome{Target: ev.Target, Correct: ok})
	}
	return res
}
