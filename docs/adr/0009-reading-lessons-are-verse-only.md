# ADR 0009 — "Reading … in the New Testament" lessons use only New Testament verses

**Status:** accepted · 2026-12-08 · requested by the owner

## Context

Each voice subsection ends with a lesson titled "Reading the … in the New
Testament" (14 lessons, kind `capstone`). It was a mixed drill of bare forms
that ended with one verse to parse (TDD §7.2: "context capstone is last planned
item"). A lesson with that title should be read in the New Testament
throughout.

## Decision

In a lesson of kind `capstone` every scored question shows an authentic verse
with one taught verb highlighted (`planner.reading`):

- **Which verses.** The lesson's own capstone passages first (rotated on a
  retry), then any other passage of the course whose highlighted verb is a form
  the learner has been taught and belongs to the lesson's focus paradigms:
  earlier capstones and the verses from the verb cards. No verse appears twice
  in a session. Every reading lesson has at least 13 such verses, so sessions
  keep their planned length (10–14 questions) and **no new passage or
  translation was written** for this change.
- **Which questions.** About half ask one feature of the verb as it stands in
  the verse (person and number, tense or voice: the existing grammar question
  with the verse in place of the bare form, `gen.ntGrammar`); the others are
  the full contextual parse. One-feature questions come first; the session
  ends with a parse. The translation is shown after answering, as before.
- **Second looks.** A missed verse question comes back as a question on a
  different verse (`Engine.Remedial`), never as a bare form.

Meaning-in-context questions were deliberately not added: a verb's first gloss
is often not its sense in a given verse (ἀφίημι "forgive / leave / allow"), so
a generated choice could mark a right reading wrong. The voice of a shared
middle/passive form is asked only inside the full parse, which accepts both
readings.

## Consequences

- These lessons give recognition evidence only; building and typing forms is
  practised in the lessons before them. With the single 70% gate (ADR 0007)
  nothing depends on a construction item being present.
- Section challenges are unchanged: a mixed session ending with one verse.
- The validator checks, for every reading lesson and several seeds, that each
  item shows a verse and that no verse repeats. Tests:
  `TestReadingLessonsUseOnlyNewTestamentVerses`,
  `TestAMissedVerseComesBackAsAnotherVerse`, `TestWholeCourse`, e2e
  `02-course`.
