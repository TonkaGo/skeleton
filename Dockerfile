# syntax=docker/dockerfile:1.7
FROM --platform=$BUILDPLATFORM oven/bun:1 AS studio-build
WORKDIR /app/studio
ADD https://github.com/TonkaGo/TonkaGoStudio.git#d36a102c205a894db19fe086ff8ba09799c2a731 ./
RUN bun install --frozen-lockfile && bun run build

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

FROM --platform=$BUILDPLATFORM golang:1.27.5-bookworm AS builder
ARG TARGETOS TARGETARCH
WORKDIR /src
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY . .
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -ldflags="-s -w" -o /out/tonkago ./cmd/tonkago

FROM debian:bookworm-slim AS runtime
RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates curl webp libavif-bin imagemagick libimage-exiftool-perl librsvg2-bin ffmpeg \
    && rm -rf /var/lib/apt/lists/* \
    && groupadd --system --gid 10001 tonkago \
    && useradd --system --uid 10001 --gid tonkago --home-dir /tmp --shell /usr/sbin/nologin tonkago \
    && install -d -o tonkago -g tonkago \
        /data /data/storage /data/static /data/extensions /app

WORKDIR /app
COPY --from=builder /out/tonkago /app/tonkago
COPY --from=studio-build /app/studio/dist /app/admin-dist
COPY --from=frontend-build /app/frontend/dist /app/frontend-dist
COPY scripts/install-layout.sh scripts/entrypoint.sh /app/
COPY --from=frontend-build /app/var/build/themes/ ./build/themes/
COPY config ./config
ADD https://github.com/TonkaGo/TonkaGoBricks.git#18fca44796140233e643f02381c3773a2c6f859c ./bricks

ENV TONKAGO_BIND_ADDR=0.0.0.0:8080 \
    TONKAGO_DATA_DIR=/data \
    TONKAGO_ADMIN_DIST_DIR=/app/admin-dist \
    TONKAGO_BRICKS_DIR=/app/bricks \
    TONKAGO_THEMES_DIR=/app/build/themes \
    TONKAGO_COOKIE_SECURE=true \
    TONKAGO_LOG=info,tonkago=debug \
    HOME=/tmp

EXPOSE 8080
USER tonkago

HEALTHCHECK --interval=30s --timeout=3s --start-period=10s --retries=3 \
    CMD curl -fsS http://127.0.0.1:8080/healthz || exit 1

ENTRYPOINT ["/bin/sh", "/app/entrypoint.sh"]
CMD ["serve"]
