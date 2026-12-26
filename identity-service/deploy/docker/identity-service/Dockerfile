# syntax=docker/dockerfile:1

# --- Build Stage ---
FROM golang:1.26-bookworm AS builder

WORKDIR /src

# Download dependencies first for better layer caching.
COPY go.mod go.sum ./
RUN go mod download

COPY . .

ARG TARGETOS=linux
ARG TARGETARCH=amd64

RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} \
    go build -trimpath -ldflags="-s -w" -o /out/identity-service ./cmd/main.go

# --- Runtime Stage ---
FROM debian:13-slim AS runtime

RUN apt-get update \
    && apt-get install -y --no-install-recommends \
        tini \
        ca-certificates \
        tzdata \
    && rm -rf /var/lib/apt/lists/* \
    && groupadd --system --gid 10001 appgroup \
    && useradd --system --uid 10001 --gid appgroup --no-create-home --shell /usr/sbin/nologin appuser

WORKDIR /app

COPY --from=builder --chown=appuser:appgroup /out/identity-service /app/identity-service
COPY --chown=appuser:appgroup config.json /app/config.json

USER appuser

EXPOSE 8082

ENTRYPOINT ["/usr/bin/tini", "--"]
CMD ["/app/identity-service"]
