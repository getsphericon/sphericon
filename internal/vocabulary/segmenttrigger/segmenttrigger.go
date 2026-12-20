// Package segmenttrigger holds what an Enrollment records of a Segment entry Trigger.
package segmenttrigger

import "time"

// Entry identifies the Segment version at the start of an Enrollment, the one the Trigger's live
// version pinned (ADR 0316), and when the entry was observed.
type Entry struct {
	Version    int64     `json:"version"`
	ObservedAt time.Time `json:"observedAt"`
}
