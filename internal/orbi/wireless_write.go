package orbi

import (
	"context"
	"fmt"
	"strings"
)

// SetChannel sets a radio's channel via the WLANConfiguration service.
//
// This is the ONLY main-radio wireless write the NETGEAR SOAP API exposes:
// there is no SOAP setter for the main SSID, the Wi-Fi password/security, or a
// radio's on/off state (those are read-only over SOAP; changing them needs the
// web-admin UI, as with DHCP reservations). The action names come from the
// netgear.js client's source:
//
//	2.4GHz -> SetChannel
//	5GHz   -> Set5GChannel
//	5GHz-1 -> Set5G1Channel
//
// NOTE: not yet verified against RBR850 firmware V7.2.8.8 — invoking it is a
// Wi-Fi-affecting write (clients re-associate), so it must be confirmed in a
// maintenance window before the orbi_wireless_channel resource is registered.
// Band accepts the values GetWireless reports ("2.4GHz", "5GHz") plus "5GHz-1".
func (c *Client) SetChannel(ctx context.Context, band, channel string) error {
	action, err := bandToAction(band)
	if err != nil {
		return err
	}
	return c.set(ctx, svcWLANConfig, action,
		"<NewChannel>"+strings.TrimSpace(channel)+"</NewChannel>")
}

// bandToAction maps a band label to its WLANConfiguration SOAP action name.
// It accepts the values GetWireless reports ("2.4GHz", "5GHz") plus "5GHz-1"
// and the short forms ("2.4G", "5G", "5G1"); an empty band defaults to 2.4GHz.
// Kept as a pure function so the mapping can be unit-tested without a router.
func bandToAction(band string) (string, error) {
	switch strings.TrimSpace(band) {
	case "2.4GHz", "2.4G", "":
		return "SetChannel", nil
	case "5GHz", "5G":
		return "Set5GChannel", nil
	case "5GHz-1", "5G1":
		return "Set5G1Channel", nil
	default:
		return "", fmt.Errorf("unknown band %q (want 2.4GHz, 5GHz or 5GHz-1)", band)
	}
}
