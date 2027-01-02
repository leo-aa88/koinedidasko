package content

// WithoutDrafts is the course a learner is served while a section is being
// written (ADR 0019): the draft sections are gone, and with them the verbs,
// the concepts and the forms that only they teach, so that nothing counts,
// announces or offers what the learner cannot reach. What is left is the
// course as it would be had the draft not been merged. The bundle itself is
// not changed; without a draft it is returned as it is.
func (b *Bundle) WithoutDrafts() *Bundle {
	lexemes, concepts := map[string]bool{}, map[string]bool{} // taught by a draft alone
	out := *b
	out.Sections, out.order = nil, nil
	for _, s := range b.Sections {
		if !s.Draft {
			out.Sections = append(out.Sections, s)
		}
	}
	if len(out.Sections) == len(b.Sections) {
		return b
	}
	for _, draft := range []bool{true, false} {
		for _, ref := range b.order {
			if ref.Section.Draft != draft {
				continue
			}
			for _, id := range ref.Lesson.IntroLexemeIDs {
				lexemes[id] = draft
			}
			for _, id := range ref.Lesson.TeachesConceptIDs {
				concepts[id] = draft
			}
		}
	}
	out.Lexemes, out.Concepts, out.Forms = nil, nil, nil
	for _, l := range b.Lexemes {
		if !lexemes[l.ID] {
			out.Lexemes = append(out.Lexemes, l)
		}
	}
	for _, c := range b.Concepts {
		if !concepts[c.ID] {
			out.Concepts = append(out.Concepts, c)
		}
	}
	for _, f := range b.Forms {
		hidden := lexemes[f.LexemeID] || concepts[f.VoiceConceptID]
		for _, id := range f.ConceptIDs {
			hidden = hidden || concepts[id]
		}
		if !hidden {
			out.Forms = append(out.Forms, f)
		}
	}
	out.index()
	return &out
}
