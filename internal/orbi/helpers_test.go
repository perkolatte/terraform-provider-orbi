package orbi

import "testing"

func TestIsPlainMAC(t *testing.T) {
	cases := map[string]bool{
		"AA:BB:CC:DD:EE:FF":               true,
		"00:11:22:33:44:55":               true,
		"aa:bb:cc:dd:ee:ff":               true,
		"":                                false,
		"AA:BB:CC":                        false,
		"AA:BB:CC:DD:EE":                  false,
		"656C2280:74735FCC:7375749C:2C30": false, // scrambled 4-group form
		"AABBCCDDEEFF":                    false,
		"AA:BB:CC:DD:EE:FF:00":            false,
	}
	for in, want := range cases {
		if got := isPlainMAC(in); got != want {
			t.Errorf("isPlainMAC(%q) = %v, want %v", in, got, want)
		}
	}
}

func TestNodeMAC(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		{"aa:bb:cc:dd:ee:ff", "AA:BB:CC:DD:EE:FF"},      // clean MAC -> uppercased
		{"656C2280:74735FCC:7375749C:2C30", "80:CC:9C"}, // scrambled -> decoded prefix
		{"", ""},          // empty -> empty
		{"not-a-mac", ""}, // junk -> empty
	}
	for _, c := range cases {
		if got := nodeMAC(c.in); got != c.want {
			t.Errorf("nodeMAC(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestValidResponse(t *testing.T) {
	ok := []byte("<ResponseCode>000</ResponseCode>")
	if !validResponse(200, ok) {
		t.Error("expected 000 at HTTP 200 to be valid")
	}
	if validResponse(500, ok) {
		t.Error("non-200 status must never be valid")
	}
	if validResponse(200, []byte("<ResponseCode>401</ResponseCode>")) {
		t.Error("401 ResponseCode must not be valid")
	}
	if validResponse(200, []byte("no response code here")) {
		t.Error("missing ResponseCode must not be valid")
	}
}
