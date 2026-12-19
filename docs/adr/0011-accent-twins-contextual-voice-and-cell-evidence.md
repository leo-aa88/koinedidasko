# ADR 0011 — The accent as a letter, reading a shared form in context, and what a parse proves

**Status:** accepted · 2026-12-09 · decided by the owner

## Context

A review of grading and mastery found four places where the course was more
lenient, or less exact, than what it teaches.

1. A typed answer with the right letters was accepted whatever its accents. In
   nine pairs of forms the accent is the whole difference: the present and the
   future of μένω and κρίνω in four persons (μένει, "he remains"; μενεῖ, "he
   will remain"), and ἐπλήρου against ἐπληροῦ. The lesson on the liquid future
   teaches exactly that contrast; the grader accepted either for the other,
   and recognition questions treated each pair as one spelling.
2. Every shared middle/passive form of a non-deponent verb was glossed as a
   passive, including ποιέω, whose five indicative tokens of those forms in
   the New Testament are all used as middles, and δύναμαι, whose present and
   imperfect were not marked as middle in form with an active meaning.
3. A verse parse said "as it is used in this passage" and then accepted the
   shared label and both readings in every verse. Context was mentioned in
   feedback and never assessed; morphology and interpretation were one blur.
4. A parse credited the grammatical cell (tense, voice, person and number)
   from person and number alone, so a learner who called ἐλύομεν a present
   was recorded as knowing the imperfect active "we".

## Decision

### 1. An accent that makes another form is not forgiven

Accent tolerance is unchanged, with one exception. A typed answer whose
letters are right is wrong if it is accented like **another real form of the
same verb**; the feedback names that form, and the miss is charged to the
dimension in which the two differ (tense, or voice), never to the verb.

- Only the accented syllable is compared (`greek.StressKey`): an acute for a
  circumflex, or a missing breathing, is still a slip. A learner with a
  one-accent keyboard still says which form they mean.
- **An accepted spelling always wins.** Text accented where any accepted
  spelling of the asked form is accented is never taken for another form, and
  an accepted spelling is never listed as "another form" of an item.
- Text with no accent at all is given the benefit of the doubt, as before.
- Recognition follows: two forms are the same word only if they are spelled
  alike accents included (`Bundle.Homographs`, `sameSpelling`). The tense of
  μένει can be asked, and μενεῖ may stand beside it as a choice.
- The validator checks every typed item: each accepted spelling grades as
  exactly right, and no other form of the verb is accepted.

### 2. Glosses of ποιέω and δύναμαι

The present and imperfect middle/passive of ποιέω are glossed as the middle
("I am making for myself"), with a note on ποιοῦμαι with a noun of action, and
δύναμαι is middle in form with an active meaning in every tense. These are
editorial statements about two verbs. **No rule is derived from them:** a
corpus tag of "middle" is the corpus's analysis of a token, it does not say
what else the form can mean, and nothing in the build or the validator
excludes a passive reading on the strength of a tag.

### 3. Parsing and reading in context are two competences

- **A parse names the form.** The verse parse now says "Parse the form of the
  highlighted word." For a shared form the label middle/passive and both
  readings are right in every verse, as for a bare form; each credits
  `voice:mp` and the cell.

  *Amended 2026-12-18 (owner's decision).* A bare form has no verse, so
  nothing tells a middle from a passive. A parse of a bare form in a tense
  whose middle and passive are one set of forms (present, imperfect,
  perfect, pluperfect) offers **active** and **middle/passive** only, for its
  active and its middle/passive forms alike, so the choices do not give the
  voice away. "Middle" and "passive" are no longer offered there on their
  own, even once they have been taught (by εἰμί's ἤμην, by the future and
  the aorist). The voice question of such a tense likewise no longer offers
  "middle" because ἤμην has taught it. A verse parse still offers all three
  and accepts them as above. The future and the aorist, whose middle and
  passive are separate forms, and the imperfect of εἰμί (ADR 0010) keep
  their own choices (`gen.parseVoices`).
- **What the form means in a verse** is a separate question ("In this verse,
  is its meaning middle or passive?", the `use` variant of the verse
  question). Its evidence is one target of its own, `ctx:voice`, in the one
  review scheduler. A contextual mistake never touches voice, cell, tense or
  verb; a parse gives no evidence about interpretation.

### 4. An interpretation question needs an editor

The question is generated only for a verse that carries an explicit
**editorial reading** (`reading` in `passages.json`: `mid`, `pas` or `either`,
with a reason a learner can follow, shown after answering). The corpus tag is
never used as a reading and never copied into one by the build; it is recorded
beside the reading so that a reviewer sees a difference, which is reported and
allowed. A reading is accepted only on a shared form of a verb that has both
readings. A verse recorded as `either` is not graded; its parse feedback says
that both can be defended.

Sixteen verses have a reading (thirteen passive, three middle), all
unreviewed. Verses whose reading can be argued (1 Corinthians 15:13
ἐγήγερται, Luke 16:20 ἐβέβλητο) have none and are not asked about; they are
open questions for the reviewer. None is recorded as `either`.

### 5. The cell needs all four

In a parse and a verse parse the cell is right only when tense, voice, person
and number are all right, and wrong otherwise (`exercise.OnCell`). The verb is
not part of the cell. "Who is the subject?" is evidence about person and
number only, and a due cell is reviewed by a question that shows the cell.
Stored mastery is not rewritten; it corrects itself with new answers.

## Not done

- No verb, paradigm or lesson was added, and no lesson's focus was changed.
  Two verses of ποιοῦμαι (Romans 1:9, Luke 5:33) join the six passages of the
  existing lesson "Reading the imperfect middle/passive in the New Testament",
  whose focus already includes the present middle/passive.
- Verses of τίθημι's aorist middle (ἔθετο) were considered and **not** added:
  no reading lesson after τίθημι is taught has the aorist middle in its focus,
  and widening a lesson's focus is a change of curriculum.
- Choice questions among real forms still credit the cell when one wrong
  choice differs from the answer in any dimension (ADR 0008). Only parsing
  was in scope.

## Tests

`internal/exercise/accent_test.go`, `context_test.go`,
`TestTheCellNeedsTenseVoicePersonAndNumber`; `internal/greek`
`TestStressKeyKeepsOnlyTheAccentedSyllable`; `internal/validate/reading_test.go`;
`internal/app` `TestAContextualMisreadingIsTrackedApartFromMorphology`.
