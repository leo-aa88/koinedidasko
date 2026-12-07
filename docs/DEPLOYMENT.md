# Deployment and recovery runbook

**Nothing in this runbook has been executed against Fly.io, Resend or
Cloudflare.** It was written against `flyctl v0.5.21`'s own help output and the
files in this repository, which were built and run locally. No domain was
purchased, no paid resource was created, no real email was sent. Angle-bracket
values are yours to supply. Never paste secrets into files or tickets.

- Domain: `koinedidasko.com` (already registered by the owner).
- One Fly app, one region, one machine, Fly Managed Postgres in the same region.
- The image is stateless: API, frontend and curriculum are inside the binary.

## 0. Before you deploy: the content gate

```bash
make content-release-gate
```

Production refuses to start with content that has not passed editorial review
(ADR 0005). Today this command **fails**, listing every unreviewed unit. For a
private staging smoke test only, see step 7.

## 1. Decide (owner decisions, not made for you)

| Decision | Where it goes |
| --- | --- |
| Fly organization and app name | `fly.toml` `app` |
| Region (must offer Managed Postgres; check `fly platform regions` and current pricing) | `fly.toml` `primary_region`, `fly mpg create --region` |
| Managed Postgres plan (cost: check Fly's current price list; there is no free tier assumption here) | `fly mpg create --plan` |
| Sender address and Resend account | `MAIL_FROM`, `RESEND_API_KEY` |

`fly.toml` ships with `app = "koinedidasko"` and `primary_region = "gru"` as
placeholders. Change them if they are not what you want.

## 2. Create the app and the database

```bash
fly auth login
```

```bash
fly apps create <app-name> --org <org>
```

```bash
fly mpg create --name <cluster-name> --org <org> --region <region> --plan <plan> --pg-major-version 16
```

```bash
fly mpg attach <CLUSTER_ID> --app <app-name>
```

`attach` sets the `DATABASE_URL` secret. The app maps it onto the framework's
`GOMBIT_DATABASE_DSN` at start (`internal/platform/env.go`).

Pooling: if the attached URL goes through a transaction-mode pooler, also set a
**direct** URL for the release migration, which uses session features:

```bash
fly secrets set MIGRATION_DATABASE_URL='<direct-connection-url>' --app <app-name>
```

If you are unsure whether the pooler supports prepared statements, use the
direct URL for `DATABASE_URL` as well; one small instance with at most ten
connections (`GOMBIT_DATABASE_MAX_OPEN_CONNS=10`) does not need a pooler.

## 3. Secrets

```bash
fly secrets set APP_SECRET="$(openssl rand -base64 48)" --app <app-name>
```

```bash
fly secrets set RESEND_API_KEY='<resend-api-key>' --app <app-name>
```

Non-secret settings (`APP_ORIGIN`, `MAIL_FROM`, …) are in `fly.toml` `[env]`.
The server refuses to start in production without an https `APP_ORIGIN`, a
32+ character `APP_SECRET`, Resend settings and Secure cookies, and with test
hooks or the dev mail sink enabled.

## 4. Email (Resend)

1. In Resend, add the sending domain (for example `koinedidasko.com` or a
   subdomain such as `mail.koinedidasko.com`).
2. Create the DNS records Resend shows (SPF `TXT`, DKIM `CNAME`/`TXT`, and the
   return-path `MX`) in Cloudflare DNS, **DNS only** (grey cloud).
3. Add a DMARC record, starting in monitoring mode:
   `_dmarc.<domain>  TXT  "v=DMARC1; p=none; rua=mailto:<your-report-address>"`.
   Tighten to `quarantine`/`reject` once reports are clean.
4. **Disable click tracking and open tracking** for the domain in Resend. A
   rewritten link would drop the URL fragment that carries the sign-in token.
5. Set `MAIL_FROM` in `fly.toml` to an address on the verified domain.

The message is plain text only (`internal/authn/mail.go`).

## 5. First deploy

```bash
fly deploy --app <app-name>
```

The release command `/app/manage db migrate` applies the versioned SQL in
`database/migrations` with Atlas before the new version takes traffic; if it
fails, the deploy stops and the old version keeps serving. Then:

```bash
fly status --app <app-name>
```

```bash
fly logs --app <app-name>
```

Look for `content loaded` with the expected version and hash. To pin it, set
`CONTENT_EXPECTED_HASH` (from `content/bundle/manifest.json`) in `fly.toml`.

## 6. Domain and TLS (Cloudflare DNS → Fly)

```bash
fly ips allocate-v4 --shared --app <app-name>
```

```bash
fly ips allocate-v6 --app <app-name>
```

```bash
fly certs add koinedidasko.com --app <app-name>
```

Create the `A` and `AAAA` records that `fly certs add` prints in Cloudflare DNS,
set to **DNS only** (grey cloud) so Fly can issue and renew the certificate.

```bash
fly certs check koinedidasko.com --app <app-name>
```

Optional later: turn on the Cloudflare proxy with SSL mode **Full (strict)**,
and add a cache rule that bypasses cache for `/api/*` and `/auth/*`. With the
proxy on, client addresses reach Fly through Cloudflare; rate limiting by
address then needs Cloudflare's connecting-IP header to be trusted, which this
app does not do. Keep DNS-only until that is designed.

## 7. Staging smoke test (allowed with candidate content)

Use a separate app and database. Set `KOINE_STAGING=1` on **that app only**:

```bash
fly secrets set KOINE_STAGING=1 --app <staging-app-name>
```

Checklist (manual, in a private browser window):

1. `https://<staging-host>/healthz`, `/livez`, `/readyz` answer 200.
2. The "Preview content — not yet reviewed" banner is visible.
3. Request a sign-in link with your own address; the email arrives from
   `MAIL_FROM`, the link opens `/auth/confirm`, the address bar loses its
   `#token=…`, and Continue signs you in. Opening the same link again fails.
4. Complete lesson 1, reload mid-session (it resumes), finish, see the summary.
5. `/sources` shows both corpora with revisions and the content hash.
6. Settings → sign out; the session cookie is gone and `/api/v1/me` is 401.
7. Response headers on `/api/v1/sources`: `strict-transport-security`,
   `content-security-policy`, `cache-control: no-store`.

## 8. Operations

- **Logs:** `fly logs`. JSON lines with `request_id`; no email addresses, tokens
  or answers.
- **Metrics:** `GET /metrics` (Prometheus text: request counts, durations by
  route and status). Fly's dashboards cover machine CPU/memory.
- **Useful SQL** (through `fly mpg connect`), all aggregate:
  - sign-ins per day: `SELECT date_trunc('day', created_at), count(*) FROM auth_sessions GROUP BY 1 ORDER BY 1 DESC LIMIT 14;`
  - session completion: `SELECT kind, status, count(*) FROM learning_sessions GROUP BY 1, 2;`
  - hardest items: `SELECT i.item_key, count(*) FILTER (WHERE NOT a.correct) AS wrong, count(*) AS total FROM attempts a JOIN session_items i ON i.id = a.session_item_id WHERE a.first_attempt GROUP BY 1 HAVING count(*) >= 20 ORDER BY wrong::float / count(*) DESC LIMIT 30;`
  - review backlog: `SELECT count(*) FROM review_targets WHERE due_at <= now();`
- **Scaling:** the server is stateless; more machines can be added. Rate-limit
  counters and sessions are in PostgreSQL, so they are shared.

## 9. Backups and restore drill

Fly Managed Postgres takes backups; verify the schedule and retention for your
plan in the Fly dashboard rather than assuming them.

```bash
fly mpg backup list <CLUSTER_ID>
```

```bash
fly mpg backup create <CLUSTER_ID>
```

Restore creates a **new** cluster:

```bash
fly mpg restore <CLUSTER_ID> --help
```

Drill (do this once before launch and record the date):

1. Restore the latest backup into a new cluster.
2. `fly mpg connect` to it; check `SELECT count(*) FROM users;` and
   `SELECT version, name FROM framework_migrations ORDER BY version;`.
3. Attach it to the staging app, deploy the current image, sign in.
4. Destroy the drill cluster.

Privacy: a deleted account disappears from the live database at once but
remains in backups until they expire. State the retention period in your
privacy notice once you know it.

## 10. Rolling back

- **Code:** `fly releases --app <app-name>`, then redeploy the previous image
  (`fly deploy --image <previous-image-ref>`). The previous image carries its
  own matching content bundle.
- **Schema:** migrations are roll-forward. Write schema changes as
  expand/contract: add nullable columns or new tables first, deploy code that
  uses them, remove old structures in a later release. `gombit db plan` and
  `gombit db lint` classify a change as safe, review, unsafe or destructive
  before it is written; destructive steps need an explicit `--allow` and their
  own release note.
- **Content:** learner state refers to stable content ids. A new bundle keeps
  ids; if an id must change, ship a data migration that maps it. Sessions in
  progress keep their own question snapshots and are flagged stale, never reset.

## 11. Updating dependencies and corpora

Each in its own pull request: Gombit (`gombit upgrade --dry-run` first), Go and
Node versions (Dockerfile and CI together), Atlas (version and checksum
together), and corpora (`docs/CONTENT_AUTHORING.md`).
