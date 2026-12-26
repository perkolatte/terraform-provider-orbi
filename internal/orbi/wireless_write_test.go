package orbi

import "testing"

func TestBandToAction(t *testing.T) {
	ok := map[string]string{
		"2.4GHz": "SetChannel",
		"2.4G":   "SetChannel",
		"":       "SetChannel", // empty defaults to 2.4GHz
		" 5GHz ": "Set5GChannel",
		"5GHz":   "Set5GChannel",
		"5G":     "Set5GChannel",
		"5GHz-1": "Set5G1Channel",
		"5G1":    "Set5G1Channel",
	}
	for band, want := range ok {
		got, err := bandToAction(band)
		if err != nil {
			t.Errorf("bandToAction(%q) unexpected error: %v", band, err)
			continue
		}
		if got != want {
			t.Errorf("bandToAction(%q) = %q, want %q", band, got, want)
		}
	}

	bad := []string{"6GHz", "5GHz-2", "2.4", "wifi", "channel 6"}
	for _, band := range bad {
		if _, err := bandToAction(band); err == nil {
			t.Errorf("bandToAction(%q) = nil error, want an error for an unknown band", band)
		}
	}
}
