package orbi

// SOAP envelope templates for the NETGEAR Orbi endpoint.
//
// These mirror what the pynetgear library sends. %s order in soapEnvelope:
//  1 session/auth header  2 service (SOAPAction ns)  3 action  4 inner body  5 action (close tag)

const soapEnvelope = `<?xml version="1.0" encoding="utf-8" standalone="no"?>
<SOAP-ENV:Envelope xmlns:SOAP-ENV="http://schemas.xmlsoap.org/soap/envelope/" SOAP-ENV:encodingStyle="http://schemas.xmlsoap.org/soap/encoding/">
<SOAP-ENV:Header>%s</SOAP-ENV:Header>
<SOAP-ENV:Body>
<M1:%s xmlns:M1="%s">%s</M1:%s>
</SOAP-ENV:Body>
</SOAP-ENV:Envelope>`

const soapAuthHeader = `<SessionID xmlns="urn:NETGEAR-ROUTER:service:DeviceConfig:1">` +
	`<Username>%s</Username><Password>%s</Password></SessionID>`
