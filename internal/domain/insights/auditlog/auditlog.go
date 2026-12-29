// Package auditlog serves the Audit log (GLOSSARY "Audit entry", ADR 0022) to every surface that
// reads it: a page of a Workspace's entries, the choices of its filter, its export and its
// retention window, each refused as unlicensed on an Instance whose License lacks the feature
// (Log), and the customer-facing view of an entry, so the surfaces map one
// result and cannot diverge on masking (ADR 0111). The Staff console's view, which names a Service
// credential, is the Edition's.
package auditlog

import (
	"encoding/json"
	"reflect"
	"time"

	"github.com/go-faster/jx"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/identity/organizationaudit"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
)

// View is an Audit entry as a customer sees it. A Staff member appears only as
// events.StaffLabel, with no id.
type View struct {
	ID         int64
	OccurredAt time.Time
	ActorKind  string
	ActorID    *string
	ActorName  *string
	// Credential is what the actor acted with (ADR 0132); nil for the system, a staff identity and
	// work the server does for a User.
	Credential *Credential
	Action     auditaction.Action
	TargetType string
	TargetID   *string
	TargetName *string
	Diff       map[string]jx.Raw
	RequestID  *string
	IP         *string
	UserAgent  *string
}

// Credential is the credential an entry's actor acted with: a session, a Personal token, an
// Agent connection (with its client's self-declared name and, when its client id is a URL, host) or the
// Workspace's API token.
type Credential struct {
	Kind       string
	TokenID    *string
	TokenName  *string
	ClientName *string
	ClientHost *string
}

// credentialOf is the credential an entry stores, nil when it stores none.
func credentialOf(e *ent.AuditEntry) *Credential {
	if e.CredentialKind == nil {
		return nil
	}
	return &Credential{
		Kind:       string(*e.CredentialKind),
		TokenID:    e.CredentialTokenID,
		TokenName:  e.CredentialTokenName,
		ClientName: e.CredentialClientName,
		ClientHost: e.CredentialClientHost,
	}
}

// ViewOf builds the customer-facing view of a stored entry: every platform staff identity, a
// Service credential among them, as events.StaffLabel with no id, address or user agent.
func ViewOf(e *ent.AuditEntry) View {
	v := View{
		ID:         e.ID,
		OccurredAt: e.OccurredAt,
		ActorKind:  string(e.ActorKind),
		ActorID:    e.ActorID,
		ActorName:  e.ActorName,
		Credential: credentialOf(e),
		Action:     e.Action,
		TargetType: e.TargetType,
		TargetID:   e.TargetID,
		TargetName: e.TargetName,
		RequestID:  e.RequestID,
		IP:         e.IP,
		UserAgent:  e.UserAgent,
	}
	if events.IsStaff(string(e.ActorKind)) {
		label := events.StaffLabel
		v.ActorKind, v.ActorID, v.ActorName, v.Credential = events.ActorStaff, nil, &label, nil
		v.IP, v.UserAgent = nil, nil
	}
	v.Diff = rawDiff(lo.OmitBy(e.Diff, func(_ string, value any) bool { return unchanged(value) }))
	return v
}

// unchanged reports a diff entry recorded only to classify the entry (schema.Audited
// Always): its before and after are equal, so a reader is not shown it as a change.
func unchanged(v any) bool {
	change, ok := v.(map[string]any)
	if !ok {
		return false
	}
	from, hasFrom := change[events.DiffFrom]
	to, hasTo := change[events.DiffTo]
	return hasFrom && hasTo && reflect.DeepEqual(from, to)
}

// OrganizationView is an entry of the Organization audit log as a customer sees it, with no target,
// credential or request, which that log does not hold. Its actions are that log's own
// (organizationaudit.Actions), not those of a Workspace's.
type OrganizationView struct {
	ID         int64
	OccurredAt time.Time
	Actor      Actor
	Action     string
	Diff       map[string]jx.Raw
}

// OrganizationViewOf builds the view of a stored entry of the Organization audit log, its actor
// masked as ViewOf masks one. A field recorded unchanged stays, since it says which object the
// entry is about.
func OrganizationViewOf(e *ent.OrganizationAuditEntry) OrganizationView {
	v := OrganizationView{
		ID:         e.ID,
		OccurredAt: e.CreatedAt,
		Actor:      Actor{Kind: string(e.ActorKind), ID: e.ActorID, Name: e.ActorName},
		Action:     e.Action,
		Diff:       rawDiff(organizationaudit.Changes(e)),
	}
	if events.IsStaff(v.Actor.Kind) {
		v.Actor = StaffActor()
	}
	return v
}

// rawDiff is the Diff of a view, nil when there is none.
func rawDiff(diff map[string]any) map[string]jx.Raw {
	if len(diff) == 0 {
		return nil
	}
	raw := make(map[string]jx.Raw, len(diff))
	for field, value := range diff {
		if encoded, err := json.Marshal(value); err == nil {
			raw[field] = jx.Raw(encoded)
		}
	}
	return raw
}

// Actor is an actor of the Audit log as a customer sees it: a Staff member appears only as
// events.StaffLabel, with no id.
type Actor struct {
	Kind string
	ID   *string
	Name *string
}

// Facets are the values that occur in a Workspace's Audit log, offered as the choices of its
// filter: every actor, with its latest name snapshot, every action and every target type.
type Facets struct {
	Actors      []Actor
	Actions     []auditaction.Action
	TargetTypes []string
}

// OrganizationFacets are the choices of the filter of an Organization audit log: its actors and
// actions.
type OrganizationFacets struct {
	Actors  []Actor
	Actions []string
}

// StaffActor is the one id-less actor that stands for every platform staff identity.
func StaffActor() Actor {
	label := events.StaffLabel
	return Actor{Kind: events.ActorStaff, Name: &label}
}
