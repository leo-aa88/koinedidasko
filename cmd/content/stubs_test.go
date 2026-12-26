package main

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestShortenBlockerMessage(t *testing.T) {
	prefix := strings.Repeat("x", 219)
	for _, tc := range []struct {
		name, input, want string
	}{
		{"at the limit", prefix + "α", prefix + "α"},
		{"over the limit", prefix + "“tail", prefix + "“…"},
		{"short", "αβ", "αβ"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := shortenBlockerMessage(tc.input)
			if !utf8.ValidString(got) || got != tc.want {
				t.Fatalf("shortenBlockerMessage() = %q, want %q", got, tc.want)
			}
		})
	}
}
