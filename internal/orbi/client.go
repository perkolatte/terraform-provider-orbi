// Package orbi is a minimal SOAP client for NETGEAR Orbi (RBR/RBS) devices.
//
// It speaks the same undocumented SOAP endpoint the Orbi mobile app uses
// (DeviceConfig / DeviceInfo services on port 5000, or 80 as a fallback).
// Only read-only calls are implemented so far: GetAttachDevice2 and
// GetAllSatellites, which back the orbi_devices and orbi_satellites data
// sources.
//
// Firmware note: on RBR850 V7.2.8.8 the attached-device payload reports each
// client's parent-node MAC in a scrambled form. We surface the raw value and
// a best-effort decoded prefix; see ParseConnAPMAC.
package orbi

import (
	"bytes"
	"context"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Client talks to one Orbi device's SOAP endpoint.
type Client struct {
	Host     string // e.g. "10.0.0.1"
	Username string // usually "admin"
	Password string
	HTTP     *http.Client
}

// New builds a Client with a sane default HTTP timeout.
func New(host, username, password string) *Client {
	return &Client{
		Host:     host,
		Username: username,
		Password: password,
		HTTP:     &http.Client{Timeout: 15 * time.Second},
	}
}

const (
	svcDeviceInfo   = "urn:NETGEAR-ROUTER:service:DeviceInfo:1"
	svcDeviceConfig = "urn:NETGEAR-ROUTER:service:DeviceConfig:1"
)

// call posts one SOAP action and returns the raw response body.
func (c *Client) call(ctx context.Context, service, action, bodyXML string) ([]byte, error) {
	env := fmt.Sprintf(soapEnvelope, c.sessionHeader(), service, action, bodyXML, action)
	// Orbi listens on :5000 (newer) and :80 (older); try 5000 first.
	var lastErr error
	for _, base := range []string{"http://" + c.Host + ":5000", "http://" + c.Host} {
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+"/soap/server_sa/", bytes.NewBufferString(env))
		if err != nil {
			return nil, err
		}
		req.Header.Set("Content-Type", `text/xml; charset="utf-8"`)
		req.Header.Set("SOAPAction", fmt.Sprintf("%s#%s", service, action))
		resp, err := c.HTTP.Do(req)
		if err != nil {
			lastErr = err
			continue
		}
		defer resp.Body.Close()
		data, err := io.ReadAll(resp.Body)
		if err != nil {
			lastErr = err
			continue
		}
		if resp.StatusCode != http.StatusOK {
			lastErr = fmt.Errorf("orbi %s: HTTP %d: %s", action, resp.StatusCode, truncate(data, 200))
			continue
		}
		return data, nil
	}
	return nil, lastErr
}

// sessionHeader returns the SOAP auth header Orbi expects.
func (c *Client) sessionHeader() string {
	return fmt.Sprintf(soapAuthHeader, c.Username, c.Password)
}

func truncate(b []byte, n int) string {
	s := strings.TrimSpace(string(b))
	if len(s) > n {
		return s[:n] + "..."
	}
	return s
}

// unwrap pulls the inner XML of a named response element out of a SOAP body,
// so the caller can unmarshal just that fragment.
func unwrap(body []byte, elem string) ([]byte, error) {
	open := []byte("<" + elem + ">")
	close := []byte("</" + elem + ">")
	i := bytes.Index(body, open)
	j := bytes.Index(body, close)
	if i < 0 || j < 0 || j < i {
		return nil, fmt.Errorf("response element %q not found", elem)
	}
	return body[i : j+len(close)], nil
}

var _ = xml.Unmarshal // keep xml imported for the model files
