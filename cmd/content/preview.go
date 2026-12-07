package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/leo-aa88/koinedidasko/internal/content"
	"github.com/leo-aa88/koinedidasko/internal/exercise"
)

// runPreview prints the session a learner would get for a lesson, with the
// answer key, so an author can read exactly what the templates produce.
func runPreview(lessonID string, seed int64) error {
	b, err := content.Load(os.DirFS(bundleDir))
	if err != nil {
		return err
	}
	ref := b.Lesson(lessonID)
	if ref == nil {
		return fmt.Errorf("no lesson %q", lessonID)
	}
	lexemes, concepts := b.TaughtThrough(ref.Index)
	eng := &exercise.Engine{B: b}
	plan, err := eng.Plan(exercise.PlanInput{Lesson: ref, Scope: exercise.Scope{Lexemes: lexemes, Concepts: concepts}, Seed: seed})
	if err != nil {
		return err
	}
	fmt.Printf("%s — %s (%d items, seed %d)\n", ref.Lesson.ID, ref.Lesson.Title, len(plan), seed)
	for i, pl := range plan {
		it := pl.Item
		key := map[string]bool{}
		for _, id := range it.Answer.Options {
			key[id] = true
		}
		fmt.Printf("\n%2d. [%s/%s] %s", i+1, pl.Slot, it.Kind, it.Prompt.Instruction)
		for _, s := range []string{it.Prompt.Greek, it.Prompt.English, it.Prompt.Cue} {
			if s != "" {
				fmt.Printf("  «%s»", s)
			}
		}
		fmt.Println()
		if it.Prompt.Passage != nil {
			var sb strings.Builder
			for _, t := range it.Prompt.Passage.Tokens {
				if t.Target {
					sb.WriteString("[" + t.Surface + "]" + t.After)
				} else {
					sb.WriteString(t.Surface + t.After)
				}
			}
			fmt.Printf("      %s: %s\n      → %s\n", it.Prompt.Passage.Reference, strings.TrimSpace(sb.String()), it.Feedback.Translation)
		}
		for _, o := range it.Prompt.Options {
			mark := " "
			if key[o.ID] {
				mark = "✓"
			}
			fmt.Printf("      %s %-28s %s\n", mark, o.Text, it.Answer.Diagnostics[o.ID])
		}
		if len(it.Prompt.Pieces) > 0 {
			var tray []string
			for _, p := range it.Prompt.Pieces {
				tray = append(tray, p.Text+"("+p.Label+")")
			}
			fmt.Printf("      tray: %s\n", strings.Join(tray, "  "))
		}
		if len(it.Prompt.Blocks) > 0 {
			var bl []string
			for _, x := range it.Prompt.Blocks {
				if x.Highlight {
					bl = append(bl, "["+x.Text+"]")
				} else {
					bl = append(bl, x.Text)
				}
			}
			fmt.Printf("      blocks: %s\n", strings.Join(bl, " · "))
		}
		fmt.Printf("      answer: %s | evidence: %v\n      hint: %s\n", it.Feedback.Correct, it.Evidence, it.Hint)
	}
	return nil
}
