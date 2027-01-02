package exercise

import (
	"errors"
	"fmt"
	"strings"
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
	typedKey := "" // the real form a typed answer was taken for, if any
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
		typedKey = greek.AccentKey(r.Text)
		switch m, _ := greek.Best(r.Text, it.Answer.Texts); m {
		case greek.Exact:
			res.Correct = true
		case greek.AccentOnly:
			// Accents and breathings are forgiven, unless what was typed is
			// another form of the verb that only the place of the accent tells
			// apart (μενεῖ for μένει): then it is that other form.
			if twin := accentTwin(it, r.Text); twin != "" {
				typedKey = twin
				res.Diagnostic = it.Answer.Other[twin] + " Here the accent is the only difference, so it decides which form this is."
				break
			}
			res.Correct, res.AccentOnly = true, true
			res.Diagnostic = "The letters are right. Check the accent and breathing against the correct spelling."
		default:
			res.Diagnostic = it.Answer.Other[typedKey]
		}
	case len(it.Prompt.Fields) > 0:
		best, bestN := map[string]bool{}, -1
		for _, a := range it.Answer.Analyses {
			m, n := map[string]bool{}, 0
			for _, fd := range it.Prompt.Fields {
				name := fd.Name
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
		res.Correct = bestN == len(it.Prompt.Fields)
		// The server, not the page, decides what may be chosen: a voice that
		// is not on offer with the verb and tense chosen is wrong (ADR 0016).
		if !voiceOnOffer(it.Prompt, r.Fields) {
			res.Fields["voice"] = false
			res.Correct = false
		}
	default:
		for _, id := range it.Answer.Options {
			res.Correct = res.Correct || id == r.OptionID
		}
		if !res.Correct {
			res.Diagnostic = it.Answer.Diagnostics[r.OptionID]
		}
	}
	// Evidence, target by target: one mistake is charged to what was wrong,
	// not to every dimension of the form (see Evidence).
	blamed := map[string]bool{}
	if !res.Correct {
		key := r.OptionID
		if it.Prompt.TypedInput {
			key = typedKey
		}
		for _, t := range it.Answer.Blame[key] {
			blamed[t] = true
		}
	}
	placed := placedKinds(it, r)
	for _, ev := range it.Evidence {
		ok, record := res.Correct, true
		switch {
		case ev.Field == "lemma", ev.Field == "tense", ev.Field == "voice", ev.Field == dimGender, ev.Field == dimCase, ev.Field == dimNumber:
			ok = res.Fields[ev.Field]
		case ev.Field == "pn":
			ok = res.Fields["person"] && res.Fields["number"]
		case ev.Field == OnCell:
			ok = true
			for name, right := range res.Fields {
				ok = ok && (right || name == "lemma")
			}
		case ev.Field == OnPositive:
			record = res.Correct
		case ev.Field == OnBlame:
			record = res.Correct || blamed[ev.Target]
		case strings.HasPrefix(ev.Field, onPieces):
			// Kinds the form does not have are ignored; if it has none of
			// them the target stands or falls with the whole item.
			if !res.Correct {
				any, all := false, true
				for _, k := range strings.Split(strings.TrimPrefix(ev.Field, onPieces), ",") {
					if v, present := placed[k]; present {
						any, all = true, all && v
					}
				}
				ok = any && all
			}
		}
		if record {
			res.Outcomes = append(res.Outcomes, Outcome{Target: ev.Target, Correct: ok})
		}
	}
	return res
}

// accentTwin reports whether a typed answer with the right letters is in fact
// another real form of the verb, one that differs from the answer only by
// where its accent falls. It returns that form's key in Answer.Other, or "".
//
// Only the accented syllable is compared (greek.StressKey): a missing
// breathing or an acute for a circumflex is still a slip. An accepted
// spelling always takes precedence: text accented where an accepted spelling
// is accented is never taken for another form, and text with no accent at all
// is the benefit of the doubt.
func accentTwin(it *Item, text string) string {
	stress := greek.StressKey(text)
	for _, a := range it.Answer.Texts {
		if greek.StressKey(a) == stress {
			return ""
		}
	}
	twin := ""
	for k := range it.Answer.Other {
		if greek.StressKey(k) == stress && (twin == "" || k < twin) {
			twin = k
		}
	}
	return twin
}

// placedKinds reports, for a built form, which kinds of piece the learner
// put in place. The pieces in place are the longest run of the response that
// keeps the answer's order; a kind is in place when all its pieces are.
func placedKinds(it *Item, r Response) map[string]bool {
	seq := it.Answer.Sequence
	if len(seq) == 0 || len(it.Answer.SequenceKinds) != len(seq) {
		return nil
	}
	pos := map[string]int{}
	for i, id := range seq {
		pos[id] = i
	}
	// Longest increasing subsequence of answer positions in the response.
	type cell struct{ n, prev int }
	var idx []int
	for _, id := range r.PieceIDs {
		if p, ok := pos[id]; ok {
			idx = append(idx, p)
		}
	}
	best := make([]cell, len(idx))
	end := -1
	for i := range idx {
		best[i] = cell{1, -1}
		for j := 0; j < i; j++ {
			if idx[j] < idx[i] && best[j].n+1 > best[i].n {
				best[i] = cell{best[j].n + 1, j}
			}
		}
		if end < 0 || best[i].n > best[end].n {
			end = i
		}
	}
	inPlace := make([]bool, len(seq))
	for i := end; i >= 0; i = best[i].prev {
		inPlace[idx[i]] = true
	}
	out := map[string]bool{}
	for i, k := range it.Answer.SequenceKinds {
		if _, seen := out[k]; !seen {
			out[k] = true
		}
		out[k] = out[k] && inPlace[i]
	}
	return out
}
