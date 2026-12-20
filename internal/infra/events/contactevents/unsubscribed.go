package contactevents

import (
	"time"

	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/vocabulary/messagesurface"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// EmailUnsubscribed is an address leaving a Sending source of email (email.unsubscribed), recorded
// with the opt-out in one transaction, only when the opt-out is new (ADR 0013). It is the contacts'
// own fact, as telegram.unsubscribed and sms.unsubscribed are: sending reports what a message's
// recipient did (EmailEngagement), the contacts record what became of the address. Via says how
// (one of events.UnsubscribedBy*, as the opt-out's row says), SendingSource what it left,
// AutomationID the Automation of an `automation` source and TopicID the Topic of a `topic` one.
// OutboundMessageID and BroadcastID name the message whose link was used, when one was.
type EmailUnsubscribed struct {
	ObservedAt        time.Time          `json:"observedAt,omitzero"`
	WorkspaceID       int64              `json:"workspaceId"`
	ContactID         int64              `json:"contactId"`
	Email             string             `json:"email"`
	BroadcastID       int64              `json:"broadcastId"`
	SendingSource     sendingsource.Kind `json:"sendingSource,omitempty"`
	AutomationID      int64              `json:"automationId,omitempty"`
	TopicID           int64              `json:"topicId,omitempty"`
	OutboundMessageID int64              `json:"outboundMessageId,omitempty"`
	Via               string             `json:"via,omitempty"`
	// DedupID is the upstream identity of the opt-out, when it has one.
	DedupID string `json:"dedupId,omitempty"`
}

func (*EmailUnsubscribed) EventName() string  { return systemevent.EmailUnsubscribed }
func (*EmailUnsubscribed) EventVersion() int  { return 1 }
func (e *EmailUnsubscribed) Workspace() int64 { return e.WorkspaceID }
func (e *EmailUnsubscribed) EventID() string  { return e.DedupID }
func (e *EmailUnsubscribed) Project() events.Projection {
	props := map[string]any{}
	// Automation sends carry no broadcast, so omit broadcastId rather than write 0, as email.sent does.
	events.SetNonZero(props, "broadcastId", e.BroadcastID)
	events.SetNonZero(props, events.SendingSourceProperty, e.SendingSource)
	events.SetNonZero(props, "automationId", e.AutomationID)
	events.SetNonZero(props, events.TopicIDProperty, e.TopicID)
	events.SetNonZero(props, events.OutboundMessageIDProperty, e.OutboundMessageID)
	events.SetNonZero(props, events.ViaProperty, e.Via)
	return events.Projection{
		OccurredAt: e.ObservedAt,
		Subject:    e.Email, Action: systemevent.EmailUnsubscribed, Email: e.Email, Properties: props, ContactID: e.ContactID,
		AutomationID: e.AutomationID, BroadcastID: e.BroadcastID,
	}
}

// emailUnsubscribedData is the data of email.unsubscribed: the contract's EmailUnsubscribedWebhookData,
// whose other keys an unsubscribe leaves null.
type emailUnsubscribedData struct {
	ObservedAt        *time.Time              `json:"observedAt"`
	ContactID         *string                 `json:"contactId"`
	Email             string                  `json:"email"`
	BroadcastID       *string                 `json:"broadcastId"`
	AutomationID      *string                 `json:"automationId"`
	AutomationStep    *struct{}               `json:"automationStep"`
	OutboundMessageID *string                 `json:"outboundMessageId"`
	ProviderMessageID *string                 `json:"providerMessageId"`
	URL               *string                 `json:"url"`
	Machine           bool                    `json:"machine"`
	Surface           *messagesurface.Surface `json:"surface"`
	SendingSource     *sendingsource.Kind     `json:"sendingSource"`
	SendingDomain     *string                 `json:"sendingDomain"`
	Captured          bool                    `json:"captured"`
	Via               *string                 `json:"via"`
	TopicID           *string                 `json:"topicId"`
}

func (e *EmailUnsubscribed) WebhookShape() any {
	return emailUnsubscribedData{
		ObservedAt: events.TimeOrNull(e.ObservedAt), ContactID: events.PublicIDOrNull(e.ContactID), Email: e.Email,
		BroadcastID: events.PublicIDOrNull(e.BroadcastID), AutomationID: events.PublicIDOrNull(e.AutomationID),
		OutboundMessageID: events.PublicIDOrNull(e.OutboundMessageID), SendingSource: events.TextOrNull(e.SendingSource),
		Via: events.TextOrNull(e.Via), TopicID: events.PublicIDOrNull(e.TopicID),
	}
}
