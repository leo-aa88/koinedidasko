# ADR 0016 — The voices a parse offers follow the tense the learner chooses

**Status:** accepted · 2026-12-18, amended 2026-12-19 · decided by the
owner · amends ADR 0010 (generator) and ADR 0011 (a parse names the form)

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

2. **What each tense offers**, of the names the learner has been taught,
   for a bare form and a form in a verse alike:

   | Tense chosen | Voices on offer |
   | --- | --- |
   | present, imperfect, perfect, pluperfect | active, middle/passive |
   | future, aorist | active, middle, passive |

   A parse names the form. In the four tenses where middle and passive are
   one set of forms, the form is named by the shared label alone, in a verse
   as on its own: what it means in the verse is the separate question "In
   this verse, is its meaning middle or passive?" (ADR 0011), asked where
   the verse has an editorial reading. In the future and the aorist the
   shared label is never offered.

   *Amended 2026-12-19 (owner's decision).* As first decided, a verse parse
   in those four tenses also offered "middle" and "passive" on their own,
   and accepted them, since ADR 0011 had accepted both readings in a verse.
   That set "middle" beside "middle/passive" again (ἤθελον, Galatians 4:20),
   and it graded an interpretation inside a parse. A verse parse now offers
   what a bare parse does.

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
   verb and tense is not accepted, and a voice that is not on offer with the
   verb and tense chosen is graded wrong even when a request names it (the
   page cannot send it). Each field is still graded against the form, so a
   learner who takes ἐλύθη for an imperfect can only choose an imperfect's
   voice and is marked wrong on the voice as well as the tense.

5. **"Which voice?"** asks about a form whose tense is shown, so its choices
   stay those of that tense; a paradigm of mixed voice lends none of its
   own voices to its tense (ἤμην does not make "middle" a voice of ἐποίει).

## Consequences

- A shared form now accepts the shared label only, bare (ἐποιούμεθα,
  πιστεύεται) or in a verse; the corpus's middle or passive tag for the
  token is no longer accepted in the parse. A spelling that is two forms
  keeps both: ἀγαπᾷ is "he loves" (active) and "you are loved"
  (middle/passive).
- A future or aorist form is no longer offered "middle/passive".
- A session keeps the questions it was created with until it is finished or
  left. An item stored before voice choices existed carries none, and the
  page shows its voice field unfiltered; an item stored by the first release
  of this decision keeps the choices it was given then, "middle" beside
  "middle/passive" in a verse parse included. Sessions started after the
  amended release have the new choices.
- Every golden digest was rewritten, since a parse now carries its voice
  choices. Before "εἰμί again: ἤμην and ἤμεθα" the plans are otherwise
  identical. Checked by generating every question for every form and verse
  at six points of the course: only parses and verse parses changed, and no
  accepted answer was added or lost.

## Tests

`internal/exercise`: `TestParseVoicesFollowTheChosenTense`,
`TestAVoiceNotOnOfferWithTheChosenTenseIsWrong`,
`TestTheVoicesOfEimiFollowTheChosenVerb`,
`TestEimiMiddleFormsParseAsMiddleNeverPassive`,
`TestSharedMiddlePassiveAcceptsEveryDefensibleVoice`,
`TestAVerseParseNamesTheFormWhateverTheVerseMeans`,
`TestTaughtLabelsStayAvailable`, `TestRegularLessonsPlanAsBefore`;
`frontend/src/pages/session/draft.test.ts` ("voice choices of a parse").
