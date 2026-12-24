package orbi

import (
	"net/url"
	"os"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// TestLiveAddFormRecon clicks the reservation "Add" button (a frmLan submit)
// to make the router render its entry form, then reports the new input fields
// so we can model AddReservation. It applies NO reservation. It is snapshot-
// guarded: it fails loudly if the reservation count or core LAN settings change.
// Run via: scripts/live-test.sh TestLiveAddFormRecon
func TestLiveAddFormRecon(t *testing.T) {
	host := os.Getenv("ORBI_HOST")
	if host == "" {
		t.Skip("ORBI_HOST not set")
	}
	c := New(host, envOr("ORBI_USERNAME", "admin"), os.Getenv("ORBI_PASSWORD"))
	ctx := t.Context()

	before, err := c.GetReservations(ctx)
	if err != nil {
		t.Fatalf("snapshot: %v", err)
	}
	t.Logf("snapshot: %d reservations", len(before))

	cookie, err := c.adminToken(ctx)
	if err != nil {
		t.Fatalf("token: %v", err)
	}
	page, err := c.adminGetWith(ctx, "/LAN_lan.htm", cookie)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	html := string(page)
	token, err := lanFormToken(html)
	if err != nil {
		t.Fatalf("token parse: %v", err)
	}
	listFields := parseFormFields(html)
	t.Logf("list-page fields: %d; lan_ipaddr=%s dhcp_start=%s dhcp_end=%s",
		len(listFields), listFields.Get("lan_ipaddr"), listFields.Get("dhcp_start"), listFields.Get("dhcp_end"))

	// Submit the Add button: buttonClick(this,'Add') sets buttonHit/buttonValue.
	form := url.Values{}
	for k, vs := range listFields {
		form[k] = vs
	}
	form.Set("buttonHit", "Add")
	form.Set("buttonValue", "Add")
	form.Set("Add", "Add")

	entry, err := c.adminPostWith(ctx, "/lan.cgi?id="+token, cookie, form)
	if err != nil {
		t.Fatalf("Add POST: %v", err)
	}
	entryHTML := string(entry)
	entryFields := parseFormFields(entryHTML)

	if out := os.Getenv("ORBI_ENTRY_DUMP"); out != "" {
		masked := regexp.MustCompile(`([0-9A-Fa-f]{2}:){5}[0-9A-Fa-f]{2}`).ReplaceAllString(entryHTML, "AA:BB:CC:DD:EE:FF")
		_ = os.WriteFile(out, []byte(masked), 0o600)
		t.Logf("wrote entry page to %s", out)
	}

	// Report fields present in the entry page but not on the list page, plus any
	// text inputs that look like IP/name/MAC entry boxes.
	var newNames []string
	for k := range entryFields {
		if _, ok := listFields[k]; !ok {
			newNames = append(newNames, k)
		}
	}
	sort.Strings(newNames)
	t.Logf("entry page %d bytes; NEW fields vs list page: %s", len(entry), strings.Join(newNames, ", "))

	textRE := regexp.MustCompile(`(?is)<input[^>]*type=["']?text["']?[^>]*>`)
	for _, m := range textRE.FindAllString(entryHTML, -1) {
		if len(m) < 300 {
			t.Logf("  text input: %s", m)
		}
	}

	// Safety: confirm nothing changed.
	after, err := c.GetReservations(ctx)
	if err != nil {
		t.Fatalf("post-check read: %v", err)
	}
	if len(after) != len(before) {
		t.Fatalf("RESERVATION COUNT CHANGED: before=%d after=%d (manual review needed)", len(before), len(after))
	}
	recheck, err := c.adminGet(ctx, "/LAN_lan.htm")
	if err != nil {
		t.Fatalf("post-check LAN fetch: %v", err)
	}
	after2 := parseFormFields(string(recheck))
	if after2.Get("lan_ipaddr") != listFields.Get("lan_ipaddr") ||
		after2.Get("dhcp_start") != listFields.Get("dhcp_start") ||
		after2.Get("dhcp_end") != listFields.Get("dhcp_end") {
		t.Fatalf("CORE LAN SETTINGS CHANGED: lan_ipaddr %s->%s pool %s-%s -> %s-%s",
			listFields.Get("lan_ipaddr"), after2.Get("lan_ipaddr"),
			listFields.Get("dhcp_start"), listFields.Get("dhcp_end"),
			after2.Get("dhcp_start"), after2.Get("dhcp_end"))
	}
	t.Logf("SAFE: %d reservations intact, LAN settings unchanged", len(after))
}
