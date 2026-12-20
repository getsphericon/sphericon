package contactevents

import (
	"time"

	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/provenance"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
	"github.com/getsphericon/sphericon/internal/vocabulary/visitornamespace"
)

// The `data` of each webhook event of the contacts context, as the contract's <Type>WebhookData
// models describe it (the bus's WebhookShaped).

type contactCreatedData struct {
	ContactID string `json:"contactId"`
	Email     string `json:"email"`
	Source    string `json:"source,omitempty"`
}

func (e *ContactCreated) WebhookShape() any {
	return contactCreatedData{ContactID: events.PublicID(e.ContactID), Email: e.Email, Source: e.Source}
}

type contactErasedData struct {
	SubjectID      string                     `json:"subjectId"`
	IdentifierKind IdentifierKind             `json:"identifierKind"`
	RequesterKind  RequesterKind              `json:"requesterKind"`
	RequesterID    string                     `json:"requesterId"`
	ContactID      *string                    `json:"contactId"`
	Visitors       []visitornamespace.Visitor `json:"visitors"`
	EmailHash      *string                    `json:"emailHash"`
	PhoneHash      *string                    `json:"phoneHash"`
}

func (e *ContactErased) WebhookShape() any {
	visitors := e.Visitors
	if visitors == nil {
		visitors = []visitornamespace.Visitor{}
	}
	return contactErasedData{
		SubjectID: e.SubjectID, IdentifierKind: e.IdentifierKind, RequesterKind: e.RequesterKind,
		RequesterID: events.PublicID(e.RequesterID), ContactID: events.PublicIDOrNull(e.ContactID), Visitors: visitors,
		EmailHash: events.TextOrNull(e.EmailHash), PhoneHash: events.TextOrNull(e.PhoneHash),
	}
}

type emailConfirmedData struct {
	ContactID  *string                 `json:"contactId"`
	Email      string                  `json:"email"`
	Provenance provenance.Confirmation `json:"provenance"`
	IP         *string                 `json:"ip"`
	Wording    *string                 `json:"wording"`
	Source     *string                 `json:"source"`
	Brand      *string                 `json:"brand"`
}

func (e *EmailConfirmed) WebhookShape() any {
	return emailConfirmedData{
		ContactID: events.PublicIDOrNull(e.ContactID), Email: e.Email, Provenance: e.Provenance, IP: events.TextOrNull(e.IP),
		Wording: events.TextOrNull(e.Wording), Source: events.TextOrNull(e.Source), Brand: events.TextOrNull(e.Brand),
	}
}

type smsConfirmedData struct {
	LiftedRefusal *bool                   `json:"liftedRefusal"`
	ContactID     *string                 `json:"contactId"`
	Phone         string                  `json:"phone"`
	Provenance    provenance.Confirmation `json:"provenance"`
	Wording       *string                 `json:"wording"`
	Source        *string                 `json:"source"`
	Brand         *string                 `json:"brand"`
}

func (e *SmsConfirmed) WebhookShape() any {
	return smsConfirmedData{
		ContactID: events.PublicIDOrNull(e.ContactID), Phone: e.Phone, Provenance: e.Provenance, LiftedRefusal: e.LiftedRefusal,
		Wording: events.TextOrNull(e.Wording), Source: events.TextOrNull(e.Source), Brand: events.TextOrNull(e.Brand),
	}
}

type contactTagChangeData struct {
	ContactID string  `json:"contactId"`
	Email     *string `json:"email"`
	Tag       string  `json:"tag"`
}

func (e *ContactTagChange) WebhookShape() any {
	return contactTagChangeData{ContactID: events.PublicID(e.ContactID), Email: events.TextOrNull(e.Email), Tag: e.Tag}
}

func (e *ContactFieldChanged) WebhookShape() any {
	data := e.fieldProperties()
	data["contactId"] = events.PublicID(e.ContactID)
	data["email"] = events.TextOrNull(e.Email)
	return data
}

type bindingChangeData struct {
	ContactID     string  `json:"contactId"`
	Email         *string `json:"email"`
	IntegrationID string  `json:"integrationId"`
}

func (e *BindingChange) WebhookShape() any {
	return bindingChangeData{ContactID: events.PublicID(e.ContactID), Email: events.TextOrNull(e.Email), IntegrationID: events.PublicID(e.IntegrationID)}
}

type telegramUnboundData struct {
	ContactID     string                         `json:"contactId"`
	Email         *string                        `json:"email"`
	IntegrationID string                         `json:"integrationId"`
	Via           systemevent.TelegramUnboundVia `json:"via"`
	Machine       bool                           `json:"machine"`
}

func (e *TelegramUnbound) WebhookShape() any {
	return telegramUnboundData{
		ContactID: events.PublicID(e.ContactID), Email: events.TextOrNull(e.Email), IntegrationID: events.PublicID(e.IntegrationID),
		Via: e.Via, Machine: e.machine(),
	}
}

type telegramReceivedData struct {
	ContactID     string  `json:"contactId"`
	Email         *string `json:"email"`
	IntegrationID string  `json:"integrationId"`
	Text          string  `json:"text"`
}

func (e *TelegramReceived) WebhookShape() any {
	return telegramReceivedData{
		ContactID: events.PublicID(e.ContactID), Email: events.TextOrNull(e.Email), IntegrationID: events.PublicID(e.IntegrationID), Text: e.Text,
	}
}

type telegramOptOutScope struct {
	Kind         sendingsource.Kind `json:"kind"`
	AutomationID *string            `json:"automationId"`
	TopicID      *string            `json:"topicId"`
}

type telegramUnsubscribedData struct {
	Scope         telegramOptOutScope `json:"scope"`
	ContactID     string              `json:"contactId"`
	Email         *string             `json:"email"`
	IntegrationID *string             `json:"integrationId"`
	Via           string              `json:"via"`
	BroadcastID   *string             `json:"broadcastId"`
	AutomationID  *string             `json:"automationId"`
}

func (e *TelegramUnsubscribed) WebhookShape() any {
	source := events.TelegramOptOutScope(e.Scope)
	automation, _ := source.AutomationID()
	topic, _ := source.TopicID()
	return telegramUnsubscribedData{
		Scope:     telegramOptOutScope{Kind: source.Kind(), AutomationID: events.PublicIDOrNull(automation), TopicID: events.PublicIDOrNull(topic)},
		ContactID: events.PublicID(e.ContactID), Email: events.TextOrNull(e.Email), IntegrationID: events.PublicIDOrNull(e.IntegrationID),
		Via: e.Via, BroadcastID: events.PublicIDOrNull(e.BroadcastID), AutomationID: events.PublicIDOrNull(e.AutomationID),
	}
}

type smsUnsubscribedData struct {
	ContactID    string  `json:"contactId"`
	Email        *string `json:"email"`
	Phone        string  `json:"phone"`
	Via          string  `json:"via"`
	BroadcastID  *string `json:"broadcastId"`
	AutomationID *string `json:"automationId"`
}

func (e *SmsUnsubscribed) WebhookShape() any {
	return smsUnsubscribedData{
		ContactID: events.PublicID(e.ContactID), Email: events.TextOrNull(e.Email), Phone: e.Phone, Via: e.Via,
		BroadcastID: events.PublicIDOrNull(e.BroadcastID), AutomationID: events.PublicIDOrNull(e.AutomationID),
	}
}

type emailResubscribedData struct {
	ContactID    string             `json:"contactId"`
	Email        string             `json:"email"`
	Source       sendingsource.Kind `json:"source"`
	AutomationID *string            `json:"automationId"`
	TopicID      *string            `json:"topicId"`
	Via          string             `json:"via"`
	ObservedAt   time.Time          `json:"observedAt"`
}

func (e *EmailResubscribed) WebhookShape() any {
	return emailResubscribedData{
		ContactID: events.PublicID(e.ContactID), Email: e.Email, Source: e.Source, AutomationID: events.PublicIDOrNull(e.AutomationID), TopicID: events.PublicIDOrNull(e.TopicID),
		Via: e.Via, ObservedAt: e.ObservedAt,
	}
}

type telegramResubscribedData struct {
	TopicID       *string            `json:"topicId"`
	Source        sendingsource.Kind `json:"source"`
	Via           *string            `json:"via,omitempty"`
	AutomationID  *string            `json:"automationId"`
	ContactID     string             `json:"contactId"`
	Email         *string            `json:"email"`
	IntegrationID *string            `json:"integrationId"`
	ObservedAt    time.Time          `json:"observedAt"`
}

func (e *TelegramResubscribed) WebhookShape() any {
	return telegramResubscribedData{
		TopicID:   events.PublicIDOrNull(e.TopicID),
		ContactID: events.PublicID(e.ContactID), Email: events.TextOrNull(e.Email),
		Source: e.Source, Via: events.TextOrNull(e.Via), AutomationID: events.PublicIDOrNull(e.AutomationID),
		IntegrationID: events.PublicIDOrNull(e.IntegrationID), ObservedAt: e.ObservedAt,
	}
}

type consentSupersededData struct {
	ContactID     string    `json:"contactId"`
	Email         *string   `json:"email"`
	Phone         *string   `json:"phone"`
	Channel       string    `json:"channel"`
	Observation   string    `json:"observation"`
	Via           *string   `json:"via"`
	Provenance    *string   `json:"provenance"`
	IntegrationID *string   `json:"integrationId"`
	ObservedAt    time.Time `json:"observedAt"`
}

func (e *ConsentSuperseded) WebhookShape() any {
	return consentSupersededData{
		ContactID: events.PublicID(e.ContactID), Email: events.TextOrNull(e.Email), Phone: events.TextOrNull(e.Phone),
		Channel: e.Channel, Observation: e.Observation, Via: events.TextOrNull(e.Via), Provenance: events.TextOrNull(e.Provenance),
		IntegrationID: events.PublicIDOrNull(e.IntegrationID), ObservedAt: e.ObservedAt,
	}
}

type optOutsCarriedData struct {
	ContactID  string              `json:"contactId"`
	Channel    string              `json:"channel"`
	Email      *string             `json:"email"`
	Phone      *string             `json:"phone"`
	Sources    []carriedSourceData `json:"sources"`
	Via        string              `json:"via"`
	ObservedAt time.Time           `json:"observedAt"`
}

type carriedSourceData struct {
	Kind         sendingsource.Kind `json:"kind"`
	AutomationID *string            `json:"automationId"`
	TopicID      *string            `json:"topicId"`
}

func (e *OptOutsCarried) WebhookShape() any {
	sources := make([]carriedSourceData, len(e.Sources))
	for i, src := range e.Sources {
		sources[i] = carriedSourceData{Kind: src.Kind, AutomationID: events.PublicIDOrNull(src.AutomationID), TopicID: events.PublicIDOrNull(src.TopicID)}
	}
	return optOutsCarriedData{
		ContactID: events.PublicID(e.ContactID), Channel: e.Channel, Email: events.TextOrNull(e.Email), Phone: events.TextOrNull(e.Phone),
		Sources: sources, Via: e.Via, ObservedAt: e.ObservedAt,
	}
}

type engagementTrackingData struct {
	ContactID   *string             `json:"contactId"`
	Channel     channels.Channel    `json:"channel"`
	Destination string              `json:"destination"`
	Provenance  provenance.Tracking `json:"provenance"`
	OccurredAt  time.Time           `json:"occurredAt"`
}

func (e *EngagementTracking) data() engagementTrackingData {
	return engagementTrackingData{
		ContactID: events.PublicIDOrNull(e.ContactID), Channel: e.Channel, Destination: e.Destination,
		Provenance: e.Provenance, OccurredAt: e.OccurredAt,
	}
}

func (e *EngagementTrackingGranted) WebhookShape() any { return e.data() }
func (e *EngagementTrackingDenied) WebhookShape() any  { return e.data() }
