# Block one client by MAC. Blocking disconnects a connected device.
# Destroying this resource restores the device to "allow".
resource "orbi_device_access" "guest_tv" {
  mac    = "AA:BB:CC:DD:EE:FF"
  access = "block" # or "allow"

  # A block only bites while access control is enabled.
  depends_on = [orbi_access_control.this]
}
