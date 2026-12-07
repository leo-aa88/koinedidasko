package authoring

import (
	"fmt"
	"strings"

	"github.com/leo-aa88/koinedidasko/internal/content"
)

var (
	subjects = [6]string{"I", "you (sg.)", "he/she/it", "we", "you (pl.)", "they"}
	beNow    = [6]string{"am", "are", "is", "are", "are", "are"}
	bePast   = [6]string{"was", "were", "was", "were", "were", "were"}
	haveNow  = [6]string{"have", "have", "has", "have", "have", "have"}
)

// english renders teaching glosses for cell i. The first gloss is primary.
// These are deliberately plain renderings; the lesson text, not the gloss,
// teaches aspect (an aorist is not "instantaneous", a present not always
// "continuous").
func english(e EnglishSpec, tense, sense string, i int) ([]string, error) {
	s := subjects[i]
	simplePresent := e.Base
	if i == 2 {
		simplePresent = e.S
	}
	if e.Style == "be" {
		comp := strings.TrimPrefix(e.Base, "be")
		switch tense {
		case content.TensePresent:
			return []string{s + " " + beNow[i] + comp}, nil
		case content.TenseImperfect:
			return []string{s + " " + bePast[i] + comp}, nil
		case content.TenseFuture:
			return []string{s + " will be" + comp}, nil
		case content.TensePerfect:
			return []string{s + " " + haveNow[i] + " been" + comp}, nil
		case content.TensePluperfect:
			return []string{s + " had been" + comp}, nil
		}
		return nil, fmt.Errorf("style \"be\" has no template for %s; give explicit \"en\"", tense)
	}
	switch sense {
	case "active":
		switch tense {
		case content.TensePresent:
			prog := s + " " + beNow[i] + " " + e.Ing
			simp := s + " " + simplePresent
			if e.Style == "simple" {
				return []string{simp, prog}, nil
			}
			return []string{prog, simp}, nil
		case content.TenseImperfect:
			return []string{s + " " + bePast[i] + " " + e.Ing, s + " used to " + e.Base}, nil
		case content.TenseFuture:
			return []string{s + " will " + e.Base}, nil
		case content.TenseAorist:
			return []string{s + " " + e.Past}, nil
		case content.TensePerfect:
			return []string{s + " " + haveNow[i] + " " + e.PP}, nil
		case content.TensePluperfect:
			return []string{s + " had " + e.PP}, nil
		}
	case "passive":
		switch tense {
		case content.TensePresent:
			return []string{s + " " + beNow[i] + " being " + e.PP, s + " " + beNow[i] + " " + e.PP}, nil
		case content.TenseImperfect:
			return []string{s + " " + bePast[i] + " being " + e.PP}, nil
		case content.TenseFuture:
			return []string{s + " will be " + e.PP}, nil
		case content.TenseAorist:
			return []string{s + " " + bePast[i] + " " + e.PP}, nil
		case content.TensePerfect:
			return []string{s + " " + haveNow[i] + " been " + e.PP}, nil
		case content.TensePluperfect:
			return []string{s + " had been " + e.PP}, nil
		}
	}
	return nil, fmt.Errorf("no English template for sense %q tense %q; give explicit \"en\"", sense, tense)
}
