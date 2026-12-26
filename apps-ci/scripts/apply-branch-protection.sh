#!/usr/bin/env bash
set -euo pipefail

REPO="${1:-regiewby/digibank}"
BRANCH="${2:-master}"
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
CONFIG_FILE="${SCRIPT_DIR}/../github/master-branch-protection.json"

echo "==> Applying branch protection rules to ${REPO} (${BRANCH})..."
gh api \
  --method PUT \
  -H "Accept: application/vnd.github+json" \
  "/repos/${REPO}/branches/${BRANCH}/protection" \
  --input "${CONFIG_FILE}"

echo "==> Branch protection applied: merges to ${BRANCH} now require passing 'CI Gate'."
