# Koine Didasko — developer commands. `make setup` once, then `make dev`.
SHELL := /bin/bash
TEST_DATABASE_URL ?= postgres://koine:koine-dev-only@127.0.0.1:54329/koinedidasko_test?sslmode=disable
MANAGE := go run ./cmd/gombit

.PHONY: setup db migrate dev server frontend build test test-go test-frontend e2e \
        content-fetch content-import content-build content-validate content-release-gate \
        api-generate api-check lint fmt docker

## One-time local setup: env file, database, migrations, frontend dependencies.
setup:
	@test -f .env || cp .env.example .env
	docker compose up -d --wait
	@for db in koinedidasko_test koinedidasko_e2e; do \
	  docker compose exec -T postgres psql -U koine -d koinedidasko -tc "SELECT 1 FROM pg_database WHERE datname='$$db'" | grep -q 1 \
	    || docker compose exec -T postgres psql -U koine -d koinedidasko -c "CREATE DATABASE $$db"; \
	done
	$(MANAGE) db migrate
	cd frontend && npm ci

db:
	docker compose up -d --wait

## Apply pending versioned migrations (the same command the release runs).
migrate:
	$(MANAGE) db migrate

## API on :8080 and Vite on :5173 together. Sign-in links appear in the app.
## gombit dev (v0.10.0) runs the frontend with pnpm whenever pnpm is on PATH,
## even with a package-lock.json; pnpm then reinstalls node_modules its own way.
## This project uses npm, so a pnpm shim that forwards to npm comes first on PATH.
dev:
	@mkdir -p tmp/npm-shim
	@printf '#!/bin/sh\nexec npm "$$@"\n' > tmp/npm-shim/pnpm && chmod +x tmp/npm-shim/pnpm
	PATH="$(CURDIR)/tmp/npm-shim:$$PATH" gombit dev

server:
	go run ./cmd/server

frontend:
	cd frontend && npm run dev

## Production-style single binary with the frontend embedded (bin/server, bin/manage).
build:
	cd frontend && npm ci && npm run build
	mkdir -p internal/web/static
	find internal/web/static -mindepth 1 ! -name .keep -delete
	cp -r frontend/dist/. internal/web/static/
	CGO_ENABLED=0 go build -trimpath -o bin/server ./cmd/server
	CGO_ENABLED=0 go build -trimpath -o bin/manage ./cmd/gombit

test: test-go test-frontend

## Unit tests plus the PostgreSQL integration suite (wipes TEST_DATABASE_URL).
test-go:
	TEST_DATABASE_URL="$(TEST_DATABASE_URL)" go test -race -count=1 ./...

test-frontend:
	cd frontend && npm run typecheck && npm run lint && npm test

## Browser end-to-end suite (starts its own server from bin/server; run `make build` first).
e2e:
	cd e2e && npm ci && npx playwright install chromium && npx playwright test

# ---- content pipeline (docs/CONTENT_AUTHORING.md) ---------------------------
## Download the pinned corpora into .corpus-cache/ (network; checksums verified).
content-fetch:
	go run ./cmd/content fetch

## Recount lemmas and re-extract verses from the cached corpora.
content-import:
	go run ./cmd/content import

## Compile content/authoring + content/corpus into content/bundle.
content-build:
	go run ./cmd/content build

## Validate the bundle as a candidate (fails only on real inconsistencies).
content-validate:
	go run ./cmd/content validate --report content/bundle-validation.json

## The production gate: also fails while editorial review is incomplete.
content-release-gate:
	go run ./cmd/content validate --release

# ---- API contract -----------------------------------------------------------
## Regenerate openapi.json and the TypeScript client from a running server.
api-generate:
	$(MANAGE) openapi generate
	$(MANAGE) client generate

## Fail if the committed OpenAPI document or client differ from the running server.
api-check:
	$(MANAGE) client check --url http://127.0.0.1:8080/openapi.json

fmt:
	gofmt -w cmd internal content

lint:
	@test -z "$$(gofmt -l cmd internal content)" || (gofmt -l cmd internal content; echo "run make fmt"; exit 1)
	go vet ./...
	cd frontend && npm run lint

docker:
	docker build -t koinedidasko:local .
