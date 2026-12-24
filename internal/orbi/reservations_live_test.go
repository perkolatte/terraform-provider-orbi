package orbi

import (
	"os"
	"testing"
)

// TestLiveReservations verifies GetReservations against the live router.
// Read-only (admin-UI GET only; no writes). Run via:
//
//	scripts/live-test.sh TestLiveReservations
func TestLiveReservations(t *testing.T) {
	host := os.Getenv("ORBI_HOST")
	if host == "" {
		t.Skip("ORBI_HOST not set")
	}
	c := New(host, envOr("ORBI_USERNAME", "admin"), os.Getenv("ORBI_PASSWORD"))
	res, err := c.GetReservations(t.Context())
	if err != nil {
		t.Fatalf("GetReservations: %v", err)
	}
	t.Logf("parsed %d reservations", len(res))
	for _, r := range res {
		t.Logf("  [%2d] %-15s %-24s %s", r.Index, r.IP, r.Name, r.MAC)
	}
	if len(res) == 0 {
		t.Fatal("expected at least one reservation")
	}
}
