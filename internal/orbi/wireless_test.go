package orbi

import "testing"

func TestFormatMAC(t *testing.T) {
	cases := map[string]string{
		"6CCDD6D99E0A":      "6C:CD:D6:D9:9E:0A",
		"6ccdd6d99e0a":      "6C:CD:D6:D9:9E:0A",
		"6C:CD:D6:D9:9E:0A": "6C:CD:D6:D9:9E:0A", // already formatted -> uppercased
		"":                  "",
		"short":             "SHORT", // not 12 hex -> as-is uppercased
		"6CCDD6D99E0A00":    "6CCDD6D99E0A00",
	}
	for in, want := range cases {
		if got := formatMAC(in); got != want {
			t.Errorf("formatMAC(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestDecodeUnderBody(t *testing.T) {
	body := []byte(`<?xml version="1.0"?>
<soap-env:Envelope xmlns:soap-env="x">
<soap-env:Body>
<m:GetInfoResponse xmlns:m="y">
<NewSSID>Castle Dracula</NewSSID>
<NewEnable>1</NewEnable>
</m:GetInfoResponse>
<ResponseCode>000</ResponseCode>
</soap-env:Body>
</soap-env:Envelope>`)
	var x radioXML
	if err := decodeUnderBody(body, "GetInfoResponse", &x); err != nil {
		t.Fatalf("decodeUnderBody: %v", err)
	}
	if x.SSID != "Castle Dracula" || x.Enable != "1" {
		t.Errorf("got SSID=%q Enable=%q", x.SSID, x.Enable)
	}
}
