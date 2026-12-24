# Reserve a static IP for a device by MAC. Adding uses a dedicated endpoint and
# does not disturb the rest of the LAN config; the DHCP service restarts briefly
# on apply/destroy, but Wi-Fi is unaffected.
resource "orbi_dhcp_reservation" "printer" {
  mac  = "AA:BB:CC:DD:EE:FF"
  ip   = "10.0.0.22"
  name = "Brother-Printer"
}
