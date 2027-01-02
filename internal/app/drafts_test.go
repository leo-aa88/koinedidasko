package app_test

import (
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/leo-aa88/koinedidasko/internal/learning"
	"github.com/leo-aa88/koinedidasko/internal/store"
)

// A learner is not served a section that is still being written: it is not on
// the path, none of its lessons opens, and nothing counts or announces it,
// not even for a learner whose account says they were taught it.
func TestADraftSectionIsNotServedToLearners(t *testing.T) {
	needDB(t)
	drafts := 0
	for _, s := range bundle.Sections {
		if s.Draft {
			drafts++
		}
	}
	if drafts == 0 {
		t.Skip("the course has no draft section")
	}
	c, email := newClient(t), newEmail()
	c.e = asServed
	c.signIn(email)
	uid := uuid.MustParse(userID(t, email))
	now := time.Now().UTC()
	insert := func(row any) {
		t.Helper()
		if err := asServed.db.Create(row).Error; err != nil {
			t.Fatal(err)
		}
	}
	ver := bundle.Manifest.ContentVersion
	for i := range bundle.Lexemes {
		insert(&store.UserLexeme{UserID: uid, LexemeID: bundle.Lexemes[i].ID, IntroducedAt: now, ContentVersion: ver})
	}
	for i := range bundle.Concepts {
		insert(&store.UserConcept{UserID: uid, ConceptID: bundle.Concepts[i].ID, IntroducedAt: now, ContentVersion: ver})
	}
	draftLesson := ""
	for _, ref := range bundle.Lessons() {
		if ref.Section.Draft {
			if draftLesson == "" {
				draftLesson = ref.Lesson.ID
			}
			continue
		}
		insert(&store.LessonProgress{UserID: uid, LessonID: ref.Lesson.ID, ContentVersion: ver, Status: learning.LessonCompleted, SeenSteps: []string{}, StartedAt: now, CompletedAt: &now})
	}

	cur := decode[learning.CurriculumView](t, want(t, c.do("GET", "/api/v1/curriculum", nil), 200))
	if len(cur.Sections) != len(bundle.Sections)-drafts || cur.NextLessonID != "" {
		t.Errorf("%d sections, next lesson %q", len(cur.Sections), cur.NextLessonID)
	}
	for _, s := range cur.Sections {
		if s.Draft || s.Status != "completed" {
			t.Errorf("section %s: draft %v, %s", s.ID, s.Draft, s.Status)
		}
	}
	want(t, c.do("GET", "/api/v1/lessons/"+draftLesson, nil), 404)
	want(t, c.do("POST", "/api/v1/sessions", map[string]any{"kind": "lesson", "lessonId": draftLesson}), 404)
	want(t, c.do("GET", "/api/v1/forms/echo.ptcp.pres.act.m.nom.sg", nil), 404)
	v := decode[learning.VerbDetail](t, want(t, c.do("GET", "/api/v1/verbs/echo", nil), 200))
	if v.Hidden != 0 {
		t.Errorf("the verb page announces %d paradigms the learner cannot reach", v.Hidden)
	}
	for _, p := range v.Paradigms {
		if p.Nominal != nil {
			t.Errorf("the verb page shows %s", p.Key)
		}
	}
	for _, o := range decode[learning.ReviewView](t, want(t, c.do("GET", "/api/v1/review", nil), 200)).Tenses {
		if o.ID == "ptcp.pres" {
			t.Error("review offers participles")
		}
	}
	// With the switch on, the same account reaches it.
	shown := newClient(t)
	shown.signIn(email)
	want(t, shown.do("GET", "/api/v1/lessons/"+draftLesson, nil), 200)
}
