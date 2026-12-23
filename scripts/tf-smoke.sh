#!/usr/bin/env bash
#
# tf-smoke.sh — exercise the provider's resources end-to-end through Terraform,
# against the live router, using a LOCAL dev override (never touches
# ~/.terraformrc).
#
# Scope: orbi_device_access only. apply blocks one device (brief disconnect);
# destroy restores it to allow. It does NOT manage orbi_access_control, so the
# router-wide access-control switch is never changed by this script.
#
# Usage:
#   ORBI_SMOKE_MAC=7C:78:B2:CA:3C:0D scripts/tf-smoke.sh plan     # safe, read-only
#   ORBI_SMOKE_MAC=... scripts/tf-smoke.sh apply                  # blocks the device
#   ORBI_SMOKE_MAC=... scripts/tf-smoke.sh destroy                # restores to allow
#
# Credentials come from ORBI_PASSWORD, else the macOS keychain (orbilogin.com).
set -euo pipefail

cmd="${1:-plan}"
root="$(cd "$(dirname "$0")/.." && pwd)"

mac="${ORBI_SMOKE_MAC:-}"
if [[ -z "$mac" ]]; then
  echo "ORBI_SMOKE_MAC is required (the MAC to block/allow)." >&2
  exit 1
fi

# Build the provider into a local dir and point Terraform at it via a local
# CLI-config file, so nothing global changes.
bindir="$root/.dev-bin"
mkdir -p "$bindir"
( cd "$root" && go build -o "$bindir/terraform-provider-orbi" . )

tfrc="$root/.dev.tfrc"
cat > "$tfrc" <<RC
provider_installation {
  dev_overrides { "perkolatte/orbi" = "$bindir" }
  direct {}
}
RC
export TF_CLI_CONFIG_FILE="$tfrc"

smoke="$root/.dev-smoke"
mkdir -p "$smoke"
cat > "$smoke/main.tf" <<'TF'
terraform {
  required_providers {
    orbi = { source = "perkolatte/orbi" }
  }
}

provider "orbi" {
  host     = "10.0.0.1"
  username = "admin"
  # password from ORBI_PASSWORD
}

variable "mac" {
  type = string
}

# Only the per-device resource; access control is already enabled router-wide
# and is intentionally not managed here.
resource "orbi_device_access" "smoke" {
  mac    = var.mac
  access = "block"
}
TF

export ORBI_HOST="${ORBI_HOST:-10.0.0.1}"
export ORBI_USERNAME="${ORBI_USERNAME:-admin}"
if [[ -z "${ORBI_PASSWORD:-}" ]]; then
  export ORBI_PASSWORD="$(security find-internet-password -s orbilogin.com -a "$ORBI_USERNAME" -w)"
fi

cd "$smoke"
case "$cmd" in
  apply|destroy) terraform "$cmd" -auto-approve -var "mac=$mac" ;;
  *)             terraform "$cmd" -var "mac=$mac" ;;
esac
