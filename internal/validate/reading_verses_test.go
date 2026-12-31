package validate

import (
	"strings"
	"testing"

	"github.com/leo-aa88/koinedidasko/internal/content"
	"github.com/leo-aa88/koinedidasko/internal/exercise"
)

func TestReadingVerseIdentity(t *testing.T) {
	for _, tt := range []struct {
		name     string
		passages []content.Passage
		want     []string // canonical references reported, in order
	}{
		{"full and excerpt", []content.Passage{
			{Reference: "Luke 16:2", Verses: []string{"LUK 16:2"}},
			{Reference: "Luke 16:2 (excerpt)", Verses: []string{"LUK 16:2"}},
		}, []string{"LUK 16:2"}},
		{"partial overlap and new verses after it", []content.Passage{
			{Reference: "first range", Verses: []string{"LUK 16:1", "LUK 16:2"}},
			{Reference: "second range", Verses: []string{"LUK 16:2", "LUK 16:3"}},
			{Reference: "single verse", Verses: []string{"LUK 16:3"}},
		}, []string{"LUK 16:2", "LUK 16:3"}},
		{"disjoint with identical display labels", []content.Passage{
			{Reference: "same label", Verses: []string{"LUK 16:1"}},
			{Reference: "same label", Verses: []string{"LUK 16:2"}},
		}, nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			v := &validator{rep: &Report{}}
			seen := map[string]bool{}
			it := &exercise.Item{Prompt: exercise.Prompt{Passage: &exercise.PromptPassage{}}}
			for i := range tt.passages {
				v.checkReadingVerse("lesson", it, &tt.passages[i], seen)
			}
			if len(v.rep.Errors) != len(tt.want) {
				t.Fatalf("want %d repeated verses; got %v", len(tt.want), v.rep.Errors)
			}
			for i, p := range v.rep.Errors {
				if p.Code != "plan" || p.Subject != "lesson" || !strings.Contains(p.Message, tt.want[i]) {
					t.Errorf("want plan error for lesson on %s; got %+v", tt.want[i], p)
				}
			}
		})
	}
}

func TestReadingVerseRequiresShownPassage(t *testing.T) {
	v := &validator{rep: &Report{}}
	seen := map[string]bool{}
	it := &exercise.Item{Key: "test-item"}
	v.checkReadingVerse("lesson", it, &content.Passage{Verses: []string{"LUK 16:1"}}, seen)
	it.Prompt.Passage = &exercise.PromptPassage{}
	v.checkReadingVerse("lesson", it, nil, seen)
	if len(v.rep.Errors) != 2 || len(seen) != 0 {
		t.Fatalf("want two missing-passage errors and no verses recorded; got %v, %v", v.rep.Errors, seen)
	}
	for _, p := range v.rep.Errors {
		if p.Code != "plan" || p.Subject != "lesson" || !strings.Contains(p.Message, it.Key) {
			t.Errorf("want plan error for missing verse on %s; got %+v", it.Key, p)
		}
	}
}
