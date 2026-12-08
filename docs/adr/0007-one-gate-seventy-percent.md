# ADR 0007 — One gate: 70% or more. A teacher, not an examiner

**Status:** accepted · 2026-12-08 · decided by the owner

## Context

`TDD.md` §7.3 made a lesson checkpoint a conjunction of conditions: at least
80% of independent first-attempt items correct, **and** an unaided correct
answer for each required concept and each new verb, **and** one unaided
construction, one unaided recognition, and the New Testament passage where a
lesson has one.

In use this failed a learner who had reached the stated score because one
exercise category had no unaided correct answer, and the summary then quoted
the score they had met. The owner's judgement: passing a lesson should mean
"understands enough to continue", not "has mastered it". Mastery comes from
repeated exposure, and the application already has the mechanism for gaps:
adaptive review.

## Decision

1. **One gate.** A lesson is passed, and the next one opens, when **70% or
   more** of first-attempt questions are answered correctly without a hint
   (`learning.PassPercent`). Exactly 70% passes; the comparison is made in
   whole numbers (`correct × 100 ≥ scored × 70`).
2. **No category requirements.** Required concepts, new verbs, construction,
   recognition and the New Testament passage no longer block. Whatever had no
   unaided correct answer is listed on the summary as "coming back in your
   review" (`CheckpointView.Gaps`).
3. **Four outcomes**, by accuracy without help (`CheckpointView.Outcome`):

   | Accuracy | Outcome |
   | --- | --- |
   | 90–100% | Excellent |
   | 70–89% | Passed |
   | 50–69% | Needs practice |
   | below 50% | Needs reinforcement |

4. **Higher accuracy earns XP, never access.** A session at 90% or more adds
   `gamify.XPLessonExcellent` (10 XP), once per lesson.
5. **Progress is never revoked.** A lesson's status only moves forward; a later
   poor session or decayed mastery changes nothing that is unlocked.

Unchanged, and now carrying the weight the gates used to:

- The score counts only first attempts answered correctly without a hint;
  remedial retries neither count for nor against it.
- A wrong answer demotes its targets and makes them due at once; a hinted
  answer never promotes (`internal/mastery`). Review sessions draw on due and
  weak targets.
- Mastery is tracked per target, independently: each verb (`lex:`), each
  grammatical cell (`cell:` tense, voice, person and number), each tense
  (`tense:`), each voice (`voice:`) and each stem or rule concept such as a
  contraction or an irregular stem (ADR 0006). ADR 0008 adds person and
  number and each kind of piece, and grades evidence per component.

The pass mark reaches the browser from the server (`requiredScore` on a
checkpoint, `passScore` on a lesson); the frontend never hard-codes it.

## Consequences

- A learner can move on without yet having built a form unaided. The planner
  still puts construction questions in every session, and review returns to
  what was missed.
- Tests: `TestCheckpoint` (bands, exactly 70%, gaps do not block),
  `TestSeventyPercentIsTheOnlyGateAndIsNeverRevoked` (7 of 10 passes, missed
  targets are due, nothing is revoked after a poor repeat or 60 days),
  `TestXPStreakAndAchievements` (accuracy bonus), e2e journey.
