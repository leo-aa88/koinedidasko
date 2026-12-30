# ADR 0017 — A lesson on new verbs keeps to them

**Status:** accepted · 2026-12-28 · decided by the owner · amends ADR 0013
(what a regular lesson's scope is) and TDD §3.3 and §7.2 (the warm-up of
a lesson) · amended by ADR 0018 (the curriculum declares which of the two
kinds a lesson is, it is not inferred; `s1-act-5` ranges over seven verbs
again)

## Context

ADR 0013 gave a lesson's session a grammatical scope of its own. For a
regular lesson that scope was: every paradigm of the section's tense in the
focus, on any verb taught so far; a paradigm the lesson compares; the verbs
the lesson introduces, in every paradigm of the focus; and any form that
carries a concept the lesson teaches.

The owner practised "Saving and sending out" (`s3-act-6`), which introduces
σῴζω and ἀποστέλλω, and was asked about verbs and forms the lesson is not
about. Two things in the rule did it.

- **Other verbs.** The first clause holds for every lesson, so a lesson that
  introduces two verbs also had the future active of every verb taught
  before it. A quarter of the session, the warm-up, was drawn from those:
  three of the twelve questions of `s3-act-6` were on ζητέω, πιστεύω and
  λέγω. A due target on another verb could be served there, and the retry
  of a missed question on ἀποστέλλω could be a question on μένω.
- **Other paradigms.** The last clause was not held to the focus. A stem is
  shared by several tenses, so teaching γνω- in the lesson on ἔγνων
  (`s4-act-7`, aorist active) made the lesson ask γνωσθήσονται, a future
  passive. Five lessons asked paradigms their focus does not list
  (`s4-act-7`, `s4-act-11`, `s4-pas-1`, `s5-act-6`, `s5-act-7`).

## Decision

### The focus is the only declaration of paradigms

A form is in a regular lesson's scope only if its paradigm is in the
lesson's `focus` or `compare`. A concept the lesson teaches brings in the
forms that carry it inside those paradigms, never a paradigm of its own.

### Lessons about verbs and lessons about a mechanism

A regular lesson is **about particular verbs** when it introduces verbs, or
when everything it teaches is the stem (or the irregular paradigm) of one
verb. Its scope is

- the forms of the verbs it introduces;
- the forms that carry a concept it teaches (a lesson that introduces
  δέχομαι and teaches the first aorist middle shows that pattern on the
  verbs already known: the pattern is what the lesson teaches);
- in a paradigm it compares, the forms of those same verbs (the liquid
  future beside the present: κρινῶ beside κρίνω, μενεῖ beside μένει);
- the rest of a paradigm of mixed voice of which it teaches a form (εἰμί:
  ἤμην and ἤμεθα among the active forms).

No form of another verb is asked about, shown as a wrong choice, or used
for a retry.

Any other regular lesson is **about a mechanism**: a pattern, a rule, a
tense, a voice. Verbs taught earlier are the examples the mechanism is
shown on, so its scope stays what ADR 0013 made it: the paradigms of the
section's tense in the focus and the paradigms it compares, on every verb
taught so far. The lesson on the temporal augment still sets ἤκουον beside
ἐπίστευον, and the lesson on the plural endings still asks the singular.

Reading lessons, challenges and Review are unchanged.

### Headwords are not forms

The scope is about the form a question tests and the forms it shows. Two
questions also offer dictionary forms as choices: a parse asks which verb
the form belongs to, and "which Greek verb has this meaning?" offers
headwords. Those choices are the verbs taught by the lesson's place, the
lesson's own and earlier ones alike, as they were before this decision.
Offering the lesson's verbs alone would make the verb of a parse no
question at all in a lesson on one verb. The same holds for the English
meanings offered as wrong choices of "what does this verb mean?". No Greek
headword taught after the lesson is ever offered, and the form parsed and
the verb whose meaning is asked are always the lesson's.

### The planner is unchanged

The session is still planned as TDD §7.2 and ADR 0013 say: a quarter warm-up
on earlier material in the scope, a sixth on due and weak targets, the rest
on the lesson's own material, one parse. A lesson about verbs has no earlier
material in its scope, so the planner gives the warm-up places to the
lesson's material, as it always did for the first lesson of the course. A
due or weak target is served only by a form of the lesson; one the lesson
cannot serve gives up its place, and the session keeps its length. Spaced
repetition of other verbs belongs to Review.

### A lesson can practise what it teaches

Because a concept no longer brings in a paradigm, the validator refuses a
lesson that teaches a concept none of whose forms lies in the lesson's
focus: it would be taught and never asked.

## Curriculum

- `s5-act-6` teaches the imperfect and the aorist middle of τίθημι in two
  explanation steps of their own (ἐτίθην, ἐθέμην); its focus now lists
  `impf.act` and `aor.mid`. `s5-act-8` teaches the aorist passive and the
  perfect of ἀνοίγω the same way (ἠνοίγη, ἀνέῳγεν); its focus now lists
  `aor.pas` and `perf.act`. In both lessons the added paradigms admit only
  the forms those steps teach: ἵστημι and δοκέω have no forms in them.
- `s5-act-7` teaches the contraction of -όω with two imperfect
  middle/passive examples in its rule (ἐπληροῦτο, ἐπληροῦντο); its focus now
  lists `impf.mp`. μαρτυρέω, which the lesson also introduces, is practised
  in that paradigm too.
- The summary of `s1-act-5`, which introduces μένω, no longer promises
  practice "across seven verbs".
- Forms that are no longer asked in the lesson that introduces their verb,
  because the focus does not list their paradigm, are met in Review, in
  reading lessons and in challenges: the future passive of γινώσκω,
  εὑρίσκω, ἀφίημι and βάλλω; the aorist passive, future middle and future
  passive of ἵστημι and the aorist passive of τίθημι. Whether any of these
  belongs in its lesson's focus is an editorial question, not the
  generator's.

## Consequences

- 32 of the 75 regular lessons and challenges plan differently: 27 that
  introduce verbs, the three on forms of εἰμί (`s2-act-9`, `s2-mp-eimi`,
  `s3-mid-3`), the one on four perfect stems (`s5-act-3`) and `s4-pas-1`.
  No review, no challenge, no reading lesson and no other lesson about a
  mechanism changed.
- A lesson that introduces one verb in one paradigm has six forms for ten
  or twelve questions (`s1-act-5` to `s1-act-8`, `s3-act-8`, `s5-act-5`).
  A form is drilled at most twice, each time by a different kind of
  question (meaning, ending, pieces, construction, person and number,
  parse), and every such lesson still reaches its length.
- A session's questions are stored when it starts. A lesson session left
  unfinished before this change keeps the questions it was planned with;
  its retries follow the new scope. No migration: a new session of the
  lesson is planned by the new rule.

## Tests

`internal/exercise/lesson_verbs_test.go` (first practice and practising
again, unrelated targets due, retries, a lesson about a mechanism, a shared
stem, the headwords on offer, review); `scope_test.go` restates the rule
over every lesson;
`golden_test.go`; `internal/validate` `TestFocusDefinitionsKeepToTheirTense`
and the validator's `scope` checks.
