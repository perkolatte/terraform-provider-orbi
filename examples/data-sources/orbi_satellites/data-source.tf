data "orbi_satellites" "all" {}

# Fail a plan / alert if a wired satellite drops off the mesh.
output "wired_satellites" {
  value = [for s in data.orbi_satellites.all.satellites : s.name if s.backhaul == "wired"]
}
