package orbi

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
)

// Reservation is one DHCP address reservation from the web admin's LAN page.
// Reservations are NOT exposed by the SOAP API, so they are read (and, later,
// written) through the authenticated admin UI at /LAN_lan.htm.
type Reservation struct {
	Index int    // zero-based position in the router's reservation table
	IP    string // reserved IPv4 address
	Name  string // device name shown in the UI
	MAC   string // colon-formatted, uppercase
}

// adminGet fetches an admin-UI page using the router's two-step auth handshake:
//
//  1. An unauthenticated GET returns 401 with Set-Cookie: XSRF_TOKEN=<n>.
//  2. The same GET, now with HTTP Basic auth AND that XSRF_TOKEN cookie echoed
//     back, returns 200 and the real page.
//
// Basic auth alone, or Basic auth with the SOAP session cookie, is rejected;
// the token binding is required. The admin UI is plain HTTP on port 80.
func (c *Client) adminGet(ctx context.Context, path string) ([]byte, error) {
	url := "http://" + c.Host + path

	req1, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	resp1, err := c.HTTP.Do(req1)
	if err != nil {
		return nil, fmt.Errorf("admin token fetch: %w", err)
	}
	cookie := resp1.Header.Get("Set-Cookie")
	_ = resp1.Body.Close()
	if i := strings.Index(cookie, ";"); i >= 0 {
		cookie = cookie[:i]
	}
	if !strings.HasPrefix(cookie, "XSRF_TOKEN=") {
		return nil, fmt.Errorf("admin token fetch: expected XSRF_TOKEN cookie, got %q", cookie)
	}

	req2, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req2.SetBasicAuth(c.Username, c.Password)
	req2.Header.Set("Cookie", cookie)
	resp2, err := c.HTTP.Do(req2)
	if err != nil {
		return nil, fmt.Errorf("admin page fetch: %w", err)
	}
	defer resp2.Body.Close()
	data, err := io.ReadAll(resp2.Body)
	if err != nil {
		return nil, err
	}
	if resp2.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("admin page fetch: HTTP %d", resp2.StatusCode)
	}
	return data, nil
}

// reservationRowRE matches one <tr> of the address-reservation table. The three
// captured <span class="ttext"> cells are, in order, IP / device name / MAC.
var reservationRowRE = regexp.MustCompile(
	`(?is)<input[^>]*name="ruleSelect"[^>]*value="(\d+)".*?` +
		`<span class="ttext">(.*?)</span>.*?` +
		`<span class="ttext">(.*?)</span>.*?` +
		`<span class="ttext">(.*?)</span>`)

// GetReservations returns the router's DHCP address reservations, in table order.
func (c *Client) GetReservations(ctx context.Context) ([]Reservation, error) {
	page, err := c.adminGet(ctx, "/LAN_lan.htm")
	if err != nil {
		return nil, err
	}
	return parseReservations(string(page))
}

// parseReservations extracts the reservation rows from the LAN page HTML.
func parseReservations(html string) ([]Reservation, error) {
	// Narrow to the reservation table so stray ttext spans elsewhere can't match.
	if start := strings.Index(html, `id="address_reser_table"`); start >= 0 {
		rest := html[start:]
		if end := strings.Index(rest, "</table>"); end >= 0 {
			html = rest[:end]
		} else {
			html = rest
		}
	}

	var out []Reservation
	for _, m := range reservationRowRE.FindAllStringSubmatch(html, -1) {
		idx := 0
		fmt.Sscanf(m[1], "%d", &idx)
		out = append(out, Reservation{
			Index: idx,
			IP:    strings.TrimSpace(unescapeHTML(m[2])),
			Name:  strings.TrimSpace(unescapeHTML(m[3])),
			MAC:   formatMAC(strings.TrimSpace(m[4])),
		})
	}
	return out, nil
}

// unescapeHTML resolves the handful of entities the Orbi UI emits in cell text.
func unescapeHTML(s string) string {
	r := strings.NewReplacer(
		"&amp;", "&",
		"&lt;", "<",
		"&gt;", ">",
		"&quot;", `"`,
		"&#32;", " ",
		"&nbsp;", " ",
	)
	return r.Replace(s)
}
