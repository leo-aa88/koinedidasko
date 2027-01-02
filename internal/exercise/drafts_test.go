package exercise_test

import (
	"encoding/json"
	"strings"
	"testing"

	contentfs "github.com/leo-aa88/koinedidasko/content"
	"github.com/leo-aa88/koinedidasko/internal/content"
	"github.com/leo-aa88/koinedidasko/internal/exercise"
)

// What learners are served while section 7 is a draft is the course of the
// six tenses, with the same sessions whether or not the draft is there.
func TestTheCourseWithoutItsDraftsPlansTheSameSessions(t *testing.T) {
	load(t)
	served := b.WithoutDrafts()
	if served == b {
		t.Skip("the course has no draft section")
	}
	for i := range served.Forms {
		if served.Forms[i].Features.IsParticiple() {
			t.Fatalf("%s is left in the course", served.Forms[i].ID)
		}
	}
	for _, k := range served.PoolKeys() {
		if strings.Contains(k, content.PtcpPrefix) {
			t.Errorf("pool %s is left in the course", k)
		}
	}
	if len(served.Lessons()) >= len(b.Lessons()) || served.Lesson("s7-nom-1") != nil || b.Lesson("s7-nom-1") == nil {
		t.Fatalf("%d lessons of %d", len(served.Lessons()), len(b.Lessons()))
	}
	engine := &exercise.Engine{B: served}
	same := func(what string, in, without exercise.PlanInput) {
		t.Helper()
		x, err := eng.Plan(in)
		y, err2 := engine.Plan(without)
		if err != nil || err2 != nil {
			t.Fatalf("%s: %v, %v", what, err, err2)
		}
		p, _ := json.Marshal(x)
		q, _ := json.Marshal(y)
		if string(p) != string(q) {
			t.Errorf("%s differs without the draft", what)
		}
	}
	for _, ref := range served.Lessons() {
		lex, con := served.TaughtThrough(ref.Index)
		sc := exercise.Scope{Lexemes: lex, Concepts: con}
		same(ref.Lesson.ID, exercise.PlanInput{Lesson: b.Lesson(ref.Lesson.ID), Scope: sc, Seed: 3}, exercise.PlanInput{Lesson: ref, Scope: sc, Seed: 3})
		if ref.Index%20 == 8 {
			same("review after "+ref.Lesson.ID, exercise.PlanInput{Scope: sc, Seed: 4}, exercise.PlanInput{Scope: sc, Seed: 4})
		}
	}
}

// A draft takes its verbs and the concepts only it teaches with it, and
// leaves those another section teaches.
func TestADraftTakesItsOwnVerbsAndConceptsWithIt(t *testing.T) {
	full, err := content.Load(contentfs.Bundle())
	if err != nil {
		t.Fatal(err)
	}
	for i := range full.Sections {
		full.Sections[i].Draft = full.Sections[i].Order >= 6
	}
	served := full.WithoutDrafts()
	if len(served.Sections) != 5 || len(served.Lexemes) != 50 || len(full.Lexemes) != 60 {
		t.Fatalf("%d sections, %d verbs", len(served.Sections), len(served.Lexemes))
	}
	lex, con := served.TaughtThrough(len(served.Lessons()) - 1)
	for id := range con {
		if served.Concept(id) == nil {
			t.Errorf("concept %s is taught and gone", id)
		}
	}
	for i := range served.Forms {
		if f := &served.Forms[i]; f.Features.Tense == content.TensePluperfect || !lex[f.LexemeID] {
			t.Errorf("%s is left in the course", f.ID)
		}
	}
}
