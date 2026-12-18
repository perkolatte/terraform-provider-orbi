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
func (c *Client) GetSatellites(ctx context.Context) ([]Satellite, error) {
	body, err := c.call(ctx, svcDeviceInfo, "GetAllSatellites", "")
	if err != nil {
		return nil, err
	}
	// The satellite list is returned as a repeated block; parse leniently.
	type wrap struct {
		Sats []Satellite `xml:"satellite"`
	}
	frag, err := unwrap(body, "GetAllSatellitesResponse")
	if err != nil {
		return nil, err
	}
	var w wrap
	if err := xml.Unmarshal(wrapRoot(frag, "GetAllSatellitesResponse"), &w); err != nil {
		return nil, err
	}
	for i := range w.Sats {
		w.Sats[i].MAC = strings.ToUpper(w.Sats[i].MAC)
		w.Sats[i].ParentMAC = strings.ToUpper(w.Sats[i].ParentMAC)
	}
	return w.Sats, nil
}

// wrapRoot ensures the fragment has a single root element for xml.Unmarshal.
func wrapRoot(frag []byte, root string) []byte {
	return []byte("<" + root + ">" + string(frag) + "</" + root + ">")
}
