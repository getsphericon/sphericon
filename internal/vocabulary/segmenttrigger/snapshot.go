package segmenttrigger

import "time"

// Entry identifies the reviewed Segment revision at the start of an Enrollment.
type Entry struct {
	Revision   int64     `json:"revision"`
	ObservedAt time.Time `json:"observedAt"`
}
