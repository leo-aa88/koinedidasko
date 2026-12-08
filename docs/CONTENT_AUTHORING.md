# Content authoring

The curriculum is static, versioned JSON. Authors edit `content/authoring/`;
the build compiles it, together with the corpus extracts in `content/corpus/`,
into the immutable bundle in `content/bundle/`, which is embedded in the server.
Never edit `content/bundle/` or `content/corpus/` by hand.

```
content/
  sources.lock.json          pinned corpora: URL, commit, SHA-256, role per file
  ATTRIBUTION.md
  authoring/                 hand-authored (edit these)
    lexicon.json             60 verbs: id, lemma, section, corpus lemma mapping
    verbs/s1.json … s6.json  glosses, notes, paradigms (explicit spellings + pieces)
    concepts.json            explanations of tenses, voices, patterns, rules
    passages.json            NT passages: verse, excerpt bounds, target, translation
    pronouns.json            subject pronouns the NT lacks (αὐταί), each with a note; attested ones come from the corpus
    curriculum/s1.json … s6  sections → voice subsections → lessons
    templates.json           the 12 exercise kinds
    editorial-review.json    reviewer approvals and open linguistic questions
    release.json             content version, release status, conventions
  corpus/                    derived by `content import` (do not edit)
  bundle/                    compiled by `content build` (do not edit)
```

## Commands

| Command | Network | What it does |
| --- | --- | --- |
| `make content-fetch` | yes | downloads the pinned files into `.corpus-cache/` and verifies checksums |
| `make content-import` | no | recounts all 60 lemmas, extracts every token of those verbs, the verses named in `passages.json` and the subject pronouns (`pronouns.json`: the nominative forms of ἐγώ, σύ and αὐτός), writes `content/corpus/` and an import audit |
| `make content-build` | no | compiles the bundle; fails with **all** problems found |
| `make content-validate` | no | strict validation, writes `content/bundle-validation.json` |
| `make content-release-gate` | no | the production gate (also requires editorial approval) |
| `go run ./cmd/content preview [--seed N] <lesson-id>` | no | prints the session a learner would get, with the answer key |

Adding a passage needs `content-import` (and therefore the corpus cache)
because verse text is always taken from the corpus, never typed.

## Adding or changing a verb paradigm

```json
{"key": "aor.act", "pattern": "aor1.act", "aug": "ἐ", "stem": "γραφ",
 "forms": "ἔγραψα ἔγραψας ἔγραψε(ν) ἐγράψαμεν ἐγράψατε ἔγραψαν"}
```

- `forms`: six slots, 1sg 2sg 3sg 1pl 2pl 3pl. `-` is a deliberate gap.
  `a/b` lists real variants (the first is displayed). `(ν)` marks movable ν.
  `x@a` gives a second-aorist cell the α endings (εἶπαν).
- Pieces: `pre`/`preFrom` (prefix as written / its full shape), `aug`, `redup`,
  `stem`, `stemPl`, `head` (fused augment/reduplication + stem, e.g. `ἠκου`),
  `stemFrom` + `stemRule`/`stemNote` (a stem change shown as a step).
- `pattern`: one of the patterns in `internal/authoring/patterns.go`
  (`whole.<tense>.<voice>` for an irregular paradigm taught as whole words).
- `stemConcept`: required for irregular (`whole.*`) paradigms and for
  unpredictable stems; its explanation is the paradigm's `note`. A lesson must
  list it under `teaches` before the forms can be practised.
- `sense`: `active` for middle/passive forms with active meaning; `en` gives six
  explicit English glosses when the templates do not fit.

The build then:

1. proves the pieces and rules spell the authored form;
2. requires at least one attested cell (or a written `unanchored` reason);
3. requires every NT-attested spelling of the paradigm to equal an authored
   spelling or variant, or to be listed under `ignore` with a reason;
4. marks each form `attested` (token, references, count) or `paradigm`.

Read the error list; it names the verse of every mismatch.

## Adding a lesson

```json
{"id": "s4-act-5", "title": "…", "summary": "…",
 "lexemes": ["…"], "teaches": ["pat:aor2.act:sg", "stem:lambano.aor"],
 "worked": ["lambano.aor.act.1sg"], "focus": ["aor.act", "impf.act"], "items": 14,
 "guided": [{"prompt": "…", "options": ["…"], "answer": 1, "why": "…"}],
 "capstones": [{"passage": "cap-s4-act-1"}]}
```

Rules the validator enforces: at most what was taught may be tested; a
concept's prerequisites are taught earlier; every verb is introduced exactly
once, in its own section; each voice subsection ends in a lesson with at least
two capstone passages; every required concept gets at least two independent
items per session; every session has recognition and production; sessions
differ between seeds; no item has a second correct option.

## Editorial review

`editorial-review.json` is the only place approvals live. The build enumerates
every review unit (60 verb cards, 369 paradigms, 131 passages, 145 concepts,
88 lessons) as `unreviewed`. A reviewer's entry looks like:

```json
{"id": "paradigm:lyo.aor.act", "status": "approved", "reviewer": "Full Name, credentials", "date": "2027-01-15", "notes": ""}
```

An approval without a reviewer and date is a validation error. Open questions
are closed by setting `"status": "closed"` after the reviewer has ruled.
When all units are approved and all questions closed, set
`"releaseStatus": "released"` and a new `contentVersion` in `release.json`,
rebuild, and run `make content-release-gate`.

**Never record an approval that a qualified reviewer did not give.**

## Updating a corpus

Change `revision` in `sources.lock.json`, blank the `sha256` values, run
`go run ./cmd/content fetch --pin`, then import, build and validate. Review the
diff of `content/corpus/frequency.json` and the build errors (new attestations
can contradict authored forms). Corpus updates go in their own pull request.
