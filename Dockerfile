# syntax=docker/dockerfile:1.7
# Koine Didasko — one stateless image: Go API + embedded React app + embedded
# curriculum bundle, plus the management binary used for the release migration.
# No corpus files and no network access to corpora are needed at build or run.

ARG GO_VERSION=1.26.11
ARG NODE_VERSION=24.13.1
ARG ATLAS_VERSION=v1.3.0
ARG ATLAS_SHA256=10d7913e3dce43ab99b8d71534a4cbadaf11a16dc293adf3b91d10e83a0ac70b

# ---- frontend ---------------------------------------------------------------
FROM node:${NODE_VERSION}-alpine AS frontend
WORKDIR /src/frontend
COPY frontend/package.json frontend/package-lock.json ./
RUN npm ci --no-audit --no-fund
COPY frontend/ ./
RUN npm run build

# ---- backend ----------------------------------------------------------------
FROM golang:${GO_VERSION}-bookworm AS backend
ARG ATLAS_VERSION
ARG ATLAS_SHA256
WORKDIR /src
# Atlas Community Edition applies the versioned SQL migrations; pinned by checksum.
RUN curl -fsSL -o /usr/local/bin/atlas "https://release.ariga.io/atlas/atlas-community-linux-amd64-${ATLAS_VERSION}" \
 && echo "${ATLAS_SHA256}  /usr/local/bin/atlas" | sha256sum -c - \
 && chmod 0755 /usr/local/bin/atlas
COPY go.mod go.sum ./
RUN go mod download
COPY cmd/ cmd/
COPY internal/ internal/
COPY content/embed.go content/embed.go
COPY content/bundle/ content/bundle/
COPY --from=frontend /src/frontend/dist/ internal/web/static/
ENV CGO_ENABLED=0 GOFLAGS=-trimpath
RUN go build -ldflags="-s -w" -o /out/server ./cmd/server \
 && go build -ldflags="-s -w" -o /out/manage ./cmd/gombit

# ---- runtime ----------------------------------------------------------------
# distroless/static: no shell, no package manager, CA certificates included,
# runs as the unprivileged "nonroot" user (uid 65532).
FROM gcr.io/distroless/static-debian12:nonroot
WORKDIR /app
COPY --from=backend /out/server /app/server
COPY --from=backend /out/manage /app/manage
COPY --from=backend /usr/local/bin/atlas /usr/local/bin/atlas
COPY database/migrations/ /app/database/migrations/
COPY gombit.yaml /app/gombit.yaml
ENV APP_ENV=production \
    PORT=8080 \
    GOMBIT_DATABASE_DRIVER=postgres \
    GOMBIT_DOCS_ENABLED=false \
    GOMBIT_COOKIE_SECURE=true \
    GOMBIT_LOG_SINK=stderr
EXPOSE 8080
USER nonroot:nonroot
# Health is checked by the platform against /livez and /readyz (fly.toml); a
# distroless image has no shell or curl for a Docker HEALTHCHECK.
# CMD, not ENTRYPOINT: Fly runs the release command (`/app/manage db migrate`)
# by replacing the image command. With an ENTRYPOINT the release machine would
# start the server with those words as arguments and never finish.
CMD ["/app/server"]
