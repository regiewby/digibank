#!/usr/bin/env bash
set -euo pipefail

if [[ $# -lt 1 ]]; then
  echo "Usage: $0 <service-dir> [min-coverage]"
  echo "Example: $0 identity-service 90"
  exit 1
fi

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "${SCRIPT_DIR}/../.." && pwd)"
SERVICE_DIR="${REPO_ROOT}/$1"
MIN_COVERAGE="${2:-90}"
LINT_CONFIG="${REPO_ROOT}/apps-ci/.golangci.yml"

if [[ ! -f "${SERVICE_DIR}/go.mod" ]]; then
  echo "Error: ${SERVICE_DIR}/go.mod not found"
  exit 1
fi

echo "==> Running CI checks for $1"
cd "${SERVICE_DIR}"

echo "==> [1/4] go vet ./..."
go vet ./...

echo "==> [2/4] golangci-lint (config: apps-ci/.golangci.yml)"
golangci-lint run --config="${LINT_CONFIG}"

echo "==> [3/4] go test -race (minimum coverage: ${MIN_COVERAGE}%)"
COVER_FILE="$(mktemp)"
trap 'rm -f "${COVER_FILE}"' EXIT
go test -race -coverpkg=./... -coverprofile="${COVER_FILE}" -covermode=atomic ./...
"${SCRIPT_DIR}/check-coverage.sh" "${COVER_FILE}" "${MIN_COVERAGE}"

echo "==> [4/4] go build ./..."
go build ./...

echo "==> CI passed for $1"
