package contactevents

import (
	"time"

	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/vocabulary/provenance"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// WhatsAppConfirmed is the proof of a WhatsApp Confirmation on a phone number (whatsapp.confirmed,
// ADR 0077). Like SmsConfirmed it is recorded once, when the Confirmation appears or a stronger one
// replaces it, and its payload carries the evidence of consent. ContactID is the Contact whose
// phone the number is, 0 when none does.
type WhatsAppConfirmed struct {
	WorkspaceID   int64                   `json:"workspaceId"`
	ContactID     int64                   `json:"contactId,omitempty"`
	Phone         string                  `json:"phone"`
	Provenance    provenance.Confirmation `json:"provenance"`
	ObservedAt    time.Time               `json:"observedAt"`
	LiftedRefusal *bool                   `json:"liftedRefusal,omitempty"`
	Wording       string                  `json:"wording,omitempty"`
	Source        string                  `json:"source,omitempty"`
	Brand         string                  `json:"brand,omitempty"`
}

func (*WhatsAppConfirmed) EventName() string  { return systemevent.WhatsappConfirmed }
func (*WhatsAppConfirmed) EventVersion() int  { return 1 }
func (e *WhatsAppConfirmed) Workspace() int64 { return e.WorkspaceID }
func (e *WhatsAppConfirmed) Project() events.Projection {
	props := map[string]any{"provenance": e.Provenance}
	events.SetNonZero(props, "wording", e.Wording)
	events.SetNonZero(props, "source", e.Source)
	events.SetNonZero(props, "brand", e.Brand)
	if e.LiftedRefusal != nil {
		props["liftedRefusal"] = *e.LiftedRefusal
	}
	return events.Projection{
		Action: systemevent.WhatsappConfirmed, Phone: e.Phone, ContactID: e.ContactID, Properties: props, OccurredAt: e.ObservedAt,
	}
}

// WhatsAppUnsubscribed is a WhatsApp opt-out of a Contact's number
// (whatsapp.unsubscribed), recorded with the opt-out in one transaction, only when the opt-out is
// new. Via says how; BroadcastID and AutomationID name the message whose link the person followed
// (ADR 0115). Scope is the Sending source left, `everything` for every opt-out but one chosen on
// the Preference page. DedupID names the opt-out, not the number.
type WhatsAppUnsubscribed struct {
	ObservedAt   time.Time `json:"observedAt,omitzero"`
	WorkspaceID  int64     `json:"workspaceId"`
	ContactID    int64     `json:"contactId"`
	Email        string    `json:"email,omitempty"`
	Phone        string    `json:"phone"`
	Via          string    `json:"via"`
	BroadcastID  int64     `json:"broadcastId,omitempty"`
	AutomationID int64     `json:"automationId,omitempty"`
	Scope        string    `json:"scope"`
	DedupID      string    `json:"dedupId,omitempty"`
}

func (*WhatsAppUnsubscribed) EventName() string  { return systemevent.WhatsappUnsubscribed }
func (*WhatsAppUnsubscribed) EventVersion() int  { return 1 }
func (e *WhatsAppUnsubscribed) Workspace() int64 { return e.WorkspaceID }
func (e *WhatsAppUnsubscribed) EventID() string  { return e.DedupID }
func (e *WhatsAppUnsubscribed) Project() events.Projection {
	props := map[string]any{events.ViaProperty: e.Via, events.OptOutScopeProperty: e.Scope}
	events.SetNonZero(props, "broadcastId", e.BroadcastID)
	events.SetNonZero(props, "automationId", e.AutomationID)
	return events.Projection{
		Subject: e.Email, OccurredAt: e.ObservedAt, Action: systemevent.WhatsappUnsubscribed, Email: e.Email, Phone: e.Phone,
		ContactID: e.ContactID, AutomationID: e.AutomationID, BroadcastID: e.BroadcastID, Properties: props,
	}
}

// WhatsAppResubscribed is a Contact's number returning to the Workspace's WhatsApp marketing after
// an opt-out (whatsapp.resubscribed). Via says how.
type WhatsAppResubscribed struct {
	Source       sendingsource.Kind `json:"source"`
	AutomationID int64              `json:"automationId,omitempty"`
	TopicID      int64              `json:"topicId,omitempty"`
	ObservedAt   time.Time          `json:"observedAt,omitzero"`
	WorkspaceID  int64              `json:"workspaceId"`
	ContactID    int64              `json:"contactId"`
	Email        string             `json:"email,omitempty"`
	Phone        string             `json:"phone"`
	Via          string             `json:"via"`
	DedupID      string             `json:"dedupId,omitempty"`
}

func (*WhatsAppResubscribed) EventName() string  { return systemevent.WhatsappResubscribed }
func (*WhatsAppResubscribed) EventVersion() int  { return 1 }
func (e *WhatsAppResubscribed) Workspace() int64 { return e.WorkspaceID }
func (e *WhatsAppResubscribed) EventID() string  { return e.DedupID }
func (e *WhatsAppResubscribed) Project() events.Projection {
	props := map[string]any{"source": e.Source, events.ViaProperty: e.Via}
	events.SetNonZero(props, "automationId", e.AutomationID)
	events.SetNonZero(props, events.TopicIDProperty, e.TopicID)
	return events.Projection{
		Subject: e.Email, OccurredAt: e.ObservedAt, Action: systemevent.WhatsappResubscribed, Email: e.Email, Phone: e.Phone,
		ContactID: e.ContactID, AutomationID: e.AutomationID, Properties: props,
	}
}

// WhatsAppNumberChanged is WhatsApp announcing that the person behind a Contact's number has
// another number or another user id (whatsapp.number_changed, ADR 0155). Consent stays with
// OldPhone and Contact.phone is not changed. NewPhone is "" when WhatsApp did not tell it.
type WhatsAppNumberChanged struct {
	ObservedAt  time.Time `json:"observedAt,omitzero"`
	WorkspaceID int64     `json:"workspaceId"`
	ContactID   int64     `json:"contactId"`
	Email       string    `json:"email,omitempty"`
	OldPhone    string    `json:"oldPhone"`
	NewPhone    string    `json:"newPhone,omitempty"`
	DedupID     string    `json:"dedupId,omitempty"`
}

func (*WhatsAppNumberChanged) EventName() string  { return systemevent.WhatsappNumberChanged }
func (*WhatsAppNumberChanged) EventVersion() int  { return 1 }
func (e *WhatsAppNumberChanged) Workspace() int64 { return e.WorkspaceID }
func (e *WhatsAppNumberChanged) EventID() string  { return e.DedupID }
func (e *WhatsAppNumberChanged) Project() events.Projection {
	props := map[string]any{"oldPhone": e.OldPhone}
	events.SetNonZero(props, "newPhone", e.NewPhone)
	return events.Projection{
		Subject: e.Email, OccurredAt: e.ObservedAt, Action: systemevent.WhatsappNumberChanged, Email: e.Email, Phone: e.OldPhone,
		ContactID: e.ContactID, Properties: props,
	}
}

func (e *WhatsAppNumberChanged) WebhookShape() any {
	return whatsappNumberChangedWebhookData{
		ContactID: events.PublicID(e.ContactID), Email: events.TextOrNull(e.Email), OldPhone: e.OldPhone,
		NewPhone: events.TextOrNull(e.NewPhone), ObservedAt: e.ObservedAt,
	}
}

func (e *WhatsAppNumberChanged) WebhookSample(s events.Sample) events.DomainEvent {
	*e = WhatsAppNumberChanged{
		WorkspaceID: s.WorkspaceID, ContactID: events.SampleContactID, Email: events.SampleEmail, OldPhone: events.SamplePhone,
		NewPhone: "+15555550199", ObservedAt: s.At,
	}
	return e
}

func (e *WhatsAppConfirmed) WebhookShape() any {
	return whatsappConfirmedWebhookData{
		ContactID: events.PublicIDOrNull(e.ContactID), Phone: e.Phone, Provenance: e.Provenance, LiftedRefusal: e.LiftedRefusal,
		Wording: events.TextOrNull(e.Wording), Source: events.TextOrNull(e.Source), Brand: events.TextOrNull(e.Brand),
	}
}

func (e *WhatsAppUnsubscribed) WebhookShape() any {
	source := events.TelegramOptOutScope(e.Scope)
	automation, _ := source.AutomationID()
	topic, _ := source.TopicID()
	return whatsappUnsubscribedWebhookData{
		Scope:     optOutWebhookScope{Kind: source.Kind(), AutomationID: events.PublicIDOrNull(automation), TopicID: events.PublicIDOrNull(topic)},
		ContactID: events.PublicID(e.ContactID), Email: events.TextOrNull(e.Email), Phone: e.Phone, Via: e.Via,
		BroadcastID: events.PublicIDOrNull(e.BroadcastID), AutomationID: events.PublicIDOrNull(e.AutomationID),
	}
}

func (e *WhatsAppResubscribed) WebhookShape() any {
	return whatsappResubscribedWebhookData{
		Source: e.Source, AutomationID: events.PublicIDOrNull(e.AutomationID), TopicID: events.PublicIDOrNull(e.TopicID),
		ContactID: events.PublicID(e.ContactID), Email: events.TextOrNull(e.Email), Phone: e.Phone, Via: e.Via, ObservedAt: e.ObservedAt,
	}
}

func (e *WhatsAppConfirmed) WebhookSample(s events.Sample) events.DomainEvent {
	*e = WhatsAppConfirmed{
		WorkspaceID: s.WorkspaceID, ContactID: events.SampleContactID, Phone: events.SamplePhone, Provenance: provenance.ImportedConfirmation,
		ObservedAt: s.At, Wording: "Send me offers on WhatsApp", Source: "checkout form", Brand: "Acme",
	}
	return e
}

func (e *WhatsAppUnsubscribed) WebhookSample(s events.Sample) events.DomainEvent {
	*e = WhatsAppUnsubscribed{
		WorkspaceID: s.WorkspaceID, ContactID: events.SampleContactID, Email: events.SampleEmail, Phone: events.SamplePhone, Via: events.UnsubscribedByLink, Scope: sendingsource.Everything().String(),
		BroadcastID: events.SampleBroadcastID, AutomationID: events.SampleAutomationID,
	}
	return e
}

func (e *WhatsAppResubscribed) WebhookSample(s events.Sample) events.DomainEvent {
	*e = WhatsAppResubscribed{
		Source:      sendingsource.KindEverything,
		WorkspaceID: s.WorkspaceID, ContactID: events.SampleContactID, Email: events.SampleEmail, Phone: events.SamplePhone,
		Via: events.UnsubscribedByKeyword, ObservedAt: s.At,
	}
	return e
}

func (*WhatsAppConfirmed) OnErasure() events.Erasure     { return events.ErasureDeleted }
func (*WhatsAppUnsubscribed) OnErasure() events.Erasure  { return events.ErasureKept }
func (*WhatsAppResubscribed) OnErasure() events.Erasure  { return events.ErasureDeleted }
func (*WhatsAppNumberChanged) OnErasure() events.Erasure { return events.ErasureKept }
