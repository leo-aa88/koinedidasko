# ADR 0005 — Unreviewed content cannot be served in production

**Status:** accepted · 2026-12-07

The curriculum was authored without an independent qualified Koine reviewer.
Three independent mechanisms keep it from being presented as finished:

1. `content/authoring/release.json` marks the bundle `"releaseStatus": "candidate"`.
   Only a human edit, made after review, changes it to `released`.
2. `content validate --release` (CI job *Content review status*, which reports without failing the run, and step 1 of
   `docs/RELEASE_CHECKLIST.md`) fails while any of the 793 review units is not
   `approved` with a named reviewer and date, while any open question is not
   `closed`, or while the status is not `released`.
3. The server itself refuses to start with `APP_ENV=production` and a
   non-released bundle (`internal/app.CheckContent`, tested). `KOINE_STAGING=1`
   lifts this for a private staging smoke test only; the UI then shows a
   permanent "Preview content — not yet reviewed" banner.

An approval entry without a reviewer name and date is a validation **error**,
so the gate cannot be satisfied by flipping flags.

## Amendment, 2026-12-07: public preview mode

The owner decided to publish the candidate content at `koinedidasko.com` as a
labelled preview while the editorial review is outstanding, so that pushes to
`main` can deploy automatically. `KOINE_STAGING=1` is therefore set as a secret
on the production Fly app. Nothing else changes: the bundle is still
`candidate`, the release gate still fails, the banner is on every page, and the
flag is removed when the review passes (`docs/DEPLOYMENT.md`, "Preview mode").
The deploy job refuses to deploy unreviewed content when the flag is absent and
warns when released content is deployed with the flag still present.
