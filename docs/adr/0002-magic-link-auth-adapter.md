# ADR 0002 — Passwordless sign-in is a thin adapter, not the framework's auth

**Status:** accepted · 2026-12-07

## Context

The product requires passwordless email magic links with opaque, server-side
sessions in a `__Host-` cookie (TDD §12). Gombit v0.10.0 was inspected for this.

## What Gombit v0.10.0 offers

- Email + **password** registration and login (`POST /auth/register`, `/auth/login`).
- A cookie mode whose session is a JWT access token in `gombit_access` plus a
  rotating refresh token in `gombit_refresh`.
- Single-use hashed tokens (`auth_one_time_tokens`) for email verification and
  password reset only.
- A signed double-submit CSRF middleware (`auth.CSRFMiddleware`), exported.
- No magic-link sign-in. Auth routes are mounted whenever `GOMBIT_JWT_SECRET`
  is set, and they always include the password endpoints.

It therefore does not satisfy: no passwords, an opaque DB-backed session, the
`__Host-` cookie prefix, absolute + idle expiry, UUID users.

## Decision

- Leave `GOMBIT_JWT_SECRET` empty so the framework mounts **no** auth routes.
- Implement `internal/authn` (about 250 lines): `magic_links`, `auth_sessions`,
  `auth_rate_limits`; SHA-256-only token storage; atomic single-use consumption
  (`UPDATE … WHERE consumed_at IS NULL AND expires_at > now RETURNING`); user
  created on first successful confirmation; 30-day absolute and 7-day idle
  expiry enforced server-side; fixed-window DB counters keyed by HMAC.
- **Reuse** the framework's `auth.CSRFMiddleware` unchanged, keyed with
  `APP_SECRET`, installed globally with `app.Router().Use(...)` together with a
  strict Origin check. The scaffolded frontend client already echoes the
  `gombit_csrf` cookie as `X-CSRF-Token`.
- Mail goes through a one-method `Mailer` interface with a Resend HTTPS adapter
  and a local in-memory sink.

## Consequences

- No password, JWT, refresh-token or admin surface exists in this app.
- The framework's `/admin/` SPA (cookie-mode only) is not mounted.
- If a later Gombit release ships magic links with opaque sessions, this
  package can be replaced; the tables are small and self-contained.
