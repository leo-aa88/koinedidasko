# ADR 0014 — The explanation of a pattern shows its paradigm as a table

**Status:** accepted · 2026-12-10 · decided by the owner

## Context

A step that introduced a set of endings ended in a sentence: "Singular
endings: -ω, -εις, -ει." The forms were in the prose above it, one after
another. The verb's page already had a conjugation table with the subject
pronouns, but a learner saw it only after the lesson, and it did not show
the endings apart from the stem.

The TDD asks for short lessons, "not one giant paradigm table" (§3.1). That
stands: a table here accompanies the explanation of one mechanism and holds
only what the lesson has taught.

## Decision

### What is shown

The explanation step of a concept that introduces forms shows one **model
paradigm** as a table under its prose: person and number, the subject
pronouns, the pieces that follow the stem, the form, its meaning.

| Step | Table |
| --- | --- |
| first half of a pattern ("… — singular") | the three singular forms, all new |
| second half ("… — plural") | all six persons of the **same verb**; the plural rows are marked new, the singular rows step back |
| a contraction rule (-έω, -άω, -όω) | all six persons of a contract verb with the **uncontracted** pieces (stem, connecting vowel, ending) beside the contracted spelling; no row is new, because the endings are not |
| an irregular paradigm (εἰμί, οἶδα) | the forms taught so far; where the course has them as whole words there is no column of pieces |

The column of pieces is headed **Ending** when every row adds only a
personal ending to the stem and **Formation** when a connecting vowel or a
tense marker stands there too, or the stem itself (a contract verb). The
pieces keep the colours of the verb pieces, each kind its own, so an ending
is never confused with the vowel or the marker before it.

The sentence that listed the endings is no longer shown; the rest of the
prose stays.

### Where the Greek comes from

Nothing is authored for a table and nothing is spelled in the frontend.

- The build chooses the model (`authoring.assignModels`,
  `Concept.ModelParadigmID`): a paradigm that carries the concept and whose
  forms are taught at the concept's lesson: all three singular persons at the
  singular lesson and all six at the plural one. It prefers the verb of the
  concept's own example, then the verbs of the lesson's worked examples. A
  pattern for which no paradigm qualifies fails the build.
- The server builds the table for one lesson (`learning.FormationTable`)
  from the bundle's forms: only the forms of the model that
  `TaughtThrough(lesson)` allows, their pieces exactly as the validated
  decomposition has them, their first English gloss, the subject pronouns of
  the verb page. A form whose voice differs from its paradigm's (ἤμην) is
  marked once that voice has been taught, as on the verb's page.
- The validator checks it again on the bundle (`models`): the model exists,
  has the persons its table is for at that lesson, and is the same verb in
  both halves of a pattern.

A paradigm that the course has only as whole words gets no pieces: the
table does not invent a decomposition the content does not have. The
pluperfect of οἶδα is shown with its endings because the bundle has it so.

### What the column leaves out

The column shows what follows the stem. An augment or a reduplication
stands before it and is not repeated in every row; it is visible in the
form beside it and is built piece by piece in the lesson's worked example.
A contract verb is the exception: its stem is shown, because the stem vowel
is what contracts.

### Presentation

One component (`ParadigmTable`) frames this table and the verb page's. The
lesson table answers to the room it is given, not to the screen (a
container query): five columns where they fit; otherwise the meaning stands
under the form, then the pronouns one per line, then smaller type, and on a
phone a long formation may take a second line. The page never scrolls
sideways. Measured over all 67 tables: none needs a scroll bar of its own
at 412 px or wider, one is 5 px over at 360 px, and at 320 px a third of
them (23) scroll inside their own frame, by 45 px at most.

New rows are marked by a bar, a tint, heavier type and the word "new", only
in a table that holds both new and known forms. Every piece has its name
for a screen reader and on hover; the key of the pieces beside the lesson
lists every kind the table uses.

## What does not change

Curriculum order, exercise generation, session scope, mastery and the
question payloads are untouched. The lesson view gains one optional field
(`StepView.table`); it shows forms the lesson teaches, in a teaching step,
never in scored practice.

## Consequences

- 67 steps have a table: 29 singular and 29 plural halves of patterns, 3
  contraction rules, 6 irregular paradigms, across the six tenses and four
  voices.
- -όω has no present active paradigm in the course (πληρόω is met in the
  imperfect), so its table is the imperfect active of πληρόω.
- A liquid aorist is decomposed in the bundle as stem and ending (-αμην),
  so its column is headed Ending; the table follows the content.

## Tests

`internal/learning/formation_test.go`; `internal/validate/models_test.go`
and the validator's `models` check; e2e `07-formation`;
`SHOTS=tables npx playwright test screenshots` writes a picture of every
table at desktop and phone width.
