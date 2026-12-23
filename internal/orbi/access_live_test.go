package orbi

import (
	"context"
	"os"
	"testing"
)

// TestLiveAccess verifies the access-control read path against a live router,
// and optionally exercises a full write round-trip.
//
// Read-only by default: it just reports the global access-control state. To
// also test a block/allow round-trip, set ORBI_ACCESS_TEST_MAC to a device you
// are willing to briefly disconnect; the test records its current state, flips
// it, reads it back, and restores the original — even on failure.
//
// Run via: scripts/live-test.sh TestLiveAccess
func TestLiveAccess(t *testing.T) {
	host := os.Getenv("ORBI_HOST")
	if host == "" {
		t.Skip("ORBI_HOST not set")
	}
	c := New(host, envOr("ORBI_USERNAME", "admin"), os.Getenv("ORBI_PASSWORD"))
	ctx := t.Context()

	enabled, err := c.GetAccessControlEnabled(ctx)
	if err != nil {
		t.Fatalf("GetAccessControlEnabled: %v", err)
	}
	t.Logf("access control enabled = %v", enabled)

	mac := os.Getenv("ORBI_ACCESS_TEST_MAC")
	if mac == "" {
		t.Log("ORBI_ACCESS_TEST_MAC not set; skipping the write round-trip")
		return
	}

	orig, found, err := c.GetDeviceAccess(ctx, mac)
	if err != nil {
		t.Fatalf("GetDeviceAccess(%s): %v", mac, err)
	}
	if !found {
		t.Fatalf("device %s not in attached list; pick a connected MAC for the round-trip", mac)
	}
	t.Logf("device %s current access = %q", mac, orig)

	// Always restore the original state, whatever happens below.
	restore := orig
	if restore == "" {
		restore = AccessAllow
	}
	t.Cleanup(func() {
		// Use a fresh context: t.Context() is already canceled by the time
		// cleanup functions run, which would fail the restore.
		if err := c.SetDeviceAccess(context.Background(), mac, restore); err != nil {
			t.Errorf("RESTORE FAILED for %s -> %s: %v (check the router!)", mac, restore, err)
		} else {
			t.Logf("restored %s to %s", mac, restore)
		}
	})

	flip := AccessBlock
	if orig == AccessBlock {
		flip = AccessAllow
	}
	if err := c.SetDeviceAccess(ctx, mac, flip); err != nil {
		t.Fatalf("SetDeviceAccess(%s, %s): %v", mac, flip, err)
	}
	got, _, err := c.GetDeviceAccess(ctx, mac)
	if err != nil {
		t.Fatalf("read-back GetDeviceAccess: %v", err)
	}
	// A blocked device may drop off the attached list, so only assert when we
	// can still see it; otherwise just log.
	if got != "" && got != flip {
		t.Errorf("after setting %s: read back %q, want %q", flip, got, flip)
	} else {
		t.Logf("after setting %s: read back %q", flip, got)
	}
}
