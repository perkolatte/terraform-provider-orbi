// Package orbi is a minimal SOAP client for NETGEAR Orbi (RBR/RBS) devices.
//
// It speaks the same undocumented SOAP endpoint the Orbi mobile app and
// pynetgear use: a SOAPLogin handshake (fixed SessionID header, credentials in
// the body) establishes a session cookie, then DeviceInfo/DeviceConfig actions
// are posted to /soap/server_sa/. The endpoint is served over HTTPS with a
// self-signed cert; RBR850 V7.2.8.8 answers only on https://host:443 (older
// models/firmware also use :5555, :5000 or :80 — see bases). Content-Type must
// be multipart/form-data. Verified against a live RBR850 mesh.
//
// Only read-only calls are implemented so far: GetAttachDevice2 and
// GetAllSatellites, which back the orbi_devices and orbi_satellites data
// sources.
//
// Firmware note: some firmware/transports report a client's parent-node MAC in
// a scrambled form; GetDevices returns a clean MAC when the payload gives one
// and falls back to a best-effort decode otherwise (see ParseConnAPMAC).
package orbi

import (
	"bytes"
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
)

// Client talks to one Orbi device's SOAP endpoint.
type Client struct {
	Host     string // e.g. "10.0.0.1"
	Username string // usually "admin"
	Password string
	HTTP     *http.Client

	mu      sync.Mutex
	cookie  string // Set-Cookie value returned by SOAPLogin
	baseURL string // base ("http://host:5000" or "http://host") that worked
}

// New builds a Client with a sane default HTTP timeout.
//
// The Orbi SOAP endpoint is served over HTTPS with a self-signed certificate,
// so the default transport skips certificate verification. This is a LAN
// appliance addressed by IP with a cert it signs itself; there is no CA to
// verify against, matching how pynetgear and the Orbi app connect.
func New(host, username, password string) *Client {
	return &Client{
		Host:     host,
		Username: username,
		Password: password,
		HTTP: &http.Client{
			Timeout: 15 * time.Second,
			Transport: &http.Transport{
				TLSClientConfig: &tls.Config{InsecureSkipVerify: true}, //nolint:gosec // self-signed LAN appliance
			},
		},
	}
}

const (
	svcDeviceInfo   = "urn:NETGEAR-ROUTER:service:DeviceInfo:1"
	svcDeviceConfig = "urn:NETGEAR-ROUTER:service:DeviceConfig:1"
	svcWLANConfig   = "urn:NETGEAR-ROUTER:service:WLANConfiguration:1"
)

// bases returns the base URLs to try, in order. Once a login succeeds we cache
// the winner so later calls skip the dead ports. Orbi serves SOAP over TLS on
// :5555 or :443, or plain HTTP on :5000 or :80, depending on model/firmware;
// RBR850 V7.2.8.8 answers only on https://host:443. Order mirrors pynetgear's
// ALL_PORTS so the common case is found fast.
func (c *Client) bases() []string {
	if c.baseURL != "" {
		return []string{c.baseURL}
	}
	return []string{
		"https://" + c.Host + ":5555",
		"https://" + c.Host + ":443",
		"http://" + c.Host + ":5000",
		"http://" + c.Host,
	}
}

// post sends one SOAP action against a specific base and returns the raw body,
// response headers, and HTTP status. The headers and envelope mirror pynetgear
// exactly (notably Content-Type: multipart/form-data), which the router
// requires; anything else earns a 500 HTML error page.
func (c *Client) post(ctx context.Context, base, service, action, params string) ([]byte, http.Header, int, error) {
	body := fmt.Sprintf(callBody, action, service, params, action)
	msg := fmt.Sprintf(soapRequest, body)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+"/soap/server_sa/", bytes.NewBufferString(msg))
	if err != nil {
		return nil, nil, 0, err
	}
	req.Header.Set("SOAPAction", fmt.Sprintf("%s#%s", service, action))
	req.Header.Set("Cache-Control", "no-cache")
	req.Header.Set("User-Agent", "pynetgear")
	req.Header.Set("Content-Type", "multipart/form-data")
	if c.cookie != "" {
		req.Header.Set("Cookie", c.cookie)
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, nil, 0, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, nil, resp.StatusCode, err
	}
	return data, resp.Header, resp.StatusCode, nil
}

// login performs the SOAPLogin (login v2) handshake, trying each base, and
// caches the cookie and the base that worked. Safe to call repeatedly.
func (c *Client) login(ctx context.Context) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.cookie != "" {
		return nil
	}
	var lastErr error
	for _, base := range c.bases() {
		data, hdr, status, err := c.post(ctx, base, svcDeviceConfig, "SOAPLogin",
			fmt.Sprintf(loginParams, c.Username, c.Password))
		if err != nil {
			lastErr = err
			continue
		}
		if !validResponse(status, data) {
			lastErr = fmt.Errorf("orbi SOAPLogin at %s: HTTP %d: %s", base, status, truncate(data, 200))
			continue
		}
		ck := hdr.Get("Set-Cookie")
		if ck == "" {
			lastErr = fmt.Errorf("orbi SOAPLogin at %s: authenticated but no Set-Cookie returned", base)
			continue
		}
		c.cookie = ck
		c.baseURL = base
		return nil
	}
	return lastErr
}

// validResponse mirrors pynetgear's is_valid_response: HTTP 200 plus a
// success <ResponseCode> in the body.
func validResponse(status int, data []byte) bool {
	if status != http.StatusOK {
		return false
	}
	s := string(data)
	for _, code := range []string{"0000", "000", "0", "1", "001", "2", "002", "3", "003"} {
		if strings.Contains(s, "<ResponseCode>"+code+"</") {
			return true
		}
	}
	return false
}

// call logs in if needed, posts one SOAP action, and returns the raw body.
func (c *Client) call(ctx context.Context, service, action, bodyXML string) ([]byte, error) {
	if err := c.login(ctx); err != nil {
		return nil, fmt.Errorf("login: %w", err)
	}
	var lastErr error
	for _, base := range c.bases() {
		data, _, status, err := c.post(ctx, base, service, action, bodyXML)
		if err != nil {
			lastErr = err
			continue
		}
		if status != http.StatusOK {
			lastErr = fmt.Errorf("orbi %s: HTTP %d: %s", action, status, truncate(data, 200))
			continue
		}
		return data, nil
	}
	return nil, lastErr
}

func truncate(b []byte, n int) string {
	s := strings.TrimSpace(string(b))
	if len(s) > n {
		return s[:n] + "..."
	}
	return s
}
