package orbi

import (
	"context"
	"os"
	"testing"
)

// TestLiveReservationWrite exercises AddReservation + DeleteReservation against
// the live router using a single disposable test entry, snapshot-guarded.
// It adds 10.0.0.250 / 02:00:00:00:00:01 / tf-smoke-test, reads it back, then
// deletes it and verifies the original reservations and LAN settings are intact.
// Wi-Fi is unaffected; the DHCP server blips briefly.
// Run via: scripts/live-test.sh TestLiveReservationWrite
func TestLiveReservationWrite(t *testing.T) {
	host := os.Getenv("ORBI_HOST")
	if host == "" {
		t.Skip("ORBI_HOST not set")
	}
	c := New(host, envOr("ORBI_USERNAME", "admin"), os.Getenv("ORBI_PASSWORD"))
	ctx := context.Background()

	const testMAC = "02:00:00:00:00:01"
	test := Reservation{IP: "10.0.0.250", Name: "tf-smoke-test", MAC: testMAC}

	// Capture core LAN settings so we can prove the delete (which goes through
	// lan.cgi) leaves them untouched.
	lanPage, err := c.adminGet(ctx, "/LAN_lan.htm")
	if err != nil {
		t.Fatalf("lan snapshot: %v", err)
	}
	lanBefore := parseFormFields(string(lanPage))
	lanGuard := func(stage string) {
		p, err := c.adminGet(context.Background(), "/LAN_lan.htm")
		if err != nil {
			return
		}
		f := parseFormFields(string(p))
		for _, key := range []string{"lan_ipaddr", "lan_netmask", "dhcp_start", "dhcp_end"} {
			if f.Get(key) != lanBefore.Get(key) {
				t.Fatalf("LAN SETTING CHANGED at %s: %s %q -> %q", stage, key, lanBefore.Get(key), f.Get(key))
			}
		}
	}

	before, err := c.GetReservations(ctx)
	if err != nil {
		t.Fatalf("snapshot: %v", err)
	}
	beforeByMAC := map[string]Reservation{}
	for _, r := range before {
		beforeByMAC[r.MAC] = r
	}
	if _, exists := beforeByMAC[formatMAC(testMAC)]; exists {
		t.Fatalf("test MAC already reserved; aborting to avoid clobbering real data")
	}
	t.Logf("snapshot: %d reservations", len(before))

	// Always attempt cleanup, even on mid-test failure.
	t.Cleanup(func() {
		cur, err := c.GetReservations(context.Background())
		if err != nil {
			return
		}
		for _, r := range cur {
			if r.MAC == formatMAC(testMAC) {
				if derr := c.DeleteReservation(context.Background(), testMAC); derr != nil {
					t.Errorf("CLEANUP FAILED: test reservation %s still present: %v", testMAC, derr)
				} else {
					t.Logf("cleanup: removed leftover test reservation")
				}
			}
		}
	})

	if err := c.AddReservation(ctx, test); err != nil {
		t.Fatalf("AddReservation: %v", err)
	}
	mid, err := c.GetReservations(ctx)
	if err != nil {
		t.Fatalf("read after add: %v", err)
	}
	var added *Reservation
	for i := range mid {
		if mid[i].MAC == formatMAC(testMAC) {
			added = &mid[i]
		}
	}
	if added == nil {
		t.Fatalf("test reservation not found after add (got %d rows)", len(mid))
	}
	t.Logf("added OK: [%d] %s %s %s", added.Index, added.IP, added.Name, added.MAC)
	if added.IP != test.IP || added.Name != test.Name {
		t.Errorf("round-trip mismatch: got ip=%s name=%s", added.IP, added.Name)
	}
	lanGuard("after add")

	if err := c.DeleteReservation(ctx, testMAC); err != nil {
		t.Fatalf("DeleteReservation: %v", err)
	}
	after, err := c.GetReservations(ctx)
	if err != nil {
		t.Fatalf("read after delete: %v", err)
	}
	for _, r := range after {
		if r.MAC == formatMAC(testMAC) {
			t.Fatalf("test reservation still present after delete")
		}
	}
	if len(after) != len(before) {
		t.Fatalf("COUNT MISMATCH after cleanup: before=%d after=%d", len(before), len(after))
	}
	for _, r := range after {
		orig, ok := beforeByMAC[r.MAC]
		if !ok || orig.IP != r.IP || orig.Name != r.Name {
			t.Errorf("original reservation altered: %+v (was %+v)", r, orig)
		}
	}
	lanGuard("after delete")
	t.Logf("SAFE: add/delete round-trip complete; %d original reservations intact; LAN settings unchanged", len(after))
}
