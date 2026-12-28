# ADR 0013 — A session has a grammatical scope of its own

**Status:** accepted · 2026-12-11 · decided by the owner · the scope of a
regular lesson amended by ADR 0017 (a lesson on new verbs keeps to them; a
taught concept brings in no paradigm outside the focus)

## Context

A learner who had started the imperfect went back to the present challenge
and was asked to identify ἐλάλει and ἐλάλουν. Imperfect lessons asked
unrelated present-tense questions.

Both came from one gap. A session was planned from everything the learner
knew, and the lesson's `focus` was consulted in two places only. The warm-up
(a quarter of a lesson) drew on any form that was not new in the lesson; due
and weak targets were served from the whole inventory; wrong choices and
transformations were built from the nearest forms in the whole inventory; a
retry was planned against the learner's whole knowledge. The section
challenges of the imperfect, future, aorist and perfect listed every earlier
tense in their focus.

Measured over every lesson for a learner who has finished the course: 82% of
warm-up questions, 66% of due questions and 12% of the lesson's own
questions were outside the lesson's focus; 74 of 89 lessons were affected;
about 1,100 Greek answer choices were forms from outside it. A learner on a
first pass was affected too (12% of questions).

## Decision

### Two things kept apart

**What the learner has acquired** (`exercise.Scope`) and **what a session is
about** (`exercise.View`, built by `Engine.SessionView`).

- A review or practice session is about everything acquired, as before; a
  filter narrows it as before.
- A lesson's session is about the lesson (`Engine.LessonScope`). A form is in
  it when it had been taught by the lesson's place in the course, and
  - for a reading lesson or a challenge, its paradigm is in the focus;
  - for a regular lesson, it is a paradigm of the section's own tense in the
    focus; or a paradigm the lesson explicitly compares (`compare`); or a
    form of a verb the lesson introduces, in any paradigm of its focus (a
    verb met in the aorist section is taught in the present too); or a form
    that carries a concept the lesson teaches.

Knowledge gained after a lesson is cut off, so a lesson revisited is the
lesson it was: with the same seed, mastery targets and recently met verses,
a learner who has finished the course gets, to the byte, the session of a
learner who has just reached it.

### Everything is generated from the session's forms

The generator is handed the session's forms and nothing else. The form a
question is on, the destination of a transformation, the forms offered as
wrong choices, the pieces in a tray, the verb highlighted in a verse and the
verses drawn from the passage pools all come from that one set, so no path
can leave the scope; nothing is filtered after the fact.

Warm-up, due, weak, integration and retry questions are drawn from the same
set. A due or weak target the lesson cannot serve is skipped and its place
goes to in-scope material; the session keeps its length. A retry is planned
in the scope of the session it belongs to. **Spaced repetition of other
tenses belongs to Review sessions only.**

### Names are not Greek

The names offered in "which tense?", "which voice?" and in a parse are the
ones the learner had been taught by the lesson's place, whatever the
session's scope: a lesson on the imperfect still asks "present or
imperfect?" of an imperfect form.

### Ambiguous forms keep every analysis

What a spelling can be is decided from the whole inventory, never from the
session's scope. A parse accepts every reading of the spelling whose names
the learner has been taught, also a reading outside the session (γεννᾷ in
the lesson that introduces γεννάω: "he fathers", and "you are being born");
a one-feature question that the spelling cannot settle is not asked; a
meaning that is also right is never offered as a wrong one.

### Curriculum

- `compare` lists the paradigms of another tense a lesson explicitly sets
  beside its own; they are part of its focus. The build and the validator
  refuse a focus that reaches into another tense without it, unless the
  lesson introduces verbs. Nine regular lessons declare the comparison their
  own text makes (present beside imperfect; aorist against imperfect;
  perfect beside pluperfect; the liquid future beside the present).
- Reading lessons keep the comparisons their summaries state and lost five
  entries that nothing stated (the present middle/passive in the future
  middle reading, the future middle in the aorist middle reading, the future
  passive in the aorist passive reading, the aorist passive in the perfect
  middle/passive reading, the present active in the aorist active reading).
- The challenges of the imperfect, future, aorist and perfect are about
  their own tense. "The whole indicative" is cumulative, by declaration, and
  is the only challenge that may be.

## Consequences

- 65 of 75 regular lessons and challenges plan differently (their warm-ups
  and wrong choices changed by design); the lessons of the present and "The
  whole indicative" are unchanged, and so is every review session pinned in
  the golden file.
- The reading lesson of the future middle no longer asks the contextual
  "middle or passive?" question (ADR 0011): it has no shared middle/passive
  form left in its scope.
- Content validation takes about a minute longer: it now replays every
  planned session for a learner who has finished the course and plans the
  retry of every question.

## Tests

`internal/exercise/scope_test.go`, `golden_test.go`;
`internal/validate/scope_test.go`; `internal/app`
`TestARevisitedLessonKeepsToItsScope`; the validator's `scope` checks.
