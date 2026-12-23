package orbi

import (
	"context"
	"encoding/xml"
	"strings"
)

// Radio is one wireless band's configuration, as reported by the
// WLANConfiguration service (GetInfo for 2.4 GHz, Get5GInfo for 5 GHz).
type Radio struct {
	Band          string // "2.4GHz" or "5GHz" (set by this package)
	Enabled       bool   // NewEnable
	SSIDBroadcast bool   // NewSSIDBroadcast
	Status        string // NewStatus, e.g. "Up"
	SSID          string // NewSSID
	Region        string // NewRegion
	Channel       string // NewChannel, e.g. "Auto" or "40"
	WirelessMode  string // NewWirelessMode, e.g. "1201M"
	Encryption    string // NewWPAEncryptionModes, e.g. "WPA2-Personal"
	MAC           string // NewWLANMACAddress, colon-formatted
}

// radioXML mirrors the common WLANConfiguration response body for both bands.
type radioXML struct {
	Enable        string `xml:"NewEnable"`
	SSIDBroadcast string `xml:"NewSSIDBroadcast"`
	Status        string `xml:"NewStatus"`
	SSID          string `xml:"NewSSID"`
	Region        string `xml:"NewRegion"`
	Channel       string `xml:"NewChannel"`
	WirelessMode  string `xml:"NewWirelessMode"`
	Encryption    string `xml:"NewWPAEncryptionModes"`
	MAC           string `xml:"NewWLANMACAddress"`
}

// GetWireless returns the 2.4 GHz and 5 GHz radio configurations.
func (c *Client) GetWireless(ctx context.Context) ([]Radio, error) {
	r24, err := c.getRadio(ctx, "GetInfo", "GetInfoResponse", "2.4GHz")
	if err != nil {
		return nil, err
	}
	r5, err := c.getRadio(ctx, "Get5GInfo", "Get5GInfoResponse", "5GHz")
	if err != nil {
		return nil, err
	}
	return []Radio{r24, r5}, nil
}

func (c *Client) getRadio(ctx context.Context, action, respElem, band string) (Radio, error) {
	body, err := c.call(ctx, svcWLANConfig, action, "")
	if err != nil {
		return Radio{}, err
	}
	var x radioXML
	if err := decodeUnderBody(body, respElem, &x); err != nil {
		return Radio{}, err
	}
	return Radio{
		Band:          band,
		Enabled:       strings.TrimSpace(x.Enable) == "1",
		SSIDBroadcast: strings.TrimSpace(x.SSIDBroadcast) == "1",
		Status:        strings.TrimSpace(x.Status),
		SSID:          strings.TrimSpace(x.SSID),
		Region:        strings.TrimSpace(x.Region),
		Channel:       strings.TrimSpace(x.Channel),
		WirelessMode:  strings.TrimSpace(x.WirelessMode),
		Encryption:    strings.TrimSpace(x.Encryption),
		MAC:           formatMAC(x.MAC),
	}, nil
}

// decodeUnderBody scans the SOAP envelope for the first element whose local
// name is respElem (ignoring the namespace prefix) and decodes it into v.
// encoding/xml can't take a runtime path, so we stream to the element.
func decodeUnderBody(body []byte, respElem string, v any) error {
	dec := xml.NewDecoder(strings.NewReader(string(body)))
	for {
		tok, err := dec.Token()
		if err != nil {
			return err
		}
		if se, ok := tok.(xml.StartElement); ok && se.Name.Local == respElem {
			return dec.DecodeElement(v, &se)
		}
	}
}

// formatMAC turns "6CCDD6D99E0A" into "6C:CD:D6:D9:9E:0A". If the input is
// already colon-formatted or not 12 hex chars, it is returned uppercased as-is.
func formatMAC(s string) string {
	s = strings.ToUpper(strings.TrimSpace(s))
	if len(s) != 12 || strings.Contains(s, ":") {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); i += 2 {
		if i > 0 {
			b.WriteByte(':')
		}
		b.WriteString(s[i : i+2])
	}
	return b.String()
}
