terraform {
  required_providers {
    orbi = {
      source = "perkolatte/orbi"
    }
  }
}

# Password comes from the ORBI_PASSWORD environment variable.
provider "orbi" {
  host     = "10.0.0.1"
  username = "admin"
}

# --- Read-only data sources ---

data "orbi_satellites" "all" {}

data "orbi_devices" "all" {}

# Example drift check: fail a plan if a satellite falls off the mesh.
output "satellite_count" {
  value = length(data.orbi_satellites.all.satellites)
}

output "wired_satellites" {
  value = [
    for s in data.orbi_satellites.all.satellites : s.name
    if s.backhaul == "wired"
  ]
}

output "device_count" {
  value = length(data.orbi_devices.all.devices)
}
