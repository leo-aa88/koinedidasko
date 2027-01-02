package authoring

import (
	"strings"
	"testing"

	"github.com/leo-aa88/koinedidasko/internal/content"
)

// The build refuses a regular lesson that does not say which verbs it
// practises, and a declaration on a lesson that has no use for one
// (ADR 0018). There is no default to fall back on.
func TestTheBuildRequiresTheVerbsOfARegularLesson(t *testing.T) {
	for _, c := range []struct {
		kind, verbs, want string
	}{
		{content.LessonOrdinary, content.VerbsOwn, ""},
		{content.LessonOrdinary, content.VerbsTaught, ""},
		{content.LessonOrdinary, "", `"verbs" is ""`},
		{content.LessonOrdinary, "all", `"verbs" is "all"`},
		{content.LessonCapstone, "", ""},
		{content.LessonChallenge, "", ""},
		{content.LessonCapstone, content.VerbsTaught, "is for regular lessons"},
		{content.LessonChallenge, content.VerbsOwn, "is for regular lessons"},
	} {
		b := &builder{}
		b.checkScope(&content.Section{Tense: "pres"}, &content.Lesson{ID: "x", Kind: c.kind, IntroLexemeIDs: []string{"lyo"},
			Practice: content.Practice{Verbs: c.verbs, FocusParadigms: []string{"pres.act"}}})
		got := strings.Join(b.errs, "; ")
		if (c.want == "") != (got == "") || !strings.Contains(got, c.want) {
			t.Errorf("a %s with verbs %q: %q, want %q", c.kind, c.verbs, got, c.want)
		}
	}
}
