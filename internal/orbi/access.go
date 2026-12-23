package orbi

import (
	"context"
	"encoding/xml"
	"fmt"
	"strings"
)

// Access-control values as the Orbi SOAP API spells them.
const (
	AccessAllow = "Allow"
	AccessBlock = "Block"
)

// NormalizeAccess maps a user-supplied access value to the API's canonical
// "Allow"/"Block" spelling. It returns ("", false) for anything else.
func NormalizeAccess(s string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "allow", "allowed", "unblock":
		return AccessAllow, true
	case "block", "blocked", "deny":
		return AccessBlock, true
	default:
		return "", false
	}
}

// callChecked posts an action and additionally requires a success ResponseCode,
// not just HTTP 200. Writes report failure in the body, so reads can skip this
// but writes must not.
func (c *Client) callChecked(ctx context.Context, service, action, params string) ([]byte, error) {
	data, err := c.call(ctx, service, action, params)
	if err != nil {
		return nil, err
	}
	if !validResponse(200, data) {
		return data, fmt.Errorf("orbi %s: unsuccessful response: %s", action, truncate(data, 200))
	}
	return data, nil
}

// set runs a write action inside the router's configuration session:
// ConfigurationStarted -> action -> ConfigurationFinished(ChangesApplied),
// mirroring pynetgear's _set. The config session is always closed, even when
// the action fails, so the router is never left mid-configuration.
func (c *Client) set(ctx context.Context, service, action, params string) error {
	if _, err := c.callChecked(ctx, svcDeviceConfig, "ConfigurationStarted",
		"<NewSessionID>"+sessionID+"</NewSessionID>"); err != nil {
		return fmt.Errorf("config start: %w", err)
	}

	_, actionErr := c.callChecked(ctx, service, action, params)

	// Always attempt to finish, regardless of the action's outcome.
	_, finErr := c.callChecked(ctx, svcDeviceConfig, "ConfigurationFinished",
		"<NewStatus>ChangesApplied</NewStatus>")

	if actionErr != nil {
		return actionErr
	}
	if finErr != nil {
		return fmt.Errorf("config finish: %w", finErr)
	}
	return nil
}

// SetDeviceAccess allows or blocks a client by MAC (SetBlockDeviceByMAC).
// access must already be canonical ("Allow"/"Block"); see NormalizeAccess.
//
// Blocking only takes effect while access control is enabled globally; see
// SetAccessControlEnabled. Blocking a connected device disconnects it.
func (c *Client) SetDeviceAccess(ctx context.Context, mac, access string) error {
	mac = strings.ToUpper(strings.TrimSpace(mac))
	return c.set(ctx, svcDeviceConfig, "SetBlockDeviceByMAC",
		"<NewAllowOrBlock>"+access+"</NewAllowOrBlock><NewMACAddress>"+mac+"</NewMACAddress>")
}

// GetDeviceAccess reports a device's current access state ("Allow"/"Block") by
// reading the attached-device list. found is false when the MAC is absent
// (e.g. an offline or never-seen device), in which case access is "".
func (c *Client) GetDeviceAccess(ctx context.Context, mac string) (access string, found bool, err error) {
	devs, err := c.GetDevices(ctx)
	if err != nil {
		return "", false, err
	}
	mac = strings.ToUpper(strings.TrimSpace(mac))
	for _, d := range devs {
		if d.MAC == mac {
			return d.AllowOrBlock, true, nil
		}
	}
	return "", false, nil
}

// SetAccessControlEnabled turns the global device-access-control feature on or
// off (SetBlockDeviceEnable). Per-device blocks are inert while it is off.
func (c *Client) SetAccessControlEnabled(ctx context.Context, enabled bool) error {
	v := "0"
	if enabled {
		v = "1"
	}
	return c.set(ctx, svcDeviceConfig, "SetBlockDeviceEnable",
		"<NewBlockDeviceEnable>"+v+"</NewBlockDeviceEnable>")
}

// GetAccessControlEnabled reports whether global access control is enabled
// (GetBlockDeviceEnableStatus).
func (c *Client) GetAccessControlEnabled(ctx context.Context) (bool, error) {
	body, err := c.call(ctx, svcDeviceConfig, "GetBlockDeviceEnableStatus", "")
	if err != nil {
		return false, err
	}
	var env struct {
		Enable string `xml:"Body>GetBlockDeviceEnableStatusResponse>NewBlockDeviceEnable"`
	}
	if err := xml.Unmarshal(body, &env); err != nil {
		return false, err
	}
	return strings.TrimSpace(env.Enable) == "1", nil
}
