# Deployment

**Deploys are automatic.** Every push to `main` runs the whole test suite in
GitHub Actions and, if everything passes, deploys to Fly.io. Nobody runs
`fly deploy` by hand.

```
push to main ─► CI: Go + PostgreSQL tests, content validation, frontend,
                browser end-to-end, Docker build
             ─► deploy job: checks the Fly secrets, `flyctl deploy`
                  ├─ release command: /app/manage db migrate   (old version keeps serving if it fails)
                  └─ rolling restart, health checks on /readyz and /livez
             ─► https://koinedidasko.fly.dev/readyz must answer 200
```

| | |
| --- | --- |
| Fly app | `koinedidasko` (organisation `personal`, region `gru`, São Paulo), one `shared-cpu-1x` 512 MB machine |
| Database | Fly Managed Postgres cluster `koinedidasko-db`, id `vmkq60937qk035ln`, region `gru`, Developer plan (`dev-256`), PostgreSQL 16 |
| Domain | `koinedidasko.com` (DNS at Cloudflare) |
| Email | Resend, sender `login@koinedidasko.com` |
| Workflow | [`.github/workflows/ci.yml`](../.github/workflows/ci.yml), job `deploy` |

## Where things stand (2026-12-07)

| Step | State |
| --- | --- |
| Fly app created | ✅ done |
| Postgres cluster created in `gru` and attached (`DATABASE_URL` secret) | ✅ done |
| `APP_SECRET` set | ✅ done |
| Preview mode on (`KOINE_STAGING=1`, see [Preview mode](#preview-mode)) | ✅ done, by the owner's decision |
| Shared IPv4 and IPv6 allocated | ✅ done |
| Certificate requested for `koinedidasko.com` | ✅ requested; it is issued once the DNS records below exist |
| Deploy token stored as GitHub secret `FLY_API_TOKEN` | ✅ done (expires 2027-12-07) |
| **Resend: domain verified, `RESEND_API_KEY` set** | ⛔ **yours: step 1 below** |
| **Cloudflare DNS records for the site** | ⛔ **yours: step 2 below** |
| First successful deploy | ⛔ waits for step 1 |

## What you must do

Three things, about twenty minutes. Until step 1 is done the deploy job stops
with the message "Fly secrets missing: RESEND_API_KEY"; nothing is broken, it is
waiting for you.

### Step 1 — Email (Resend)

The server will not start in production without a working mail configuration,
because sign-in is by emailed link.

1. Sign in at <https://resend.com> (create an account if you have none).
2. **Domains → Add domain →** `koinedidasko.com`.
3. Resend shows a few DNS records (an `MX` and a `TXT` for SPF, a `TXT` for
   DKIM). Create each of them in **Cloudflare → koinedidasko.com → DNS →
   Records**, exactly as shown, with proxy status **DNS only** (grey cloud).
4. Back in Resend, press **Verify** and wait until the domain shows as verified.
5. In the domain's settings, make sure **click tracking** and **open tracking**
   are **off**. A tracked link is rewritten and loses the part of the URL that
   carries the sign-in token, so sign-in would stop working.
6. **API Keys → Create API key**, permission "Sending access", domain
   `koinedidasko.com`. Copy the key (it starts with `re_`).
7. Give the key to the app. Run this yourself so the key never passes through
   anyone else's hands:

```bash
fly secrets set RESEND_API_KEY='<paste-the-key>' --app koinedidasko
```

8. Recommended: add a DMARC record in Cloudflare, starting in monitoring mode,
   and tighten it to `quarantine` later:

   | Type | Name | Content |
   | --- | --- | --- |
   | TXT | `_dmarc` | `v=DMARC1; p=none; rua=mailto:<an-address-you-read>` |

### Step 2 — Point the domain at Fly (Cloudflare DNS)

In **Cloudflare → koinedidasko.com → DNS → Records**, add both records with
proxy status **DNS only** (grey cloud, not orange). Fly needs to see the real
records to issue and renew the certificate.

| Type | Name | Content | Proxy |
| --- | --- | --- | --- |
| A | `@` | `66.241.125.76` | DNS only |
| AAAA | `@` | `2a09:8280:1::243:5bba:0` | DNS only |

Then check the certificate (repeat after a minute or two until it is issued):

```bash
fly certs check koinedidasko.com --app koinedidasko
```

`www.koinedidasko.com` is not configured. The app only accepts sign-ins on
`https://koinedidasko.com`; if you want `www`, add a Cloudflare redirect rule
from `www` to the bare domain rather than a second hostname.

### Step 3 — Start the deploy

If the last run on `main` stopped at the deploy job, start a new one:

```bash
gh workflow run ci.yml --ref main
```

```bash
gh run watch
```

(Or: GitHub → Actions → "CI and deploy" → Run workflow.) From now on every push
to `main` deploys by itself.

### Step 4 — Check the live site

In a private browser window:

1. <https://koinedidasko.com> loads. *Sources, licences and methods* in the
   footer shows the review status ("Preview content").
2. Enter your own email address. The message arrives from
   `login@koinedidasko.com`; the link opens `/auth/confirm`; **Continue** signs
   you in. Opening the same link a second time is refused.
3. Do lesson 1. Reload in the middle of the practice: it resumes.
4. Settings → Sign out.

If the email does not arrive: `fly logs --app koinedidasko` and look for
`auth: sending the sign-in email failed` (it gives the reason, never the address
or the token); then check the domain's status in Resend. The page says "check
your email" either way, by design, so that nobody can probe which addresses have
accounts.

## The public repository

The repository is public under the GNU AGPL v3, with a
contributing guide, code of conduct, security policy, issue and pull-request
forms and Dependabot. The git history was scanned on 2026-12-09, before publishing: no keys,
tokens or database URLs in any commit. Private vulnerability reporting, secret
scanning and push protection are switched on. Three things only you can do are
still open:

### 1. Make `contact@koinedidasko.com` receive mail

The privacy notice, the terms, the code of conduct and the security policy all
give this address. Until it forwards somewhere, reports and privacy requests
are lost.

1. Cloudflare dashboard → **koinedidasko.com** → **Email** → **Email Routing**
   → **Get started** (free).
2. Custom address: `contact` → Action: *Send to an email* → your own mailbox.
   Confirm the link Cloudflare emails to that mailbox.
3. Let Cloudflare add its `MX` records and its SPF `TXT` record on the root
   domain. Resend's records are on its own subdomain and are not affected. If
   Cloudflare reports an existing root `TXT` record starting `v=spf1`, merge
   the two into one record instead of keeping both.
4. Send a test message to `contact@koinedidasko.com` from another account.

### 2. Get the site into search engines

The app serves <https://koinedidasko.com/sitemap.xml> and `/robots.txt` by
itself. Search engines find a new site much sooner when its owner tells them:

1. [Google Search Console](https://search.google.com/search-console) → **Add
   property** → **Domain** → `koinedidasko.com`. Copy the `TXT` record it shows.
2. **Cloudflare → koinedidasko.com → DNS → Records**: add it as type `TXT`, name
   `@`. Back in Search Console, press **Verify**. (No code or tracking script is
   added to the site.)
3. Search Console → **Sitemaps** → enter
   `https://koinedidasko.com/sitemap.xml` → **Submit**.
4. [Bing Webmaster Tools](https://www.bing.com/webmasters) → **Import from
   Google Search Console**. DuckDuckGo uses Bing's results.
5. Optional: make `www.koinedidasko.com` work. In Cloudflare DNS add `CNAME`
   `www` → `koinedidasko.com`, **Proxied** (orange cloud), then **Rules →
   Redirect Rules**: hostname `www.koinedidasko.com` → dynamic redirect to
   `concat("https://koinedidasko.com", http.request.uri.path)`, status 301,
   preserve the query string. The bare domain's own records stay *DNS only*.

Only `/`, `/sources`, `/privacy` and `/terms` are offered to search engines. The
site is indexed in preview mode too; the review status stays on *Sources*. The
`fly.dev` address redirects to the domain, except for the health checks.

### 3. Protect `main`

`main` has no ruleset yet. In **Settings → Rules → Rulesets**, require a pull
request and the *CI and deploy* checks before merging. Merging to `main`
deploys to production, so nothing should reach it unchecked. In **Settings →
Actions → General**, keep "Require approval for first-time contributors" on,
so that a stranger's pull request does not run workflows until you look at it.
Pull requests from forks never receive the deploy token.

This file names the Fly app, the database cluster id and the site's IP
addresses. None of them is a secret (the addresses are in public DNS), and no
credential is stored in the repository.

## Day to day

| I want to… | Do this |
| --- | --- |
| Ship a change | merge or push to `main`; watch with `gh run watch` |
| See what is deployed | `fly status --app koinedidasko`, `fly releases --app koinedidasko` |
| Read logs | `fly logs --app koinedidasko` (JSON lines with `request_id`; no email addresses, tokens or answers) |
| Redeploy without a change | `gh workflow run ci.yml --ref main` |
| Go back to the previous version | `git revert <bad-commit>` and push; the pipeline deploys the revert. In an emergency: `fly releases --app koinedidasko --image`, then `fly deploy --app koinedidasko --image <previous-image>` |
| Open a database shell | `fly mpg connect vmkq60937qk035ln` |
| Change a secret | `fly secrets set NAME=value --app koinedidasko` (restarts the app) |

A deploy never happens from a pull request or from another branch, and never
when a check fails.

## Preview mode

The Greek content has not been approved by a qualified reviewer
([`RELEASE_CHECKLIST.md`](RELEASE_CHECKLIST.md)). A production server refuses to
serve unreviewed content ([ADR 0005](adr/0005-production-content-gate.md)). The
Fly secret `KOINE_STAGING=1` is the explicit override: the site runs, and the
*Sources* page (linked from every footer) says the content is a preview that
has not been reviewed. The owner chose to publish the preview on 2026-12-07 and
to remove the page-top banner on 2026-12-08.

When the review is complete and `make content-release-gate` passes:

```bash
fly secrets unset KOINE_STAGING --app koinedidasko
```

The deploy job warns if the flag is still set with released content, and fails
early with an explanation if the content is unreviewed and the flag is missing.

## What this costs

Recurring charges on the Fly account, at Fly's published rates on 2026-12-07
(check <https://fly.io/pricing> for current numbers):

- Managed Postgres, Developer plan: **USD 4 per month**, storage included up to
  5 GB.
- One always-on `shared-cpu-1x` machine with 512 MB: billed at Fly's machine
  rate.
- Shared IPv4, IPv6 and the certificate: no charge.

Resend and Cloudflare DNS: check your own plans; this app sends one short
plain-text message per sign-in.

## Troubleshooting the deploy job

| Message | Meaning | Fix |
| --- | --- | --- |
| "Deploy skipped: FLY_API_TOKEN is not set" | the GitHub secret is missing or the token expired (it expires **2027-12-07**) | [Renew the deploy token](#renew-the-deploy-token) |
| "Fly secrets missing: …" | the server would refuse to start | `fly secrets set …`, then re-run |
| "Server would refuse to start" | unreviewed content and no preview flag | see [Preview mode](#preview-mode) |
| release command fails with a connection timeout | the Developer-plan database pauses when nothing is connected and takes 15–25 s to wake | re-run the job |
| release command fails on a migration | the new version is not started; the old one keeps serving | fix the migration, push again |
| health checks fail after the release command | the server exited at start | `fly logs --app koinedidasko`: the first error line says which setting is wrong |
| "The deployed app answers" fails | the machine is up but not reachable from outside | `fly status`, `fly ips list --app koinedidasko` |

When the deploy step fails, the job prints the app's recent Fly logs in the
step "Recent Fly logs"; the first error line there usually names the cause.

### Renew the deploy token

```bash
fly tokens create deploy --app koinedidasko --name github-actions-deploy --expiry 8760h | gh secret set FLY_API_TOKEN --repo leo-aa88/koinedidasko
```

The token goes straight from Fly to GitHub without appearing on screen. Remove
the old one with `fly tokens list --app koinedidasko` and `fly tokens revoke <id>`.

## The database plan and its limits

The Developer plan is meant for small apps: 256 MB, a primary and a replica,
up to 20 direct connections (the app uses at most 10), storage that grows to
5 GB, **one daily backup kept for one day, no point-in-time restore**. A full
disk stops the database.

Move to the Basic plan from the Fly dashboard when the course has real users
whose progress matters, and before the database approaches 4 GB. Basic and
larger plans connect through a pooler (PgBouncer). If the app then logs errors
about prepared statements, replace `DATABASE_URL` with the cluster's **direct**
connection string from the dashboard; one small app does not need the pooler.
This has not been tested, because the current plan has no pooler.

```bash
fly mpg status vmkq60937qk035ln
```

```bash
fly mpg backup list vmkq60937qk035ln
```

Restore creates a **new** cluster (`fly mpg restore --help`). Do one restore
drill before relying on it: restore, `fly mpg connect` to the new cluster, check
`SELECT count(*) FROM users;`, then destroy the drill cluster. No drill has been
done yet.

Privacy: a deleted account disappears from the live database at once and from
the backup when it expires a day later.

## Schema and content changes

- **Schema:** migrations only roll forward. Write changes as expand, then
  contract: add nullable columns or new tables first, deploy code that uses
  them, remove old structures in a later release. `gombit db plan` and
  `gombit db lint` classify a change before it is written; destructive steps
  need an explicit `--allow` and their own note.
- **Content:** learner state refers to stable content ids. A new bundle keeps
  ids; if an id must change, ship a data migration that maps it. Sessions in
  progress keep their own question snapshots.
- **Dependencies and corpora:** one pull request each — Gombit
  (`gombit upgrade --dry-run` first), Go and Node (Dockerfile and CI together),
  Atlas (version and checksum together), corpora
  ([`CONTENT_AUTHORING.md`](CONTENT_AUTHORING.md)).

## Operations

- **Metrics:** `GET /metrics` (Prometheus text). Fly's dashboard covers machine
  CPU and memory.
- **Useful SQL** (all aggregate), through `fly mpg connect`:
  - sign-ins per day: `SELECT date_trunc('day', created_at), count(*) FROM auth_sessions GROUP BY 1 ORDER BY 1 DESC LIMIT 14;`
  - session completion: `SELECT kind, status, count(*) FROM learning_sessions GROUP BY 1, 2;`
  - hardest items: `SELECT i.item_key, count(*) FILTER (WHERE NOT a.correct) AS wrong, count(*) AS total FROM attempts a JOIN session_items i ON i.id = a.session_item_id WHERE a.first_attempt GROUP BY 1 HAVING count(*) >= 20 ORDER BY wrong::float / count(*) DESC LIMIT 30;`
  - review backlog: `SELECT count(*) FROM review_targets WHERE due_at <= now();`
- **Cloudflare proxy:** keep the records DNS-only. Behind the orange-cloud
  proxy the app would see Cloudflare's addresses instead of the visitor's, and
  its rate limiting by address would stop working.
- **Scaling:** the server is stateless; sessions and rate-limit counters are in
  PostgreSQL. The pipeline deploys one machine (`--ha=false`).

## Setting up from scratch

For reference: these are the commands that created the current setup. Run them
again only to rebuild it somewhere else (another app name, account or region).

```bash
fly apps create <app-name> --org <org>
```

```bash
fly mpg create --name <app-name>-db --org <org> --region gru --plan dev-256 --pg-major-version 16
```

```bash
fly mpg attach <CLUSTER_ID> --app <app-name>
```

```bash
fly secrets set APP_SECRET="$(openssl rand -base64 48)" --app <app-name>
```

```bash
fly ips allocate-v4 --shared --app <app-name>
```

```bash
fly ips allocate-v6 --app <app-name>
```

```bash
fly certs add <domain> --app <app-name>
```

```bash
fly tokens create deploy --app <app-name> --name github-actions-deploy --expiry 8760h | gh secret set FLY_API_TOKEN --repo <owner>/<repo>
```

Then set `app`, `primary_region`, `APP_ORIGIN` and `MAIL_FROM` in `fly.toml`,
do steps 1–3 above, and push to `main`. `fly mpg create` and `fly mpg attach`
print the database password; do not paste their output anywhere.
