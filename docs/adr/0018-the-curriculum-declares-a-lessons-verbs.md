# ADR 0018 — The curriculum declares which verbs a lesson practises

**Status:** accepted · 2026-12-29 · decided by the owner · amends ADR 0017
(how a lesson about its own verbs is told from one about every verb)

## Context

ADR 0017 stopped lessons on new verbs from asking about other verbs. It told
the two kinds of lesson apart by inference: a lesson that introduces verbs,
or teaches nothing but stems, was about those verbs. Two things were wrong.

- **The inference is not always true.** `s1-act-5` introduces μένω and was
  written to "mix every person and number across seven verbs". The rule cut
  it to μένω alone, and its summary was rewritten to match. The curriculum
  had been bent to fit an assumption of the engine.
- **The first lesson of the future had two verbs.** This is older than ADR
  0017 and has another cause. At `s3-act-1` twenty verbs are known, but only
  πιστεύω and ἀκούω have a future that needs nothing beyond the σ. γράψω,
  βλέψω, πέμψω and δοξάσω need the rule for σ after a consonant, which was
  taught one lesson later, so ten questions were made from six forms.

## Decision

### The curriculum says what is practised; the engine says how

Every regular lesson declares `verbs`:

- `"own"`: the verbs it introduces and the forms that carry a concept it
  teaches. No other verb is asked about. This is the scope ADR 0017 gives a
  lesson about particular verbs.
- `"taught"`: every verb taught by the lesson's place, its own included, in
  the paradigms the lesson declares. This is the scope ADR 0017 gives a
  lesson about a mechanism.

The declaration is mandatory. The build and the validator refuse a regular
lesson without one, or with another value, and refuse one on a reading
lesson or a challenge, whose scope is its focus. The engine has no default:
an undeclared lesson has nothing in scope.

Two values are enough. Lessons differ in purpose in more ways than two
(vocabulary, a new mechanism, consolidation, the forms of one verb), but the
engine has one question to ask, and those purposes give it two answers.

Everything else in ADR 0017 stands: the focus is the only declaration of
paradigms, headwords are not forms, and the planner is unchanged. So does
ADR 0013: a lesson revisited is the lesson it was. Practising more widely
with everything learned since is what Review is for.

### Curriculum

- 39 lessons declare `own` and 30 `taught`. All but `s1-act-5` declare what
  ADR 0017 inferred for them.
- `s1-act-5` declares `taught`, and has its summary back.
- `rule:stop-sigma` (ψ, ξ and the vanishing dental) moves from `s3-act-2` to
  `s3-act-1`, with the worked example γράψω and the question on πέμψω. The
  explanation is unchanged. The first lesson then has six verbs: πιστεύω,
  ἀκούω, γράφω, βλέπω, πέμπω, δοξάζω. It teaches a tense, a rule and the
  singular, as the first lesson of the imperfect does. `s3-act-2` is about
  the plural, with διδάξω and ἕξω, whose stems it teaches. Contract verbs
  and liquid futures wait for their own lessons, as before.

### A concept that moves is still taught

What a learner has been taught is recorded step by step. One who had passed
`s3-act-1` and not yet reached the rule in `s3-act-2` would have found it in
neither lesson, and no form that needs it (ἔγραψα too) would ever have been
asked. So a lesson opens with the explanation of any concept that an earlier,
passed lesson teaches now and the learner was never shown
(`Service.stepsFor`). It is a step like any other: practice waits for it.
Nothing is granted without being shown, and no migration is needed.

The same holds for a lesson already passed, `s3-act-1` itself included.
Passing a lesson counts as having seen its steps, except the explanation of a
concept the learner was never taught: that step was added since. It is shown
before the lesson is practised again, or the practice would still be about
the two verbs that need no rule. The lesson stays completed and nothing after
it is locked.

### Too few verbs is reported

The validator warns (`variety`) when a `taught` lesson has forms of fewer
than four verbs although more are known.

### Pinned sessions change only by name

`go test ./internal/exercise -run TestRegularLessonsPlanAsBefore -update`
now needs `-changed` with the ids of the sessions meant to change, and
writes the golden file only if exactly those differ.

## Consequences

- Three of 87 pinned sessions change: `s1-act-5`, `s3-act-1`, `s3-act-2`.
  The digest of `s1-act-5` is the one it had before ADR 0017.
- `s1-act-6` and `s1-act-7` stay on λαλέω and ἀγαπάω, the only verbs that
  show their contraction at that point. Widening either is now one word in
  the curriculum, and an editorial decision.
- A lesson session left unfinished keeps the questions it was planned with.

## Tests

`internal/exercise/declared_verbs_test.go` (the scope alone, and the spread
of the questions over it, separately); `scope_test.go`,
`lesson_verbs_test.go`, `golden_test.go`; `internal/validate/scope_test.go`;
`internal/authoring/scope_test.go`; `internal/app`
`TestAConceptMovedIntoAPassedLessonIsStillTaught`.
