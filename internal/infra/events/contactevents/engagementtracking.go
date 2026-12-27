package contactevents

import (
	"maps"
	"slices"
	"time"

	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/vocabulary/provenance"

	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// EngagementTracking is an observation of a Destination's Engagement tracking consent (ADR 0120)
// that set the consent: the System event its derived row is projected from. Channel is the
// Destination's (email, sms, telegram), and the action is the Channel's own
// (EngagementTrackingGranted, EngagementTrackingDenied). Destination is the
// email address on email and the number in E.164 on sms, which the Event row holds as its email or
// its phone; ContactID is the Contact holding the Destination, 0 when none does. Provenance is who
// recorded it (page, manual, imported, onsite_form), OccurredAt when the observation occurred.
type EngagementTracking struct {
	WorkspaceID int64               `json:"workspaceId"`
	ContactID   int64               `json:"contactId,omitempty"`
	Channel     channels.Channel    `json:"channel"`
	Destination string              `json:"destination"`
	Provenance  provenance.Tracking `json:"provenance"`
	OccurredAt  time.Time           `json:"occurredAt"`
	// Captured says a grant came through the link of a Captured message (ADR 0058). Published as
	// history.
	Captured bool `json:"captured,omitempty"`
}

// project is the Event row of e under action: the Destination as the row's email or phone, the
// provenance as its property, dated when the observation occurred.
func (e *EngagementTracking) project(action string) events.Projection {
	p := events.Projection{
		Action: action, ContactID: e.ContactID, OccurredAt: e.OccurredAt,
		Properties: map[string]any{"provenance": e.Provenance}, Captured: e.Captured,
	}
	switch e.Channel {
	case channels.Email:
		p.Subject, p.Email = e.Destination, e.Destination
	case channels.SMS, channels.WhatsApp:
		p.Phone = e.Destination
	case channels.Telegram:
		// A Telegram Destination is a user id, which the Event row has no column for: the Event
		// names it by its Contact.
	}
	events.SetNonZero(p.Properties, events.CapturedProperty, e.Captured)
	return p
}

// EngagementTrackingGranted is a Destination agreeing to have its opens and clicks tracked
// (`<channel>.engagement_tracking_granted`). Like a Confirmation's proof, Erasure deletes it: it is
// consent of a person who is gone, and losing it falls back to the default.
type EngagementTrackingGranted struct {
	EngagementTracking
}

// EngagementTrackingDenied is a Destination refusing to have its opens and clicks tracked
// (`<channel>.engagement_tracking_denied`). Like an unsubscribe, Erasure keeps it as an anonymous
// row, as it keeps the refusal.
type EngagementTrackingDenied struct {
	EngagementTracking
}

// EventNames are the names the type answers to, one for each Channel (events.SharedNames).
func (*EngagementTrackingGranted) EventNames() []string {
	return slices.Collect(maps.Values(systemevent.EngagementTrackingGrantedActions))
}

// EventNames are the names the type answers to, one for each Channel (events.SharedNames).
func (*EngagementTrackingDenied) EventNames() []string {
	return slices.Collect(maps.Values(systemevent.EngagementTrackingDeniedActions))
}

func (e *EngagementTrackingGranted) EventName() string {
	return systemevent.EngagementTrackingGrantedActions[e.Channel]
}
func (*EngagementTrackingGranted) EventVersion() int            { return 1 }
func (e *EngagementTrackingGranted) Workspace() int64           { return e.WorkspaceID }
func (e *EngagementTrackingGranted) ObservationTime() time.Time { return e.OccurredAt }
func (e *EngagementTrackingGranted) Project() events.Projection { return e.project(e.EventName()) }

func (e *EngagementTrackingDenied) EventName() string {
	return systemevent.EngagementTrackingDeniedActions[e.Channel]
}
func (*EngagementTrackingDenied) EventVersion() int            { return 1 }
func (e *EngagementTrackingDenied) Workspace() int64           { return e.WorkspaceID }
func (e *EngagementTrackingDenied) ObservationTime() time.Time { return e.OccurredAt }
func (e *EngagementTrackingDenied) Project() events.Projection { return e.project(e.EventName()) }
