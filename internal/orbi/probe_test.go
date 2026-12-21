package orbi

import (
	"bytes"
	"crypto/tls"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"
)

// TestLiveProbe is a diagnostic: it sends the pynetgear SOAPLogin envelope to
// every scheme/port the router might use and reports status, Set-Cookie, and a
// response snippet for each, so we can see which endpoint actually works.
// Skipped unless ORBI_HOST is set. Run via: scripts/live-test.sh TestLiveProbe
func TestLiveProbe(t *testing.T) {
	host := os.Getenv("ORBI_HOST")
	if host == "" {
		t.Skip("ORBI_HOST not set")
	}
	user := envOr("ORBI_USERNAME", "admin")
	pass := os.Getenv("ORBI_PASSWORD")
	if pass == "" {
		t.Fatal("ORBI_PASSWORD empty")
	}

	body := fmt.Sprintf(callBody, "SOAPLogin", svcDeviceConfig,
		fmt.Sprintf(loginParams, user, pass), "SOAPLogin")
	msg := fmt.Sprintf(soapRequest, body)

	targets := []struct {
		scheme string
		port   int
	}{
		{"https", 5555},
		{"https", 443},
		{"http", 5000},
		{"http", 80},
	}

	hc := &http.Client{
		Timeout:   8 * time.Second,
		Transport: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}},
	}

	for _, tg := range targets {
		url := fmt.Sprintf("%s://%s:%d/soap/server_sa/", tg.scheme, host, tg.port)
		req, err := http.NewRequest(http.MethodPost, url, bytes.NewBufferString(msg))
		if err != nil {
			t.Logf("%-5s :%-4d  build error: %v", tg.scheme, tg.port, err)
			continue
		}
		req.Header.Set("SOAPAction", svcDeviceConfig+"#SOAPLogin")
		req.Header.Set("Cache-Control", "no-cache")
		req.Header.Set("User-Agent", "pynetgear")
		req.Header.Set("Content-Type", "multipart/form-data")

		resp, err := hc.Do(req)
		if err != nil {
			t.Logf("%-5s :%-4d  -> ERR: %v", tg.scheme, tg.port, err)
			continue
		}
		data, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		snippet := truncate(data, 140)
		// redact the password if the router ever echoes it
		if pass != "" {
			snippet = strings.ReplaceAll(snippet, pass, "«PW»")
		}
		t.Logf("%-5s :%-4d  -> HTTP %d  set-cookie=%q  valid=%v\n      body: %s",
			tg.scheme, tg.port, resp.StatusCode, resp.Header.Get("Set-Cookie"),
			validResponse(resp.StatusCode, data), snippet)
	}
}

// TestLiveRaw logs in, then dumps the raw (redacted) response bodies for the
// two read actions, so we can read the real element and field names.
// Run via: scripts/live-test.sh TestLiveRaw
func TestLiveRaw(t *testing.T) {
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
	t.Logf("logged in via %s", c.baseURL)

	for _, action := range []string{"GetAllSatellites", "GetAttachDevice2"} {
		data, _, status, err := c.post(ctx, c.baseURL, svcDeviceInfo, action, "")
		if err != nil {
			t.Logf("%s: post err: %v", action, err)
			continue
		}
		body := string(data)
		if pass != "" {
			body = strings.ReplaceAll(body, pass, "«PW»")
		}
		t.Logf("=== %s (HTTP %d) ===\n%s\n=== end %s ===", action, status, body, action)
	}
}

func envOr(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
