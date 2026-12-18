package orbi

import "testing"

func TestParseConnAPMAC(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{"scrambled v7.2.8.8", "656C2280:74735FCC:7375749C:2C30", "80:CC:9C"},
		{"plain mac returns empty", "80:CC:9C:3A:54:D4", ""},
		{"empty", "", ""},
		{"too few groups", "656C2280:74735FCC", ""},
		{"wrong group length", "6580:7435:7549:2C30", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := ParseConnAPMAC(c.in); got != c.want {
				t.Errorf("ParseConnAPMAC(%q) = %q, want %q", c.in, got, c.want)
			}
		})
	}
}
