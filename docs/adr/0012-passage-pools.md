# ADR 0012 — Passage pools: verse questions draw on one shared, sampled inventory

**Status:** accepted · 2026-12-10 · decided by the owner

## Context

Each "Reading … in the New Testament" lesson had four to seven fixed
passages, shown first in every session, and was topped up with whatever other
verse of the course was in scope. A section challenge closed on one of three
to seven fixed passages. No verb had more than three verses in any tense and
voice, so a learner met the same verses again and again, and verbs with more
passages were over-represented.

## Decision

### One inventory, indexed by verb, tense and morphological voice

Every passage with one highlighted, studied verb is in a **pool** keyed by
its form: verb, tense and the form's own voice (`poieo|impf|mp`). The voice is
morphological: a shared middle/passive form is in the middle/passive pool
whatever it means in its verse, and εἰμί's ἤμην is in a middle pool of its
own. A pool holds **twenty** distinct verses when the pinned text has that
many eligible ones, and all of them when it has fewer.

A verse is *eligible* for a pool when it has an indicative token of the verb
that links to a form the course teaches (`Bundle.FormForToken`, the build's
own rule; a second accent thrown back by an enclitic is not part of the
spelling). No verse is drawn from the two passages the edition prints in
double brackets, John 7:53–8:11 and Mark 16:9–20. A verse in which εἰμί is
construed with a participle is not used for a pool of εἰμί (periphrastic
constructions wait for the participles module, ADR 0010): the proposal
avoids such verses, the stretch shown for εἰμί contains no participle, and
eight verses are excluded by name in the policy.

The passages that existed keep their ids and are in the pools. New verses are
authored by verse in `content/authoring/pools/<tense>.json`: one entry per
verse or excerpt, with one original translation and the words to highlight;
the build makes one passage per highlighted word (`nt-rom-1-9-23`), so a
verse that serves two pools is written once. `content pools TENSE` proposes
the verses: the passages a pool has, then eligible verses chosen for variety
of person and number, of spelling and of book, preferring a verse that
already serves another pool. The proposal is deterministic; translations and
excerpt bounds are an editor's.

Pools are filled tense by tense. `pools/policy.json` lists the tenses
declared **complete**; for those the validator requires every place filled,
for the others it reports progress. The policy also records any eligible
verse deliberately left out, with its reason.

### Selection

All of it is a function of the session's seed and inputs; the same input
gives the same session.

- **No verse twice in a session**, judged by canonical verse reference
  (`ROM 1:9`), never by passage id or displayed reference.
- **Recency.** `PlanInput.Seen` lists the verses the learner met lately,
  newest first. A verse not on the list comes first, then the one met longest
  ago. The list is read from the learner's latest forty sessions through an
  index on (user, created) and from the keys of their verse questions; no
  snapshot is opened, nothing new is stored, and there is no mastery target
  for a verse.
- **Reading lessons** sample the pools their existing focus allows; the fixed
  passages are no longer forced in. Half the verses come from the lesson's
  own paradigm (the first of its focus), the rest from the others in turn.
  Within a paradigm the verb shown least in the session comes next, so a
  frequent verb with a full pool does not dominate; of that verb's verses,
  the least recently met, then a person and number not yet shown.
- **Contextual questions** ("middle or passive in this verse?", ADR 0011)
  are sampled apart, from the verses with an editorial reading, and take
  some of the single-feature places without adding any. Their rate is the
  one the lessons had with fixed passages (measured before the change): one
  or two a session where the lesson's own paradigm is a shared
  middle/passive one, one in about two sessions of three where such a
  paradigm is only part of its scope, none elsewhere. It does not depend on
  the size of the pools.
- **Review** plans a verse question only where it did: for the contextual
  target, and as the retry of a missed verse question. *(Amended by ADR
  0015: about a quarter of a review is now asked in verses from the pools.)* The retry comes from
  the pool of what was missed (tense, voice, person, verb), inside what the
  learner has unlocked and the filter they chose.
- **Section challenges**, the last included, keep exactly one verse question,
  the final parse. Its paradigm is drawn evenly over the challenge's whole
  scope, then a verb, then the least recently met verse. Everything before
  it is unchanged.

Regular lessons are untouched: `TestRegularLessonsPlanAsBefore` pins their
sessions to a golden file written from the planner before this change.

### Tokens that are no studied form

Of 9,378 indicative tokens of the sixty verbs, 9,366 link to a studied form.
The other twelve are listed, each with a note, in the policy, and the
validator fails on an unlisted one. Four are questions about the corpus or
the edition (Luke 19:22 κρίνω, Revelation 18:3 πέπτωκαν, Luke 10:15
καταβιβασθήσῃ, John 8:44 ἔστηκεν), checked against MorphGNT and the editions
shown by Bible Hub and left for the reviewer; seven are forms of paradigms
the course does not teach; one is a by-form. No paradigm was added, and the
corpus is unchanged.

## The inventory (2026-12-11)

367 pools, every place filled: 3,136 passages (the 136 that existed and 3,000
new ones, on 2,407 authored verses or excerpts; 2,366 newly translated).

| Tense | Pools | Places |
| --- | --- | --- |
| Present | 76 | 741 |
| Imperfect | 55 | 359 |
| Future | 76 | 515 |
| Aorist | 89 | 1,119 |
| Perfect | 55 | 341 |
| Pluperfect | 16 | 61 |

The translations are drafts by the editor's assistant in the house style,
checked mechanically (every entry against its worksheet, excerpt bounds,
opening capital from the punctuation of the pinned text, no archaic wording,
no Greek left in the English) and by sample against the Greek; they are
unreviewed like the rest of the content. What the drafting turned up is in
the open questions `q-pools-unlinked-tokens` and `q-pools-flagged-forms`.

## Consequences

- One migration: an index, `idx_learning_sessions_user_created`.
- The bundle grows with each tense (about 3 KB a passage). Measurements are
  in `docs/ACCEPTANCE_MATRIX.md`.
- New shared middle/passive verses carry no contextual reading (ADR 0011):
  they are parsed, not asked about their meaning.
- The reference sites named by the owner (Blue Letter Bible, Bible Hub,
  MorphGNT) are consulted by hand for single forms; none is a source of the
  content, and none is fetched in bulk or at run time.

## Tests

`internal/exercise/pools_test.go`, `golden_test.go`, `bench_test.go`;
`internal/validate/pools_test.go`; `internal/app`
`TestVerseQuestionsKnowWhatTheLearnerMetLately`.
