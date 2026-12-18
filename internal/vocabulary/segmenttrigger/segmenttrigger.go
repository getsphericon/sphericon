// Package segmenttrigger holds the reviewed audience of a Segment entry Trigger.
package segmenttrigger

import "github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"

// Snapshot is the stored copy of a Segment and the revision its author reviewed.
type Snapshot struct {
	SegmentID int64                 `json:"segmentId"`
	Name      string                `json:"name"`
	Revision  int64                 `json:"revision"`
	Condition conditiontree.Segment `json:"condition"`
}
