package events

// NameEventsRemoved is the bus type of the deletion of Events a refusal of Engagement tracking
// reaches back to (ADR 0120, 0246).
const NameEventsRemoved = "events.removed"

// EventsRemoved is published in the transaction that deletes the open and click Events of a
// batch of the earlier Outbound messages of a Destination that refused tracking: one per batch,
// naming the Workspace and the ids of the Events deleted, and the envelope's time is when they were. The Removals stream stores one Removal
// for each (ADR 0246). It is not a data-plane fact, so it is not Projected: no Event row, no
// automation trigger, no webhook. An Erasure's own deletions never publish it: the Erasures
// stream announces them by subject.
type EventsRemoved struct {
	WorkspaceID int64   `json:"workspaceId"`
	EventIDs    []int64 `json:"eventIds"`
}

func (*EventsRemoved) EventName() string  { return NameEventsRemoved }
func (*EventsRemoved) EventVersion() int  { return 1 }
func (e *EventsRemoved) Workspace() int64 { return e.WorkspaceID }
