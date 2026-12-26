# Changelog

All notable changes to this project are documented here. This provider is
pre-1.0 and reverse-engineered; expect breaking changes across releases and
across Orbi firmware versions.

## Unreleased

### Added
- `orbi_wireless` data source — per-band radio config (2.4 GHz / 5 GHz).
- `orbi_dhcp_reservations` data source — all DHCP address reservations, read
  from the web admin UI (two-step XSRF auth), since the SOAP API omits them.
- `orbi_dhcp_reservation` resource — add/update/delete a static DHCP lease,
  with `terraform import` by MAC. Adds via a dedicated `reserv.cgi` endpoint
  (no collateral LAN change); deletes preserve the LAN IP and DHCP pool. Wi-Fi
  is unaffected. Verified end-to-end through Terraform against an RBR850.
- `orbi_access_control` resource — the router-wide device access-control switch.
- `orbi_device_access` resource — allow/block a client by MAC, with
  `terraform import` by MAC. Destroying it restores the device to `allow`.
- `access` attribute on the `orbi_devices` data source.
- Generated registry documentation (`docs/`) and examples.
- Release scaffolding: GoReleaser config, release workflow, registry manifest.

### Changed
- SOAP client verified against a live RBR850 mesh: HTTPS on :443 with a
  self-signed cert, `SOAPLogin` cookie handshake, `multipart/form-data`
  Content-Type, and namespaced response parsing. (Earlier code was modeled on
  pynetgear and had never talked to a router.)

### Notes
- DHCP reservations are **not** in the Orbi SOAP API, so `orbi_dhcp_reservation`
  and its data source drive the authenticated web admin UI instead.
- The SOAP API can write only a radio's **channel** — the main SSID, Wi-Fi
  password/security, and radio on/off state are read-only over SOAP. An
  `orbi_wireless_channel` resource is scaffolded but **not yet registered**,
  pending live verification of the `SetChannel` action (a Wi-Fi-affecting write)
  in a maintenance window.
