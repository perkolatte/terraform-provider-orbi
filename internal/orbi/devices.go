package orbi

import (
	"context"
	"encoding/xml"
	"strings"
)

// Device is one attached client as reported by GetAttachDevice2.
type Device struct {
	IP           string `xml:"IP"`
	Name         string `xml:"Name"`
	MAC          string `xml:"MAC"`
	Type         string `xml:"ConnectionType"` // "wired", "2.4GHz", "5GHz", ...
	LinkRate     string `xml:"Linkspeed"`
	Signal       string `xml:"SignalStrength"`
	SSID         string `xml:"SSID"`
	AllowOrBlock string `xml:"AllowOrBlock"` // "Allow" or "Block" (access control)
	ConnAPMAC    string `xml:"ConnAPMAC"`    // parent node MAC (scrambled on some firmware)
	NodeMACHint  string `xml:"-"`            // best-effort decode, filled by GetDevices
}

// GetDevices returns the clients attached across the mesh.
//
// The SOAP response nests the list as
// Envelope>Body>GetAttachDevice2Response>NewAttachDevice>Device, with namespace
// prefixes that encoding/xml matches by local name.
func (c *Client) GetDevices(ctx context.Context) ([]Device, error) {
	body, err := c.call(ctx, svcDeviceInfo, "GetAttachDevice2", "")
	if err != nil {
		return nil, err
	}
	var env struct {
		Devices []Device `xml:"Body>GetAttachDevice2Response>NewAttachDevice>Device"`
	}
	if err := xml.Unmarshal(body, &env); err != nil {
		return nil, err
	}
	for i := range env.Devices {
		env.Devices[i].MAC = strings.ToUpper(strings.TrimSpace(env.Devices[i].MAC))
		env.Devices[i].AllowOrBlock = strings.TrimSpace(env.Devices[i].AllowOrBlock)
		env.Devices[i].ConnAPMAC = strings.TrimSpace(env.Devices[i].ConnAPMAC)
		env.Devices[i].NodeMACHint = nodeMAC(env.Devices[i].ConnAPMAC)
	}
	return env.Devices, nil
}

// nodeMAC resolves the parent-node MAC from a ConnAPMAC value. Over the HTTPS
// endpoint the firmware returns a clean "AA:BB:CC:DD:EE:FF", which we return
// uppercased; the scrambled 4-group form seen elsewhere falls back to the
// best-effort decoder.
func nodeMAC(raw string) string {
	if isPlainMAC(raw) {
		return strings.ToUpper(raw)
	}
	return ParseConnAPMAC(raw)
}

// isPlainMAC reports whether s is a normal six-group colon MAC address.
func isPlainMAC(s string) bool {
	parts := strings.Split(s, ":")
	if len(parts) != 6 {
		return false
	}
	for _, p := range parts {
		if len(p) != 2 {
			return false
		}
	}
	return true
}

// ParseConnAPMAC best-effort decodes the scrambled parent-node MAC seen on
// RBR850 V7.2.8.8, e.g. "656C2280:74735FCC:7375749C:2C30". For each of the
// first three colon-groups, the last two hex digits approximate a byte of the
// real node MAC prefix. Returns "AA:BB:CC" or "" if the input isn't scrambled.
func ParseConnAPMAC(raw string) string {
	parts := strings.Split(raw, ":")
	if len(parts) < 3 {
		return ""
	}
	var out []string
	for _, p := range parts[:3] {
		if len(p) != 8 {
			return ""
		}
		out = append(out, strings.ToUpper(p[len(p)-2:]))
	}
	return strings.Join(out, ":")
}
