package authoring

import (
	"strings"
	"testing"
)

func TestSoundChangeTables(t *testing.T) {
	for _, c := range []struct{ stem, marker, want, rule string }{
		{"γραφ", "σ", "γραψ", RuleLabialSigma}, {"πεμπ", "σ", "πεμψ", RuleLabialSigma}, {"ἀγ", "σ", "ἀξ", RuleVelarSigma},
		{"διδακ", "σ", "διδαξ", RuleVelarSigma}, {"δοξαζ", "σ", "δοξασ", RuleDentalSigma}, {"ἐλευθ", "σ", "ἐλευσ", RuleDentalSigma},
		{"πεμπ", "θη", "πεμφθη", RuleStopTheta}, {"ἀγ", "θησ", "ἀχθησ", RuleStopTheta}, {"δοξαζ", "θη", "δοξασθη", RuleStopTheta},
		{"λυ", "σ", "λυσ", ""}, {"λυ", "θη", "λυθη", ""}, {"μεν", "σ", "μενσ", ""}, {"πιστευ", "κ", "πιστευκ", ""},
	} {
		got, rule, _ := joinMarker(c.stem, c.marker)
		if got != c.want || rule != c.rule {
			t.Errorf("joinMarker(%s, %s) = %s (%s), want %s (%s)", c.stem, c.marker, got, rule, c.want, c.rule)
		}
	}
	for _, c := range []struct{ stem, tail, want string }{
		{"λαλε", "ω", "λαλω"}, {"λαλε", "εις", "λαλεις"}, {"λαλε", "ομεν", "λαλουμεν"}, {"λαλε", "ετε", "λαλειτε"}, {"λαλε", "ουσι(ν)", "λαλουσι(ν)"},
		{"ἀγαπα", "ω", "ἀγαπω"}, {"ἀγαπα", "εις", "ἀγαπᾳς"}, {"ἀγαπα", "ει", "ἀγαπᾳ"}, {"ἀγαπα", "ομεν", "ἀγαπωμεν"}, {"ἀγαπα", "ετε", "ἀγαπατε"}, {"ἀγαπα", "ουσι(ν)", "ἀγαπωσι(ν)"},
		{"ἐπληρο", "ον", "ἐπληρουν"}, {"ἐπληρο", "ες", "ἐπληρους"}, {"ἐπληρο", "ε(ν)", "ἐπληρου"}, {"ἐπληρο", "ετο", "ἐπληρουτο"}, {"πληρο", "ει", "πληροι"},
		{"ποιε", "ῃ", "ποιῃ"}, {"γεννα", "ῃ", "γεννᾳ"}, {"ἐποιε", "ου", "ἐποιου"}, {"ἐλαλε", "ε(ν)", "ἐλαλει"},
	} {
		got, _, _, ok := contract(c.stem, c.tail)
		if !ok || got != c.want {
			t.Errorf("contract(%s, %s) = %s, want %s", c.stem, c.tail, got, c.want)
		}
	}
	if _, _, _, ok := contract("λυ", "ομεν"); ok {
		t.Error("a non-contract stem must not contract")
	}
	for _, c := range []struct{ stem, ending, want string }{
		{"γεγραφ", "μαι", "γεγραμμαι"}, {"γεγραφ", "σαι", "γεγραψαι"}, {"γεγραφ", "ται", "γεγραπται"}, {"γεγραφ", "σθε", "γεγραφθε"},
		{"δεδεχ", "μαι", "δεδεγμαι"}, {"δεδεχ", "ται", "δεδεκται"}, {"δεδεχ", "σαι", "δεδεξαι"}, {"δεδεχ", "σθε", "δεδεχθε"},
		{"δεδοξαζ", "μαι", "δεδοξασμαι"}, {"δεδοξαζ", "ται", "δεδοξασται"}, {"δεδοξαζ", "σθε", "δεδοξασθε"},
		{"ἐγνωσ", "σαι", "ἐγνωσαι"}, {"ἐγνωσ", "σθε", "ἐγνωσθε"}, {"ἐγνωσ", "ται", "ἐγνωσται"}, {"λελυ", "ται", "λελυται"},
	} {
		got, _, _, ok := assimilate(c.stem, c.ending)
		if !ok || got != c.want {
			t.Errorf("assimilate(%s, %s) = %s, want %s", c.stem, c.ending, got, c.want)
		}
	}
	if _, _, _, ok := assimilate("γεγραφ", "νται"); ok {
		t.Error("-νται after a consonant stem must be refused, not invented")
	}
}

func TestAssembleProvesTheAuthoredSpelling(t *testing.T) {
	ps := ParadigmSpec{Key: "aor.act", Pattern: "aor1.act", Aug: "ἐ", Stem: "γραφ"}
	d, rules, err := assemble(patterns["aor1.act"], ps, 0, "ἔγραψα", "ἔγραψα", false)
	if err != nil {
		t.Fatal(err)
	}
	if len(d.Blocks) != 4 || d.Blocks[2].Text != "σ" || d.Steps[len(d.Steps)-1].Output != "ἔγραψα" {
		t.Fatalf("decomposition: %+v", d)
	}
	if !strings.Contains(strings.Join(rules, ","), RuleLabialSigma) || !strings.Contains(strings.Join(rules, ","), RuleAugSyllabic) {
		t.Fatalf("rules: %v", rules)
	}
	// A typo in the authored form, or pieces that do not produce it, fails the build.
	for _, wrong := range []string{"ἔγραφσα", "ἔγραψας", "ἔγραψε"} {
		if _, _, err := assemble(patterns["aor1.act"], ps, 0, wrong, wrong, false); err == nil {
			t.Errorf("assemble accepted %q for ἐ + γραφ + σ + α", wrong)
		}
	}
	// Irregular forms are single bricks, never sliced up.
	w, _, err := assemble(patterns["whole.pres.act"], ParadigmSpec{Note: "learn whole"}, 0, "εἰμί", "εἰμί", false)
	if err != nil || !w.WholeForm || len(w.Blocks) != 1 || w.Blocks[0].Text != "εἰμί" {
		t.Fatalf("whole form: %+v %v", w, err)
	}
	// α endings on a second-aorist stem.
	a, ar, err := assemble(patterns["aor2.act"], ParadigmSpec{Stem: "εἰπ"}, 5, "εἶπαν", "εἶπαν", true)
	if err != nil || a.Blocks[len(a.Blocks)-1].Text != "αν" || !strings.Contains(strings.Join(ar, ","), RuleAor2Alpha) {
		t.Fatalf("alpha second aorist: %+v %v %v", a, ar, err)
	}
	if err := checkLengthening("λαλε", "λαλη"); err != nil {
		t.Error(err)
	}
	if err := checkLengthening("λαλε", "λαλω"); err == nil {
		t.Error("ε → ω accepted as lengthening")
	}
}

func TestEnglishTemplates(t *testing.T) {
	loose := EnglishSpec{Base: "loose", S: "looses", Past: "loosed", PP: "loosed", Ing: "loosing"}
	for _, c := range []struct {
		tense, sense string
		i            int
		want         string
	}{
		{"pres", "active", 3, "we are loosing"}, {"impf", "active", 0, "I was loosing"}, {"fut", "active", 2, "he/she/it will loose"},
		{"aor", "active", 5, "they loosed"}, {"perf", "active", 2, "he/she/it has loosed"}, {"plup", "active", 4, "you (pl.) had loosed"},
		{"pres", "passive", 1, "you (sg.) are being loosed"}, {"aor", "passive", 0, "I was loosed"}, {"fut", "passive", 3, "we will be loosed"}, {"perf", "passive", 5, "they have been loosed"},
	} {
		got, err := english(loose, c.tense, c.sense, c.i)
		if err != nil || got[0] != c.want {
			t.Errorf("english(%s %s %d) = %v %v, want %s", c.tense, c.sense, c.i, got, err, c.want)
		}
	}
	if got, _ := english(EnglishSpec{Base: "believe", S: "believes", Ing: "believing", Style: "simple"}, "pres", "active", 2); got[0] != "he/she/it believes" {
		t.Errorf("stative present = %v", got)
	}
	if got, _ := english(EnglishSpec{Base: "be", Style: "be"}, "impf", "active", 3); got[0] != "we were" {
		t.Errorf("be imperfect = %v", got)
	}
	if _, err := english(loose, "aor", "middle", 0); err == nil {
		t.Error("a true middle needs explicit glosses, not a template")
	}
}

// A slot is one form unless some of its spellings are given a voice of their
// own; then each voice is a form, in the order the voices first appear.
func TestSlotGroupsSplitASlotByVoice(t *testing.T) {
	voices := map[string]string{"ἤμην": "mid", "ἤμεθα": "mid"}
	cases := []struct {
		raw  string
		want string
	}{
		{"ἦν", "act:ἦν"},
		{"ἦς/ἦσθα", "act:ἦς,ἦσθα"},           // a by-form of the same voice stays an alternative spelling
		{"ἤμην", "mid:ἤμην"},                 // the only form of its cell, in a voice of its own
		{"ἦμεν/ἤμεθα", "act:ἦμεν mid:ἤμεθα"}, // two forms of one cell
	}
	for _, c := range cases {
		var got []string
		for _, g := range slotGroups(c.raw, "act", voices) {
			got = append(got, g.voice+":"+strings.Join(g.spellings, ","))
		}
		if strings.Join(got, " ") != c.want {
			t.Errorf("slotGroups(%q) = %v, want %s", c.raw, got, c.want)
		}
	}
	// Without formVoices nothing changes: one form, every variant a spelling.
	if g := slotGroups("ἐστί(ν)", "act", nil); len(g) != 1 || len(g[0].spellings) != 2 || g[0].voice != "act" {
		t.Errorf("an ordinary slot was split: %+v", g)
	}
}
