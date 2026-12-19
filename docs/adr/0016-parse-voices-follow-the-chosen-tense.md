# ADR 0016 — The voices a parse offers follow the tense the learner chooses

**Status:** accepted · 2026-12-18 · decided by the owner · amends ADR 0010
(generator) and ADR 0011 (a parse names the form)

## Context

A parse asks the verb, tense, voice, person and number of a form. Its voice
field offered every voice name the learner had been taught, whatever the
form and whatever tense it was in. Once εἰμί's ἤμην had taught "middle",
and the future and the aorist "passive", every parse offered active, middle,
passive and middle/passive. Three things were wrong with that:

- ἤμην, which the course labels middle because εἰμί has no passive, was
  parsed against "middle" and "middle/passive" side by side, and the
  shared label overlapped the right answer.
- A bare present or imperfect middle/passive form such as ἐποιούμεθα was
  offered "middle" and "passive" on their own, though with no verse nothing
  tells the two apart.
- A future or aorist form was offered "middle/passive", a label that is
  never right in those tenses: their middle and passive are separate forms
  (λύσομαι and λυθήσομαι, ἐλυσάμην and ἐλύθην).

The first two were corrected the same day by choosing the voices from the
form's own tense. That made the choices hint at the answer: seeing
"middle/passive" told the learner the tense was not the future or the
aorist.

## Decision

1. **The voices go with the tense the learner chooses.** A parse sends, for
   every tense taught, the voices on offer with it (`Prompt.VoiceChoices`).
   The page shows the voice field once a tense is chosen, with that tense's
   voices only; changing the tense clears a voice the new tense does not
   offer, and a single voice on offer is filled in. Every parse in a session
   carries the same choices for each tense, so they say nothing about which
   form is asked.

2. **What each tense offers**, of the names the learner has been taught:

   | Tense chosen | Bare form | Form in a verse |
   | --- | --- | --- |
   | present, imperfect, perfect, pluperfect | active, middle/passive | active, middle, passive, middle/passive |
   | future, aorist | active, middle, passive | active, middle, passive |

   In the four tenses where middle and passive are one set of forms, a bare
   form is named by the shared label alone. In a verse the shared label and
   both readings stay right, as ADR 0011 decided; what the form means in the
   verse remains a separate question. In the future and the aorist the
   shared label is never offered.

3. **The imperfect of εἰμί goes with the verb as well.** Once ἤμην's voice is
   taught, εἰμί with the imperfect offers active, middle and passive (ADR
   0010): passive is the voice εἰμί does not have. The parse sends this as
   an entry for the verb and the tense together, whenever εἰμί is one of
   the verbs on offer, right or not, so it gives away neither the verb nor
   the tense. Before that lesson εἰμί's imperfect offers what any imperfect
   does.

4. **The server stays the authority.** The page only filters what it shows.
   Grading is unchanged in kind: an answer is right when it matches an
   accepted reading, and a reading whose voice is not on offer with its
   verb and tense is not accepted. Each field is still graded against the
   form, so a learner who takes ἐλύθη for an imperfect can only choose an
   imperfect's voice and is marked wrong on the voice as well as the tense.

5. **"Which voice?"** asks about a form whose tense is shown, so its choices
   stay those of that tense; a paradigm of mixed voice lends none of its
   own voices to its tense (ἤμην does not make "middle" a voice of ἐποίει).

## Consequences

- A bare shared form now accepts the shared label only (ἐποιούμεθα,
  πιστεύεται). A spelling that is two forms keeps both: ἀγαπᾷ is "he
  loves" (active) and "you are loved" (middle/passive).
- A future or aorist form is no longer offered "middle/passive".
- An item stored before this change carries no voice choices; the page then
  shows its voice field unfiltered, as before.
- Every golden digest was rewritten, since a parse now carries its voice
  choices. Before "εἰμί again: ἤμην and ἤμεθα" the plans are otherwise
  identical. Checked by generating every question for every form and verse
  at six points of the course: only parses and verse parses changed, and no
  accepted answer was added or lost.

## Tests

`internal/exercise`: `TestParseVoicesFollowTheChosenTense`,
`TestTheVoicesOfEimiFollowTheChosenVerb`,
`TestEimiMiddleFormsParseAsMiddleNeverPassive`,
`TestSharedMiddlePassiveAcceptsEveryDefensibleVoice`,
`TestAVerseParseNamesTheFormWhateverTheVerseMeans`,
`TestTaughtLabelsStayAvailable`, `TestRegularLessonsPlanAsBefore`;
`frontend/src/pages/session/draft.test.ts` ("voice choices of a parse").
