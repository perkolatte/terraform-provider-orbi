package orbi

import "testing"

func TestNormalizeAccess(t *testing.T) {
	cases := []struct {
		in     string
		want   string
		wantOK bool
	}{
		{"allow", AccessAllow, true},
		{"Allow", AccessAllow, true},
		{"ALLOW", AccessAllow, true},
		{"  allow  ", AccessAllow, true},
		{"unblock", AccessAllow, true},
		{"block", AccessBlock, true},
		{"Block", AccessBlock, true},
		{"deny", AccessBlock, true},
		{"", "", false},
		{"nope", "", false},
		{"allowed ", AccessAllow, true},
	}
	for _, c := range cases {
		got, ok := NormalizeAccess(c.in)
		if got != c.want || ok != c.wantOK {
			t.Errorf("NormalizeAccess(%q) = (%q, %v), want (%q, %v)", c.in, got, ok, c.want, c.wantOK)
		}
	}
}
