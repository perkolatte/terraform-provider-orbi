data "orbi_devices" "all" {}

output "blocked_devices" {
  value = [for d in data.orbi_devices.all.devices : d.name if d.access == "Block"]
}
