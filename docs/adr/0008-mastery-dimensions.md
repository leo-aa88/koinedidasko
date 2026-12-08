# ADR 0008 — Mastery per dimension, evidence per component

**Status:** accepted · 2026-12-08 · requested by the owner · extends ADR 0006

## Context

ADR 0006 tracked a verb's meaning, an ending-set cell, a tense, a voice and
rule or stem concepts. Two things were missing for a course that teaches verbs
as pieces:

- no target for a **kind of piece** (the augment as such, on any verb) or for
  **person and number** as such (independent of tense and voice);
- most exercises were graded as a whole, so one wrong ending in a built form
  also marked the cell, the verb's rules and stems as missed, and a wrong
  translation marked the verb as unknown even when the learner had only
  confused the person.

The owner's requirement: granular assessment without fragmented learning. The
engine should know precisely where a learner struggles; the learner should not
see more machinery.

## Decision

**Two new target families in the existing scheduler.** `pn:<1sg…3pl>` and
`piece:<preverb|augment|reduplication|stem|tense|vowel|ending>`. They are rows
in `review_targets` like any other; there is no new table, no migration, no
new session kind, no gate. TDD §7.4 has the full table.

**Evidence is per component** (`exercise.Evidence.Field`, graded in
`exercise.Grade`):

| Selector | Used by | Rule |
| --- | --- | --- |
| whole item | naming a piece, grammar questions, ending and stem choice (for the piece itself), the cell of a typed form | right or wrong with the item |
| parse field | parse, New Testament parse | each field separately |
| `pieces:<kinds>` | building a form | right when every piece of those kinds is in place; a piece is in place when it is part of the longest run of the response that keeps the answer's order |
| `blame` | choosing among real forms; typing another real form | credited when the item is right; charged only when the wrong choice differs from the answer in that dimension (`Answer.Blame`, server-only) |
| `positive` | rules, verb-specific stems, the verb of a typed form | credited when the item is right; a miss records nothing, because it cannot be attributed |

A choice item is evidence for a dimension only if one of its wrong choices
differs from the answer in it: getting it right required that discrimination.

**Review uses the dimensions.** `planner.forTarget` knows the two new families:
a piece target draws forms of any taught verb and tense that carry the piece
(naming the piece, building the form, and for endings and stems the dedicated
choice question); a person-and-number target draws forms of any taught tense
and voice. Dimensions the learner is struggling with (`PlanInput.Focus`: a
piece, person and number, tense or voice whose last unaided answer was a miss,
or with repeated lapses at the bottom of the ladder; at most three) are
practised first in a review, two questions each on different verbs, within
half of the due share. A lesson's warm-up slot takes them first as well.

**Only introduced material.** Evidence comes from items generated from taught
forms, so a target cannot exist before a taught form carries that piece,
tense, voice or person (`TestOnlyIntroducedDimensionsAreAssessed`).

## What deliberately did not change

- The pass rule: 70% or more, nothing else (ADR 0007). No dimension gates
  anything; none creates a mandatory session or a separate path.
- The scheduler (stages, intervals, hinted answers never promote).
- The learner's screens. The new targets appear by plain names in the
  existing review list.

## Consequences and limits

- Naming an augment or tense marker used to count as evidence for the tense;
  it now counts for the piece only. Tense evidence comes from tense
  questions, parses, transformations and typed forms.
- A piece placed where the form has none (an augment added to a present) makes
  the build wrong but is not charged to that piece: evidence is recorded only
  for kinds the form has.
- Verb-specific stems and sound-change rules are never demoted by an
  unattributable miss; they simply do not advance until produced correctly.
- A second form with the same grammatical description (the two aorists of
  ἵστημι) is never offered as a wrong choice in a transformation.
- Tests: `internal/exercise/mastery_dimensions_test.go`,
  `TestComponentMasteryUsesTheOneReviewEngine`.
