# Router-wide device access-control switch. Per-device blocks
# (orbi_device_access) are inert while this is disabled.
resource "orbi_access_control" "this" {
  enabled = true
}
