package greek

import (
	"reflect"
	"testing"

	"golang.org/x/text/unicode/norm"
)

func TestKeys(t *testing.T) {
	nfd := norm.NFD.String("ἔλυσεν")
	cases := []struct {
		name, a, b string
		want       Match
	}{
		{"identical", "λύω", "λύω", Exact},
		{"NFD input equals NFC", nfd, "ἔλυσεν", Exact},
		{"contextual grave is the acute", "εἰμὶ", "εἰμί", Exact},
		{"final sigma folded", "λύεισ", "λύεις", Exact},
		{"case folded", "Πιστεύω", "πιστεύω", Exact},
		{"surrounding space and punctuation trimmed", "  λέγω· ", "λέγω", Exact},
		{"missing accent accepted as accent-only", "λυω", "λύω", AccentOnly},
		{"wrong accent accepted as accent-only", "λυώ", "λύω", AccentOnly},
		{"missing breathing accepted as accent-only", "ακούω", "ἀκούω", AccentOnly},
		{"wrong breathing accepted as accent-only", "ἁκούω", "ἀκούω", AccentOnly},
		// As spellings these two share their letters; that they are different
		// forms is decided where forms are known (exercise.Grade, StressKey).
		{"present vs future share their letters", "μένει", "μενεῖ", AccentOnly},
		{"iota subscript is never ignored", "λύη", "λύῃ", NoMatch},
		{"iota subscript is never ignored (σῴζω)", "σώζω", "σῴζω", NoMatch},
		{"a different letter", "λύει", "λύεις", NoMatch},
		{"movable nu is a different spelling unless listed", "ἔλυσε", "ἔλυσεν", NoMatch},
		{"elision is not silently discarded", "ἀλλ", "ἀλλ’", NoMatch},
		{"apostrophe variants of elision agree", "ἀλλ'", "ἀλλ’", Exact},
		{"latin look-alike rejected", "λύo", "λύο", NoMatch},
	}
	for _, c := range cases {
		if got := Compare(c.a, c.b); got != c.want {
			t.Errorf("%s: Compare(%q, %q) = %v, want %v", c.name, c.a, c.b, got, c.want)
		}
	}
}

func TestBestPrefersExactAlias(t *testing.T) {
	m, which := Best("ἔλυσε", ExpandMovableNu("ἔλυσε(ν)"))
	if m != Exact || which != "ἔλυσε" {
		t.Fatalf("Best = %v %q", m, which)
	}
	if m, _ := Best("ελυσεν", []string{"ἔλυσεν", "ἔλυσε"}); m != AccentOnly {
		t.Fatalf("accent-insensitive pass = %v", m)
	}
	if m, _ := Best("ἔλυσα", []string{"ἔλυσεν", "ἔλυσε"}); m != NoMatch {
		t.Fatalf("other form = %v", m)
	}
}

func TestHelpers(t *testing.T) {
	if got := ExpandMovableNu("λύουσι(ν)"); !reflect.DeepEqual(got, []string{"λύουσι", "λύουσιν"}) {
		t.Errorf("ExpandMovableNu = %v", got)
	}
	if got := ExpandMovableNu("λύω"); !reflect.DeepEqual(got, []string{"λύω"}) {
		t.Errorf("ExpandMovableNu without notation = %v", got)
	}
	if got := DropEncliticAccent("ἤκουσάς"); got != "ἤκουσας" {
		t.Errorf("DropEncliticAccent = %q", got)
	}
	if got := Citation("Πιστεύετέ,"); got != "πιστεύετε" {
		t.Errorf("Citation = %q", got)
	}
	if got := Citation("εἰμὶ"); got != "εἰμί" {
		t.Errorf("Citation grave = %q", got)
	}
	if IsGreekWord("λύo") || IsGreekWord("") || !IsGreekWord("ᾔδειν") || !IsGreekWord("ἀλλ’") {
		t.Error("IsGreekWord misjudged")
	}
	if !IsNFC("ᾗ") || IsNFC(norm.NFD.String("ᾗ")) {
		t.Error("IsNFC misjudged")
	}
	if AccentCount("ἐστιν") != 0 || AccentCount("ἤκουσάς") != 2 || AccentCount("λαλῶ") != 1 {
		t.Error("AccentCount misjudged")
	}
}

func TestStressKeyKeepsOnlyTheAccentedSyllable(t *testing.T) {
	same := [][2]string{
		{"μενεῖ", "μενεί"},     // circumflex or acute
		{"ἐπλήρου", "επλήρου"}, // with or without the breathing
		{"ἐπλήρου", "ἑπλήρου"}, // whichever breathing
		{"εἰμὶ", "εἰμί"},       // contextual grave
		{"Μένει", "μένει"},
	}
	for _, p := range same {
		if StressKey(p[0]) != StressKey(p[1]) {
			t.Errorf("StressKey(%q) != StressKey(%q)", p[0], p[1])
		}
	}
	differ := [][2]string{
		{"μένει", "μενεῖ"}, // another syllable: another form
		{"ἐπλήρου", "ἐπληροῦ"},
		{"μένει", "μενει"}, // no accent is not an accent
		{"λύῃ", "λύη"},     // the subscript is a letter
	}
	for _, p := range differ {
		if StressKey(p[0]) == StressKey(p[1]) {
			t.Errorf("StressKey(%q) == StressKey(%q)", p[0], p[1])
		}
	}
}
