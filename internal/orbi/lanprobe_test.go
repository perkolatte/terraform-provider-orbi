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

// TestLiveLANProbe is a read-only diagnostic for the DHCP-reservation work: the
// reservation list is managed via the web admin UI, not SOAP, so we need to
// learn the page URL, the auth it expects, and the data/field format. It GETs
// candidate admin pages with HTTP Basic auth over both schemes and reports
// status, auth method, and whether reservation markers appear. Reads nothing
// destructive. Run via: scripts/live-test.sh TestLiveLANProbe
func TestLiveLANProbe(t *testing.T) {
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

	// Establish a SOAP session so we have the login cookie to offer the web UI.
	c := New(host, user, pass)
	if err := c.login(t.Context()); err != nil {
		t.Logf("SOAP login failed (continuing without cookie): %v", err)
	}
	t.Logf("SOAP base=%s cookie-present=%v", c.baseURL, c.cookie != "")

	pages := []string{"LAN_lan.htm", "LAN.htm", "RES_lan.htm", "start.htm", "DEV_device.htm"}
	schemes := []struct {
		scheme string
		port   string
	}{
		{"http", "80"},
		{"https", "443"},
	}

	// markers that indicate we got the reservation form, not a login/401 page
	markers := regexp.MustCompile(`(?i)rsv_mac|rsv_ip4|dev_mac|dev_name|Address Reservation|dhcp`)

	// auth variants: basic only, cookie only, basic+cookie
	variants := []struct {
		name   string
		basic  bool
		cookie bool
	}{
		{"basic", true, false},
		{"cookie", false, true},
		{"both", true, true},
	}

	for _, sc := range schemes {
		for _, v := range variants {
			pg := "LAN_lan.htm"
			url := sc.scheme + "://" + host + ":" + sc.port + "/" + pg
			req, _ := http.NewRequest(http.MethodGet, url, nil)
			if v.basic {
				req.SetBasicAuth(user, pass)
			}
			if v.cookie && c.cookie != "" {
				req.Header.Set("Cookie", c.cookie)
			}
			resp, err := hc.Do(req)
			if err != nil {
				t.Logf("%-5s %-14s %-7s -> ERR: %v", sc.scheme, pg, v.name, err)
				continue
			}
			data, _ := io.ReadAll(io.LimitReader(resp.Body, 60000))
			resp.Body.Close()
			body := string(data)
			title := ""
			if m := regexp.MustCompile(`(?is)<title>(.*?)</title>`).FindStringSubmatch(body); m != nil {
				title = strings.TrimSpace(m[1])
			}
			t.Logf("%-5s %-14s %-7s -> HTTP %d  title=%q  markers=%v  len=%d",
				sc.scheme, pg, v.name, resp.StatusCode, title, markers.MatchString(body), len(data))
		}
	}
	_ = pages
}
