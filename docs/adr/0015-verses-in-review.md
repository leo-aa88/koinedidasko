# ADR 0015 — Verses in review

**Status:** accepted · 2026-12-17 · decided by the owner · amends ADR 0012
(review)

## Context

ADR 0012 gave the course 3,136 passages in pools by verb, tense and
morphological voice, and kept review as it was: a review planned a verse
question only for the contextual target (`ctx:voice`) and as the retry of a
missed verse question. In practice a review almost never showed a verse.
For learners at eight points of the course, 600 planned reviews each (spread
of due and weak targets, as in the tests) held **no** verse question at all:
the contextual target was rarely reached in a long due list, and with no
verse in the session there was none to miss.

Yet the verses are there from the first lesson (11 usable after it, 164 at
the end of the first section, all 3,136 at the end of the course), and the
verse questions already exist: a full parse of the highlighted verb, and one
feature of it (person and number, tense, voice). Their evidence is that of
the same questions on a bare form (ADR 0008, ADR 0011).

## Decision

### About a quarter of a review is read in the New Testament

A review or optional practice session aims to ask **a quarter** of its
questions about a verb in a verse: three of twelve. This is a goal, not a
quota. Due and weak targets, the session's length and its filter come first;
a session with too few places that can be given up, or too few verses in its
filter, has fewer.

A quarter, not more: verse questions are recognition, and review is the only
place where forms of every tense come back to be built and typed, so three
quarters stay with bare forms; and a verse takes longer to read, so a review
of twelve questions keeps about its length in time.

### Planned as before, then swapped

The review is planned first exactly as it was: the dimensions the learner is
struggling with, then due targets, then mixed reinforcement, from the same
seed. Then some of its questions are swapped for verse questions:

1. **Every other question planned for a due target that a verse can show**
   (a tense, a voice, a person and number, a cell) is asked in a verse of
   that target's pool: the one feature the target names, or a full parse
   (always for a cell). The most urgent such target keeps its bare-form
   question, with production.
2. **Then reinforcement questions**, recognition before production.
3. A question is swapped only when the verse question shows every due or
   weak target that question alone showed. Otherwise it stays.

So the session has its length, and every due target it served it still
serves. Checked over 480 reviews at eight points of the course against the
planner before this change: no session changed length, no due target that a
session tested was lost, 24 sessions tested more.

### A verse does not stand for a verb's meaning

The verb field of a parse picks a dictionary form from up to six. That is
identifying the lemma, not recalling what the verb means, which `lex:<verb>`
is about (ADR 0006). So a verse never stands in for a due `lex:` target: it
keeps its question about meaning. In deciding whether a question alone shows
a target, the verb field of a parse does not count as showing a meaning, so
a meaning question is never given up for a parse. Pieces, rules and stems
are asked of bare forms as before.

The verb field of a parse, bare or in a verse, still records evidence about
the verb as it did (ADR 0006); this decision does not change grading.

### One full parse

Of a session's verse questions about the form, at least one is a full parse:
the last verse place is kept for one, and if the places run out first a
one-feature question becomes the parse of the same verb in the same verse,
which shows everything the one feature showed. The others alternate.

### Choosing the verse

From the pools of what the learner has acquired, inside the session's filter
(`planner.versesIn`), never a verse already in the session, never one with
an editorial reading while `ctx:voice` is due (those few verses are kept for
its question). Then:

- a tense and voice the session has shown least, so that the large aorist
  pools do not dominate;
- a verb the session has shown least;
- the verse met longest ago, or never (`PlanInput.Seen`, ADR 0012);
- a person and number the session has shown least;
- a seeded draw between equals.

Over 60 reviews at the end of the course: no verse met in the previous
session comes back, 59 of 60 sessions show three different verbs, every
tense appears, the aorist has 30% of the verse questions (36% of the
verses).

### Morphology and meaning stay apart

The verse questions a review adds are the full parse and the person, tense
and voice questions, which name the form (ADR 0011). The voice question is
not asked of a shared middle/passive form. What a form means in its verse is
asked, as before, only for a due `ctx:voice` target and only on a verse with
an editorial reading; it counts toward the quarter.

### What did not change

- No new mastery dimension, exercise kind or session kind.
- Regular lessons, reading lessons and section challenges: their planners are
  untouched, and every lesson digest in `golden_test.go` is unchanged.
- Retries: a missed verse question comes back as another verse, a bare-form
  question as a bare form. The retry keeps the session's filter (fixed in the
  commit before this one: the filter was stored but not read back).
- No migration, no API change, nothing new stored.

## Consequences

- Planning a review for a learner who has finished the course takes about
  3.1 ms instead of 2.0 ms (`BenchmarkPlanReview`).
- The review digests in `golden_test.go` were rewritten.
- Verse questions in review raise the number of answers about verses, which
  makes `PlanInput.Seen` matter more in reading lessons and challenges too.

## Tests

`internal/exercise/review_verses_test.go` (`TestReviewsReadTheNewTestament`,
`TestVersesInReviewKeepEveryDueTarget`,
`TestReviewVersesPreferTheUnseenAndVary`,
`TestContextualVersesAreKeptForTheirQuestion`);
`TestReviewDrawsVersesFromThePoolOfItsTarget`; `TestRegularLessonsPlanAsBefore`;
`TestARetryKeepsTheReviewFilter`; `internal/app`
`TestARetryKeepsThePracticeFilter`.
