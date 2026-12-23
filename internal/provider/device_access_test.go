package provider

import "testing"

func TestAccessToTF(t *testing.T) {
	if got := accessToTF("Block"); got != "block" {
		t.Errorf("accessToTF(Block) = %q, want block", got)
	}
	if got := accessToTF("Allow"); got != "allow" {
		t.Errorf("accessToTF(Allow) = %q, want allow", got)
	}
	// Anything not Block normalizes to allow.
	if got := accessToTF(""); got != "allow" {
		t.Errorf("accessToTF(\"\") = %q, want allow", got)
	}
}

func TestMacPattern(t *testing.T) {
	cases := map[string]bool{
		"AA:BB:CC:DD:EE:FF": true,
		"aa:bb:cc:dd:ee:ff": true,
		"00:11:22:33:44:55": true,
		"AA-BB-CC-DD-EE-FF": false,
		"AABBCCDDEEFF":      false,
		"AA:BB:CC:DD:EE":    false,
		"":                  false,
		"GG:BB:CC:DD:EE:FF": false,
	}
	for in, want := range cases {
		if got := macPattern.MatchString(in); got != want {
			t.Errorf("macPattern.MatchString(%q) = %v, want %v", in, got, want)
		}
	}
}
