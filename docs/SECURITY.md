# Security considerations

This is a baseline with tests, not a proof of security. To report a
vulnerability privately, see the [security policy](../.github/SECURITY.md).

## Sign-in

| Control | Implementation | Test |
| --- | --- | --- |
| No passwords, no JWT in storage | `internal/authn`; the framework's password routes are not mounted (ADR 0002) | `TestSecurityHeadersAndNoStore` (401s), OpenAPI has no login route |
| A visitor's signed-out state is not an error and reveals nothing | `GET /auth/session` answers 200 with `me: null` without a valid session; `/me` still answers 401 | `TestSessionStateNeverFails`; e2e "a signed-out first visit makes no failed request" |
| 256-bit random link token, stored as SHA-256 only | `newToken`, `HashToken` | `TestSignInCreatesUserOnlyOnConfirmation`, `TestTokensAreLongRandomAndStoredHashed` |
| 15-minute expiry, single use, atomic consumption | one `UPDATE … RETURNING` | `TestLinkIsSingleUse`, `TestLinkExpiresAfterFifteenMinutes` |
| Newest link invalidates older ones | `RequestLink` | `TestNewestLinkInvalidatesOlderOnes` |
| Token in URL fragment; consumed only by an explicit POST | link is `origin + /auth/confirm#token=`; the page strips the fragment and waits for Continue | `TestGETScannersDoNotConsumeTheLink`, e2e `03-auth.spec.ts` |
| Link built from configured `APP_ORIGIN`, never the Host header | `authn.Config.Origin` | harness asserts the link prefix |
| No account enumeration | identical 202 for any valid address; user row created only on confirmation | `TestLinkRequestsAreRateLimitedWithoutEnumeration` |
| Rate limits: 3 / 15 min per email (silent), 10 / 15 min per client address (429), 30 confirmations / 15 min per address | atomic `INSERT … ON CONFLICT DO UPDATE` counters keyed by HMAC | same test; buckets contain no address |
| Session: opaque 256-bit token, hash stored, `__Host-kd_session`, Secure, HttpOnly, SameSite=Lax, Path=/, no Domain | `api.sessionCookie` | cookie attribute assertions, `TestSecureCookieUsesHostPrefix` |
| 30-day absolute and 7-day idle expiry, server-side | `Authenticate` | `TestSessionIdleAndAbsoluteExpiry` |
| Logout revokes server-side | `Logout` | `TestLogoutRevokesTheSession` |
| Account deletion: typed confirmation + sign-in within 15 minutes; cascades | `DeleteAccount`, `ON DELETE CASCADE` | `TestAccountDeletionNeedsConfirmationAndRecentSignIn` |

Development exception: over plain `http://localhost` the cookie is named
`kd_session` without `Secure` (`GOMBIT_COOKIE_SECURE=false`). Production
configuration refuses that (`appconfig`, tested).

## Request forgery and headers

- Every state-changing request must pass **both** a strict `Origin` check against
  the configured origin(s) and the framework's signed double-submit CSRF token
  (`gombit_csrf` cookie echoed as `X-CSRF-Token`). `TestStateChangesNeedCSRFTokenAndOrigin`.
- Framework security headers: API responses `Content-Security-Policy: default-src 'none'; frame-ancestors 'none'`,
  `X-Content-Type-Options: nosniff`, HSTS in production; HTML gets a `script-src 'self'` policy and `X-Frame-Options: DENY`.
  This app adds `Cache-Control: no-store` to all API and auth responses and
  `Referrer-Policy: no-referrer` to `/auth/*`.
- Learner pages, `/auth/*` and API answers carry `X-Robots-Tag: noindex`, and
  outside production everything does (`internal/seo`, `TestIndexingRules`). In
  production a page asked for on another host (the `fly.dev` address) is
  redirected to the configured `APP_ORIGIN`; the target is never taken from the
  request's host. `TestOtherHostsLeadToTheOneAddress`.
- No third-party scripts, analytics or fonts are loaded. The typeface is self-hosted.
- Greek and translations are rendered as text by React; there is no HTML sink.

## Learning data integrity

- The server is authoritative: questions are immutable server-side snapshots;
  the client receives only the prompt. Option ids are random per item.
  `TestQuestionPayloadHidesTheAnswerKey`, `TestPromptNeverCarriesTheKey`.
- Grading, evidence, schedule and XP happen in one transaction under a row lock
  on the session. `TestConcurrentSubmissionsGradeOnce`, `TestGradingIsOneTransaction`.
- Idempotency: same response → same saved result; different response or a
  reused key → 409. `TestAnswerIsIdempotentAndConflictsOnDifferentReplay`.
- Ownership: every lookup is scoped to the signed-in user; a foreign id is a 404.
  `TestSessionsAreOwnedResumableAndSharedAcrossTabs`.
- Progression cannot be skipped. `TestProgressionIsGatedAndLinear`.
- Request bodies are bounded (2 KiB auth, 16 KiB otherwise; framework cap 8 MiB)
  and response shapes are validated (`exercise.Validate` → 422).
- Session creation and answering are rate limited per learner.

## Secrets, logs and privacy

- Secrets come from the environment only (`fly secrets`); `.env` is git-ignored.
  The repository contains no real credentials.
- Logs are structured with a request id. Tokens, cookies, answers and email
  addresses are never logged; mail failures log only a provider status.
- Stored personal data: email address, time zone, daily goal, and learning
  history. Deleting the account deletes all of it in one transaction. Database
  backups retain deleted data until they expire (see the runbook).
- Development-only endpoints (`/api/v1/dev/*`) exist only with the dev mail
  sink or `KOINE_TEST_HOOKS=1`; both are refused when `APP_ENV=production`. So is
  `KOINE_SHOW_DRAFTS=1`, which serves sections that are still being written.

## Known limitations

- Rate-limit counters live in PostgreSQL (shared across instances) with fixed
  windows; a burst straddling a window boundary can reach twice the limit.
- Behind a proxy other than Fly's, set `GOMBIT_HTTP_TRUSTED_PROXIES`; otherwise
  all clients share the proxy's address for rate limiting.
- No independent penetration test has been performed.

## Deployment credentials

- GitHub Actions deploys with an app-scoped Fly **deploy token** stored as the
  repository secret `FLY_API_TOKEN` (expires 2027-12-07). It can manage only the
  `koinedidasko` app. The deploy job runs only for `main`, never for pull
  requests, so code from a fork cannot reach it.
- The workflow has `contents: read` permission only and prints no secrets; the
  pre-deploy check lists secret *names*.
- Database credentials, `APP_SECRET` and `RESEND_API_KEY` exist only as Fly
  secrets. They are not in the repository, in GitHub, or in any log.
- The site currently runs in preview mode (`KOINE_STAGING=1`); see ADR 0005.
