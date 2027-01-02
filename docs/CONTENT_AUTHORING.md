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
    passages.json            NT passages: verse, excerpt bounds, target, translation, optional contextual reading
    pronouns.json            subject pronouns the NT lacks (αὐταί), each with a note; attested ones come from the corpus
    curriculum/s1.json … s7  sections → voice subsections → lessons
    participles/<key>.json   participles of a pattern, by verb: cells and spellings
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

## Participles

ADR 0019. `content/authoring/participles/pres.act.json` lists, for each verb,
the cells of its present active participle that the New Testament text has,
written `gender.case.number` (`m.nom.sg`). One verb is the `model`; it alone
has all 24 cells, the unattested ones marked as regular forms.

- The stem comes from the verb's own `pres.act` paradigm. The build proves
  each spelling from stem and ending (`nominalPatterns` in
  `internal/authoring/participles.go`) and refuses one that does not fit.
- Author only cells the text attests. The validator checks each against the
  corpus; a vocative counts as the nominative it is spelled as.
- The other cells a spelling can be (`alsoCells`) are derived from the
  endings. Never write them.
- In a lesson the paradigm is `ptcp.pres.act`, in `focus` and `compare`; the
  pool file is `pools/ptcp.pres.json`.
- A section with `"mood": "participle"` teaches participles. `"draft": true`
  exempts it from the ten verbs and the challenge, and keeps the bundle from
  being released. Learners are not served a draft; set `KOINE_SHOW_DRAFTS=1`
  in `.env` to see it locally.
- The article table comes from the corpus (`content/corpus/article.json`).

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
- `formVoices` and `voiceConcept`: for a paradigm of mixed voice. `formVoices`
  maps a spelling, as written in `forms`, to a voice other than the paradigm's
  (εἰμί's imperfect: `{"ἤμην": "mid", "ἤμεθα": "mid"}`). The form stays in this
  paradigm; do not author a second paradigm for it. `voiceConcept` names the
  concept, taught by a lesson, after which the voice of those forms is asked.
  The only form of a cell (ἤμην) is practised as a word from the paradigm's
  own lesson; a second form of a cell (ἤμεθα beside ἦμεν) is introduced by the
  voice lesson.
- `annotationOverrides`: `[{"spelling", "corpusVoice", "reason"}]`, for a
  spelling the corpus tags with a voice the course deliberately does not follow
  (ἦσθα, tagged middle, is taught as an active by-form of ἦς). The corpus is
  never edited. The form counts as attested, the override is written into the
  bundle and the build audit, and the validator reports it. An override that is
  not needed, has no reason, or matches no corpus token is an error. There is
  no paradigm-wide way to accept another voice (ADR 0010).
- `sense`: `active` for middle/passive forms with active meaning; `en` gives six
  explicit English glosses when the templates do not fit.

The build then:

1. proves the pieces and rules spell the authored form;
2. requires at least one attested cell (or a written `unanchored` reason);
3. requires every NT-attested spelling of the paradigm to equal an authored
   spelling or variant, or to be listed under `ignore` with a reason;
   a form answers to the corpus cells of its own voice (middle/passive answers
   to both), and any other tag needs an `annotationOverrides` entry;
4. marks each form `attested` (token, references, count) or `paradigm`.

Read the error list; it names the verse of every mismatch.

## A lesson's grammatical scope

`focus` lists the paradigms a lesson practises, and it is the only place
that does: a form is asked in a lesson only if its paradigm is in the
lesson's `focus` (ADR 0013, ADR 0017). Inside those paradigms, what is asked
depends on `verbs`, which every regular lesson declares (ADR 0018). There is
no default: the build and the validator refuse a lesson without it. Reading
lessons and challenges do not take it; their scope is the focus.

- `"verbs": "own"` is for a lesson **about particular verbs**: it introduces
  them (`lexemes`), or teaches their stems. It asks about the verbs it
  introduces, in every paradigm the focus lists (a verb met in the aorist
  section is new in the present too), and about the forms that carry a
  concept it teaches. No form of another verb is asked about, offered as a
  wrong choice or used for a retry. (The headwords offered in a parse's
  verb field are the verbs taught so far.)
- `"verbs": "taught"` is for a lesson **about a mechanism** (a pattern, a
  rule, a tense, a voice), or one that mixes a new verb with the earlier
  ones, as `s1-act-5` does. It asks about every verb taught so far, its own
  included, in the paradigms of the section's tense.

Declare what the lesson is for, and leave its text alone: if the practice
does not match the summary, the declaration is what is wrong.

A verb is asked only in forms whose every rule and stem has been taught, so a
`taught` lesson can still be short of verbs. The validator warns (`variety`)
when one has fewer than four and more are known: teach the rule that holds
the others back there, or earlier. Moving a concept to an earlier lesson is
safe for learners who have passed it: they are shown it at the head of their
next lesson.

The focus keeps to the section's tense. A paradigm of another tense is in
it in two cases only:

- the lesson **introduces verbs**: those verbs are practised in every
  paradigm the focus lists;
- the lesson **explicitly compares** the two (its concept text or summary
  says so): list the paradigm in `focus` and again in `compare`. A lesson
  with `taught` then asks every taught verb in it; one with `own` asks its
  own verbs.

The build refuses a focus that reaches into another tense otherwise. A
reading lesson or a challenge introduces no verbs, so every other tense in
its focus is declared in `compare`; the section challenges declare none.

A concept in `teaches` brings no paradigm with it. A stem serves several
tenses, and teaching it does not put all of them into the lesson: only the
paradigms in the focus. So **list in `focus` every paradigm the lesson
teaches**. The validator refuses a lesson that teaches a concept none of
whose forms is in its focus. Add a paradigm because the lesson teaches it
(an explanation step is about it), never to make a session longer or the
validator quiet: places that the scope cannot fill go to in-scope material.

## The table of a pattern

The step that explains a pattern, a contraction rule or an irregular
paradigm shows a conjugation table (ADR 0014). There is nothing to author
for it: `make content-build` chooses the model paradigm and writes it to the
concept as `modelParadigmId`, and the server fills the table from the forms
of that paradigm which the lesson has taught.

- The model is a paradigm that carries the concept and is complete where it
  is needed: three singular persons at the lesson of the `:sg` half, six at
  the lesson of the `:pl` half, the same verb for both. The build prefers
  the verb of the concept's `example`, then the verbs of the lesson's
  `worked` examples. To show another verb, change the `example` of the
  concept or the worked examples of the lesson; do not edit the bundle.
- The build fails if no paradigm qualifies, which means the lesson explains
  endings that no verb taught by then has in full. Fix the curriculum, not
  the table.
- The last paragraph of a pattern's explanation (the generated "Singular
  endings: …") is not shown in the lesson; the table says it. Keep the
  authored prose about what the endings are and why.
- The column shows the pieces as the decomposition has them. If a table
  looks wrong, the decomposition is what to look at.

## Passage pools

Verse questions draw on pools: every passage with one highlighted, studied
verb, by verb, tense and the form's own voice (ADR 0012). A pool holds twenty
distinct verses, or every eligible verse when the text has fewer. The
passages of `passages.json` are in the pools under their own ids; further
verses are authored by tense in `pools/<tense>.json`:

```json
{"verse": "JHN 6:17", "from": "JHN 6:17!11", "to": "JHN 6:17!21",
 "targets": ["JHN 6:17!14", "JHN 6:17!17"],
 "translation": "And darkness had already come, and Jesus had not yet come to them,"}
```

1. `go run ./cmd/content pools --out /tmp/sheet.json plup` writes the verses
   that would fill the pools of a tense, each with its words numbered and the
   words to highlight. The choice is deterministic: what a pool has, then
   variety of person and number, of spelling and of book, and verses that
   already serve another pool first.
2. For each verse write an original translation in the style of the others
   (never a published one), and `from`/`to` when only a clause of a long
   verse is shown. One entry may highlight several words; the build makes
   one passage per word, named after the verse and the word's place
   (`nt-jhn-6-17-14`).
3. `make content-import content-build content-validate`. When every pool of
   the tense is full, add the tense to `complete` in `pools/policy.json`; the
   validator then fails if a place is empty.

`pools/policy.json` also holds `exclusions` (an eligible verse left out of a
pool, with the reason) and `unlinked`: every indicative token of a course
verb that is no studied form, classed as `variant`, `corpus` (a question
about the corpus or the edition, for the reviewer) or `excluded` (a paradigm
the course does not teach). The validator fails on an unlisted one.

Two rules narrow what a pool takes. No verse of the passages the edition
prints in double brackets is used (John 7:53–8:11; Mark 16:9–20). And a verse
in which εἰμί is construed with a participle is not used for a pool of εἰμί:
`content pools` takes one only when a pool has nothing else, the shown
stretch of an εἰμί verse contains no participle, and a periphrastic verse is
excluded in the policy with its reason. Do not
add a contextual `reading` to a pool verse unless you can justify it (next
section); without one the verse is parsed and nothing more.

## A contextual reading of a verse

A passage whose highlighted verb is a shared middle/passive form may carry the
course's reading of it in that verse:

```json
"reading": {"voice": "mid", "reason": "Paul is the one acting, and the verb has an object, μνείαν, “mention”. …"}
```

- `voice` is `mid`, `pas`, or `either` (both can be defended). `reason` is
  required and is shown to the learner after answering, so write it for a
  learner: who acts, who is affected, what in the verse shows it.
- It is an editorial judgement. **The corpus tag is not a reading**, is never
  copied into one, and need not agree with one; the build records the tag
  beside the reading and the validator reports a difference without refusing
  it.
- Only with a `mid` or `pas` reading is the learner asked what the form means
  in that verse. A verse without a reading, or with `either`, is parsed as a
  form and nothing more. If the reading can be argued, do not choose: leave it
  out and add an open question to `editorial-review.json`.
- A reading is refused on a form that is not shared, and on a verb that is
  middle in form with an active meaning (ἔρχομαι).
- Do not gloss or classify a form from its corpus tag either. `sense: middle`
  on a shared paradigm (ποιέω) is a statement about that verb, made with a
  note and an open question.

## Adding a lesson

```json
{"id": "s4-act-5", "title": "…", "summary": "…",
 "lexemes": ["…"], "teaches": ["pat:aor2.act:sg", "stem:lambano.aor"],
 "worked": ["lambano.aor.act.1sg"], "verbs": "own", "focus": ["aor.act", "impf.act"],
 "items": 14,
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
every review unit (60 verb cards, 369 paradigms, 3,136 passages, 146 concepts,
96 lessons) as `unreviewed`. A reviewer's entry looks like:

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
