#!/usr/bin/env bash
set -euo pipefail

if [[ $# -lt 1 ]]; then
  echo "Usage: $0 <coverage-file> [min-coverage]"
  echo "Example: $0 coverage.out 90"
  exit 1
fi

COVERAGE_FILE="$1"
MIN_COVERAGE="${2:-90}"

if [[ ! -f "${COVERAGE_FILE}" ]]; then
  echo "Error: coverage file not found: ${COVERAGE_FILE}"
  exit 1
fi

FILTERED_FILE="$(mktemp)"
trap 'rm -f "${FILTERED_FILE}"' EXIT

# Preserve coverage header line and filter out mocks, wiring, entrypoints, and generated files.
head -n 1 "${COVERAGE_FILE}" > "${FILTERED_FILE}"
tail -n +2 "${COVERAGE_FILE}" \
  | grep -vE "(/mock/|/mock_|_mock\.go:|/cmd/|/internal/config/|/internal/server/|/internal/routes/|routes\.go:|/internal/repository/db/|/internal/entity/|/internal/model/)" \
  >> "${FILTERED_FILE}" || true

if [[ "$(wc -l < "${FILTERED_FILE}")" -le 1 ]]; then
  echo "SKIP: no measurable business-logic statements found yet after filtering boilerplate."
  exit 0
fi

go tool cover -func="${FILTERED_FILE}"

TOTAL_COV="$(go tool cover -func="${FILTERED_FILE}" | awk '/^total:/ {gsub("%", "", $3); print $3}')"
echo "==> Total unit test coverage: ${TOTAL_COV}% (minimum required: ${MIN_COVERAGE}%)"

if ! awk -v cov="${TOTAL_COV}" -v min="${MIN_COVERAGE}" 'BEGIN { exit !(cov + 0 >= min + 0) }'; then
  echo "FAIL: unit test coverage ${TOTAL_COV}% is below the minimum threshold of ${MIN_COVERAGE}%"
  exit 1
fi

echo "PASS: unit test coverage ${TOTAL_COV}% meets minimum ${MIN_COVERAGE}%"
