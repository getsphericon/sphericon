package contactevents

import (
	"strings"

	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// ContactMerged records only the key names, never the values the person dropped.
type ContactMerged struct {
	WorkspaceID     int64    `json:"workspaceId"`
	ContactID       int64    `json:"contactId"`
	MergedContactID int64    `json:"mergedContactId"`
	UserID          int64    `json:"userId"`
	DroppedKeys     []string `json:"droppedKeys"`
}

func (*ContactMerged) EventName() string         { return systemevent.ContactMerged }
func (*ContactMerged) EventVersion() int         { return 1 }
func (e *ContactMerged) Workspace() int64        { return e.WorkspaceID }
func (*ContactMerged) OnErasure() events.Erasure { return events.ErasureKept }
func (e *ContactMerged) Project() events.Projection {
	return events.Projection{Action: systemevent.ContactMerged, ContactID: e.ContactID, Properties: map[string]any{
		"mergedContactId": events.PublicID(e.MergedContactID), "userId": events.PublicID(e.UserID), "droppedKeys": strings.Join(e.DroppedKeys, ","),
	}}
}
func (e *ContactMerged) WebhookShape() any {
	return struct {
		ContactID       string   `json:"contactId"`
		MergedContactID string   `json:"mergedContactId"`
		UserID          string   `json:"userId"`
		DroppedKeys     []string `json:"droppedKeys"`
	}{events.PublicID(e.ContactID), events.PublicID(e.MergedContactID), events.PublicID(e.UserID), e.DroppedKeys}
}
func (e *ContactMerged) WebhookSample(s events.Sample) events.DomainEvent {
	*e = ContactMerged{WorkspaceID: s.WorkspaceID, ContactID: events.SampleContactID, MergedContactID: events.SampleContactID + 1, UserID: 1, DroppedKeys: []string{"email"}}
	return e
}
