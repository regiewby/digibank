# Centralized CI/CD (`apps-ci`)

Shared CI/CD configs, Dockerfiles, and scripts referenced by all Digibank Go services and GitHub Actions workflows.

## Contents

- [`.golangci.yml`](./.golangci.yml) — Centralized `golangci-lint` v2 configuration shared across all Go modules.
- [`docker/go-service.Dockerfile`](./docker/go-service.Dockerfile) — Reusable multi-stage Go service Dockerfile (`tini`, non-root user, `ca-certificates`, `tzdata`).
- [`scripts/ci-go.sh`](./scripts/ci-go.sh) — Local CI runner (`go vet`, `golangci-lint`, `go test -race` + 90% coverage gate, `go build`).
- [`scripts/check-coverage.sh`](./scripts/check-coverage.sh) — Enforces minimum unit test coverage (default `90%`) while excluding generated mocks, wiring, and entrypoints.

## Running CI Locally

```bash
./apps-ci/scripts/ci-go.sh identity-service
./apps-ci/scripts/ci-go.sh common
```

## GitHub Actions Architecture

GitHub Actions requires workflow definitions in `.github/workflows/`:

- `.github/workflows/_go-service-ci.yml` — Reusable Go CI/CD workflow (`lint`, `test`, `build`, optional Docker build & push to GHCR) that reads `apps-ci/.golangci.yml`.
- `.github/workflows/ci-go-services.yml` — Path-filtered monorepo entrypoint that detects which Go services changed and runs `_go-service-ci.yml` only for affected services.

## Onboarding a New Go Service

1. Add the service folder to the `filters` list in `.github/workflows/ci-go-services.yml`.
2. Add a job in `.github/workflows/ci-go-services.yml` calling `./.github/workflows/_go-service-ci.yml` with `service-dir`, `service-name`, and (optional) `dockerfile` (either the service's own `deploy/docker/<service>/Dockerfile` or `apps-ci/docker/go-service.Dockerfile`).
3. Point the service's `Makefile` `lint` target to `--config=../apps-ci/.golangci.yml`.
