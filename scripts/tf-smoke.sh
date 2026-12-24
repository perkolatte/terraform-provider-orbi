#!/usr/bin/env bash
#
# tf-smoke.sh — exercise the provider's resources end-to-end through Terraform,
# against the live router, using a LOCAL dev override (never touches
# ~/.terraformrc).
#
# Which resource is driven is selected by ORBI_SMOKE_RESOURCE:
#
#   device_access (default)
#     apply blocks one device (brief disconnect); destroy restores it to allow.
#     Does NOT manage orbi_access_control (the router-wide switch is untouched).
#       ORBI_SMOKE_MAC=7C:78:B2:CA:3C:0D scripts/tf-smoke.sh plan|apply|destroy
#
#   reservation
#     apply adds a DHCP address reservation; destroy removes it. Wi-Fi is
#     unaffected; the DHCP service restarts briefly. Use a spare/unused IP.
#       ORBI_SMOKE_RESOURCE=reservation \
#       ORBI_SMOKE_RES_IP=10.0.0.250 ORBI_SMOKE_RES_MAC=02:00:00:00:00:01 \
#       ORBI_SMOKE_RES_NAME=tf-smoke-test scripts/tf-smoke.sh plan|apply|destroy
#
# Credentials come from ORBI_PASSWORD, else the macOS keychain (orbilogin.com).
set -euo pipefail

cmd="${1:-plan}"
root="$(cd "$(dirname "$0")/.." && pwd)"
resource="${ORBI_SMOKE_RESOURCE:-device_access}"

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

case "$resource" in
  device_access)
    mac="${ORBI_SMOKE_MAC:-}"
    [[ -z "$mac" ]] && { echo "ORBI_SMOKE_MAC is required (the MAC to block/allow)." >&2; exit 1; }
    cat > "$smoke/main.tf" <<'TF'
terraform {
  required_providers { orbi = { source = "perkolatte/orbi" } }
}
provider "orbi" {
  host     = "10.0.0.1"
  username = "admin"
}
variable "mac" { type = string }
resource "orbi_device_access" "smoke" {
  mac    = var.mac
  access = "block"
}
TF
    tfargs=(-var "mac=$mac")
    ;;

  reservation)
    ip="${ORBI_SMOKE_RES_IP:-}"
    mac="${ORBI_SMOKE_RES_MAC:-}"
    name="${ORBI_SMOKE_RES_NAME:-tf-smoke-test}"
    [[ -z "$ip" || -z "$mac" ]] && { echo "ORBI_SMOKE_RES_IP and ORBI_SMOKE_RES_MAC are required." >&2; exit 1; }
    cat > "$smoke/main.tf" <<'TF'
terraform {
  required_providers { orbi = { source = "perkolatte/orbi" } }
}
provider "orbi" {
  host     = "10.0.0.1"
  username = "admin"
}
variable "ip"   { type = string }
variable "mac"  { type = string }
variable "name" { type = string }
resource "orbi_dhcp_reservation" "smoke" {
  ip   = var.ip
  mac  = var.mac
  name = var.name
}
TF
    tfargs=(-var "ip=$ip" -var "mac=$mac" -var "name=$name")
    ;;

  *)
    echo "unknown ORBI_SMOKE_RESOURCE=$resource (want device_access|reservation)" >&2
    exit 1
    ;;
esac

export ORBI_HOST="${ORBI_HOST:-10.0.0.1}"
export ORBI_USERNAME="${ORBI_USERNAME:-admin}"
if [[ -z "${ORBI_PASSWORD:-}" ]]; then
  export ORBI_PASSWORD="$(security find-internet-password -s orbilogin.com -a "$ORBI_USERNAME" -w)"
fi

cd "$smoke"
case "$cmd" in
  apply|destroy) terraform "$cmd" -auto-approve "${tfargs[@]}" ;;
  *)             terraform "$cmd" "${tfargs[@]}" ;;
esac
