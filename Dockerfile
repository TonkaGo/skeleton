# syntax=docker/dockerfile:1.14
# Foundation Inky v2.0.0-beta.11 runs only in the build stage.
FROM scratch AS inky-amd64
ADD --checksum=sha256:7a29d8a3893d8af4715d5eeda91cfbf53b8fcb7d921f109fb337ecf054503c10 https://github.com/foundation/inky/releases/download/v2.0.0-beta.11/inky-x86_64-unknown-linux-gnu.tar.gz /inky.tgz
FROM scratch AS inky-arm64
ADD --checksum=sha256:859ed94851e48700e7618829540900d825ec57822ef6ac5aac8464bc22583a4a https://github.com/foundation/inky/releases/download/v2.0.0-beta.11/inky-aarch64-unknown-linux-gnu.tar.gz /inky.tgz
FROM inky-${BUILDARCH} AS inky

FROM --platform=$BUILDPLATFORM oven/bun:1 AS frontend-build
WORKDIR /app/frontend
COPY frontend/package.json frontend/bun.lock ./
RUN bun install --frozen-lockfile
COPY --from=inky /inky.tgz /tmp/inky.tgz
RUN tar -xzf /tmp/inky.tgz -C /usr/local/bin inky
COPY frontend/ ./
COPY templates/ /app/templates/
RUN bun run --bun build:email

FROM golang:1.27.5-bookworm AS builder
WORKDIR /src
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY . .
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/tonkago ./cmd/tonkago

# The Core image brings the programs for images and videos.
# "tonkago update" sets both versions from go.mod.
# The server runs as user 10001. --chmod makes its files readable even when the
# checkout has private permissions.
FROM ghcr.io/tonkago/core:2026.12.4
WORKDIR /app
COPY --chmod=u=rwX,go=rX --from=ghcr.io/tonkago/studio:2026.12.1 /dist ./admin-dist
COPY --chmod=u=rwX,go=rX --from=builder /out/tonkago /app/tonkago
COPY --chmod=u=rwX,go=rX --from=frontend-build /app/frontend/dist /app/frontend-dist
COPY --chmod=u=rwX,go=rX --from=frontend-build /app/var/build/themes/ ./build/themes/
COPY --chmod=u=rwX,go=rX config ./config
COPY --chmod=u=rwX,go=rX bricks/ ./bricks/

# The server copies the frontend to /data/static when it starts.
ENV TONKAGO_FRONTEND_DIST_DIR=/app/frontend-dist \
    TONKAGO_BRICKS_DIR=/app/bricks \
    TONKAGO_THEMES_DIR=/app/build/themes
