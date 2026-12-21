package orbi

import (
	"context"
	"encoding/xml"
	"strings"
)

// Satellite is one RBS mesh node as reported by GetAllSatellites.
type Satellite struct {
	Name       string `xml:"DeviceName"`
	Model      string `xml:"ModelName"`
	Serial     string `xml:"SerialNumber"`
	IP         string `xml:"IP"`
	MAC        string `xml:"MAC"`
	Firmware   string `xml:"FWVersion"`
	Signal     string `xml:"SignalStrength"`
	BackhaulBH string `xml:"BHConnType"` // "wired" or "5GHz"
	BHStatus   string `xml:"BHConnStatus"`
	ParentMAC  string `xml:"ParentMac"`
}

// GetSatellites returns the mesh satellites joined to this router.
//
// The SOAP response nests the list as
// Envelope>Body>GetAllSatellitesResponse>CurrentSatellites>satellite, with
// namespace prefixes (soap-env:, m:) that encoding/xml matches by local name.
func (c *Client) GetSatellites(ctx context.Context) ([]Satellite, error) {
	body, err := c.call(ctx, svcDeviceInfo, "GetAllSatellites", "")
	if err != nil {
		return nil, err
	}
	var env struct {
		Sats []Satellite `xml:"Body>GetAllSatellitesResponse>CurrentSatellites>satellite"`
	}
	if err := xml.Unmarshal(body, &env); err != nil {
		return nil, err
	}
	for i := range env.Sats {
		env.Sats[i].MAC = strings.ToUpper(strings.TrimSpace(env.Sats[i].MAC))
		env.Sats[i].ParentMAC = strings.ToUpper(strings.TrimSpace(env.Sats[i].ParentMAC))
	}
	return env.Sats, nil
}
