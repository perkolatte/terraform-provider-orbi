# terraform-provider-orbi

A Terraform provider for **NETGEAR Orbi** mesh systems (RBR/RBS, e.g. RBR850 + RBS850).

NETGEAR ships no public API for Orbi, so this provider speaks the same
undocumented SOAP endpoint the Orbi mobile app uses. It started as a way to
manage a home RBR850 mesh as code instead of clicking through the web admin and
the phone app.

> **Status: early.** Two data sources and two access-control resources work
> today (verified against a live RBR850 mesh). DHCP reservations are next.
> Expect breakage across Orbi firmware versions — this is reverse-engineered,
> not a supported interface.

## Why

Managing an Orbi by hand is error-prone. A satellite can sit on the network yet
never finish pairing (it answers pings and gets a DHCP lease but is missing from
the router's firmware list, broadcasts `NETGEAR_ORBI_hidden09` instead of your
SSID, and silently drops its clients' internet). This provider makes that state
*visible and assertable* in a `terraform plan`.

## Data sources

### `orbi_satellites`

Every mesh node, with `name`, `model`, `serial`, `ip`, `mac`, `firmware`,
`backhaul` (`wired`/`5GHz`), and `parent_mac`.

### `orbi_devices`

Every attached client, with `ip`, `name`, `mac`, `type`, `link_rate`, `signal`,
`ssid`, `access` (`Allow`/`Block`), and `node_mac_hint`.

### `orbi_wireless`

Per-band radio config (2.4 GHz and 5 GHz): `band`, `enabled`, `ssid_broadcast`,
`status`, `ssid`, `region`, `channel`, `wireless_mode`, `encryption`, and `mac`.
The WPA passphrase is intentionally not exposed.

### `orbi_dhcp_reservations`

All DHCP address reservations, each with `index`, `ip`, `name`, and `mac`. Read
from the web admin UI (see below), not SOAP.

> **Firmware quirk:** some firmware/transports return each client's parent-node
> MAC scrambled (e.g. `656C2280:74735FCC:...`). Over the HTTPS endpoint on
> RBR850 V7.2.8.8 it comes back as a clean MAC; when it doesn't, `node_mac_hint`
> is a best-effort decode. See `ParseConnAPMAC` and its test.

## Resources

### `orbi_access_control`

The router-wide access-control switch (a singleton). Per-device blocks only
take effect while this is enabled.

```hcl
resource "orbi_access_control" "this" {
  enabled = true
}
```

### `orbi_device_access`

Allow or block one client by MAC. Changing `mac` replaces the resource;
`access` updates in place. Destroying it restores the device to `allow`.

```hcl
resource "orbi_device_access" "guest_tv" {
  mac    = "AA:BB:CC:DD:EE:FF"
  access = "block" # or "allow"

  depends_on = [orbi_access_control.this]
}
```

> **Blocking disconnects the device.** `import` by MAC:
> `terraform import orbi_device_access.guest_tv AA:BB:CC:DD:EE:FF`.

## Usage

```hcl
provider "orbi" {
  host     = "10.0.0.1"
  username = "admin"
  # password via ORBI_PASSWORD env var
}

data "orbi_satellites" "all" {}

output "satellite_count" {
  value = length(data.orbi_satellites.all.satellites)
}
```

Configuration resolves from the provider block, then env vars
(`ORBI_HOST`, `ORBI_USERNAME`, `ORBI_PASSWORD`), then defaults
(`10.0.0.1` / `admin`). Prefer the env var for the password.

## Develop

```sh
make build   # compile the plugin
make test    # unit tests (no router needed)
make testacc # acceptance tests against a real Orbi (set ORBI_* env vars)
make docs    # regenerate docs/ from the schema + examples (tfplugindocs)
```

### Try it locally (no registry)

Build and install the binary, then point Terraform at it with a dev override so
`terraform plan` uses your local build instead of the registry:

```sh
make install   # installs terraform-provider-orbi into $GOBIN (e.g. ~/go/bin)
```

Add to `~/.terraformrc`:

```hcl
provider_installation {
  dev_overrides {
    "perkolatte/orbi" = "/Users/you/go/bin" # dir containing the binary
  }
  direct {}
}
```

Then, with `ORBI_PASSWORD` exported, run `terraform plan` in a config that uses
the provider. (With a dev override, skip `terraform init`.)

There are also live smoke tests, skipped unless `ORBI_HOST` is set:

```sh
ORBI_HOST=10.0.0.1 ORBI_PASSWORD=... go test ./internal/orbi -run TestLiveSOAP -v
# or: scripts/live-test.sh TestLiveSOAP   (reads the password from the macOS keychain)
```

## Roadmap

- [x] `orbi_satellites`, `orbi_devices`, `orbi_wireless` data sources
- [x] `orbi_access_control` resource (router-wide on/off)
- [x] `orbi_device_access` resource (allow/block a MAC, with `terraform import`)
- [x] `orbi_dhcp_reservations` data source (web-admin flow, not SOAP — read path)
- [x] `orbi_dhcp_reservation` resource (add/update/delete + `terraform import`, web-admin flow)
- [~] `orbi_wireless_channel` *resource* — scaffolded, not yet registered (see below)
- [x] Generated docs (tfplugindocs) + release scaffolding (GoReleaser, workflow)
- [ ] Registry publish (needs a GPG key + a `vX.Y.Z` tag — see [RELEASING.md](RELEASING.md))

## DHCP reservations (web-admin, not SOAP)

Reservations aren't in the SOAP API, so they're read and written through the web
admin UI. The admin auth is a two-step handshake (reverse-engineered, verified
live):

1. `GET /LAN_lan.htm` with no credentials → `401` plus `Set-Cookie: XSRF_TOKEN=…`.
2. Re-request with **HTTP Basic auth _and_ that `XSRF_TOKEN` cookie echoed back**
   → `200`, the real LAN page. (Basic auth alone, or with the SOAP session
   cookie, is rejected — the token binding is required.)

**Reading** (done — `orbi_dhcp_reservations` data source): the reservations are
rows in `<table id="address_reser_table">`, each cell a `<span class="ttext">`
holding IP / device name / MAC, with a zero-based `ruleSelect` radio index.

**Writing** (done — the `orbi_dhcp_reservation` resource):

- **Add** opens the entry page `LAN_reserv_add.htm`, whose form posts to a
  dedicated `reserv.cgi?id=<token>` endpoint (`rsv_mode=add`, `rsv_ip1..4` +
  assembled `rsv_ip`, `rsv_mac` with separators stripped, `dv_name`,
  `apply=Add`). This endpoint touches only the reservation list, **not** the
  rest of the LAN config.
- **Delete** uses the LAN page's `Delete` button on `frmLan` → `lan.cgi?id=<token>`
  with `select=<zero-based index>` and `buttonValue=Delete`. The provider echoes
  the entire current LAN form back unchanged, so the LAN IP and DHCP pool are
  preserved (verified live: they stay untouched).
- **Update** (changing `ip`/`name`) is delete-then-add; changing `mac` forces
  replacement.

Either write restarts the DHCP service for a few seconds, but **Wi-Fi is
unaffected**. The add/delete round-trip is exercised live by
`TestLiveReservationWrite`, which is snapshot-guarded against collateral change.

## Wireless writes (what SOAP can and can't do)

The SOAP API is almost entirely read-only for the main radios. There is **no**
SOAP action to set the main SSID, the Wi-Fi password/security, or a radio's
on/off state — those are readable but not writable over SOAP (changing them
would need a web-admin flow, as with DHCP reservations). The one main-radio
setting SOAP *can* write is the **channel** (`SetChannel` / `Set5GChannel` /
`Set5G1Channel` on `WLANConfiguration:1`).

An `orbi_wireless_channel` resource is scaffolded
([`wireless_channel_resource.go`](internal/provider/wireless_channel_resource.go))
but intentionally **not registered**: changing a channel briefly interrupts
Wi-Fi on that band, so the write action must first be confirmed in a maintenance
window. Registering it is a one-line change once verified.

## Scope & limits

- Satellite *names* are app-only and out of scope.
- No root shell: `telnet` is blocked server-side on current RBR850 firmware, so
  the few config keys hidden from the web UI aren't reachable here.
- Tested only against RBR850/RBS850 on V7.2.8.8. PRs for other models welcome.

## License

MIT
