package orbi

import (
	"crypto/tls"
	"io"
	"net/http"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"
)

// TestLiveLANDump fetches the authenticated LAN page (two-step XSRF handshake)
// and prints the reservation-relevant lines so we can model the add/delete
// POST for a future orbi_dhcp_reservation resource. Read-only. MACs masked.
// Run via: scripts/live-test.sh TestLiveLANDump
func TestLiveLANDump(t *testing.T) {
	host := os.Getenv("ORBI_HOST")
	if host == "" {
		t.Skip("ORBI_HOST not set")
	}
	user := envOr("ORBI_USERNAME", "admin")
	pass := os.Getenv("ORBI_PASSWORD")

	hc := &http.Client{
		Timeout:   10 * time.Second,
		Transport: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}},
	}
	base := "http://" + host + "/LAN_lan.htm"

	req1, _ := http.NewRequest(http.MethodGet, base, nil)
	resp1, err := hc.Do(req1)
	if err != nil {
		t.Fatalf("step1: %v", err)
	}
	cookie := resp1.Header.Get("Set-Cookie")
	resp1.Body.Close()
	if i := strings.Index(cookie, ";"); i >= 0 {
		cookie = cookie[:i]
	}

	req2, _ := http.NewRequest(http.MethodGet, base, nil)
	req2.SetBasicAuth(user, pass)
	req2.Header.Set("Cookie", cookie)
	resp2, err := hc.Do(req2)
	if err != nil {
		t.Fatalf("step2: %v", err)
	}
	data, _ := io.ReadAll(resp2.Body)
	resp2.Body.Close()
	body := string(data)

	// Mask MACs.
	body = regexp.MustCompile(`([0-9A-Fa-f]{2}:){5}[0-9A-Fa-f]{2}`).ReplaceAllString(body, "AA:BB:CC:DD:EE:FF")

	t.Logf("page %d bytes; token cookie %q", len(data), cookie)

	// Optionally dump the full masked page for offline inspection.
	if out := os.Getenv("ORBI_LAN_DUMP"); out != "" {
		if err := os.WriteFile(out, []byte(body), 0o600); err != nil {
			t.Fatalf("dump: %v", err)
		}
		t.Logf("wrote masked page to %s", out)
	}

	// Print only lines that look reservation-related.
	kw := regexp.MustCompile(`(?i)rsv|reserv|dhcp|lan.cgi|buttonHit|buttonValue|frmLan|dev_|dhcp_|\bAdd\b|maxRsv|ipMac`)
	for _, line := range strings.Split(body, "\n") {
		s := strings.TrimSpace(line)
		if s != "" && kw.MatchString(s) && len(s) < 400 {
			t.Logf("  %s", s)
		}
	}
}
