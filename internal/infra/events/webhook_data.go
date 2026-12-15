package events

import (
	"cmp"
	"strconv"
	"time"

	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/visitornamespace"
)

// The `data` of each webhook event, as the contract's <Type>WebhookData models describe it
// (typespec/external/resources/webhook-events.tsp, ADR 0222): every key is present, an absent
// value is null, and an id is a decimal string. An event's own bookkeeping (its Workspace, which
// the payload names once, its dedupe id, the action its type already says) stays off it.

// webhookShaped is a DomainEvent capability of an event a Webhook endpoint receives: the `data` of
// its payload.
type webhookShaped interface {
	webhookShape() any
}

// publicID is a row id as the API writes it.
func publicID(id int64) string { return strconv.FormatInt(id, 10) }

// publicIDOrNull is a row id as the API writes it, nil for none (0).
func publicIDOrNull(id int64) *string {
	if id == 0 {
		return nil
	}
	return new(publicID(id))
}

// textOrNull is s, nil when empty.
func textOrNull[T ~string](s T) *T {
	if s == "" {
		return nil
	}
	return &s
}

// timeOrNull is t, nil when zero.
func timeOrNull(t time.Time) *time.Time {
	if t.IsZero() {
		return nil
	}
	return &t
}

// automationStepData is the version and the Step of the Automation message an Event is about.
type automationStepData struct {
	Version int               `json:"version"`
	StepID  automationstep.ID `json:"stepId"`
}

func automationStepOrNull(s *automationstep.Sent) *automationStepData {
	if s == nil {
		return nil
	}
	return &automationStepData{Version: s.Version, StepID: s.StepID}
}

type contactCreatedData struct {
	ContactID string `json:"contactId"`
	Email     string `json:"email"`
}

func (e *ContactCreated) webhookShape() any {
	return contactCreatedData{ContactID: publicID(e.ContactID), Email: e.Email}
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

func (e *ContactErased) webhookShape() any {
	visitors := e.Visitors
	if visitors == nil {
		visitors = []visitornamespace.Visitor{}
	}
	return contactErasedData{
		SubjectID: e.SubjectID, IdentifierKind: e.IdentifierKind, RequesterKind: e.RequesterKind,
		RequesterID: publicID(e.RequesterID), ContactID: publicIDOrNull(e.ContactID), Visitors: visitors,
		EmailHash: textOrNull(e.EmailHash), PhoneHash: textOrNull(e.PhoneHash),
	}
}

type emailEngagementData struct {
	ObservedAt        *time.Time          `json:"observedAt"`
	ContactID         *string             `json:"contactId"`
	Email             string              `json:"email"`
	BroadcastID       *string             `json:"broadcastId"`
	AutomationID      *string             `json:"automationId"`
	AutomationStep    *automationStepData `json:"automationStep"`
	OutboundMessageID *string             `json:"outboundMessageId"`
	ProviderMessageID *string             `json:"providerMessageId"`
	URL               *string             `json:"url"`
	Machine           bool                `json:"machine"`
	Surface           *string             `json:"surface"`
	SendingSource     *sendingsource.Kind `json:"sendingSource"`
	SendingDomain     *string             `json:"sendingDomain"`
	Captured          bool                `json:"captured"`
	Via               *string             `json:"via"`
}

func (e *EmailEngagement) webhookShape() any {
	return emailEngagementData{
		ObservedAt: timeOrNull(e.ObservedAt), ContactID: publicIDOrNull(e.ContactID), Email: e.Email,
		BroadcastID: publicIDOrNull(e.BroadcastID), AutomationID: publicIDOrNull(e.AutomationID),
		AutomationStep: automationStepOrNull(e.AutomationStep), OutboundMessageID: publicIDOrNull(e.OutboundMessageID),
		ProviderMessageID: textOrNull(e.ProviderMessageID), URL: textOrNull(e.URL), Machine: e.Machine,
		Surface: textOrNull(e.Surface), SendingSource: textOrNull(e.SendingSource),
		SendingDomain: textOrNull(e.SendingDomain), Captured: e.Captured, Via: textOrNull(e.Via),
	}
}

type emailDeliveryData struct {
	ObservedAt        *time.Time          `json:"observedAt"`
	ContactID         *string             `json:"contactId"`
	Email             string              `json:"email"`
	StatusCode        *string             `json:"statusCode"`
	BounceKind        *string             `json:"bounceKind"`
	Provider          *string             `json:"provider"`
	Reason            *string             `json:"reason"`
	ProviderMessageID *string             `json:"providerMessageId"`
	OutboundMessageID *string             `json:"outboundMessageId"`
	BroadcastID       *string             `json:"broadcastId"`
	AutomationID      *string             `json:"automationId"`
	Surface           *string             `json:"surface"`
	SendingSource     *sendingsource.Kind `json:"sendingSource"`
	SendingDomain     *string             `json:"sendingDomain"`
	Captured          bool                `json:"captured"`
}

func (e *EmailDelivery) webhookShape() any {
	return emailDeliveryData{
		ObservedAt: timeOrNull(e.ObservedAt), ContactID: publicIDOrNull(e.ContactID), Email: e.Email,
		StatusCode: textOrNull(e.StatusCode), BounceKind: textOrNull(e.BounceKind), Provider: textOrNull(e.Provider),
		Reason: textOrNull(e.Reason), ProviderMessageID: textOrNull(e.ProviderMessageID),
		OutboundMessageID: publicIDOrNull(e.OutboundMessageID), BroadcastID: publicIDOrNull(e.BroadcastID),
		AutomationID: publicIDOrNull(e.AutomationID), Surface: textOrNull(e.Surface),
		SendingSource: textOrNull(e.SendingSource), SendingDomain: textOrNull(e.SendingDomain), Captured: e.Captured,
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

func (e *MarketingConfirmed) webhookShape() any {
	return marketingConfirmedData{
		ContactID: publicIDOrNull(e.ContactID), Email: e.Email, Provenance: e.Provenance, IP: textOrNull(e.IP),
		Wording: textOrNull(e.Wording), Source: textOrNull(e.Source), Brand: textOrNull(e.Brand),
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

func (e *SmsConfirmed) webhookShape() any {
	return smsConfirmedData{
		ContactID: publicIDOrNull(e.ContactID), Phone: e.Phone, Provenance: e.Provenance,
		Wording: textOrNull(e.Wording), Source: textOrNull(e.Source), Brand: textOrNull(e.Brand),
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

func (e *CollectedEvent) webhookShape() any {
	props := e.Properties
	if props == nil {
		props = map[string]any{}
	}
	return customerEventData{
		ContactID: publicIDOrNull(e.ContactID), VisitorID: textOrNull(e.VisitorID), VisitorNamespace: e.visitorNamespaceOrNull(), SubjectID: textOrNull(e.SubjectID),
		Email: textOrNull(e.Email), Phone: textOrNull(e.Phone), Properties: props,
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

func (e *ContactTagChange) webhookShape() any {
	return contactTagChangeData{ContactID: publicID(e.ContactID), Email: textOrNull(e.Email), Tag: e.Tag}
}

type contactFieldChangedData struct {
	ContactID string  `json:"contactId"`
	Email     *string `json:"email"`
	Key       string  `json:"key"`
	Value     any     `json:"value"`
}

func (e *ContactFieldChanged) webhookShape() any {
	return contactFieldChangedData{ContactID: publicID(e.ContactID), Email: textOrNull(e.Email), Key: e.Key, Value: e.Value}
}

type enrollmentChangeData struct {
	ContactID    string  `json:"contactId"`
	Email        *string `json:"email"`
	AutomationID string  `json:"automationId"`
}

func (e *EnrollmentChange) webhookShape() any {
	return enrollmentChangeData{ContactID: publicID(e.ContactID), Email: textOrNull(e.Email), AutomationID: publicID(e.AutomationID)}
}

type bindingChangeData struct {
	ContactID     string  `json:"contactId"`
	Email         *string `json:"email"`
	IntegrationID string  `json:"integrationId"`
}

func (e *BindingChange) webhookShape() any {
	return bindingChangeData{ContactID: publicID(e.ContactID), Email: textOrNull(e.Email), IntegrationID: publicID(e.IntegrationID)}
}

type telegramReceivedData struct {
	ContactID     string  `json:"contactId"`
	Email         *string `json:"email"`
	IntegrationID string  `json:"integrationId"`
	Text          string  `json:"text"`
}

func (e *TelegramReceived) webhookShape() any {
	return telegramReceivedData{
		ContactID: publicID(e.ContactID), Email: textOrNull(e.Email), IntegrationID: publicID(e.IntegrationID), Text: e.Text,
	}
}

type smsReceivedData struct {
	ContactID     string  `json:"contactId"`
	Email         *string `json:"email"`
	Phone         string  `json:"phone"`
	IntegrationID string  `json:"integrationId"`
	Text          string  `json:"text"`
}

func (e *SmsReceived) webhookShape() any {
	return smsReceivedData{
		ContactID: publicID(e.ContactID), Email: textOrNull(e.Email), Phone: e.Phone,
		IntegrationID: publicID(e.IntegrationID), Text: e.Text,
	}
}

// messageSentData is the data of telegram.sent and sms.sent, and with ErrorCode of sms.delivered
// and sms.undelivered.
type messageSentData struct {
	ContactID         string              `json:"contactId"`
	Email             *string             `json:"email"`
	IntegrationID     *string             `json:"integrationId"`
	Destination       string              `json:"destination"`
	BroadcastID       *string             `json:"broadcastId"`
	AutomationID      *string             `json:"automationId"`
	OutboundMessageID string              `json:"outboundMessageId"`
	Surface           *string             `json:"surface"`
	SendingSource     *sendingsource.Kind `json:"sendingSource"`
}

func (e *messageSent) data() messageSentData {
	return messageSentData{
		ContactID: publicID(e.ContactID), Email: textOrNull(e.Email), IntegrationID: publicIDOrNull(e.IntegrationID),
		Destination: e.Destination, BroadcastID: publicIDOrNull(e.BroadcastID), AutomationID: publicIDOrNull(e.AutomationID),
		OutboundMessageID: publicID(e.OutboundMessageID), Surface: textOrNull(e.Surface), SendingSource: textOrNull(e.SendingSource),
	}
}

func (e *TelegramSent) webhookShape() any { return (*messageSent)(e).data() }
func (e *SmsSent) webhookShape() any      { return (*messageSent)(e).data() }

type smsDeliveryData struct {
	messageSentData

	ErrorCode *string `json:"errorCode"`
}

func (e *SmsDelivery) webhookShape() any {
	sent := messageSent{
		ContactID: e.ContactID, Email: e.Email, IntegrationID: e.IntegrationID, Destination: e.Destination,
		BroadcastID: e.BroadcastID, AutomationID: e.AutomationID, OutboundMessageID: e.OutboundMessageID,
		Surface: e.Surface, SendingSource: e.SendingSource,
	}
	return smsDeliveryData{messageSentData: sent.data(), ErrorCode: textOrNull(e.ErrorCode)}
}

type linkClickData struct {
	ObservedAt        *time.Time          `json:"observedAt"`
	ContactID         string              `json:"contactId"`
	Destination       string              `json:"destination"`
	IntegrationID     *string             `json:"integrationId"`
	URL               string              `json:"url"`
	BroadcastID       *string             `json:"broadcastId"`
	AutomationID      *string             `json:"automationId"`
	AutomationStep    *automationStepData `json:"automationStep"`
	OutboundMessageID string              `json:"outboundMessageId"`
	Machine           bool                `json:"machine"`
}

func (e *LinkClick) data() linkClickData {
	return linkClickData{
		ObservedAt: timeOrNull(e.ObservedAt), ContactID: publicID(e.ContactID), Destination: e.Destination,
		IntegrationID: publicIDOrNull(e.IntegrationID), URL: e.URL, BroadcastID: publicIDOrNull(e.BroadcastID),
		AutomationID: publicIDOrNull(e.AutomationID), AutomationStep: automationStepOrNull(e.AutomationStep),
		OutboundMessageID: publicID(e.OutboundMessageID), Machine: e.Machine,
	}
}

func (e *SmsClicked) webhookShape() any      { return (*LinkClick)(e).data() }
func (e *TelegramClicked) webhookShape() any { return (*LinkClick)(e).data() }

type telegramUnsubscribedData struct {
	ContactID     string  `json:"contactId"`
	Email         *string `json:"email"`
	IntegrationID *string `json:"integrationId"`
	Via           string  `json:"via"`
	BroadcastID   *string `json:"broadcastId"`
	AutomationID  *string `json:"automationId"`
}

func (e *TelegramUnsubscribed) webhookShape() any {
	return telegramUnsubscribedData{
		ContactID: publicID(e.ContactID), Email: textOrNull(e.Email), IntegrationID: publicIDOrNull(e.IntegrationID),
		Via: e.Via, BroadcastID: publicIDOrNull(e.BroadcastID), AutomationID: publicIDOrNull(e.AutomationID),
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

func (e *SmsUnsubscribed) webhookShape() any {
	return smsUnsubscribedData{
		ContactID: publicID(e.ContactID), Email: textOrNull(e.Email), Phone: e.Phone, Via: e.Via,
		BroadcastID: publicIDOrNull(e.BroadcastID), AutomationID: publicIDOrNull(e.AutomationID),
	}
}

type emailResubscribedData struct {
	ContactID  string             `json:"contactId"`
	Email      string             `json:"email"`
	Source     sendingsource.Kind `json:"source"`
	Via        string             `json:"via"`
	ObservedAt time.Time          `json:"observedAt"`
}

func (e *EmailResubscribed) webhookShape() any {
	return emailResubscribedData{
		ContactID: publicID(e.ContactID), Email: e.Email, Source: e.Source, Via: e.Via, ObservedAt: e.ObservedAt,
	}
}

type telegramResubscribedData struct {
	ContactID     string    `json:"contactId"`
	Email         *string   `json:"email"`
	IntegrationID *string   `json:"integrationId"`
	ObservedAt    time.Time `json:"observedAt"`
}

func (e *TelegramResubscribed) webhookShape() any {
	return telegramResubscribedData{
		ContactID: publicID(e.ContactID), Email: textOrNull(e.Email),
		IntegrationID: publicIDOrNull(e.IntegrationID), ObservedAt: e.ObservedAt,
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

func (e *ConsentSuperseded) webhookShape() any {
	return consentSupersededData{
		ContactID: publicID(e.ContactID), Email: textOrNull(e.Email), Phone: textOrNull(e.Phone),
		Channel: e.Channel, Observation: e.Observation, Via: textOrNull(e.Via), Provenance: textOrNull(e.Provenance),
		IntegrationID: publicIDOrNull(e.IntegrationID), ObservedAt: e.ObservedAt,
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
}

func (e *OptOutsCarried) webhookShape() any {
	sources := make([]carriedSourceData, len(e.Sources))
	for i, src := range e.Sources {
		sources[i] = carriedSourceData{Kind: src.Kind, AutomationID: publicIDOrNull(src.AutomationID)}
	}
	return optOutsCarriedData{
		ContactID: publicID(e.ContactID), Channel: e.Channel, Email: textOrNull(e.Email), Phone: textOrNull(e.Phone),
		Sources: sources, Via: e.Via, ObservedAt: e.ObservedAt,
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
		ContactID: publicIDOrNull(e.ContactID), Channel: e.Channel, Destination: e.Destination,
		Provenance: e.Provenance, OccurredAt: e.OccurredAt,
	}
}

func (e *EngagementTrackingGranted) webhookShape() any { return e.data() }
func (e *EngagementTrackingDenied) webhookShape() any  { return e.data() }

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

func (e *AttentionChange) webhookShape() any {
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

// webhookShape is the entry an endpoint receives, as the API's Audit log shows it: a staff actor
// (a Staff member or a Service credential) masked as the customer-facing label, without the staff
// id or credential, as on every surface that leaves the platform (ADR 0022). The stored entry keeps
// the real identity.
func (e *AuditEntry) webhookShape() any {
	actor := auditActorData{Kind: e.Actor.Kind, ID: textOrNull(e.Actor.ID), Name: textOrNull(e.Actor.Name)}
	var credential *auditCredentialData
	if IsStaff(e.Actor.Kind) {
		actor = auditActorData{Kind: ActorStaff, Name: new(StaffLabel)}
	} else if c := e.Actor.Credential; c.Kind != "" {
		credential = &auditCredentialData{
			Kind: string(c.Kind), TokenID: textOrNull(c.TokenID), TokenName: textOrNull(c.TokenName),
			ClientName: textOrNull(c.ClientName), ClientHost: textOrNull(c.ClientHost),
		}
	}
	return auditEntryData{
		Actor: actor, Credential: credential, Action: e.Action,
		Target:    auditTargetData{Type: e.TargetType, ID: textOrNull(e.TargetID), Name: textOrNull(e.TargetName)},
		Diff:      e.Diff,
		RequestID: textOrNull(e.RequestID), IP: textOrNull(e.IP), UserAgent: textOrNull(e.UserAgent),
	}
}
