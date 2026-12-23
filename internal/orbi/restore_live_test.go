package orbi

import (
	"context"
	"os"
	"testing"
)

// TestLiveRestoreAllow unconditionally sets ORBI_ACCESS_TEST_MAC back to Allow.
// It exists to recover a device left blocked by a failed round-trip. Uses a
// fresh context so it is not affected by test-context cancellation.
// Run via: ORBI_ACCESS_TEST_MAC=.. scripts/live-test.sh TestLiveRestoreAllow
func TestLiveRestoreAllow(t *testing.T) {
	host := os.Getenv("ORBI_HOST")
	mac := os.Getenv("ORBI_ACCESS_TEST_MAC")
	if host == "" || mac == "" {
		t.Skip("ORBI_HOST and ORBI_ACCESS_TEST_MAC required")
	}
	c := New(host, envOr("ORBI_USERNAME", "admin"), os.Getenv("ORBI_PASSWORD"))
	ctx := context.Background()
	if err := c.SetDeviceAccess(ctx, mac, AccessAllow); err != nil {
		t.Fatalf("restore %s to Allow: %v", mac, err)
	}
	got, found, _ := c.GetDeviceAccess(ctx, mac)
	t.Logf("restored %s -> Allow (now read %q, found=%v)", mac, got, found)
}
