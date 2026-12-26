package orbi

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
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

// The admin UI uses a two-step auth handshake:
//
//  1. An unauthenticated GET returns 401 with Set-Cookie: XSRF_TOKEN=<n>.
//  2. Subsequent requests with HTTP Basic auth AND that XSRF_TOKEN cookie
//     echoed back are accepted (200).
//
// Basic auth alone, or Basic auth with the SOAP session cookie, is rejected;
// the token binding is required. The admin UI is plain HTTP on port 80. GETs
// and POSTs in one operation must reuse the same cookie, so the handshake is
// split out here.

// adminToken performs step 1 and returns the "XSRF_TOKEN=<n>" cookie string.
func (c *Client) adminToken(ctx context.Context) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://"+c.Host+"/LAN_lan.htm", nil)
	if err != nil {
		return "", err
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return "", fmt.Errorf("admin token fetch: %w", err)
	}
	cookie := resp.Header.Get("Set-Cookie")
	_ = resp.Body.Close()
	if i := strings.Index(cookie, ";"); i >= 0 {
		cookie = cookie[:i]
	}
	if !strings.HasPrefix(cookie, "XSRF_TOKEN=") {
		return "", fmt.Errorf("admin token fetch: expected XSRF_TOKEN cookie, got %q", cookie)
	}
	return cookie, nil
}

// adminGetWith performs step 2: an authenticated GET sharing the given cookie.
func (c *Client) adminGetWith(ctx context.Context, path, cookie string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://"+c.Host+path, nil)
	if err != nil {
		return nil, err
	}
	req.SetBasicAuth(c.Username, c.Password)
	req.Header.Set("Cookie", cookie)
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, fmt.Errorf("admin page fetch: %w", err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("admin page fetch: HTTP %d", resp.StatusCode)
	}
	return data, nil
}

// adminPostWith submits a urlencoded form to an admin CGI path, sharing cookie.
func (c *Client) adminPostWith(ctx context.Context, path, cookie string, form url.Values) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "http://"+c.Host+path, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, err
	}
	req.SetBasicAuth(c.Username, c.Password)
	req.Header.Set("Cookie", cookie)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, fmt.Errorf("admin post: %w", err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("admin post: HTTP %d", resp.StatusCode)
	}
	return data, nil
}

// adminGet does the full two-step handshake for a single authenticated GET.
func (c *Client) adminGet(ctx context.Context, path string) ([]byte, error) {
	cookie, err := c.adminToken(ctx)
	if err != nil {
		return nil, err
	}
	return c.adminGetWith(ctx, path, cookie)
}

// CSRF tokens the admin pages embed in their form actions. Hoisted to package
// level (like the other regexes here) so they compile once, not per call.
var (
	lanTokenRE    = regexp.MustCompile(`lan\.cgi\?id=([0-9a-fA-F]+)`)
	reservTokenRE = regexp.MustCompile(`reserv\.cgi\?id=([0-9a-fA-F]+)`)
)

// lanFormToken extracts the per-request CSRF id from the frmLan action
// (action="lan.cgi?id=<token>").
func lanFormToken(html string) (string, error) {
	m := lanTokenRE.FindStringSubmatch(html)
	if m == nil {
		return "", fmt.Errorf("lan.cgi CSRF token not found in page")
	}
	return m[1], nil
}

// inputFieldRE captures the name and (optional) value of HTML <input> elements,
// tolerating both quoted and unquoted attributes and the "value= " spacing the
// Orbi UI emits.
var inputFieldRE = regexp.MustCompile(`(?is)<input\b([^>]*)>`)
var attrRE = regexp.MustCompile(`(?is)\b(name|value|type)\s*=\s*(?:"([^"]*)"|'([^']*)'|([^\s>]+))`)

// parseFormFields collects every <input>'s name=value into url.Values so a
// write can faithfully echo the entire LAN config back (only changing the
// fields it means to). Checkboxes are included only when marked checked, since
// an unchecked HTML checkbox submits nothing.
func parseFormFields(html string) url.Values {
	v := url.Values{}
	for _, m := range inputFieldRE.FindAllStringSubmatch(html, -1) {
		tag := m[1]
		var name, value, typ string
		checked := strings.Contains(strings.ToLower(tag), "checked")
		for _, a := range attrRE.FindAllStringSubmatch(tag, -1) {
			key := strings.ToLower(a[1])
			val := a[2] + a[3] + a[4]
			switch key {
			case "name":
				name = val
			case "value":
				value = val
			case "type":
				typ = strings.ToLower(val)
			}
		}
		if name == "" {
			continue
		}
		if (typ == "checkbox" || typ == "radio") && !checked {
			continue
		}
		v.Set(name, unescapeHTML(value))
	}
	return v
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

// macNoSep returns a MAC with ':' and '-' separators removed, uppercased,
// matching what the reservation entry form submits (checkData strips them).
func macNoSep(mac string) string {
	r := strings.NewReplacer(":", "", "-", "")
	return strings.ToUpper(r.Replace(strings.TrimSpace(mac)))
}

// AddReservation adds a DHCP address reservation via the web admin. It loads the
// reservation entry page (LAN_reserv_add.htm), which posts to a dedicated
// reserv.cgi endpoint — so, unlike the LAN page's Delete, adding does not
// resubmit the whole LAN config. The caller should validate ip/mac/name first.
func (c *Client) AddReservation(ctx context.Context, r Reservation) error {
	octets := strings.Split(strings.TrimSpace(r.IP), ".")
	if len(octets) != 4 {
		return fmt.Errorf("invalid IPv4 address %q", r.IP)
	}
	mac := macNoSep(r.MAC)
	if len(mac) != 12 {
		return fmt.Errorf("invalid MAC address %q", r.MAC)
	}

	cookie, err := c.adminToken(ctx)
	if err != nil {
		return err
	}
	page, err := c.adminGetWith(ctx, "/LAN_reserv_add.htm", cookie)
	if err != nil {
		return err
	}
	html := string(page)
	m := reservTokenRE.FindStringSubmatch(html)
	if m == nil {
		return fmt.Errorf("reserv.cgi CSRF token not found")
	}
	token := m[1]

	form := parseFormFields(html)
	form.Set("rsv_mode", "add")
	form.Set("rsv_ip1", octets[0])
	form.Set("rsv_ip2", octets[1])
	form.Set("rsv_ip3", octets[2])
	form.Set("rsv_ip4", octets[3])
	form.Set("rsv_ip", strings.TrimSpace(r.IP))
	form.Set("rsv_mac", mac)
	form.Set("dv_name", r.Name)
	form.Set("apply", "Add")
	form.Set("buttonHit", "apply")
	form.Set("buttonValue", "Add")

	if _, err := c.adminPostWith(ctx, "/reserv.cgi?id="+token, cookie, form); err != nil {
		return err
	}
	return nil
}

// DeleteReservation removes the reservation whose MAC matches, via the LAN
// page's Delete button (select=<zero-based index> on frmLan -> lan.cgi). It
// echoes the entire current LAN form back unchanged except for the delete
// action, so the LAN IP and DHCP pool are preserved.
func (c *Client) DeleteReservation(ctx context.Context, mac string) error {
	want := formatMAC(mac)

	cookie, err := c.adminToken(ctx)
	if err != nil {
		return err
	}
	page, err := c.adminGetWith(ctx, "/LAN_lan.htm", cookie)
	if err != nil {
		return err
	}
	html := string(page)

	res, err := parseReservations(html)
	if err != nil {
		return err
	}
	idx := -1
	for _, r := range res {
		if r.MAC == want {
			idx = r.Index
			break
		}
	}
	if idx < 0 {
		return fmt.Errorf("no reservation with MAC %s", want)
	}

	token, err := lanFormToken(html)
	if err != nil {
		return err
	}
	form := parseFormFields(html)
	form.Set("select", fmt.Sprintf("%d", idx))
	form.Set("Delete", "Delete")
	form.Set("buttonHit", "Delete")
	form.Set("buttonValue", "Delete")

	if _, err := c.adminPostWith(ctx, "/lan.cgi?id="+token, cookie, form); err != nil {
		return err
	}
	return nil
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
