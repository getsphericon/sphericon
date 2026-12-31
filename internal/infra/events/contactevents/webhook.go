package contactevents

import (
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/visitornamespace"
)

// The `data` of each webhook event of the contacts context, as the contract's <Type>WebhookData
// models describe it (the bus's WebhookShaped).

type contactCreatedData struct {
	ContactID  string `json:"contactId"`
	Email      string `json:"email"`
	CreatedVia string `json:"createdVia,omitempty"`
}

func (e *ContactCreated) WebhookShape() any {
	return contactCreatedData{ContactID: events.PublicID(e.ContactID), Email: e.Email, CreatedVia: e.CreatedVia}
}

func (e *ContactErased) WebhookShape() any {
	visitors := e.Visitors
	if visitors == nil {
		visitors = []visitornamespace.Visitor{}
	}
	return contactErasedWebhookData{
		SubjectID: e.SubjectID, IdentifierKind: e.IdentifierKind, RequesterKind: e.RequesterKind,
		RequesterID: events.PublicID(e.RequesterID), ContactID: events.PublicIDOrNull(e.ContactID), Visitors: visitors,
		EmailHash: events.TextOrNull(e.EmailHash), PhoneHash: events.TextOrNull(e.PhoneHash),
	}
}

func (e *EmailConfirmed) WebhookShape() any {
	return emailConfirmedWebhookData{
		ContactID: events.PublicIDOrNull(e.ContactID), Email: e.Email, Provenance: e.Provenance, IP: events.TextOrNull(e.IP),
		Wording: events.TextOrNull(e.Wording), Source: events.TextOrNull(e.Source), Brand: events.TextOrNull(e.Brand),
	}
}

func (e *EmailVerified) WebhookShape() any {
	return emailVerifiedWebhookData{ContactID: events.PublicID(e.ContactID), Email: e.Email, Via: e.Via}
}

func (e *SmsConfirmed) WebhookShape() any {
	return smsConfirmedWebhookData{
		ContactID: events.PublicIDOrNull(e.ContactID), Phone: e.Phone, Provenance: e.Provenance, LiftedRefusal: e.LiftedRefusal,
		Wording: events.TextOrNull(e.Wording), Source: events.TextOrNull(e.Source), Brand: events.TextOrNull(e.Brand),
	}
}

func (e *ContactTagChange) WebhookShape() any {
	return contactTagWebhookData{ContactID: events.PublicID(e.ContactID), Email: events.TextOrNull(e.Email), Tag: e.Tag}
}

func (e *ContactFieldChanged) WebhookShape() any {
	data := e.fieldProperties()
	data["contactId"] = events.PublicID(e.ContactID)
	data["email"] = events.TextOrNull(e.Email)
	return data
}

func (e *BindingChange) WebhookShape() any {
	return telegramBindingWebhookData{ContactID: events.PublicID(e.ContactID), Email: events.TextOrNull(e.Email), IntegrationID: events.PublicID(e.IntegrationID)}
}

func (e *TelegramUnbound) WebhookShape() any {
	return telegramUnboundWebhookData{
		ContactID: events.PublicID(e.ContactID), Email: events.TextOrNull(e.Email), IntegrationID: events.PublicID(e.IntegrationID),
		Via: e.Via, Machine: e.machine(),
	}
}

func (e *TelegramReceived) WebhookShape() any {
	return telegramReceivedWebhookData{
		ContactID: events.PublicID(e.ContactID), Email: events.TextOrNull(e.Email), IntegrationID: events.PublicID(e.IntegrationID), Text: e.Text,
	}
}

func (e *TelegramUnsubscribed) WebhookShape() any {
	source := events.TelegramOptOutScope(e.Scope)
	automation, _ := source.AutomationID()
	topic, _ := source.TopicID()
	return telegramUnsubscribedWebhookData{
		Scope:     optOutWebhookScope{Kind: source.Kind(), AutomationID: events.PublicIDOrNull(automation), TopicID: events.PublicIDOrNull(topic)},
		ContactID: events.PublicID(e.ContactID), Email: events.TextOrNull(e.Email), IntegrationID: events.PublicIDOrNull(e.IntegrationID),
		Via: e.Via, BroadcastID: events.PublicIDOrNull(e.BroadcastID), AutomationID: events.PublicIDOrNull(e.AutomationID),
	}
}

func (e *SmsUnsubscribed) WebhookShape() any {
	return smsUnsubscribedWebhookData{
		ContactID: events.PublicID(e.ContactID), Email: events.TextOrNull(e.Email), Phone: e.Phone, Via: e.Via,
		BroadcastID: events.PublicIDOrNull(e.BroadcastID), AutomationID: events.PublicIDOrNull(e.AutomationID),
	}
}

func (e *EmailResubscribed) WebhookShape() any {
	return emailResubscribedWebhookData{
		ContactID: events.PublicID(e.ContactID), Email: e.Email, Source: e.Source, AutomationID: events.PublicIDOrNull(e.AutomationID), TopicID: events.PublicIDOrNull(e.TopicID),
		Via: e.Via, ObservedAt: e.ObservedAt,
	}
}

func (e *TelegramResubscribed) WebhookShape() any {
	return telegramResubscribedWebhookData{
		TopicID:   events.PublicIDOrNull(e.TopicID),
		ContactID: events.PublicID(e.ContactID), Email: events.TextOrNull(e.Email),
		Source: e.Source, Via: events.TextOrNull(e.Via), AutomationID: events.PublicIDOrNull(e.AutomationID),
		IntegrationID: events.PublicIDOrNull(e.IntegrationID), ObservedAt: e.ObservedAt,
	}
}

func (e *ConsentSuperseded) WebhookShape() any {
	return consentSupersededWebhookData{
		ContactID: events.PublicID(e.ContactID), Email: events.TextOrNull(e.Email), Phone: events.TextOrNull(e.Phone),
		Channel: channels.Channel(e.Channel), Observation: e.Observation, Via: events.TextOrNull(e.Via), Provenance: events.TextOrNull(e.Provenance),
		IntegrationID: events.PublicIDOrNull(e.IntegrationID), ObservedAt: e.ObservedAt,
	}
}

func (e *OptOutsCarried) WebhookShape() any {
	sources := make([]carriedSourceWebhookData, len(e.Sources))
	for i, src := range e.Sources {
		sources[i] = carriedSourceWebhookData{Kind: src.Kind, AutomationID: events.PublicIDOrNull(src.AutomationID), TopicID: events.PublicIDOrNull(src.TopicID)}
	}
	return optOutsCarriedWebhookData{
		ContactID: events.PublicID(e.ContactID), Channel: channels.Channel(e.Channel), Email: events.TextOrNull(e.Email), Phone: events.TextOrNull(e.Phone),
		Sources: sources, Via: e.Via, ObservedAt: e.ObservedAt,
	}
}

func (e *EngagementTracking) data() engagementTrackingWebhookData {
	return engagementTrackingWebhookData{
		ContactID: events.PublicIDOrNull(e.ContactID), Channel: e.Channel, Destination: e.Destination,
		Provenance: e.Provenance, OccurredAt: e.OccurredAt,
	}
}

func (e *EngagementTrackingGranted) WebhookShape() any { return e.data() }
func (e *EngagementTrackingDenied) WebhookShape() any  { return e.data() }
