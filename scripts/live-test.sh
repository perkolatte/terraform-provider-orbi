#!/usr/bin/env bash
#
# live-test.sh — run the live Orbi SOAP tests against the real router.
#
# These tests are skipped by the normal `go test`/CI run (they need a reachable
# router), so run them explicitly with this helper.
#
# Credentials:
#   - ORBI_PASSWORD, if already set in the environment, is used as-is.
#   - Otherwise, on macOS, the password is read from the login keychain item
#     for host ORBI_HOST (default orbilogin.com) and user ORBI_USERNAME.
#
# Usage:
#   scripts/live-test.sh                  # runs TestLiveSOAP
#   scripts/live-test.sh TestSomethingElse
#   ORBI_HOST=10.0.0.1 scripts/live-test.sh
#
set -euo pipefail

export ORBI_HOST="${ORBI_HOST:-10.0.0.1}"
export ORBI_USERNAME="${ORBI_USERNAME:-admin}"

if [[ -z "${ORBI_PASSWORD:-}" ]]; then
  if command -v security >/dev/null 2>&1; then
    # macOS keychain. -s matches the keychain item's "where"/server field.
    export ORBI_PASSWORD="$(security find-internet-password -s orbilogin.com -a "$ORBI_USERNAME" -w)"
  fi
fi

if [[ -z "${ORBI_PASSWORD:-}" ]]; then
  echo "ORBI_PASSWORD is not set and could not be read from the keychain." >&2
  echo "Set ORBI_PASSWORD and re-run." >&2
  exit 1
fi

cd "$(dirname "$0")/.."
exec go test ./internal/orbi -run "${1:-TestLiveSOAP}" -v -count=1
