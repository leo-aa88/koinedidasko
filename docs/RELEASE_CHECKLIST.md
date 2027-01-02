# Release checklist

A public launch needs every box below ticked. Boxes are ticked only by the
person who did the work, with a date. **As of 2026-12-07 the release is blocked
at section 1**: no qualified reviewer has read the content. The site may run in
*preview mode* in the meantime (review status on the Sources page; see
[`DEPLOYMENT.md`](DEPLOYMENT.md)); a preview is not a release.

Status key: `[x]` done and verified · `[ ]` not done.

## 1. Linguistic and editorial review (blocking, external)

The validator proves the content is internally consistent and agrees with the
pinned corpora. It cannot prove that an explanation is good Greek pedagogy.

- [ ] A named, qualified Koine Greek reader is appointed as reviewer.
- [ ] Every review unit is approved in `content/authoring/editorial-review.json`
      (an entry is added only by, or on the written instruction of, the reviewer
      named in it). Units today: **3,800 pending, 0 approved**.

  | Kind | Units | What the reviewer checks |
  | --- | --- | --- |
  | Verb card (`lexeme:*`) | 60 | headword, glosses, first-person gloss, notes, the count wording |
  | Paradigm (`paradigm:*`) | 395 | every spelling and accent, every brick boundary and label, every named sound change, the English rendering |
  | Passage (`passage:*`) | 3,200 | excerpt bounds, the highlighted token and its parse, the teaching translation, any closest-form justification, and the contextual reading and its reason where there is one (16 today) |
  | Concept (`concept:*`) | 156 | the explanation text and its examples |
  | Lesson (`lesson:*`) | 96 | order, pacing, that each step is needed and sufficient for the practice that follows |

- [ ] Every open linguistic question is resolved (answer recorded, content
      changed if needed, entry removed from `openQuestions`). Open today: **24**.

  | Id | Question |
  | --- | --- |
  | `q-segmentation-convention` | The brick convention: σ/κ as tense marker with α-endings; connecting vowel + ending shown as one block where they have fused |
  | `q-unattested-accents` | Accent and breathing of the 1,208 regular forms that do not occur in the SBLGNT (letters are proven by the build; accents follow the recessive rule) |
  | `q-lyo-pres-mp` | λύω present middle/passive is a model paradigm with no NT token (6 forms); keep, or replace with an attested verb |
  | `q-akouo-sigma` | Wording "inserts σ before θη" for ἠκούσθην |
  | `q-passive-glosses` | Shared middle/passive forms are drilled with the passive rendering only; check verb by verb |
  | `q-practice-glosses` | Single-word drill glosses: γεννάω "father", ἀφίημι "forgive", ἀποστέλλω "send out", δύναμαι aorist "could", τίθημι "place", ἄγω "lead", φέρω "bring" |
  | `q-histemi-glosses` | ἵστημι transitive/intransitive gloss split; ἕστηκα "I stand", εἱστήκειν "I was standing" |
  | `q-eipamen` | εἴπομεν shown, εἴπαμεν and εἴπετε accepted, though only εἴπατε is attested |
  | `q-aspect-wording` | Learner-level statements about aspect in the six tense explanations and practice cues |
  | `q-s6-mp-capstones` | Pluperfect middle/passive has one NT token among the sixty verbs (ἐβέβλητο, Luke 16:20); perfect middle/passive passages serve as parallel capstones |
  | `q-lxx-policy` | One LXX text per book, Odes excluded; and the wording shown to learners |
  | `q-krino-luke-19-22` | κρίνω printed with present accent, tagged future in MACULA; token ignored |
  | `q-pino-rev-18-3` | πέπτωκαν filed under πίνω in MACULA; counted, not taught |
  | `q-katabaino-katabibazo` | καταβιβασθήσῃ filed under καταβαίνω; counted, not taught |
  | `q-histemi-john-8-44` | ἔστηκεν (John 8:44) and ἱστάνομεν (Romans 3:31) filed under ἵστημι; not taught |
  | `q-lyo-gloss` | λύω is glossed and drilled as "release" (owner's choice) instead of the traditional "loose" |
  | `q-participles-foundations` | Section 7, draft: how participle endings are divided, the unattested forms of ἔχω, spellings that serve two genders or cases, the new lesson texts |
  | `q-exerchomai-voice-tag` | Two ἐξήρχοντο tokens tagged with different voices; treated as one form |

- [ ] Corrections from the review are applied in `content/authoring/`, the
      bundle is rebuilt, and `make content-validate` reports 0 errors.
- [ ] `content/authoring/release.json` is changed to `"releaseStatus": "released"`
      with a non-candidate `contentVersion`, by the owner, after the reviewer's
      sign-off.
- [ ] `make content-release-gate` exits 0.

```bash
make content-release-gate
```

Today this prints 32 release blockers (the status line, the draft section 7,
five review-unit groups, twenty-four questions, and the six unanchored λύω
forms) and exits 1.

## 2. Software (done locally; re-verify on the release commit)

- [x] `make lint` clean.
- [x] `make test-go` passes (unit + PostgreSQL integration, race detector).
- [x] `make test-frontend` passes.
- [x] `make content-build` reproduces the committed bundle byte for byte.
- [x] `make build && make e2e` passes (includes the OpenAPI/client drift check).
- [x] `make docker` builds the image.
- [ ] The same checks are green in GitHub Actions on the release commit.

## 3. Owner decisions

- [x] Fly organisation `personal`, app `koinedidasko`, region `gru`, Managed
      Postgres Developer plan (owner, 2026-12-07).
- [x] Publish the unreviewed content as a labelled preview (owner, 2026-12-07).
- [ ] Resend account; DMARC reporting address.
- [x] A privacy notice (what is stored: email address, learning history; backup
      retention; how to delete an account) and terms, linked from the footer
      (`/privacy`, `/terms`; 2026-12-09). Written to match what the code does;
      **not reviewed by a lawyer**.
- [x] A licence for the application code and the authored content: AGPL-3.0,
      chosen by the owner (`LICENSE`, 2026-12-08).
- [ ] The contact address in those pages, `contact@koinedidasko.com`, receives
      mail (see `DEPLOYMENT.md`, "The public repository").
- [ ] Whether Cloudflare stays DNS-only (the runbook's default) or proxies.

## 4. Provisioning and preview deploy

Follow [`DEPLOYMENT.md`](DEPLOYMENT.md), "What you must do".

- [x] Fly app and Managed Postgres created in `gru`; `DATABASE_URL` attached
      (2026-12-07).
- [x] `APP_SECRET` set; IPs allocated; certificate requested; deploy token
      stored as the GitHub secret `FLY_API_TOKEN` (2026-12-07).
- [ ] Resend domain verified (SPF, DKIM), DMARC published, **click and open
      tracking disabled**; `RESEND_API_KEY` set as a Fly secret.
- [ ] Cloudflare `A`/`AAAA` records created (DNS only); certificate issued.
- [ ] First automatic deploy green; the live-site check in the runbook
      completed, including a real sign-in email.
- [ ] Move the database from the Developer plan to Basic or larger (the
      Developer plan keeps one daily backup for one day).
- [ ] Backup listed and a restore drill completed; date recorded.

## 5. Production launch

- [ ] Sections 1–4 complete.
- [ ] The preview flag is removed: `fly secrets unset KOINE_STAGING --app koinedidasko`.
- [ ] `CONTENT_EXPECTED_HASH` in `fly.toml` equals the released bundle's hash.
- [ ] Push to `main`; the deploy job is green; logs show `content loaded` with
      the released version.
- [ ] Certificate issued for `koinedidasko.com`; `http://` redirects to
      `https://`; `/readyz` is 200.
- [ ] Production smoke: sign in with a real mailbox, complete lesson 1, sign out.
- [ ] The Sources page says the content has been reviewed and released.

## 6. After launch

- [ ] Watch `fly logs` and `/metrics` for the first day.
- [ ] Look at the "hardest items" query in the runbook after the first hundred
      sessions; unusual error rates are content bugs until proven otherwise.
