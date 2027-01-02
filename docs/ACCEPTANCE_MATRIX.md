# Acceptance matrix

Each requirement of the product contract and of [`TDD.md`](../TDD.md) §14, where
it is implemented, what checks it, and its state. "Verified" means the named
automated check was run and passed on the date in the
[verification record](#verification-record). A requirement that software cannot
prove is marked as needing human review, never as verified.

Status key: ✅ verified by an automated check · 🟡 implemented, awaiting human
review or an external step · ⛔ not done.

Test locations: Go tests are `internal/<package>/*_test.go`; integration tests
(PostgreSQL) are in `internal/app`; browser tests are `e2e/tests/*.spec.ts`;
"validator" is `go run ./cmd/content validate` (`internal/validate`).

## A. Curriculum and content

| # | Requirement | Implementation | Check | Status |
| --- | --- | --- | --- | --- |
| A1 | Exactly 60 distinct verb lemmas, 10 new per section, 6 sections in the fixed order | `content/authoring/lexicon.json`, `curriculum/s1…s6.json` | validator (structure); `TestWholeCourse` ("88 lessons, 6 sections, 60 verbs"); e2e `02-course` | ✅ |
| A2 | Sections 1–6 teach the indicative only; participles belong to the sections after them (ADR 0019) | a section owns the paradigms of its tense and mood; item generator draws only from bundle forms | validator (form features; item sweep) | ✅ |
| A3 | Lessons incremental by tense and voice; shared middle/passive taught as one form | `curriculum/*.json` subsections `act`, `mp`/`mid`/`pas` per tense; `Applicability` on forms | validator (order, reachability); `TestSharedMiddlePassiveAcceptsEveryDefensibleVoice` | ✅ |
| A4 | Every voice subsection ends by parsing a studied verb in an authentic NT passage | capstone lessons + `nt_parse` items | validator (capstones); e2e `02-course` asserts `nt_parse` in every capstone and challenge | ✅ |
| A5 | Lexical card: headword, glosses, first-person gloss, NT and LXX lemma-token counts with edition metadata, authentic NT excerpt, translation, highlighted target | `internal/learning` `LexemeCard`; `frontend/src/components/LexemeCardView.tsx` | e2e `01-journey` (card content, counts 241/81, John 9:38, highlighted Πιστεύω) | ✅ |
| A6 | Counts are computed from the complete pinned corpora, never typed | `internal/corpus`, `cmd/content import`; `content/corpus/frequency.json` | validator recounts all 120 numbers from `content/corpus/nt-verb-tokens.tsv` and the import audit; checksums in `sources.lock.json` | ✅ |
| A7 | Exact dictionary form in the intro verse where the NT attests it; otherwise a documented closest-form exception; never invented text | `passages.json` (`exception` text) — 30 exact, 30 exceptions | validator: every passage token compared with the SBLGNT extract; a non-headword intro must carry a documented exception. Build: fails if the dictionary form is attested as a first-person-singular indicative but another form is highlighted. e2e `01-journey` (λύω exception) | ✅ |
| A8 | LEGO-style assembly with the real phonological changes | `internal/authoring/{patterns,assemble}.go`; `Decomposition` on every form; `Brick`, `WorkedExample` components | build proves pieces + rules spell each of the 2,193 forms; `TestAssembleProvesTheAuthoredSpelling`, `TestSoundChangeTables` | ✅ |
| A9 | Forms agree with the corpus | two-way cross-check at build: every attested indicative token of the 60 verbs is in a paradigm or explicitly ignored with a reason; every form marked attested occurs | `content build` (fails otherwise); validator | ✅ |
| A10 | Translations are original; licences and attribution stored | `content/ATTRIBUTION.md`, `sources.lock.json`, manifest, `/sources` page | validator (sources, licences present); e2e `01-journey` (/sources shows revision and licence) | ✅ |
| A11 | **Greek accuracy and pedagogy of all shipped material** | 3,800 review units, 23 open questions in `editorial-review.json` | **human review; none has taken place.** Release gate fails by design | 🟡 blocked |

## B. Exercises

| # | Requirement | Implementation | Check | Status |
| --- | --- | --- | --- | --- |
| B1 | Twelve exercise kinds | `internal/exercise/generate.go`; `templates.json` | `TestEveryKindIsReachable`; e2e `02-course` plays all twelve in the browser | ✅ |
| B2 | Nothing is tested before it is taught | `Scope` from `TaughtThrough`; planner `need`/`needTarget` | `TestNothingIsTestedBeforeItIsTaught`; validator plan checks (704 plans) | ✅ |
| B3 | Distractors valid Greek, unambiguous, diagnostic | distractors are real bundle forms; homograph and English-reading exclusion; per-distractor diagnostics | validator item sweep (478,436 items: unique key, no second correct option, diagnostics present); `TestHomographsAreNeverUnfair`, `TestChoiceGradingAndDiagnostics` | ✅ |
| B4 | Server authoritative; opaque option ids; no key before submission | `internal/learning/session.go` stores the item snapshot; option ids are random hex | `TestPromptNeverCarriesTheKey`, `TestQuestionPayloadHidesTheAnswerKey`; e2e `03-auth` "carries no answer key" (payload and DOM) | ✅ |
| B5 | Explicit Greek normalisation policy for typed answers | `internal/greek`; accent-only miss is a near miss with its own feedback | `internal/greek` tests; `TestTypedAnswersFollowTheAccentPolicy`; frontend `greekInput.test.ts` | ✅ |
| B6 | Contextual parse is of the token in its verse, not the bare surface form | `nt_parse` bound to passage + token id | `TestContextualParseIsBoundToTheToken`, `TestParseScoresEachFieldSeparately` | ✅ |
| B7 | Wrong answer → explanation, then a parallel (not identical) remedial item | `Engine.Remedial` | `TestRemedialIsAParallelItem`; e2e `01-journey` (feedback shows the answer and breakdown) | ✅ |

## C. Progression, review, motivation

| # | Requirement | Implementation | Check | Status |
| --- | --- | --- | --- | --- |
| C1 | Checkpoint: ≥ 70 % independent is the only gate; gaps go to review (ADR 0007 replaces the TDD's 80 % and category requirements) | `internal/learning/checkpoint.go` | `TestCheckpoint`; `TestFailedCheckpointDoesNotUnlockAndAllowsFreshRetry`; e2e `01-journey` (fail, retry, pass) | ✅ |
| C2 | Linear unlock; no skipping ahead | `Service.Curriculum`, `Start` | `TestProgressionIsGatedAndLinear`; e2e `01-journey` | ✅ |
| C3 | Scheduler v1: stages 0–5, intervals 0/1/3/7/14/30 days, lapses, hinted answers never promote | `internal/mastery/scheduler.go` | `internal/mastery` tests (boundaries, early review, same-session cap) | ✅ |
| C4 | Adaptive review of due and weak targets with filters; delayed recall demonstrated with a fake clock | `Service.Review`, `Plan` with `Due`/`Filter` | `TestReviewSchedulesDelayedRecall`, `TestReviewPlanTargetsDueItemsAndRespectsFilters`; a retry keeps the filter: `TestARetryKeepsTheReviewFilter`, `TestARetryKeepsThePracticeFilter`; e2e `01-journey` (+24 h due, +72 h retained) | ✅ |
| C4a | Mastery per dimension (verb, tense, voice, person and number, kind of piece); evidence per component; a weak component is practised across verbs in the ordinary review; only introduced material (TDD §7.4, ADR 0008) | `exercise.Grade`, `exercise.Evidence`, `planner.forTarget`, `Service.strugglingTargets` | `internal/exercise/mastery_dimensions_test.go`; `TestComponentMasteryUsesTheOneReviewEngine` | ✅ |
| C4b | The reading lesson of each voice subsection uses only New Testament verses, none twice; retries too (ADR 0009) | `planner.reading`, `gen.ntGrammar`, `Engine.Remedial` | `TestReadingLessonsUseOnlyNewTestamentVerses`; `TestAMissedVerseComesBackAsAnotherVerse`; `TestWholeCourse`; e2e `02-course` | ✅ |
| C4c | εἰμί follows the corpus: three paradigms only (defective), one imperfect paradigm of mixed voice (ἤμην, ἤμεθα middle; never passive), voice asked only after its lesson and then always as active, middle or passive; attestation validated apart from the corpus's voice tag, with per-spelling overrides (ADR 0010) | `authoring.slotGroups`, `Form.VoiceConceptID`, `validate.annotation`, `Service.statusOf` | `internal/exercise/eimi_test.go` (incl. `TestEimiMiddleIsNotNamedBeforeItsLesson`); `internal/validate/annotation_test.go`; `TestSlotGroupsSplitASlotByVoice`; `TestAStartedLessonStaysOpenWhenALessonIsAddedBeforeIt`; `TestEimiImperfectIsOneTableOnTheVerbPage` | ✅ |
| C4d | Accents are forgiven unless they spell another form of the verb (μενεῖ for μένει), accepted spellings first; parsing is graded apart from reading a shared middle/passive form in its verse, which needs an explicit editorial reading and has its own mastery target; the cell is credited by a parse only with tense, voice, person and number all right (ADR 0011) | `exercise` `TestAFormThatOnlyTheAccentTellsApartIsNotAccepted`, `TestAccentToleranceIsOtherwiseUnchanged`, `TestAnAcceptedSpellingTakesPrecedenceOverAConflictingForm`, `TestAccentTwinsAreToldApartInRecognition`, `TestTheContextualQuestionNeedsAnEditorialReading`, `TestAContextualMistakeDoesNotTouchMorphology`, `TestAVerseParseNamesTheFormWhateverTheVerseMeans`, `TestTheMiddleVersesAreReadInTheirLesson`, `TestTheCellNeedsTenseVoicePersonAndNumber`; `validate` `TestContextReadingsAreEditorialJudgements`; `app` `TestAContextualMisreadingIsTrackedApartFromMorphology` | ✅ (the readings and glosses themselves are unreviewed: A11) |
| C4e | Passage pools (ADR 0012): verse questions in reading lessons, review (ADR 0015) and challenge capstones draw on one inventory by verb, tense and morphological voice, at most 20 verses a pool, sampled by seed with verb balance, no verse twice, least recently met first; contextual questions keep their rate; regular lessons unchanged; pools checked against the pinned text | `exercise` `TestPoolsAreIndexedByVerbTenseAndVoice`, `TestReadingSessionsSampleThePoolsEvenly`, `TestVerseSelectionPrefersWhatWasNotSeenLately`, `TestChallengesCloseOnAPooledVerse`, `TestReviewDrawsVersesFromThePoolOfItsTarget`, `TestContextualQuestionsKeepTheirFrequency`, `TestRegularLessonsPlanAsBefore`; `validate` `TestPassagePoolsAgainstThePinnedText`; `app` `TestVerseQuestionsKnowWhatTheLearnerMetLately` | ✅ all six tenses complete: 367 pools, 3,136 places |
| C4f | A session has a grammatical scope apart from what the learner has acquired (ADR 0013): every question, wrong choice, transformation, verse and retry of a lesson comes from the lesson's own scope; a lesson revisited after finishing the course is byte-identical to a first pass; section challenges keep to their tense, the course challenge is cumulative; taught tense and voice names stay available; ambiguous forms keep every analysis; review is not narrowed by any lesson. A lesson that introduces verbs asks about those verbs and the concepts it teaches and about no other verb, on a first practice, on practising again, with other verbs due, and in a retry; a lesson about a mechanism keeps the verbs taught before it; a taught stem brings in no paradigm the focus does not list; the headwords offered as choices are the verbs taught by the lesson's place, never later ones (ADR 0017). Every regular lesson declares whether it practises its own verbs or every verb taught so far, with no default; the questions of a lesson on every verb are spread over them; a pinned session changes only by name; a concept moved into a lesson already passed is still taught, in the next lesson and before the passed one is practised again (ADR 0018) | `exercise` `TestTheScopeOfALessonIsWhatItDeclares`, `TestALessonOnTaughtVerbsSpreadsItsQuestions`, `TestALessonOnNewVerbsAsksOnlyAboutThem`, `TestHeadwordChoicesAreTheVerbsTaughtSoFar`, `TestLessonsThatOnlyIntroduceVerbsKeepToThem`, `TestALessonOnAMechanismKeepsEarlierVerbs`, `TestASharedStemDoesNotBringInAnUndeclaredParadigm`, `TestEveryTaughtConceptHasAFormInItsLesson`, `TestReviewIsNotNarrowedToALessonsVerbs`, `TestNoQuestionLeavesTheSessionScope`, `TestALessonRevisitedIsTheLessonItWas`, `TestOutOfScopeTargetsDoNotChangeALessonsLength`, `TestChallengesKeepToTheirTense`, `TestTaughtLabelsStayAvailable`, `TestAmbiguousFormsKeepEveryAnalysisInANarrowSession`, `TestReviewStillRangesOverEverythingAcquired`, `TestRegularLessonsPlanAsBefore`; `validate` `TestFocusDefinitionsKeepToTheirTense`, `TestALessonOnTaughtVerbsWithFewOfThemIsReported` and the `scope` checks on every planned session; `authoring` `TestTheBuildRequiresTheVerbsOfARegularLesson`; `app` `TestARevisitedLessonKeepsToItsScope`, `TestAConceptMovedIntoAPassedLessonIsStillTaught`, `TestAPassedLessonTeachesWhatWasAddedBeforeItIsPractisedAgain` | ✅ |
| C4g | The explanation of a pattern shows its model paradigm as a table (ADR 0014): three singular forms, then all six of the same verb with the plural marked new; contract verbs with their uncontracted pieces; irregular paradigms as whole words; "Ending" or "Formation" by what the column holds; only forms the lesson has taught; all Greek derived from the bundle; no page scrolls sideways from 320 px up | `learning` `TestEveryEndingStepHasItsTable`, `TestFormationTablesOfParticularLessons`; `validate` `TestModelParadigmsAreTaughtWhereTheyAreShown` and the `models` check; e2e `07-formation` (contents against the API, columns, new rows, widths 320–1600 px, axe) | ✅ |
| C4h | Verses in review (ADR 0015): about a quarter of a review or practice session asks about a verb in a pooled verse, as a goal that never costs a due target, the session's length or its filter; at least one full parse; a verse never stands for a verb's meaning; unseen verses first, varied by tense and voice, verb and person; the contextual question only for its target, its verses kept for it; regular lessons, reading lessons and challenges unchanged | `exercise` `TestReviewsReadTheNewTestament`, `TestVersesInReviewKeepEveryDueTarget`, `TestReviewVersesPreferTheUnseenAndVary`, `TestContextualVersesAreKeptForTheirQuestion`, `TestReviewDrawsVersesFromThePoolOfItsTarget`, `TestRegularLessonsPlanAsBefore` (lesson digests unchanged) | ✅ |
| C4i | A parse's voice choices follow the tense (and, for the imperfect of εἰμί, the verb) the learner chooses, never the right answer: the present, imperfect, perfect and pluperfect offer active and middle/passive, bare or in a verse; the future and aorist offer active, middle and passive; a changed tense clears a voice it does not offer (ADR 0016) | `gen.parseFields`, `Prompt.VoiceChoices`, `draft.voiceOptionIds`, `draft.settleParse` | `exercise` `TestParseVoicesFollowTheChosenTense`, `TestTheVoicesOfEimiFollowTheChosenVerb`, `TestAVoiceNotOnOfferWithTheChosenTenseIsWrong`, `TestEimiMiddleFormsParseAsMiddleNeverPassive`; `frontend` `draft.test.ts` | ✅ |
| C4j | Participles (ADR 0019), first slice: keys apart from the indicative's; gender, case and number in place of a person; attested cells only, one complete model; the other analyses of a spelling derived and accepted; a dimension asked only once two values are taught and evidence only where the spelling settles it; sections 1–6 plan exactly as before; a draft section blocks the release and is not served to learners; the model and the article shown as tables derived from the bundle | `authoring` and `corpus` `participle(s)_test.go`; `exercise` `participle_test.go`, `TestRegularLessonsPlanAsBefore` (the 75 lessons and 12 reviews pinned before keep their digests); `validate` `TestParticiplesAreCheckedAndADraftIsNotReleased`; `learning` `nominal_test.go`; `exercise` `drafts_test.go`; `app` `TestADraftSectionIsNotServedToLearners`; e2e `02-course` (section 7 played, table, verb page, review filter, axe) | 🟡 draft section, unreviewed |
| C5 | XP, streaks, achievements: supportive only, never gate content or punish | `internal/gamify` | `TestXPAmounts`, `TestStreak`, `TestLocalDateAcrossDaylightSaving`, `TestXPStreakAndAchievements`; e2e `01-journey` | ✅ |
| C6 | Resume after refresh and after signing in again; one active session | partial unique index; session snapshot | `TestSessionsAreOwnedResumableAndSharedAcrossTabs`; e2e `01-journey` (reload mid-feedback, re-login), `03-auth` (second tab) | ✅ |
| C7 | Idempotent, race-safe answers | idempotency key + row lock in one transaction | `TestAnswerIsIdempotentAndConflictsOnDifferentReplay`, `TestConcurrentSubmissionsGradeOnce`, `TestGradingIsOneTransaction` | ✅ |
| C8 | Content update does not break sessions in progress | sessions carry their content version and item snapshots | `TestStaleContentVersionKeepsTheSessionAnswerable` | ✅ |

## D. Authentication and security

| # | Requirement | Implementation | Check | Status |
| --- | --- | --- | --- | --- |
| D1 | Passwordless magic link; token stored hashed; 15-minute expiry; single use | `internal/authn` | `TestTokensAreLongRandomAndStoredHashed`, `TestLinkIsSingleUse`, `TestLinkExpiresAfterFifteenMinutes`, `TestNewestLinkInvalidatesOlderOnes`; e2e `03-auth` | ✅ |
| D2 | A GET (mail scanner, link preview) never consumes the link; confirmation is an explicit POST | token in URL fragment; `ConfirmPage` strips it and waits for Continue | `TestGETScannersDoNotConsumeTheLink`; e2e `03-auth` (scanner GETs, then the link still works; replay refused; token not in URL, storage or any request before Continue) | ✅ |
| D3 | No account enumeration; generic errors | 202 for every address; one neutral failure message | `TestLinkRequestsAreRateLimitedWithoutEnumeration`, `TestInvalidTokensAreRejectedGenerically` | ✅ |
| D4 | Rate limiting | PostgreSQL counters keyed by HMAC of address / client IP | `TestLinkRequestsAreRateLimitedWithoutEnumeration` | ✅ |
| D5 | Secure cookies; CSRF; Origin check | `__Host-kd_session`, HttpOnly, SameSite=Lax; double-submit token; `OriginGuard` | `TestSecureCookieUsesHostPrefix`, `TestStateChangesNeedCSRFTokenAndOrigin` | ✅ |
| D6 | Ownership: no access to another learner's sessions or data | every query scoped by user id; 404 for foreign ids | `TestSessionsAreOwnedResumableAndSharedAcrossTabs`; e2e `03-auth` (signed-out access) | ✅ |
| D7 | Session expiry and revocation; account deletion | 30-day absolute, 7-day idle; logout revokes; delete cascades | `TestSessionIdleAndAbsoluteExpiry`, `TestLogoutRevokesTheSession`, `TestAccountDeletionNeedsConfirmationAndRecentSignIn` | ✅ |
| D8 | Redaction: no tokens, addresses or answers in logs; no secrets in the repository | `internal/authn/mail.go`, request logging | `TestResendMailerSendsNoSecretsAndReportsOnlyStatus`; `.env` is git-ignored, `.env.example` holds only a marked development value | ✅ |
| D9 | Production fails closed on unsafe configuration | `internal/appconfig` | `TestProductionFailsClosed` (missing origin/secret/mailer, insecure cookies, test hooks, dev mailer) | ✅ |
| D10 | Security headers; private responses not cached | `PrivacyHeaders` | `TestSecurityHeadersAndNoStore`; e2e `05-contract` | ✅ |

## E. Interface

| # | Requirement | Implementation | Check | Status |
| --- | --- | --- | --- | --- |
| E1 | English UI, polytonic Greek marked as Greek, self-hosted Greek typeface | `lang="grc"` wrappers; Gentium Plus bundled | e2e `04-accessibility` (lang attributes) | ✅ |
| E2 | Mobile-first; no sideways scroll at phone width and at 320 px | plain CSS, fluid layout | e2e `mobile` (Pixel 7 emulation; 320 px) | ✅ |
| E3 | Keyboard-only use with visible focus | native controls, focus styles | e2e `04-accessibility` "keyboard only" (sign in, read a lesson, complete a practice session without a pointer) | ✅ |
| E4 | No serious WCAG A/AA violations (automated smoke) | — | e2e `04-accessibility` axe scan of every screen (landing, check-email, confirm, path, lesson, question, feedback, summary, review, progress, verbs, verb detail, settings, sources) | ✅ |
| E5 | Feedback not by colour alone; announced to assistive technology | text verdict, `aria-live` | e2e `04-accessibility` | ✅ |
| E6 | Original visual design | `frontend/src/styles` | owner's judgement | 🟡 |
| E7 | Screen-reader usability | — | **manual pass not done** | ⛔ |

## F. Platform and operations

| # | Requirement | Implementation | Check | Status |
| --- | --- | --- | --- | --- |
| F1 | Gombit conventions; generated typed client; no drift | `openapi.json`, `frontend/src/api/generated` | e2e `05-contract` (`manage client check` against the running server) | ✅ |
| F2 | Versioned migrations apply to an empty database | `database/migrations` | `TestMigrationsCreateEveryTable`; e2e global setup runs `manage db migrate` | ✅ |
| F3 | Static content separate from learner state; immutable bundle verified at start | `content/bundle` embedded; manifest hash | `TestTamperedBundleDoesNotLoad` | ✅ |
| F4 | Production refuses unreviewed content | `app.CheckContent`; `validate --release` | `TestUnreviewedContentIsRefusedInProduction`; `make content-release-gate` exits 1 today | ✅ |
| F5 | Docker image: multi-stage, non-root, no network at start | `Dockerfile` | `make docker`; container started against local PostgreSQL | ✅ |
| F6 | Fly configuration with release migration and health checks | `fly.toml`; app `koinedidasko` and Managed Postgres `koinedidasko-db` created in `gru` | `fly config validate`; **no deploy has completed yet** (waits for the Resend key) | 🟡 |
| F7 | Real email adapter and local fake | `ResendMailer`, `DevMailer` | adapter tested against a fake HTTP server; **no real email sent** | 🟡 |
| F8 | CI workflow with automatic deploy of `main` | `.github/workflows/ci.yml` | Go and content jobs rehearsed on a clean clone; see the Actions tab for runs | 🟡 |
| F9 | Health, readiness, metrics, structured logs without PII | Gombit `/livez`, `/readyz`, `/metrics`; `/healthz` alias | e2e `05-contract` | ✅ |
| F10 | Live deployment on `koinedidasko.com` | automatic from `main`, preview mode (`docs/DEPLOYMENT.md`) | **not live yet**: needs the owner's Resend key and DNS records | 🟡 |
| F11 | Backup and restore drill | runbook | **not performed** | ⛔ |

## TDD §14 automated-test list, item by item

| TDD item | Covered by |
| --- | --- |
| Content validator (structure, references, order, capstones, indicative only, source match, counts, intro form, translations, disagreements flagged, answer uniqueness, distractor confounds, NFC, decompositions, sources/licences/review state, retry pools, exhaustive items) | `internal/validate`, run by `make content-validate` |
| Unit: normalisation (acute/grave, final sigma, iota subscript, spacing, breathings, NFC/NFD) | `internal/greek` |
| Unit: alternative forms, shared middle/passive, English ambiguity, scoring, hints, partial parse evidence, diagnostics | `internal/exercise` |
| Unit: due stage, lapses, early review, clock boundaries | `internal/mastery` |
| Unit: XP, time zone, DST, streak | `internal/gamify` |
| Unit: selection reproducibility, prerequisites | `TestPlansAreDeterministicAndVaried`, `TestNothingIsTestedBeforeItIsTaught` |
| Integration: migrations | `TestMigrationsCreateEveryTable` |
| Integration: concurrent same-answer submissions; replay with different body | `TestConcurrentSubmissionsGradeOnce`, `TestAnswerIsIdempotentAndConflictsOnDifferentReplay` |
| Integration: stale item; dual tabs; persistence/resume; unauthorised session access | `TestSessionsAreOwnedResumableAndSharedAcrossTabs`; e2e `03-auth` |
| Integration: content version mismatch; transaction rollback | `TestStaleContentVersionKeepsTheSessionAnswerable`, `TestGradingIsOneTransaction` |
| Integration: token expiry, single use, scanner GET, CSRF, rate limits | `internal/app/auth_test.go` |
| Integration: account deletion; API hides keys; no unlock ahead | `TestAccountDeletionNeedsConfirmationAndRecentSignIn`, `TestQuestionPayloadHidesTheAnswerKey`, `TestProgressionIsGatedAndLinear` |
| E2E journey | `01-journey.spec.ts` |
| E2E all six sections on the actual bundle with time travel | `02-course.spec.ts` (first lesson, every capstone and every section challenge in the browser; the other lessons through the API) and `TestWholeCourse` |
| E2E mobile viewport, keyboard-only, accessibility smoke | `mobile.spec.ts`, `04-accessibility.spec.ts` |
| Manual content QA by a qualified reader | **not done** |
| Migration test from the previous schema | not applicable yet: there is one migration |

## Verification record

Run on 2026-12-07, on the uncommitted working tree, Linux (WSL2), Go 1.26,
Node 24.13.1, PostgreSQL 16 in Docker, Chromium via Playwright 1.57.

| Command | Result |
| --- | --- |
| `gofmt -l cmd internal content` | no files listed |
| `go vet ./...` | clean |
| `TEST_DATABASE_URL=… go test -race -count=1 ./...` | all 10 packages with tests `ok`; 67 tests passed, 0 failed, 0 skipped (PostgreSQL suite included; `TestWholeCourse`: "walked 88 lessons, 6 sections, 60 verbs") |
| `npm run typecheck`, `npm run lint`, `npm test` in `frontend/` | clean; 27 tests in 3 files passed |
| `go run ./cmd/content build` | all 14 bundle files byte-identical to the previous build |
| `go run ./cmd/content validate` | exit 0: `0 errors, 9 warnings, 30 release blockers; 491209 items and 712 session plans checked` |
| `go run ./cmd/content validate --release` | **exit 1, as intended**: "valid candidate but NOT release-ready: 24 release blocker(s)" |
| `make build` | `bin/server`, `bin/manage` built |
| `npx playwright test` in `e2e/` | **15 passed, 0 failed** in 5.5 min (13 desktop Chromium, 2 emulated Pixel 7); includes `manage client check`: no contract drift |
| `docker build -t koinedidasko:local .` | built; 54 MB; runs as `nonroot` |
| image, `APP_ENV=production` | refuses to start: content is "candidate", not released |
| image, `APP_ENV=production` + `KOINE_STAGING=1`, local PostgreSQL | `/livez`, `/readyz`, `/healthz`, `/`, `/api/v1/sources` → 200; `/docs` and dev routes → 404; HSTS and CSP headers present; `/app/manage db migrate` → "No pending migrations" |

Not run, because they need accounts, credentials or people this project does not
have yet: the GitHub Actions workflow, any Fly.io / Resend / Cloudflare step, a
real email, a restore drill, a screen-reader pass, and the editorial review.

## Passage pools: measurements (ADR 0012)

Measured on the development machine. "Before" is commit `8b7a735` (136
passages, fixed lists); "now" is the full inventory of 2026-12-11.

| | Before | Now |
| --- | --- | --- |
| Passages | 136 | 3,136 |
| `content/bundle/passages.json` | 0.32 MB | 10.0 MB (0.9 MB gzipped) |
| Whole bundle | 4.8 MB | 14.9 MB |
| `content/corpus/nt-verses.json` | 0.46 MB | 10.7 MB |
| Authored pool files | none | 0.54 MB |
| Server binary | 78.2 MB | 84.7 MB |
| Bundle load at start | 57 ms, 5.8 MB heap | 161–169 ms, 19.9 MB heap |
| `make content-validate` | 1 min 36 s | 1 min 37 s |
| Plan a reading session, early / late lesson | 0.29 / 0.85 ms | 0.50 / 1.07 ms |
| Plan a section challenge | 2.5 ms | 2.9 ms |
| Plan a regular lesson | 1.7 ms | 1.7 ms |
| Plan a review | 2.0 ms | 2.1 ms |
| Retry of a missed verse question | 0.89 ms | 1.5 ms |

Re-measure with `go test -bench 'Plan|Remedial' -run XXX ./internal/exercise`.
