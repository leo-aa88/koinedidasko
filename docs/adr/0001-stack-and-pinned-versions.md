# ADR 0001 — Stack and pinned versions

**Status:** accepted · 2026-12-07

## Decision

| Component | Version actually used | Where pinned |
| --- | --- | --- |
| Gombit | v0.10.0 (CLI and module) | `go.mod`, `gombit.yaml` |
| Go | 1.26.9 language level; 1.26.11 toolchain in the image | `go.mod`, `Dockerfile` |
| Huma | v2.40.0 (via Gombit) | `go.sum` |
| Gin | v1.12.0 (via Gombit) | `go.sum` |
| GORM | v1.31.2 | `go.mod` |
| Atlas Community | v1.3.0, SHA-256 `10d7913e…ac70b` | `Dockerfile`, CI |
| PostgreSQL | 16 (local and CI); Fly Managed Postgres in production | `compose.yaml`, CI |
| Node | 24.13.1 | `Dockerfile`, CI |
| React / react-router / Vite | 19 / 7 / 6 | `frontend/package-lock.json` |
| openapi-typescript / openapi-fetch | 7.13.0 / 0.17.0 (what `gombit client generate` uses) | `frontend/package-lock.json` |

The app was created with `gombit new koinedidasko --database postgres --auth cookie --ui minimal`.
The scaffold's example `product` feature and the framework's auth models were removed.

## What was inspected, not assumed

Gombit's own `AGENTS.md`, `README.md`, `docs/auth.md`, `docs/auth-cookie.md`,
`docs/security.md`, `docs/router.md`, `docs/contract.md`, `docs/client.md`,
`docs/migrations.md`, `docs/health.md`, `docs/build.md` and the source of
`framework/app.go`, `auth/csrf.go`, `auth/mount.go`, `config/config.go` in the
module cache at v0.10.0.

## Framework conventions followed

- Huma-typed handlers registered on `app.API()`; OpenAPI is emitted from them
  (`gombit openapi generate`) and the TypeScript client is generated from that
  (`gombit client generate`). No hand-written client.
- Response envelope `{"data": …}` / `{"error": {code, message, fields?, request_id}}`.
- GORM models → Atlas versioned SQL via `gombit db makemigrations`; applied with
  `gombit db migrate`. The server does not auto-migrate.
- Feature packages under `internal/`.

## Deviations from the design document, with reasons

1. **Error body.** The TDD sketches `{code, message, requestId}`. Gombit's fixed
   envelope is `{"error": {code, message, fields?, request_id}}` with codes
   `authentication`, `authorization`, `not_found`, `conflict`, `validation_error`,
   `rate_limited`, `dependency_unavailable`, `internal`. The framework envelope is
   used unchanged so the generated client's `ContractError` works.
2. **Health paths.** Gombit serves `/livez` (liveness, no dependencies) and
   `/readyz` (database reachable, not shutting down) and deliberately has no
   `/healthz`. Both are used by `fly.toml`; `/healthz` is added as a plain
   liveness alias because the TDD names it.
3. **Table name.** GORM pluralises `LessonProgress` to `lesson_progresses` and
   `TargetEvidence` to `target_evidences`.
4. **Environment names.** Gombit reads `GOMBIT_*`. The TDD's `APP_ENV`, `PORT`,
   `DATABASE_URL`, `MIGRATION_DATABASE_URL`, `LOG_LEVEL` are accepted as aliases
   (`internal/platform/env.go`).
5. **Auth.** See ADR 0002.
6. **Content tooling.** One command `cmd/content` with subcommands
   (`fetch`, `import`, `build`, `validate`, `preview`) instead of separate
   `content-import` / `content-validate` binaries.
