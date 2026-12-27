// Package whatsappobservation is the Consent observation that waits under a WhatsApp user id until
// the number the id stands for is known (ADR 0155).
package whatsappobservation

import "time"

// Kind is what the person did.
type Kind string

const (
	// Stop is a STOP, the opt-out button or WhatsApp's own marketing stop.
	Stop Kind = "stop"
	// Start is a START.
	Start Kind = "start"
	// Resume is marketing turned on again in WhatsApp's own control.
	Resume Kind = "resume"
)

// Waiting is one observation as it waits.
type Waiting struct {
	Kind Kind `json:"kind"`
	// Via is how the person stopped, set on a stop.
	Via string `json:"via,omitempty"`
	// At is when it occurred, which orders it when it applies (ADR 0154).
	At time.Time `json:"at"`
	// DedupID is the observation's source identity, which the Event it publishes keeps.
	DedupID string `json:"dedupId"`
}
