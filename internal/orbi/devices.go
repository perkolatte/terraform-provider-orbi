package orbi

import (
	"context"
	"encoding/xml"
	"strings"
)

// Device is one attached client as reported by GetAttachDevice2.
type Device struct {
	IP          string `xml:"IP"`
	Name        string `xml:"Name"`
	MAC         string `xml:"MAC"`
	Type        string `xml:"ConnectionType"` // "wired", "2.4GHz", "5GHz", ...
	LinkRate    string `xml:"Linkspeed"`
	Signal      string `xml:"SignalStrength"`
	SSID        string `xml:"SSID"`
	ConnAPMAC   string `xml:"ConnAPMAC"` // parent node MAC (scrambled on V7.2.8.8)
	NodeMACHint string `xml:"-"`         // best-effort decode, filled by GetDevices
}

// GetDevices returns the clients attached across the mesh.
func (c *Client) GetDevices(ctx context.Context) ([]Device, error) {
	body, err := c.call(ctx, svcDeviceInfo, "GetAttachDevice2", "")
	if err != nil {
		return nil, err
	}
	frag, err := unwrap(body, "GetAttachDevice2Response")
	if err != nil {
		return nil, err
	}
	type wrap struct {
		Devices []Device `xml:"Device"`
	}
	var w wrap
	if err := xml.Unmarshal(wrapRoot(frag, "GetAttachDevice2Response"), &w); err != nil {
		return nil, err
	}
	for i := range w.Devices {
		w.Devices[i].MAC = strings.ToUpper(w.Devices[i].MAC)
		w.Devices[i].NodeMACHint = ParseConnAPMAC(w.Devices[i].ConnAPMAC)
	}
	return w.Devices, nil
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
