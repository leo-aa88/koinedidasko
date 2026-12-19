# ADR 0010 — εἰμί follows the corpus: one mixed paradigm, and attestation kept apart from annotation

**Status:** accepted · 2026-12-09 · decided by the owner

## Context

εἰμί is a defective verb. In the pinned New Testament it has a present (1,428
indicative tokens, all tagged active), an imperfect (433 tagged active; 22
tagged middle: ἤμην 15, ἤμεθα 5, ἦσθα 2) and a future (186, all middle). It
has no aorist, perfect or pluperfect.

The course taught the three tenses in the right subsections but modelled the
whole imperfect as one *active* paradigm with a paradigm-wide switch that let
its forms match middle tokens as well. As a result ἤμην was labelled
"imperfect active", ἤμεθα and ἦσθα were only hidden alternative spellings of
ἦμεν and ἦς, a learner who parsed ἤμην as middle was marked wrong, and the
imperfect middle/passive subsection had nothing on εἰμί. The same switch let
ἐξήρχοντο absorb one token the corpus tags active (John 8:9).

## Decision

1. **No paradigm the text does not have.** εἰμί keeps exactly its three
   paradigms. Nothing is supplied for the aorist, perfect or pluperfect, and
   the present middle/passive subsection says in a sentence that εἰμί has no
   such forms. Periphrastic constructions (εἰμί with a participle) wait for a
   participles module; no verse used for εἰμί contains one.

2. **One paradigm, voice per form.** The imperfect of εἰμί stays a single
   paradigm (`eimi.impf.act`). A paradigm may give individual spellings a
   voice of their own (`formVoices`): ἤμην and ἤμεθα are **middle**, never
   middle/passive, so nothing can be read as passive. Where a cell then has
   two forms of different voice (ἦμεν, ἤμεθα) each is a form; `ParadigmKey`
   is the paradigm's, so lessons, focus lists and the verb page keep the
   paradigm together.

3. **Voice is taught where its morphology is.** ἤμην stays in the imperfect
   active lesson as a word, "I was": meaning, person and tense. Its voice is
   not asked, named in a prompt or counted as evidence until the new lesson
   "εἰμί again: ἤμην and ἤμεθα" in the imperfect middle/passive subsection
   (`Form.VoiceConceptID`), which also introduces ἤμεθα beside ἦμεν and ends
   on a real verse (1 Corinthians 13:11, Ephesians 2:3, Romans 7:5). The
   forms keep the meaning "to be".

4. **Attestation is not annotation.** Whether a spelling occurs in the text is
   a fact; the voice tag on it is an analysis. A form answers to the corpus
   cells of its own voice. A spelling the corpus tags otherwise must carry a
   per-spelling `annotationOverrides` entry with a reason; the corpus is
   never edited, the form counts as attested, and the override is written
   into the bundle, the build audit and the validator's report. The
   paradigm-wide switch is removed. Two overrides exist:

   | Spelling | Corpus tag | Course | Why |
   | --- | --- | --- | --- |
   | ἦσθα (2×) | middle | active | an older active by-form of ἦς; -σθα is not a middle ending (owner's editorial decision) |
   | ἐξήρχοντο (1×, John 8:9) | active | middle/passive | -οντο is a middle/passive ending; the token in Acts 8:7 is tagged middle |

   The validator recounts every attested form from the corpus extract under
   any voice, requires the count to match, and fails on an undeclared
   disagreement, a needless or stale override, or an attested form recorded
   as unattested.

5. **Generator.** A parse accepts exactly the form's voice (the shared label
   middle/passive still accepts middle and passive). A voice question never
   offers a label that overlaps the right one. A transformation must change
   the meaning, so ἦμεν and ἤμεθα are never turned into each other, and two
   choices that say the same thing are never offered side by side.

   *Amended 2026-12-18 (owner's decision).* A parse used to offer every voice
   name taught so far, so ἤμην was parsed against "active, middle,
   middle/passive": the shared label overlapped the right answer. Once the
   voice of ἤμην is taught, every voice choice on a form of a paradigm of
   mixed voice (only the imperfect of εἰμί has one) is **active, middle,
   passive**, in a parse, a verse parse and a "which voice?" question alike.
   Passive is the voice εἰμί does not have, which is what the lesson teaches.
   The choices are the same for ἦν as for ἤμην, so they do not hint which
   is asked. In a parse they go with εἰμί and the imperfect as the learner
   chooses them (ADR 0016). Before that lesson the active forms are parsed
   against what any imperfect offers (`gen.mixedVoice`, `gen.parseFields`).

   *Amended 2026-12-19.* Point 3 was not kept everywhere: before its lesson
   the hint of "Which Greek form says this?" asked for "the imperfect
   middle", and the feedback and the explanation of a wrong or mistyped
   choice called ἤμην, ἤμεθα and εἰμί's future forms middle. Every text a
   learner reads now names a form's voice only once that voice and its
   name are taught (`gen.voiceNamed`); before, it gives the tense, person
   and number. Test: `TestEimiMiddleIsNotNamedBeforeItsLesson`.

6. **A lesson added in front of one already opened.** `statusOf` keeps a
   lesson open once the learner has a progress row for it. Rows are created
   only for lessons that were unlocked at the time, so this cannot open
   anything early; a lesson never opened still waits for its predecessor.

## Consequences

- The form id of ἤμην changes from `eimi.impf.act.1sg` to
  `eimi.impf.mid.1sg`; ἤμεθα becomes `eimi.impf.mid.1pl`. Stored sessions keep
  their own snapshots and are unaffected.
- Learners who have passed the reading lesson of the imperfect middle/passive
  subsection see the new lesson as an optional gap behind them.
- Tests: `internal/exercise/eimi_test.go`,
  `internal/validate/annotation_test.go`, `TestSlotGroupsSplitASlotByVoice`,
  `TestAStartedLessonStaysOpenWhenALessonIsAddedBeforeIt`,
  `TestEimiImperfectIsOneTableOnTheVerbPage`.
