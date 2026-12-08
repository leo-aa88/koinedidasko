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
   lifts this for a private staging smoke test only. (The UI originally showed
   a "Preview content — not yet reviewed" banner on every page in that mode;
   see the second amendment below.)

An approval entry without a reviewer name and date is a validation **error**,
so the gate cannot be satisfied by flipping flags.

## Amendment, 2026-12-07: public preview mode

The owner decided to publish the candidate content at `koinedidasko.com` as a
labelled preview while the editorial review is outstanding, so that pushes to
`main` can deploy automatically. `KOINE_STAGING=1` is therefore set as a secret
on the production Fly app. Nothing else changes: the bundle is still
`candidate`, the release gate still fails, the banner is on every page (until
the second amendment), and the
flag is removed when the review passes (`docs/DEPLOYMENT.md`, "Preview mode").
The deploy job refuses to deploy unreviewed content when the flag is absent and
warns when released content is deployed with the flag still present.

## Amendment, 2026-12-08: the preview banner is removed

The owner asked for the "Preview content — not yet reviewed by a Koine Greek
specialist" banner to be removed from the site. It is gone from every page.

What still tells a visitor the truth: the *Sources, licences and methods* page,
linked from every footer, states that the content is preview content, not yet
reviewed, and shows how many items have been reviewed. `GET /api/v1/sources`
and `GET /api/v1/me` still report `releaseStatus`.

What does not change: the bundle stays `candidate`, the release gate still
fails, a production server still refuses candidate content without
`KOINE_STAGING=1`, and nothing in the product claims that a reviewer approved
the content.
