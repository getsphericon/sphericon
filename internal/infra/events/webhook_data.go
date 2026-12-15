package events

import (
	"cmp"
	"strconv"
	"time"

	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/visitornamespace"
)

// The `data` of each webhook event, as the contract's <Type>WebhookData models describe it
// (typespec/external/resources/webhook-events.tsp, ADR 0222): every key is present, an absent
// value is null, and an id is a decimal string. An event's own bookkeeping (its Workspace, which
// the payload names once, its dedupe id, the action its type already says) stays off it.

// WebhookShaped is a DomainEvent capability of an event a Webhook endpoint receives: the `data` of
// its payload.
type WebhookShaped interface {
	WebhookShape() any
}

// PublicID is a row id as the API writes it.
func PublicID(id int64) string { return strconv.FormatInt(id, 10) }

// PublicIDOrNull is a row id as the API writes it, nil for none (0).
func PublicIDOrNull(id int64) *string {
	if id == 0 {
		return nil
	}
	return new(PublicID(id))
}

// TextOrNull is s, nil when empty.
func TextOrNull[T ~string](s T) *T {
	if s == "" {
		return nil
	}
	return &s
}

// TimeOrNull is t, nil when zero.
func TimeOrNull(t time.Time) *time.Time {
	if t.IsZero() {
		return nil
	}
	return &t
}

type contactCreatedData struct {
	ContactID string `json:"contactId"`
	Email     string `json:"email"`
}

func (e *ContactCreated) WebhookShape() any {
	return contactCreatedData{ContactID: PublicID(e.ContactID), Email: e.Email}
}

type contactErasedData struct {
	SubjectID      string                     `json:"subjectId"`
	IdentifierKind string                     `json:"identifierKind"`
	RequesterKind  string                     `json:"requesterKind"`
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
		RequesterID: PublicID(e.RequesterID), ContactID: PublicIDOrNull(e.ContactID), Visitors: visitors,
		EmailHash: TextOrNull(e.EmailHash), PhoneHash: TextOrNull(e.PhoneHash),
	}
}

type marketingConfirmedData struct {
	ContactID  *string `json:"contactId"`
	Email      string  `json:"email"`
	Provenance string  `json:"provenance"`
	IP         *string `json:"ip"`
	Wording    *string `json:"wording"`
	Source     *string `json:"source"`
	Brand      *string `json:"brand"`
}

func (e *MarketingConfirmed) WebhookShape() any {
	return marketingConfirmedData{
		ContactID: PublicIDOrNull(e.ContactID), Email: e.Email, Provenance: e.Provenance, IP: TextOrNull(e.IP),
		Wording: TextOrNull(e.Wording), Source: TextOrNull(e.Source), Brand: TextOrNull(e.Brand),
	}
}

type smsConfirmedData struct {
	ContactID  *string `json:"contactId"`
	Phone      string  `json:"phone"`
	Provenance string  `json:"provenance"`
	Wording    *string `json:"wording"`
	Source     *string `json:"source"`
	Brand      *string `json:"brand"`
}

func (e *SmsConfirmed) WebhookShape() any {
	return smsConfirmedData{
		ContactID: PublicIDOrNull(e.ContactID), Phone: e.Phone, Provenance: e.Provenance,
		Wording: TextOrNull(e.Wording), Source: TextOrNull(e.Source), Brand: TextOrNull(e.Brand),
	}
}

type customerEventData struct {
	ContactID *string `json:"contactId"`
	VisitorID *string `json:"visitorId"`
	// VisitorNamespace is whose id VisitorID is; null when the Event has no visitor.
	VisitorNamespace *visitornamespace.Namespace `json:"visitorNamespace"`
	SubjectID        *string                     `json:"subjectId"`
	Email            *string                     `json:"email"`
	Phone            *string                     `json:"phone"`
	Properties       map[string]any              `json:"properties"`
}

func (e *CollectedEvent) WebhookShape() any {
	props := e.Properties
	if props == nil {
		props = map[string]any{}
	}
	return customerEventData{
		ContactID: PublicIDOrNull(e.ContactID), VisitorID: TextOrNull(e.VisitorID), VisitorNamespace: e.visitorNamespaceOrNull(), SubjectID: TextOrNull(e.SubjectID),
		Email: TextOrNull(e.Email), Phone: TextOrNull(e.Phone), Properties: props,
	}
}

// visitorNamespaceOrNull is the namespace of the Event's visitor id: the tracker's unless an Event
// source's, and null when the Event has no visitor.
func (e *CollectedEvent) visitorNamespaceOrNull() *visitornamespace.Namespace {
	if e.VisitorID == "" {
		return nil
	}
	return new(cmp.Or(e.VisitorNamespace, visitornamespace.Tracker))
}

type contactTagChangeData struct {
	ContactID string  `json:"contactId"`
	Email     *string `json:"email"`
	Tag       string  `json:"tag"`
}

func (e *ContactTagChange) WebhookShape() any {
	return contactTagChangeData{ContactID: PublicID(e.ContactID), Email: TextOrNull(e.Email), Tag: e.Tag}
}

type contactFieldChangedData struct {
	ContactID string  `json:"contactId"`
	Email     *string `json:"email"`
	Key       string  `json:"key"`
	Value     any     `json:"value"`
}

func (e *ContactFieldChanged) WebhookShape() any {
	return contactFieldChangedData{ContactID: PublicID(e.ContactID), Email: TextOrNull(e.Email), Key: e.Key, Value: e.Value}
}

type enrollmentChangeData struct {
	ContactID    string  `json:"contactId"`
	Email        *string `json:"email"`
	AutomationID string  `json:"automationId"`
}

func (e *EnrollmentChange) WebhookShape() any {
	return enrollmentChangeData{ContactID: PublicID(e.ContactID), Email: TextOrNull(e.Email), AutomationID: PublicID(e.AutomationID)}
}

type bindingChangeData struct {
	ContactID     string  `json:"contactId"`
	Email         *string `json:"email"`
	IntegrationID string  `json:"integrationId"`
}

func (e *BindingChange) WebhookShape() any {
	return bindingChangeData{ContactID: PublicID(e.ContactID), Email: TextOrNull(e.Email), IntegrationID: PublicID(e.IntegrationID)}
}

type telegramReceivedData struct {
	ContactID     string  `json:"contactId"`
	Email         *string `json:"email"`
	IntegrationID string  `json:"integrationId"`
	Text          string  `json:"text"`
}

func (e *TelegramReceived) WebhookShape() any {
	return telegramReceivedData{
		ContactID: PublicID(e.ContactID), Email: TextOrNull(e.Email), IntegrationID: PublicID(e.IntegrationID), Text: e.Text,
	}
}

type telegramUnsubscribedData struct {
	ContactID     string  `json:"contactId"`
	Email         *string `json:"email"`
	IntegrationID *string `json:"integrationId"`
	Via           string  `json:"via"`
	BroadcastID   *string `json:"broadcastId"`
	AutomationID  *string `json:"automationId"`
}

func (e *TelegramUnsubscribed) WebhookShape() any {
	return telegramUnsubscribedData{
		ContactID: PublicID(e.ContactID), Email: TextOrNull(e.Email), IntegrationID: PublicIDOrNull(e.IntegrationID),
		Via: e.Via, BroadcastID: PublicIDOrNull(e.BroadcastID), AutomationID: PublicIDOrNull(e.AutomationID),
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
		ContactID: PublicID(e.ContactID), Email: TextOrNull(e.Email), Phone: e.Phone, Via: e.Via,
		BroadcastID: PublicIDOrNull(e.BroadcastID), AutomationID: PublicIDOrNull(e.AutomationID),
	}
}

type emailResubscribedData struct {
	ContactID  string             `json:"contactId"`
	Email      string             `json:"email"`
	Source     sendingsource.Kind `json:"source"`
	Via        string             `json:"via"`
	ObservedAt time.Time          `json:"observedAt"`
}

func (e *EmailResubscribed) WebhookShape() any {
	return emailResubscribedData{
		ContactID: PublicID(e.ContactID), Email: e.Email, Source: e.Source, Via: e.Via, ObservedAt: e.ObservedAt,
	}
}

type telegramResubscribedData struct {
	ContactID     string    `json:"contactId"`
	Email         *string   `json:"email"`
	IntegrationID *string   `json:"integrationId"`
	ObservedAt    time.Time `json:"observedAt"`
}

func (e *TelegramResubscribed) WebhookShape() any {
	return telegramResubscribedData{
		ContactID: PublicID(e.ContactID), Email: TextOrNull(e.Email),
		IntegrationID: PublicIDOrNull(e.IntegrationID), ObservedAt: e.ObservedAt,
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
		ContactID: PublicID(e.ContactID), Email: TextOrNull(e.Email), Phone: TextOrNull(e.Phone),
		Channel: e.Channel, Observation: e.Observation, Via: TextOrNull(e.Via), Provenance: TextOrNull(e.Provenance),
		IntegrationID: PublicIDOrNull(e.IntegrationID), ObservedAt: e.ObservedAt,
	}
}

type engagementTrackingData struct {
	ContactID   *string          `json:"contactId"`
	Channel     channels.Channel `json:"channel"`
	Destination string           `json:"destination"`
	Provenance  string           `json:"provenance"`
	OccurredAt  time.Time        `json:"occurredAt"`
}

func (e *EngagementTracking) data() engagementTrackingData {
	return engagementTrackingData{
		ContactID: PublicIDOrNull(e.ContactID), Channel: e.Channel, Destination: e.Destination,
		Provenance: e.Provenance, OccurredAt: e.OccurredAt,
	}
}

func (e *EngagementTrackingGranted) WebhookShape() any { return e.data() }
func (e *EngagementTrackingDenied) WebhookShape() any  { return e.data() }

type attentionObjectData struct {
	Type AttentionObjectType `json:"type"`
	ID   string              `json:"id"`
}

type attentionData struct {
	Kind       AttentionKind       `json:"kind"`
	Object     attentionObjectData `json:"object"`
	StartedAt  time.Time           `json:"startedAt"`
	ResolvedAt *time.Time          `json:"resolvedAt"`
}

func (e *AttentionChange) WebhookShape() any {
	return attentionData{
		Kind: e.Kind, Object: attentionObjectData{Type: e.ObjectType, ID: e.ObjectID},
		StartedAt: e.StartedAt, ResolvedAt: e.ResolvedAt,
	}
}

type auditActorData struct {
	Kind string  `json:"kind"`
	ID   *string `json:"id"`
	Name *string `json:"name"`
}

type auditCredentialData struct {
	Kind       string  `json:"kind"`
	TokenID    *string `json:"tokenId"`
	TokenName  *string `json:"tokenName"`
	ClientName *string `json:"clientName"`
	ClientHost *string `json:"clientHost"`
}

type auditTargetData struct {
	Type string  `json:"type"`
	ID   *string `json:"id"`
	Name *string `json:"name"`
}

type auditEntryData struct {
	Actor      auditActorData       `json:"actor"`
	Credential *auditCredentialData `json:"credential"`
	Action     string               `json:"action"`
	Target     auditTargetData      `json:"target"`
	Diff       map[string]any       `json:"diff"`
	RequestID  *string              `json:"requestId"`
	IP         *string              `json:"ip"`
	UserAgent  *string              `json:"userAgent"`
}

// WebhookShape is the entry an endpoint receives, as the API's Audit log shows it: a staff actor
// (a Staff member or a Service credential) masked as the customer-facing label, without the staff
// id or credential, as on every surface that leaves the platform (ADR 0022). The stored entry keeps
// the real identity.
func (e *AuditEntry) WebhookShape() any {
	actor := auditActorData{Kind: e.Actor.Kind, ID: TextOrNull(e.Actor.ID), Name: TextOrNull(e.Actor.Name)}
	var credential *auditCredentialData
	if IsStaff(e.Actor.Kind) {
		actor = auditActorData{Kind: ActorStaff, Name: new(StaffLabel)}
	} else if c := e.Actor.Credential; c.Kind != "" {
		credential = &auditCredentialData{
			Kind: string(c.Kind), TokenID: TextOrNull(c.TokenID), TokenName: TextOrNull(c.TokenName),
			ClientName: TextOrNull(c.ClientName), ClientHost: TextOrNull(c.ClientHost),
		}
	}
	return auditEntryData{
		Actor: actor, Credential: credential, Action: e.Action,
		Target:    auditTargetData{Type: e.TargetType, ID: TextOrNull(e.TargetID), Name: TextOrNull(e.TargetName)},
		Diff:      e.Diff,
		RequestID: TextOrNull(e.RequestID), IP: TextOrNull(e.IP), UserAgent: TextOrNull(e.UserAgent),
	}
}
