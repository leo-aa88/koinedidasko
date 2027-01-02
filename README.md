# Koine Didasko

[![CI and deploy](https://github.com/leo-aa88/koinedidasko/actions/workflows/ci.yml/badge.svg)](https://github.com/leo-aa88/koinedidasko/actions/workflows/ci.yml)
[![License: AGPL v3](https://img.shields.io/badge/License-AGPL_v3-blue.svg)](LICENSE)

A web application that teaches the **indicative verbs of New Testament (Koine)
Greek**: sixty verbs, six tenses, one small step at a time. Every verb form is
shown as labelled bricks that snap together with the real sound changes, every
verb is met in an authentic New Testament verse, and everything taught comes
back for spaced review.

> **Status: public preview, unreviewed content.** The application is complete
> and tested. The Greek content was authored for this project and has been
> checked mechanically against the pinned corpora, but **no qualified Koine
> Greek reviewer has approved it yet**. The release gate fails on purpose; the
> site runs in *preview mode*; its Sources page states the review status. See
> [Release status](#release-status).

The design contract is [`TDD.md`](TDD.md). Decisions and deviations are in
[`docs/adr/`](docs/adr).

The course runs at **<https://koinedidasko.com>**. Corrections to the Greek,
bug reports and pull requests are welcome: see [Contributing](#contributing).

## What is in the box

| | |
| --- | --- |
| Curriculum | 6 sections (present, imperfect, future, aorist, perfect, pluperfect indicative), 10 new verbs each, 89 lessons, each voice subsection ending in a New Testament parsing capstone. Section 7, present participles, is a draft that learners are not shown yet: 7 lessons on gender, case and number ([ADR 0019](docs/adr/0019-participles.md)) |
| Content | 60 lexical cards with computed NT and LXX lemma counts, 2,194 verb forms with brick decompositions, 146 concept explanations, 3,136 NT passages with original teaching translations, in pools by verb, tense and voice (up to twenty verses a pool) |
| Practice | 12 exercise kinds, server-graded, with diagnostic feedback and parallel remedial items |
| Review | due/weak targets on a six-step ladder (same day, 1, 3, 7, 14, 30 days), filters by tense, voice and verb |
| Account | passwordless email sign-in, settings (time zone, daily goal), account deletion; a privacy notice and terms |
| Stack | Go modular monolith on Gombit, PostgreSQL, React + TypeScript, one static binary |

## Pinned stack (inspected, not assumed)

| Component | Version | Pinned in |
| --- | --- | --- |
| [Gombit](https://github.com/gombit-dev/gombit) | v0.10.0 (module and CLI) | `go.mod` |
| Go | 1.26.9 language level | `go.mod`, `Dockerfile` |
| Huma / Gin / GORM | v2.40.0 / v1.12.0 / v1.31.2 | `go.mod`, `go.sum` |
| Atlas Community (migrations) | v1.3.0, by SHA-256 | `Dockerfile`, CI |
| PostgreSQL | 16 | `compose.yaml`, CI |
| Node | 24.13.1 | `Dockerfile`, CI |
| React / react-router / Vite | 19 / 7 / 6 | `frontend/package-lock.json` |
| Playwright | 1.57.0 | `e2e/package-lock.json` |

Gombit API actually used: Huma-typed handlers registered on `app.API()`, the
`{"data": …}` / `{"error": {code, message, fields?, request_id}}` envelope from
`contract`, `auth.CSRFMiddleware`, `/livez` and `/readyz`, `gombit db
makemigrations` / `db migrate` (Atlas versioned SQL), `gombit openapi generate`
and `gombit client generate` / `client check`. Gombit's built-in authentication
is password + JWT and has no magic link, so sign-in is a small adapter in
`internal/authn` ([ADR 0002](docs/adr/0002-magic-link-auth-adapter.md)). The
full list of what was read and where the app departs from the design document is
in [ADR 0001](docs/adr/0001-stack-and-pinned-versions.md).

## Run it locally

Needs Go 1.26+, Node 24, Docker (for PostgreSQL and for writing new migrations)
and the pinned Gombit CLI:

```bash
go install github.com/gombit-dev/gombit/cmd/gombit@v0.10.0
```

One-time setup (creates `.env` from `.env.example`, starts PostgreSQL on
`127.0.0.1:54329`, creates the test databases, applies migrations, installs
frontend packages):

```bash
make setup
```

Start the API on `:8080` and the frontend on `:5173`:

```bash
make dev
```

Open <http://127.0.0.1:5173>. **No email is sent in development:** after you
ask for a sign-in link, the "check your email" page shows the link itself (the
local fake mail sink). Without the Gombit CLI, run `make server` and
`make frontend` in two terminals instead of `make dev`.

To run the production-style single binary (frontend and curriculum embedded):

```bash
make build
```

```bash
APP_ORIGIN=http://127.0.0.1:8080 ./bin/server
```

## Deployment

Every push to `main` runs all checks in GitHub Actions and then deploys to
Fly.io (São Paulo) automatically; pull requests run the checks and never
deploy. What the owner still has to do by hand, and how to operate the site, is
in [`docs/DEPLOYMENT.md`](docs/DEPLOYMENT.md).

## Tests

| Command | What runs |
| --- | --- |
| `make test-go` | Go unit tests and the PostgreSQL integration suite with the race detector. It applies the committed migration SQL to an empty `koinedidasko_test` database (which it wipes) |
| `make test-frontend` | TypeScript typecheck, ESLint, Vitest |
| `make content-validate` | strict validation of the content bundle against the corpus extracts, including an exhaustive sweep of every exercise item the engine can generate |
| `make build && make e2e` | Playwright against `bin/server` and a fresh `koinedidasko_e2e` database: the learner journey, every section, sign-in security, answer-key leakage, keyboard-only use, axe accessibility scan, phone and 320 px layouts, and the OpenAPI/client drift check |
| `make lint` | gofmt, `go vet`, ESLint |
| `make docker` | builds the production image |

Without `TEST_DATABASE_URL`, plain `go test ./...` skips the PostgreSQL tests
and says so. `make setup` creates the `koinedidasko_test` and `koinedidasko_e2e`
databases; both are wiped by their suites.

The last recorded results are in
[`docs/ACCEPTANCE_MATRIX.md`](docs/ACCEPTANCE_MATRIX.md).

## Content: authoring and validation

The curriculum is static, versioned JSON, separate from learner state. Authors
edit `content/authoring/`; nothing in `content/corpus/` or `content/bundle/` is
edited by hand. Full instructions: [`docs/CONTENT_AUTHORING.md`](docs/CONTENT_AUTHORING.md).

| Command | What it does |
| --- | --- |
| `make content-fetch` | downloads the pinned corpus files into `.corpus-cache/` and verifies their SHA-256 (the only step that needs the network) |
| `make content-import` | recounts all 60 lemmas in the NT and LXX and extracts the verses used; writes `content/corpus/` and an audit report |
| `make content-build` | compiles authoring files into `content/bundle/`, proving that every form's bricks and rules spell the form, and cross-checking every paradigm against the corpus in both directions |
| `make content-validate` | validates the bundle as a candidate; writes `content/bundle-validation.json` |
| `make content-release-gate` | the production gate: additionally fails while any editorial review unit is unapproved or any linguistic question is open |
| `go run ./cmd/content preview --seed 1 s1-act-1` | prints the practice session a lesson would generate, with answers |

No frequency count is typed by hand: counts are computed from the pinned files,
and the validator recounts them. No Greek text is invented: every passage is
checked token by token against the SBLGNT extract.

## Sources and attribution

- **Greek New Testament:** SBLGNT v1.2 (CC BY 4.0) with the MACULA Greek
  word-level analysis (CC BY 4.0), pinned at commit `8423afe4…`.
- **Septuagint counts:** Rahlfs 1935 text (public domain) with the
  OpenScriptorium `lxx-morph` lemmatisation (CC BY 4.0), pinned at commit
  `c91f6b1e…`. One text per book; see [ADR 0004](docs/adr/0004-lxx-book-policy.md).
- **English translations** of the passages are original teaching translations
  written for this project. No modern published translation is copied.

Complete notices, file checksums and what is redistributed:
[`content/ATTRIBUTION.md`](content/ATTRIBUTION.md) and
[`content/sources.lock.json`](content/sources.lock.json). The same information
is shown in the app at `/sources`.

## Layout

```
cmd/server        the application process (API + embedded frontend + embedded content)
cmd/gombit        app-owned management CLI (shipped as /app/manage: db migrate, client check …)
cmd/content       content pipeline: fetch, import, build, validate, preview
content/          authoring sources, corpus extracts, compiled bundle, attribution
database/         versioned SQL migrations (Atlas)
internal/greek    Unicode normalisation and comparison policy for Greek
internal/corpus   pinned corpus download, parsing, counting
internal/authoring, internal/validate, internal/content   build, validator, bundle loader
internal/exercise the 12 exercise kinds, grading, session planner
internal/mastery  review scheduler · internal/gamify  XP, streaks, achievements
internal/learning sessions, checkpoints, progress (PostgreSQL transactions)
internal/authn    magic-link sign-in, sessions, rate limits, mail adapters
internal/seo      sitemap, robots.txt, indexing rules, per-page head tags
internal/api      HTTP routes · internal/app  wiring · internal/appconfig  fail-closed settings
frontend/         React + TypeScript single-page app (client generated from openapi.json)
e2e/              Playwright suite
docs/             ADRs, security notes, deployment runbook, release checklist, acceptance matrix
```

## Documentation

- [`docs/ACCEPTANCE_MATRIX.md`](docs/ACCEPTANCE_MATRIX.md) — each requirement, where it is implemented, how it is tested, and its status
- [`docs/RELEASE_CHECKLIST.md`](docs/RELEASE_CHECKLIST.md) — what must be true before a public launch, and what is still open
- [`docs/TASKS.md`](docs/TASKS.md) — milestone checklist and blockers
- [`docs/DEPLOYMENT.md`](docs/DEPLOYMENT.md) — automatic deploys, what the owner must do, operations, backup and rollback
- [`AGENTS.md`](AGENTS.md) — rules and commands for coding agents and new contributors
- [`CONTRIBUTING.md`](CONTRIBUTING.md), [`CODE_OF_CONDUCT.md`](CODE_OF_CONDUCT.md) and the [security policy](.github/SECURITY.md) — how to take part and how to report a vulnerability privately
- [`docs/SECURITY.md`](docs/SECURITY.md) — authentication and abuse protection, with the test for each control
- [`docs/CONTENT_AUTHORING.md`](docs/CONTENT_AUTHORING.md) — how to add or correct content and update a corpus

## Release status

| Area | State |
| --- | --- |
| Software | complete for the MVP scope; all automated suites pass locally |
| Content | the indicative complete as a **candidate**: 60 verbs, 89 lessons, all capstones; participles begun (7 draft lessons); 0 validation errors |
| Linguistic review | **not done.** 3,800 review units are unapproved and 23 linguistic questions are open; `make content-release-gate` fails and lists them |
| Deployment | live at <https://koinedidasko.com>, in preview mode: the Fly app and database run in São Paulo and every push to `main` deploys automatically ([`docs/DEPLOYMENT.md`](docs/DEPLOYMENT.md)) |
| Notices and licence | privacy notice and terms are on the site (`/privacy`, `/terms`); the code is under the AGPL-3.0 ([`LICENSE`](LICENSE)) |

## Known limitations

- The database is on Fly's Developer plan: one daily backup kept for one day
  and no point-in-time restore. Move to a larger plan before real learners
  depend on their progress.
- English practice glosses are deliberately simple (one rendering per form;
  shared middle/passive forms are drilled with the passive rendering). The
  cases this simplifies are listed as open questions for the reviewer.
- Among the sixty verbs the New Testament has a single pluperfect
  middle/passive token, so that subsection uses perfect middle/passive passages
  as parallel capstones.
- LXX lemma counts depend on an automatic lemmatisation; tokens with low
  tagging confidence are counted and reported (for example ὁράω).
- Rate limiting reads the client address from Fly's own header. Behind the
  Cloudflare proxy it would see Cloudflare's addresses; keep DNS-only until that
  is designed (see the runbook).
- A target counts as "weak" until it has been recalled once after a day, so a
  review can be started on the day a lesson is learned even with nothing due.
- There is one migration so far, so "upgrade from the previous schema" is not
  yet a meaningful test; the suite tests the empty-database case.

## Contributing

The most useful contribution right now is a **correction to the Greek** from
someone who reads Koine: the content has not been through a specialist's
review. Bug reports, questions and pull requests are welcome too.

- [`CONTRIBUTING.md`](CONTRIBUTING.md) explains how to set up, which checks to
  run and the rules that are easy to break.
- Issues use forms: bug report, Greek content correction, feature request and
  question.
- Report a vulnerability privately, as the
  [security policy](.github/SECURITY.md) describes, never in a public issue.
- Everyone taking part is expected to follow the
  [Code of Conduct](CODE_OF_CONDUCT.md).

## Licence

The application code and the course material written for it are free software
under the [GNU Affero General Public License v3.0](LICENSE): if you run a
modified version as a network service, you must offer its source to its users.

The Greek text and the word-level analyses are derived from openly licensed
corpora (CC BY 4.0) and keep their own terms and credits; see
[Sources and attribution](#sources-and-attribution) and
[`content/ATTRIBUTION.md`](content/ATTRIBUTION.md).
