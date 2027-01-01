package main

import (
	"fmt"
	"os"
	"unicode/utf8"

	"github.com/leo-aa88/koinedidasko/internal/authoring"
	"github.com/leo-aa88/koinedidasko/internal/content"
	"github.com/leo-aa88/koinedidasko/internal/corpus"
	"github.com/leo-aa88/koinedidasko/internal/validate"
)

func runBuild() error {
	warns, err := authoring.Build(authoring.Options{AuthoringDir: authorDir, CorpusDir: corpusDir, LockPath: lockPath, OutDir: bundleDir})
	for _, w := range warns {
		logf("warning: %s", w)
	}
	return err
}

// runValidate validates the compiled bundle. Without --release it fails only
// on real inconsistencies; with --release it also fails while any editorial
// review unit is unapproved, so an unreviewed bundle can never be shipped.
func runValidate(release bool, report string) error {
	b, err := content.Load(os.DirFS(bundleDir))
	if err != nil {
		return err
	}
	rep := validate.Run(b, validate.Options{CorpusDir: corpusDir, LockPath: lockPath})
	if report != "" {
		if err := corpus.WriteJSON(report, rep); err != nil {
			return err
		}
	}
	for _, p := range rep.Errors {
		logf("ERROR   [%s] %s: %s", p.Code, p.Subject, p.Message)
	}
	for _, p := range rep.Warnings {
		logf("warning [%s] %s: %s", p.Code, p.Subject, p.Message)
	}
	for _, p := range rep.ReleaseBlockers {
		logf("RELEASE BLOCKER [%s] %s: %s", p.Code, p.Subject, truncateRunes(p.Message, 220))
	}
	logf("content %s (%s…): %d errors, %d warnings, %d release blockers; %d items and %d session plans checked",
		rep.ContentVersion, rep.Hash[:12], len(rep.Errors), len(rep.Warnings), len(rep.ReleaseBlockers), rep.Stats["items.checked"], rep.Stats["plans.checked"])
	switch {
	case !rep.Valid:
		return fmt.Errorf("the bundle is not valid")
	case release && !rep.ReleaseReady:
		return fmt.Errorf("the bundle is a valid candidate but is NOT release-ready: %d release blocker(s)", len(rep.ReleaseBlockers))
	}
	return nil
}

// truncateRunes shortens s to at most max runes and marks the cut with an
// ellipsis. It never splits a UTF-8 sequence, unlike a byte slice.
func truncateRunes(s string, max int) string {
	if utf8.RuneCountInString(s) <= max {
		return s
	}
	return string([]rune(s)[:max]) + "…"
}
