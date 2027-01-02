# Task checklist

Milestones from [`TDD.md`](../TDD.md) §15, with what was done and what blocks
the rest. Requirement-level traceability is in
[`ACCEPTANCE_MATRIX.md`](ACCEPTANCE_MATRIX.md); launch steps are in
[`RELEASE_CHECKLIST.md`](RELEASE_CHECKLIST.md).

## P0 — Foundations

- [x] Inspect the repository and the pinned Gombit version (v0.10.0); record
      what was read and the deviations ([ADR 0001](adr/0001-stack-and-pinned-versions.md)).
- [x] Scaffold with `gombit new` (PostgreSQL, cookie mode, minimal UI); remove
      the example feature.
- [x] Local PostgreSQL (`compose.yaml`), `.env.example`, `Makefile`.
- [x] Select corpora, check licences, pin revisions and checksums
      (`content/sources.lock.json`, [ADR 0004](adr/0004-lxx-book-policy.md)).
- [x] Corpus import with audit report; Greek normalisation policy
      (`internal/greek`, `internal/corpus`, `cmd/content`).
- [x] Content schema, loader with manifest hash, strict validator
      ([ADR 0003](adr/0003-content-pipeline-and-form-inventory.md)).

## P1 — First section, end to end

- [x] Authoring format: explicit spellings plus declared bricks; the build
      proves each form from its bricks and rules.
- [x] Section 1 content: ten verbs, cards, explanations, worked examples.
- [x] Magic-link sign-in ([ADR 0002](adr/0002-magic-link-auth-adapter.md)).
- [x] Exercise engine (12 kinds), grading, diagnostic feedback, remedial items.
- [x] Sessions, checkpoint, unlock; lesson and practice pages.
- [ ] Try the first section with real beginners before finalising wording.
      **Not done:** no learner has used it.

## P2 — Review, resilience, hardening

- [x] Review targets, evidence and scheduler ([ADR 0006](adr/0006-review-targets-and-evidence.md)).
- [x] Review page with filters; progress page; verb reference.
- [x] XP, streaks (time-zone aware), achievements.
- [x] Idempotent and race-safe answering; resume; second-tab handling.
- [x] Rate limits, CSRF, Origin guard, secure cookies, fail-closed production
      configuration ([`SECURITY.md`](SECURITY.md)).
- [x] Settings, account deletion.
- [x] Accessibility: keyboard paths, focus, `lang` marking, axe smoke test.

## P3 — All six sections

- [x] Sections 2–6 authored: 60 verbs, 369 paradigms, 2,194 forms.
- [x] 3,136 passages (60 introductions, 76 lesson passages, 3,000 pool passages on 2,407 verses or excerpts) with original translations. The passage pools (ADR 0012) are complete for all six tenses: 367 pools, every place filled.
- [x] 89 lessons; every voice subsection ends in a capstone; every section in a
      challenge.
- [x] Two-way corpus cross-check clean; validator: 0 errors.
- [x] Corpus/analysis disagreements recorded as open questions, not hidden.

## P5 — Participles ([ADR 0019](adr/0019-participles.md))

- [x] Model, corpus import, build, validator, engine, service and interface for
      participles, proved on the present active.
- [x] Section 7 foundations, draft: 7 lessons, 26 familiar verbs, 132 forms,
      a pool of 60 verses for the present participle.
- [ ] Corpus audit and the choice of the forty new verbs.
- [ ] Section 7: contract verbs, εἰμί and the μι-verbs, middle/passive, the ten
      new verbs, its challenge.
- [ ] A parse that asks finite or participle; paradigm-level exclusions; sourced
      principal parts; the agreement annotation.
- [ ] Sections 8 (aorist), 9 (perfect), 10 (participles in context).

## P4 — Verification and delivery

- [x] Unit, integration (PostgreSQL) and browser suites; results recorded in
      the acceptance matrix.
- [x] Production content gate ([ADR 0005](adr/0005-production-content-gate.md)).
- [x] Dockerfile, `fly.toml`, CI workflow, deployment and recovery runbook.
- [x] README, attribution, content-authoring guide, security notes, release
      checklist.
- [ ] Manual content QA by a qualified Koine reader. **Blocked: external.**
- [x] Fly app and database provisioned in São Paulo; automatic deploy of `main`
      wired in CI (2026-12-07, with the owner's approval).
- [ ] First preview deploy live. **Blocked: the owner's Resend key and
      Cloudflare DNS records** ([`DEPLOYMENT.md`](DEPLOYMENT.md), steps 1–2).
- [ ] Production launch with released content. **Blocked by the review.**

## Blockers, by kind

| Kind | Blocker | Who can clear it |
| --- | --- | --- |
| Linguistic review | 3,907 review units unapproved; 24 open questions | a qualified Koine Greek reviewer, appointed by the owner |
| Owner step | make `contact@koinedidasko.com` receive mail; have the privacy notice and terms read by a lawyer if the site grows | owner |
| External access | Resend account and API key; Cloudflare DNS records | owner |
| Verification still owed | no real email sent; no restore drill; no screen-reader pass; no learner trial | after the first deploy |

## Decision log

| Decision | Record |
| --- | --- |
| Participles: four more sections, forty more verbs, gender, case and number | [ADR 0019](adr/0019-participles.md) |
| Framework envelope, health paths, env aliases, one `cmd/content` tool | ADR 0001 |
| Own magic-link adapter; framework CSRF reused; no JWT | ADR 0002 |
| Authored paradigms proven by assembly; a paradigm is included only if at least one of its cells is attested in the NT (one flagged exception: λύω present middle/passive) | ADR 0003 |
| LXX: one text per book, Odes excluded | ADR 0004 |
| Candidate content cannot be served in production without the explicit preview flag; the owner publishes a labelled preview | ADR 0005 and its amendment |
| Review targets per verb, paradigm cell, tense, voice and rule | ADR 0006 |
