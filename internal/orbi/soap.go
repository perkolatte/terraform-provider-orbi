package orbi

// SOAP templates for the NETGEAR Orbi endpoint, mirroring pynetgear exactly
// (pynetgear/const.py). The router is picky: it wants the SOAPSDK namespaces,
// no encodingStyle attribute, and a multipart/form-data Content-Type header
// (set in client.go), or it answers 500 with an HTML error page.

// sessionID is the fixed session token pynetgear captured and reuses; the real
// credentials travel in the SOAPLogin body, not here.
const sessionID = "A7D88AE69687E58D9A00"

// soapRequest wraps a body. %s = the full <SOAP-ENV:Body>...</SOAP-ENV:Body>.
const soapRequest = `<?xml version="1.0" encoding="utf-8" standalone="no"?>
<SOAP-ENV:Envelope xmlns:SOAPSDK1="http://www.w3.org/2001/XMLSchema"
  xmlns:SOAPSDK2="http://www.w3.org/2001/XMLSchema-instance"
  xmlns:SOAPSDK3="http://schemas.xmlsoap.org/soap/encoding/"
  xmlns:SOAP-ENV="http://schemas.xmlsoap.org/soap/envelope/">
<SOAP-ENV:Header>
<SessionID>` + sessionID + `</SessionID>
</SOAP-ENV:Header>
%s
</SOAP-ENV:Envelope>
`

// callBody is the body for an ordinary action. %s order:
//
//	1 method (element name)  2 service (M1 namespace)  3 params XML  4 method (close tag)
const callBody = `<SOAP-ENV:Body>
<M1:%s xmlns:M1="%s">
%s</M1:%s>
</SOAP-ENV:Body>`

// loginParams is the params block for SOAPLogin. %s order: 1 username 2 password.
const loginParams = "<Username>%s</Username>\n<Password>%s</Password>\n"
