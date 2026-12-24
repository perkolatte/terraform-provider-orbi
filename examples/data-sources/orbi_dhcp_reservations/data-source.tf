data "orbi_dhcp_reservations" "all" {}

# Map of reserved IP -> device name, handy for auditing static leases.
output "reserved_ips" {
  value = {
    for r in data.orbi_dhcp_reservations.all.reservations :
    r.ip => r.name
  }
}
