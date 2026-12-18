# terraform-provider-orbi

A Terraform provider for **NETGEAR Orbi** mesh systems (RBR/RBS, e.g. RBR850 + RBS850).

NETGEAR ships no public API for Orbi, so this provider speaks the same
undocumented SOAP endpoint the Orbi mobile app uses. It started as a way to
manage a home RBR850 mesh as code instead of clicking through the web admin and
the phone app.

> **Status: early / read-only.** Two data sources work today. Write resources
> (DHCP reservations, access control) are next. Expect breakage across Orbi
> firmware versions — this is reverse-engineered, not a supported interface.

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
`ssid`, and `node_mac_hint`.

> **Firmware quirk:** on RBR850 **V7.2.8.8**, the attached-device payload returns
> each client's parent-node MAC scrambled (e.g. `656C2280:74735FCC:...`).
> `node_mac_hint` is a best-effort decode (last two hex digits of each of the
> first three groups → node MAC prefix). See `ParseConnAPMAC` and its test.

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
```

## Roadmap

- [x] `orbi_satellites`, `orbi_devices` data sources
- [ ] `orbi_dhcp_reservation` resource (with `terraform import`)
- [ ] `orbi_access_control` resource (on/off + new-device policy)
- [ ] `orbi_device_access` resource (allow/block a MAC)
- [ ] `orbi_wireless` resource — **drops Wi-Fi on apply**, documented loudly
- [ ] Registry publish + generated docs (tfplugindocs)

## Scope & limits

- Satellite *names* are app-only and out of scope.
- No root shell: `telnet` is blocked server-side on current RBR850 firmware, so
  the few config keys hidden from the web UI aren't reachable here.
- Tested only against RBR850/RBS850 on V7.2.8.8. PRs for other models welcome.

## License

MIT
