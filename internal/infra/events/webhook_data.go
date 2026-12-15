package events

import (
	"cmp"
	"strconv"
	"time"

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
