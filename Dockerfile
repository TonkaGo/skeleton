# Builds the project binary from the core module dependency.
FROM golang:1.27.5-bookworm AS build
WORKDIR /src
ENV GOPRIVATE=github.com/TonkaGo/*
COPY go.mod go.sum ./
RUN go mod download || true
COPY cmd ./cmd
RUN CGO_ENABLED=0 go build -o /out/tonkago ./cmd/tonkago

FROM debian:bookworm-slim
RUN apt-get update && apt-get install -y --no-install-recommends curl ca-certificates && rm -rf /var/lib/apt/lists/*
WORKDIR /app
COPY --from=build /out/tonkago /app/tonkago
COPY templates ./templates
COPY config ./config
RUN useradd -r -u 10001 tonkago && chown -R tonkago:tonkago /app
USER tonkago
EXPOSE 8080
HEALTHCHECK CMD curl -fsS http://127.0.0.1:8080/healthz || exit 1
ENTRYPOINT ["/app/tonkago"]
