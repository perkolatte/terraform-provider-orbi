data "orbi_wireless" "all" {}

# Alert if a radio stops broadcasting or drops off its expected channel.
output "radios" {
  value = {
    for r in data.orbi_wireless.all.radios :
    r.band => { ssid = r.ssid, channel = r.channel, enabled = r.enabled }
  }
}
