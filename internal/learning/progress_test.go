package learning

import (
	"strings"
	"testing"

	"github.com/leo-aa88/koinedidasko/internal/greek"
)

func TestVerbMatchDoesNotLetPunctuationMatchEveryVerb(t *testing.T) {
	glosses := []string{"I loose, release"}
	cases := []struct {
		query string
		want  bool
	}{
		{"", true},
		{" ", true},
		{"?", false},
		{".", false},
		{";", false},
		{"(", false},
		{"zzz", false},
		{"λυ", true},
		{"LOOSE", true},
	}
	for _, tc := range cases {
		q := strings.ToLower(strings.TrimSpace(tc.query))
		if got := verbMatches("λύω", glosses, q, greek.LetterKey(q)); got != tc.want {
			t.Errorf("query %q: got %v, want %v", tc.query, got, tc.want)
		}
	}
}

func TestVerbPageBoundsDoNotOverflow(t *testing.T) {
	const maxInt = int(^uint(0) >> 1)
	cases := []struct {
		name             string
		total, page, per int
		start, end       int
		ok               bool
	}{
		{"first page", 60, 1, 20, 0, 20, true},
		{"last full page", 60, 3, 20, 40, 60, true},
		{"partial page", 55, 3, 20, 40, 55, true},
		{"just past the end", 60, 4, 20, 0, 0, false},
		{"largest page does not overflow", 60, maxInt, 20, 0, 0, false},
		{"empty result", 0, 1, 20, 0, 0, false},
		{"page below one", 60, 0, 20, 0, 0, false},
	}
	for _, tc := range cases {
		start, end, ok := verbPageBounds(tc.total, tc.page, tc.per)
		if ok != tc.ok || start != tc.start || end != tc.end {
			t.Errorf("%s: got (%d, %d, %v), want (%d, %d, %v)",
				tc.name, start, end, ok, tc.start, tc.end, tc.ok)
		}
	}
}
