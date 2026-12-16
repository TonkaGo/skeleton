#syntax=docker/dockerfile:1.7

# Fresh-server build for a skeleton project. The build context is
# the PARENT directory containing the sibling checkouts:
#   docker build -f skeleton/Dockerfile .
# (scripts/quickstart.sh prepares that layout and .dockerignore.)

FROM oven/bun:1 AS studio-build
WORKDIR /app/studio
COPY tonkago/studio/package.json tonkago/studio/bun.lock ./
COPY tonkago/openapi /app/openapi
RUN bun install --frozen-lockfile
COPY tonkago/studio/ ./
RUN bun run codegen && bun run build

FROM golang:1.27.5-bookworm AS builder
WORKDIR /src
ENV GOPRIVATE=github.com/TonkaGo/*
COPY tonkago ./tonkago
COPY skeleton ./skeleton
COPY TonkaGoShop ./TonkaGoShop
COPY TonkaGoNewsletter ./TonkaGoNewsletter
COPY TonkaGoAI ./TonkaGoAI
WORKDIR /src/skeleton
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/tonkago ./cmd/tonkago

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
COPY skeleton/templates ./templates
COPY skeleton/config ./config
COPY tonkago/bricks ./bricks

ENV TONKAGO_BIND_ADDR=0.0.0.0:8080 \
    TONKAGO_DATA_DIR=/data \
    TONKAGO_ADMIN_DIST_DIR=/app/admin-dist \
    TONKAGO_BRICKS_DIR=/app/bricks \
    TONKAGO_THEMES_DIR=/app/templates \
    TONKAGO_COOKIE_SECURE=true \
    TONKAGO_LOG=info,tonkago=debug \
    HOME=/tmp

EXPOSE 8080
USER tonkago

HEALTHCHECK --interval=30s --timeout=3s --start-period=10s --retries=3 \
    CMD curl -fsS http://127.0.0.1:8080/healthz || exit 1

ENTRYPOINT ["/app/tonkago"]
CMD ["serve"]
