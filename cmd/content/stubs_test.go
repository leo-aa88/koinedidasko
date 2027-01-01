package main

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestTruncateRunesKeepsValidUTF8(t *testing.T) {
	short := "μικρό κείμενο"
	if got := truncateRunes(short, 220); got != short {
		t.Fatalf("short message changed: %q", got)
	}
	// Greek letters and typographic quotes take two or three bytes each, so
	// a byte cut at 220 can fall inside a character.
	long := strings.Repeat("α", 100) + " " + strings.Repeat("“", 100) + " " + strings.Repeat("ω", 30)
	if len(long) <= 220 {
		t.Fatalf("fixture is too short: %d bytes", len(long))
	}
	got := truncateRunes(long, 220)
	if !utf8.ValidString(got) {
		t.Fatalf("truncated message is not valid UTF-8: %q", got)
	}
	if !strings.HasSuffix(got, "…") {
		t.Fatalf("truncated message has no ellipsis: %q", got)
	}
	if n := utf8.RuneCountInString(got); n != 221 {
		t.Fatalf("truncated message has %d runes, want 221", n)
	}
	exact := strings.Repeat("β", 220)
	if got := truncateRunes(exact, 220); got != exact {
		t.Fatalf("a message of exactly 220 runes was changed")
	}
}
