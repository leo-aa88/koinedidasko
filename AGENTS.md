# AGENTS.md

Guidance for AI coding agents (and new contributors) working in this
repository. Read this first; then [`README.md`](README.md) for the overview and
[`TDD.md`](TDD.md) for the product contract.

## What this is

Koine Didasko teaches the indicative verbs of New Testament Greek: 60 verbs,
6 tense sections, 89 lessons. Participles (sections 7–10, ADR 0019) have
begun: section 7 is a draft of 7 lessons. **It is a teaching engine, not a conjugation
engine.** When pedagogy and implementation convenience conflict, pedagogy wins;
after that, prefer the simpler implementation.

Go modular monolith on Gombit v0.10.0 + PostgreSQL, React + TypeScript frontend,
one binary with the frontend and the curriculum embedded. Deployed to Fly.io
automatically from `main`.

## Commands

| Task | Command |
| --- | --- |
| First-time setup (database, migrations, packages) | `make setup` |
| Run API + frontend with reload | `make dev` (sign-in links are shown in the app; no email is sent) |
| Format / lint | `make fmt` / `make lint` |
| Go unit + PostgreSQL integration tests (race) | `make test-go` |
| Frontend typecheck, lint, unit tests | `make test-frontend` |
| Build the single binary | `make build` |
| Browser end-to-end tests (needs `make build` first) | `make e2e` |
| Rebuild the content bundle | `make content-build` |
| Validate the content | `make content-validate` |
| Propose verses for the passage pools of a tense | `go run ./cmd/content pools --out FILE plup` |
| Preview a lesson's practice session | `go run ./cmd/content preview --seed 1 s1-act-1` (flags before the lesson id) |
| Regenerate `openapi.json` and the TypeScript client (server must be running) | `make api-generate` |
| New migration from changed GORM models | `gombit db makemigrations <name> --driver postgres --model <pkg>.<Model>…`, then `make migrate` |

Before you call a change done, run the checks that cover it and report the real
result. A change to Go code: `make lint test-go`. To the frontend:
`make test-frontend`. To anything a learner sees end to end: `make build e2e`.
To content: `make content-build content-validate`. Never say a test passed that
you did not run.

## Where things are

```
cmd/server, cmd/gombit, cmd/content   server · management CLI (/app/manage) · content pipeline
content/authoring/    hand-authored curriculum sources            ← edit these
content/corpus/       derived from the pinned corpora             ← generated, never edit
content/bundle/       compiled, embedded in the server            ← generated, never edit
internal/greek        Unicode normalisation and comparison of Greek
internal/authoring    builds the bundle; proves every form from its pieces
internal/validate     the content validator and the release gate
internal/exercise     12 exercise kinds, grading, session planner
internal/mastery      review scheduler · internal/gamify  XP, streaks
internal/learning     sessions, checkpoints, progress (transactions)
internal/authn        magic-link sign-in, sessions, rate limits, mail
internal/api          HTTP routes (Huma handlers on Gombit)
internal/seo          sitemap, robots.txt, noindex, 404s, per-page head tags
internal/store        GORM models · database/migrations  versioned SQL
frontend/             React app; frontend/src/api/generated is generated
e2e/                  Playwright suite
docs/                 ADRs, DEPLOYMENT, SECURITY, CONTENT_AUTHORING, RELEASE_CHECKLIST, ACCEPTANCE_MATRIX
```

## Rules that are easy to break

### Greek content

- **Never invent Greek.** No made-up verses, forms or morphology. Every passage
  is checked token by token against the SBLGNT extract; every paradigm is
  cross-checked against the corpus. If the corpus does not attest something,
  say so in the content (there is a documented-exception mechanism), do not
  smooth it over.
- **Attestation is not annotation.** A form is attested if its spelling is in
  the text; the corpus's voice tag is an analysis. Where the course
  classifies a form otherwise, declare it per spelling in
  `annotationOverrides` with a reason. Never edit the corpus, and never add a
  paradigm the text does not have (εἰμί has no aorist, perfect or
  pluperfect). A paradigm of mixed voice stays one paradigm (`formVoices`,
  ADR 0010).
- **Never type a frequency count.** Counts come from `make content-import` and
  are recounted by the validator.
- **Never mark anything as reviewed.** `content/authoring/editorial-review.json`
  records approvals by a named human reviewer. An agent must not add approval
  entries, remove open questions, or set `releaseStatus` to `released`. If you
  are unsure about a point of Greek, add an open question there instead of
  guessing.
- Do not copy a published modern Bible translation. Passage translations are
  original.
- Verses for the pools go in `content/authoring/pools/<tense>.json`, proposed
  by `go run ./cmd/content pools --out FILE TENSE` and translated by an
  editor. Never change the id of an existing passage. An indicative token of
  a course verb that is no studied form must be classified in
  `pools/policy.json`; do not add a paradigm to make it fit.
- A participle is not a tense of the indicative (ADR 0019). Its keys begin
  with `ptcp.` (`ptcp.pres.act`); it has gender, case and number and no
  person. Author only cells the text attests, except for the pattern's one
  model verb. The other cells a spelling can be (`alsoCells`) are derived,
  never typed. Use `Features.Cell()`, `content.SplitKey` and
  `Section.Owns`, not string surgery on keys.
- `"draft": true` on a section blocks the release, and keeps the section from
  learners: the server leaves it out (`Bundle.WithoutDrafts`) unless
  `KOINE_SHOW_DRAFTS=1`, which production refuses. Do not remove it to make
  the gate pass; removing it publishes the section.
- Edit only `content/authoring/`. After any change run `make content-build
  content-validate` and commit the regenerated `content/bundle/` with it; CI
  fails if the committed bundle differs from a rebuild.
- Details: [`docs/CONTENT_AUTHORING.md`](docs/CONTENT_AUTHORING.md).

### Learning engine

- Nothing is tested before it is taught. The planner and the validator enforce
  this; do not work around either.
- The server is the authority. The answer key never reaches the browser before
  an answer is submitted; option ids are opaque. A new field on a question
  payload must not reveal the answer (`TestQuestionPayloadHidesTheAnswerKey`,
  e2e "carries no answer key").
- Mastery is tracked per dimension (verb, tense, voice, person and number,
  kind of piece, cell, rule, reading in context) in the one review scheduler
  (TDD §7.4, ADR 0008, ADR 0011).
  A new exercise kind must say what each answer is evidence about
  (`exercise.Evidence.Field`) and must not charge a dimension the answer does
  not show. Do not add a second mastery system, a gate or a session kind.
- Parsing and reading in context are two competences (ADR 0011). A parse
  names the form: a middle/passive form is named by the shared label, bare
  or in a verse. A parse's voices follow the tense the learner chooses,
  never the right answer (ADR 0016): the present, imperfect, perfect and
  pluperfect offer active and middle/passive, the future and aorist active,
  middle and passive, and εἰμί with the imperfect active, middle and
  passive. What the form means in a verse is asked only where
  `passages.json` has an explicit editorial `reading` with its reason, and
  is evidence about `ctx:voice` alone. Never derive a reading, a
  gloss or a question from a corpus tag, and never record a disputed verse as
  `either` yourself: leave it without a reading and add an open question.
- A participle's mastery is `mood:`, `gender:`, `case:`, `num:` and one cell
  for the pattern (`cell:ptcp.pres.act`), never a target per cell. `num:` is
  not `pn:`. A parse offers a dimension only once two of its values are
  taught and states the rest. Every analysis the spelling allows is right, in
  a verse too, and a dimension is evidence only where the spelling settles it
  (ADR 0019). Never score agreement or syntax from a corpus tag.
- The cell (`cell:<tense>.<voice>.<pn>`) is credited by a parse only when
  tense, voice, person and number are all right.
- Accents are forgiven in a typed answer unless they spell another real form
  of the verb (μενεῖ for μένει); an accepted spelling always takes precedence.
  Two forms are the same word only if spelled alike accents included.
- Verse questions draw on the passage pools (ADR 0012): reading lessons,
  the verse questions of review, and the last question of a challenge. A
  pool is one verb in one tense and morphological voice, at most twenty
  verses. Do not force a fixed passage into a session, do not show a verse
  twice in one, and compare verses by canonical reference (`ROM 1:9`).
  Regular lessons are pinned by `TestRegularLessonsPlanAsBefore`; do not
  change how they are planned. (A decision of the owner's that does, as
  ADR 0017 did, rewrites the golden file with `-update -changed <ids>`,
  which refuses any difference not named, and says why.)
- About a quarter of a review is asked in verses (ADR 0015), as a goal: the
  review is planned as before and questions are then swapped for verse
  questions only where the verse shows every due target the question alone
  showed. Never trade a due target, the session's length or its filter for
  a verse, and never let a parse's verb field stand for a verb's meaning.
- What the learner has acquired and what a session is about are two things
  (ADR 0013). A lesson's session is generated from `Engine.SessionView`:
  only forms of the lesson's own grammatical scope, cut off at its place in
  the course. Never plan a lesson question, wrong choice, transformation,
  verse or retry from `View(scope)` of everything the learner knows; that is
  for Review. Names of tenses and voices come from what was taught; what a
  spelling can be comes from the whole inventory.
- A lesson's focus keeps to its section's tense. Another tense needs
  `compare` (the lesson explicitly compares it) or verbs the lesson
  introduces. Section challenges are about their own tense; only "The whole
  indicative" is cumulative.
- Every regular lesson declares which verbs it practises (`verbs`, ADR
  0018), and the engine does what it says. Never infer it from what the
  lesson introduces or teaches, never give it a default, and never reword a
  lesson to fit the engine. `"own"`: the verbs it introduces and forms that
  carry a concept it teaches, never a form of another verb, in a question, a
  wrong choice or a retry (ADR 0017). `"taught"`: every verb taught by its
  place. (Headwords offered as choices, in a parse's verb field or a meaning
  question, are the verbs taught by the lesson's place in both.)
- A concept moved to an earlier lesson is still shown to a learner who had
  passed that lesson: at the head of their next one, and in the passed lesson
  before it is practised again (`Service.stepsFor`). The lesson stays
  completed. Never record a concept as taught without showing it.
- The focus is the only declaration of paradigms (ADR 0017): a taught stem
  never brings in a paradigm the focus does not list, and a lesson's focus
  lists every paradigm the lesson teaches. Do not widen a focus to make
  validation pass; add a paradigm only if the lesson teaches it.
- Grading, evidence, XP and progress for one answer happen in one database
  transaction and are idempotent. Keep it that way.
- One gate on progression: 70% or more right without a hint passes a lesson
  (`learning.PassPercent`, ADR 0007). Do not add per-category pass conditions;
  what a learner misses goes to review. An unlocked lesson is never locked
  again.
- Gamification is supportive only: it never blocks content or punishes.
  Higher accuracy may earn XP; it never restricts access.

### Security

- Sign-in tokens are stored hashed, expire in 15 minutes, work once, and are
  consumed only by an explicit POST. A GET must never consume a link.
- Never log email addresses, tokens or answers. Never commit secrets; `.env` is
  git-ignored and `.env.example` holds only marked development values.
- State-changing routes need the CSRF token and an allowed `Origin`.
- Production configuration fails closed (`internal/appconfig`). Do not add a
  default that makes an unsafe setting start quietly.
- The privacy notice and terms (`frontend/src/pages/LegalPages.tsx`, `/privacy`,
  `/terms`) describe what the code stores, sends and keeps. A change to any of
  that changes the notice in the same pull request.
- "Who is signed in?" is `GET /auth/session`, which answers 200 with
  `me: null` for a visitor. Do not make a signed-out page load call a route
  that answers 401 (e2e "a signed-out first visit makes no failed request").
- Every control and its test: [`docs/SECURITY.md`](docs/SECURITY.md). How to
  report a vulnerability: [`.github/SECURITY.md`](.github/SECURITY.md).

### Search engines

- The public pages are the list in `internal/seo/pages.go`: it is the sitemap,
  and it gives each page its title, description and canonical address. Every
  other page is served with `noindex`. A new client route goes in that file
  too (`Pages` if anyone may open it, otherwise `appRoutes`), or the server
  answers it with 404; `TestRoutesMatchTheRouter` fails on a difference.
- Do not disallow `/api/` in `robots.txt`: a crawler renders `/sources`
  through it. API answers carry `X-Robots-Tag: noindex` instead.
- Only production may be indexed, preview mode included.

### API and database

- Handlers are Huma-typed and registered on `app.API()`. After changing a
  request or response type, run `make api-generate` with the server running and
  commit `openapi.json` and `frontend/src/api/generated/`. Never edit the
  generated client by hand; the e2e suite fails on drift.
- The server never auto-migrates. Schema changes are versioned SQL made with
  `gombit db makemigrations`. Migrations only roll forward: expand first,
  contract in a later release.
- Use the pinned Gombit API as it is in the module cache
  (`$(go env GOMODCACHE)/github.com/gombit-dev/gombit@v0.10.0`), not from memory.

### Scope

No microservices, Redis, queues, runtime LLM calls, plugin systems or a
universal conjugator. The indicative, and participles as ADR 0019 sets out;
no other mood, no infinitive, no noun exercises. Static content stays separate from
learner state.

## Deployment

- **Pushing to `main` deploys to production** (`.github/workflows/ci.yml`, job
  `deploy`), after all checks pass. Treat a push or merge to `main` as a
  production release: do it only when the owner asks.
- Work on a branch and open a pull request; pull requests run every check and
  never deploy. [`CONTRIBUTING.md`](CONTRIBUTING.md) is the contributor's
  version of this file; keep the two in step.
- Do not run `fly deploy`, change Fly secrets, or create Fly resources unless
  the owner asks. Never print a secret, token or database URL.
- The site currently runs in **preview mode** (`KOINE_STAGING=1` on Fly)
  because the content is unreviewed. The owner removed the page-top preview
  banner on 2026-12-08; the review status on the Sources page and the
  production content gate stay. Do not remove either.
- Runbook and current state: [`docs/DEPLOYMENT.md`](docs/DEPLOYMENT.md).

## Practical notes

- Integration tests need PostgreSQL: `make test-go` sets `TEST_DATABASE_URL`
  and wipes that database. Plain `go test ./...` skips them and says so.
- The e2e suite starts `bin/server` on port 8099 with a fake clock and a test
  answer-key endpoint (`KOINE_TEST_HOOKS=1`, refused in production). It wipes
  the `koinedidasko_e2e` database.
- After a UI action that calls the API, e2e tests must wait for the visible
  result before reading server state; several early failures were exactly this
  race.
- Greek text is compared through `internal/greek` (NFC, accent-insensitive and
  letter-only keys). Do not compare Greek strings with `==` in new code.
- Mark Greek in the UI with `lang="grc"`.
- Visual language (owner's reference designs): cream page, Newsreader serif for
  Latin text and Gentium Plus for Greek, an amber accent for the one action to
  take, pastel tiles for verb pieces. Tokens are in
  `frontend/src/styles/tokens.css`; lesson and practice screens use the focus
  layout (`frontend/src/layouts/FocusLayout.tsx`, `styles/focus.css`).
  `SHOTS=1 npx playwright test screenshots` in `e2e/` writes a PNG of every
  screen to `e2e/shots/` for design review.
- One idea per screen. A new verb is one server step shown as three screens
  (meet the word and its counts, the verse, how the form is built;
  `screensOf` in `frontend/src/pages/LessonPage.tsx`). Reference material a
  beginner does not need yet (verb type, principal parts, why a form other than
  the dictionary form is shown) sits in a closed `<details>`. Do not put it
  back on the main path.
- The step that explains a pattern shows its model paradigm as a table
  (ADR 0014). The build chooses the paradigm (`Concept.ModelParadigmID`,
  `authoring.assignModels`), the server derives the rows from the bundle's
  forms taught at that lesson (`learning.FormationTable`), and
  `components/ParadigmTable.tsx` draws it. Never type a Greek form, an
  ending or a decomposition into the frontend or into a table; a paradigm
  the course has as whole words gets no pieces. The column is "Ending" only
  when it holds nothing but personal endings, otherwise "Formation". Both
  halves of a pattern show the same verb.
- The lesson that closes a voice subsection ("Reading … in the New
  Testament", kind `capstone`) shows a real verse with every question, no verse
  twice (`planner.reading`, ADR 0009). It draws on passages already in the
  bundle; do not fill it with bare-form drills.
- The colour key of verb pieces shows only the kinds the learner has met
  (`stats.pieceKinds` from `/api/v1/me`). Never show a learner pieces or a
  paradigm row that would give away an answer in scored practice.
- Record a decision that departs from `TDD.md` as an ADR in `docs/adr/`.
