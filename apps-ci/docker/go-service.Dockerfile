# syntax=docker/dockerfile:1

# Centralized multi-stage Dockerfile for Digibank Go services.
# Example usage from repo root:
#   docker build -f apps-ci/docker/go-service.Dockerfile \
#     --build-arg SERVICE_NAME=identity-service \
#     --build-arg SERVICE_PORT=8082 \
#     -t digibank/identity-service:latest ./identity-service

ARG GO_VERSION=1.26

# --- Build Stage ---
FROM golang:${GO_VERSION}-bookworm AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

ARG SERVICE_NAME=service
ARG TARGETOS=linux
ARG TARGETARCH=amd64

RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} \
    go build -trimpath -ldflags="-s -w" -o /out/app ./cmd/main.go

# --- Runtime Stage ---
FROM debian:13-slim AS runtime

ARG SERVICE_PORT=8080

RUN apt-get update \
    && apt-get install -y --no-install-recommends \
        tini \
        ca-certificates \
        tzdata \
    && rm -rf /var/lib/apt/lists/* \
    && groupadd --system --gid 10001 appgroup \
    && useradd --system --uid 10001 --gid appgroup --no-create-home --shell /usr/sbin/nologin appuser

WORKDIR /app

COPY --from=builder --chown=appuser:appgroup /out/app /app/app
COPY --chown=appuser:appgroup config.json /app/config.json

USER appuser

EXPOSE ${SERVICE_PORT}

ENTRYPOINT ["/usr/bin/tini", "--"]
CMD ["/app/app"]
