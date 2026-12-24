package orbi

import (
	"context"
	"os"
	"testing"
)

// TestLiveReservationCleanup deletes the smoke-test reservation if present.
// Run via: scripts/live-test.sh TestLiveReservationCleanup
func TestLiveReservationCleanup(t *testing.T) {
	host := os.Getenv("ORBI_HOST")
	if host == "" {
		t.Skip("ORBI_HOST not set")
	}
	c := New(host, envOr("ORBI_USERNAME", "admin"), os.Getenv("ORBI_PASSWORD"))
	ctx := context.Background()
	const testMAC = "02:00:00:00:00:01"

	before, err := c.GetReservations(ctx)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	present := false
	for _, r := range before {
		if r.MAC == formatMAC(testMAC) {
			present = true
		}
	}
	if !present {
		t.Logf("no test reservation present (%d total); nothing to do", len(before))
		return
	}
	if err := c.DeleteReservation(ctx, testMAC); err != nil {
		t.Fatalf("DeleteReservation: %v", err)
	}
	after, err := c.GetReservations(ctx)
	if err != nil {
		t.Fatalf("read after: %v", err)
	}
	for _, r := range after {
		if r.MAC == formatMAC(testMAC) {
			t.Fatalf("still present after delete")
		}
	}
	t.Logf("deleted test reservation; %d -> %d", len(before), len(after))
}
