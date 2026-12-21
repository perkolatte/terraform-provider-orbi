package orbi

import (
	"context"
	"os"
	"testing"
	"time"
)

// TestLiveSOAP exercises the real SOAP path against a running Orbi router.
// It is skipped unless ORBI_HOST is set, so the normal offline test run and CI
// never touch the network. Run it with:
//
//	ORBI_HOST=10.0.0.1 ORBI_PASSWORD=... go test ./internal/orbi -run TestLiveSOAP -v
//
// (the Makefile's `testacc` target sets TF_ACC=1 and runs the whole suite, so
// `ORBI_HOST=... make testacc` includes this.)
//
// This is the test that verifies the envelope, ports (:5000 then :80), and
// response element names that the rest of the package assumes. If it fails on
// auth, the Orbi login handshake (SOAPLogin / configuration_started) needs to
// be added to client.go before these read calls will work.
func TestLiveSOAP(t *testing.T) {
	host := os.Getenv("ORBI_HOST")
	if host == "" {
		t.Skip("ORBI_HOST not set; skipping live router smoke test")
	}
	user := os.Getenv("ORBI_USERNAME")
	if user == "" {
		user = "admin"
	}
	pass := os.Getenv("ORBI_PASSWORD")
	if pass == "" {
		t.Fatal("ORBI_HOST is set but ORBI_PASSWORD is empty")
	}

	c := New(host, user, pass)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	t.Run("GetSatellites", func(t *testing.T) {
		sats, err := c.GetSatellites(ctx)
		if err != nil {
			t.Fatalf("GetSatellites: %v", err)
		}
		t.Logf("got %d satellites", len(sats))
		for _, s := range sats {
			t.Logf("  %-18s %-10s %-17s fw=%s bh=%s", s.Name, s.Model, s.MAC, s.Firmware, s.BackhaulBH)
		}
		if len(sats) == 0 {
			t.Error("no satellites returned; check the GetAllSatellitesResponse element/field names against the live payload")
		}
	})

	t.Run("GetDevices", func(t *testing.T) {
		devs, err := c.GetDevices(ctx)
		if err != nil {
			t.Fatalf("GetDevices: %v", err)
		}
		t.Logf("got %d attached devices", len(devs))
		for _, d := range devs {
			t.Logf("  %-18s %-17s %-7s node=%s raw=%s", d.Name, d.MAC, d.Type, d.NodeMACHint, d.ConnAPMAC)
		}
		if len(devs) == 0 {
			t.Error("no devices returned; check the GetAttachDevice2Response element/field names against the live payload")
		}
	})
}
