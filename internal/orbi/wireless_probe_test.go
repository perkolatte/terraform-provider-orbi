package orbi

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

// TestLiveWirelessProbe dumps the wireless SOAP responses (redacting the
// passphrase) so we can model the orbi_wireless data source. Read-only.
// Run via: scripts/live-test.sh TestLiveWirelessProbe
func TestLiveWirelessProbe(t *testing.T) {
	host := os.Getenv("ORBI_HOST")
	if host == "" {
		t.Skip("ORBI_HOST not set")
	}
	pass := os.Getenv("ORBI_PASSWORD")
	c := New(host, envOr("ORBI_USERNAME", "admin"), pass)
	ctx := t.Context()
	if err := c.login(ctx); err != nil {
		t.Fatalf("login: %v", err)
	}
	// Redact anything that looks like a WPA passphrase value.
	passphrase := regexp.MustCompile(`(?s)(<NewWPAPassphrase>)(.*?)(</NewWPAPassphrase>)`)

	calls := []struct {
		service, action string
	}{
		{svcWLANConfig, "GetInfo"},   // 2.4 GHz
		{svcWLANConfig, "Get5GInfo"}, // 5 GHz
		{svcWLANConfig, "IsSmartConnectEnabled"},
	}
	for _, call := range calls {
		data, _, status, err := c.post(ctx, c.baseURL, call.service, call.action, "")
		if err != nil {
			t.Logf("%s: err: %v", call.action, err)
			continue
		}
		body := passphrase.ReplaceAllString(string(data), "${1}«REDACTED»${3}")
		if pass != "" {
			body = strings.ReplaceAll(body, pass, "«PW»")
		}
		t.Logf("=== %s (HTTP %d) ===\n%s\n=== end %s ===", call.action, status, body, call.action)
	}
}

// TestLiveWireless verifies GetWireless end-to-end against the live router.
// Run via: scripts/live-test.sh TestLiveWireless
func TestLiveWireless(t *testing.T) {
	host := os.Getenv("ORBI_HOST")
	if host == "" {
		t.Skip("ORBI_HOST not set")
	}
	c := New(host, envOr("ORBI_USERNAME", "admin"), os.Getenv("ORBI_PASSWORD"))
	radios, err := c.GetWireless(t.Context())
	if err != nil {
		t.Fatalf("GetWireless: %v", err)
	}
	if len(radios) != 2 {
		t.Fatalf("expected 2 radios, got %d", len(radios))
	}
	for _, r := range radios {
		t.Logf("%-6s ssid=%q enabled=%v broadcast=%v status=%s ch=%s mode=%s enc=%s mac=%s",
			r.Band, r.SSID, r.Enabled, r.SSIDBroadcast, r.Status, r.Channel, r.WirelessMode, r.Encryption, r.MAC)
	}
}
