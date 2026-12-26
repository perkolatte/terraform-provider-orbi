# Set a radio's channel. Channel is the ONLY main-radio wireless setting the
# Orbi SOAP API can write; SSID and security are read-only over SOAP.
#
# NOTE: changing a channel briefly interrupts Wi-Fi on that band while clients
# re-associate. Plan a maintenance window before applying.
resource "orbi_wireless_channel" "two_four" {
  band    = "2.4GHz" # "2.4GHz", "5GHz", or "5GHz-1"
  channel = "6"      # a channel number, or "Auto"
}
