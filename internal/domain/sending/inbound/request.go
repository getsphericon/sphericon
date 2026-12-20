// Package inbound holds what an Integration's Inbound adapter is given and keeps: the request that
// arrived at the hook, the adapter's settings and what the source behind it reports (ADR 0254,
// ADR 0319).
package inbound

import "net/http"

// Request is what arrived at the hook.
type Request struct {
	// URL is the full URL the request was posted to (scheme, host, path and query), as the
	// provider addressed it: a scheme that signs the URL (twilio) checks it.
	URL    string
	Method string
	Header http.Header
	// Body is the raw body, exactly as received.
	Body []byte
}

// Reporting is what the source behind an Integration reports besides bounces (ADR 0232).
type Reporting struct {
	// Deliveries: it reports deliveries of email.
	Deliveries bool
	// Complaints: it reports complaints.
	Complaints bool
}

// InComplaintRate says whether mail through the source counts in the Complaint rate: it reports
// both sides, so a complaint is over the deliveries it could have come from.
func (r Reporting) InComplaintRate() bool { return r.Deliveries && r.Complaints }
