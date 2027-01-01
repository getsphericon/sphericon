// Package organizationaudit owns the Organization audit log (ADR 0411): the record of the changes of
// an Organization itself, who made each and what changed. It is the Organization's counterpart of a
// Workspace's Audit log, and it is core: written on every Instance, whatever the License key. What
// happens in a Workspace is recorded in that Workspace's Audit log, not here.
//
// A change is recorded with Record, on the transaction client of the change itself, so the change and
// its entry commit together or not at all. An Entry is made only by this package's constructors, one
// per action, so every action of the log and the values it carries are named here.
package organizationaudit

import (
	"context"
	"fmt"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/organization"
	"github.com/getsphericon/sphericon/ent/organizationtoken"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditactor"
)

// The actions of the log.
const (
	// ActionRename records an Organization Owner renaming the Organization.
	ActionRename = "organization.rename"
	// ActionOwnerAppoint records a person appointed an Organization Owner.
	ActionOwnerAppoint = "organization.owner_appoint"
	// ActionOwnerRemove records an Organization Owner who stopped being one: the role was taken
	// from them, they gave it up, or they deleted themself.
	ActionOwnerRemove = "organization.owner_remove"
	// ActionHandOver records the Organization handed over: one person got the role and the one who
	// handed it over lost it.
	ActionHandOver = "organization.hand_over"
	// ActionDelete records an Organization Owner deleting the Organization.
	ActionDelete = "organization.delete"
	// ActionBillingMemberInvite records an Invitation to be a Billing member made or renewed.
	ActionBillingMemberInvite = "organization.billing_member_invite"
	// ActionBillingMemberInviteRevoke records such an Invitation ended before it was accepted.
	ActionBillingMemberInviteRevoke = "organization.billing_member_invite_revoke"
	// ActionBillingMemberAdd records a person given the Billing member role.
	ActionBillingMemberAdd = "organization.billing_member_add"
	// ActionBillingMemberRemove records a person who stopped being a Billing member.
	ActionBillingMemberRemove = "organization.billing_member_remove"
)

// ActionExport records an Organization Owner downloading the log itself.
const ActionExport = "organization_audit.export"

// Actions lists every action of the log, so a contract that shows it can be held to them.
var Actions = []string{
	ActionRename,
	ActionOwnerAppoint,
	ActionOwnerRemove,
	ActionHandOver,
	ActionDelete,
	ActionBillingMemberInvite,
	ActionBillingMemberInviteRevoke,
	ActionBillingMemberAdd,
	ActionBillingMemberRemove,
	ActionTokenCreate,
	ActionTokenRevoke,
	ActionAgentConnect,
	ActionAgentDisconnect,
	ActionExport,
}

// The Diff fields of the role and Invitation entries.
const (
	ownerField         = "owner"
	billingMemberField = "billingMember"
	invitationField    = "invitationId"
)

// filterField is the Diff field of the filters an export is narrowed by.
const filterField = "filter"

// deletedField is the Diff field of whether the Organization is deleted.
const deletedField = "deleted"

// Person is a User as an entry names them: the id, and the name they had, which stays readable
// after the User is deleted.
type Person struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// ActionTokenCreate and ActionTokenRevoke record an Organization Owner making and revoking an
// Organization token (ADR 0412).
const (
	ActionTokenCreate = "organization_token.create"
	ActionTokenRevoke = "organization_token.revoke"
)

// ActionAgentConnect and ActionAgentDisconnect record an agent connected to the Organization and
// such a connection ended: by an Organization Owner, or by the loss of its User's role (ADR 0412).
const (
	ActionAgentConnect    = "organization_agent_connection.create"
	ActionAgentDisconnect = "organization_agent_connection.revoke"
)

// Entry is what one change records: its action and, under each changed field, the old and the new
// value (events.Change).
type Entry struct {
	action string
	diff   map[string]any
}

// Rename is the Organization renamed from one name to another.
func Rename(from, to string) Entry {
	return Entry{action: ActionRename, diff: map[string]any{organization.FieldName: events.Change(from, to)}}
}

// BillingMemberInvite is the Invitation id to be a Billing member made or renewed. It names no
// address, which would outlive a User who deletes themself (ADR 0050).
func BillingMemberInvite(id int64) Entry {
	return Entry{action: ActionBillingMemberInvite, diff: map[string]any{invitationField: events.Became(id)}}
}

// BillingMemberInviteRevoke is that Invitation ended.
func BillingMemberInviteRevoke(id int64) Entry {
	return Entry{action: ActionBillingMemberInviteRevoke, diff: map[string]any{invitationField: map[string]any{events.DiffFrom: id}}}
}

// BillingMemberAdd is who was made a Billing member.
func BillingMemberAdd(who Person) Entry {
	return Entry{action: ActionBillingMemberAdd, diff: map[string]any{billingMemberField: events.Became(who)}}
}

// BillingMemberRemove is who ceased to be a Billing member.
func BillingMemberRemove(who Person) Entry {
	return Entry{action: ActionBillingMemberRemove, diff: map[string]any{billingMemberField: map[string]any{events.DiffFrom: who}}}
}

// TokenCreate is the Organization token made: its name, scopes and expiry.
func TokenCreate(t *ent.OrganizationToken) Entry {
	diff := map[string]any{
		organizationtoken.FieldName:   events.Became(t.Name),
		organizationtoken.FieldScopes: events.Became(t.Scopes),
	}
	if t.ExpiresAt != nil {
		diff[organizationtoken.FieldExpiresAt] = events.Became(*t.ExpiresAt)
	}
	return Entry{action: ActionTokenCreate, diff: diff}
}

// TokenRevoke is the Organization token revoked, named so that the entry says which.
func TokenRevoke(t *ent.OrganizationToken) Entry {
	return Entry{action: ActionTokenRevoke, diff: map[string]any{
		organizationtoken.FieldName:      events.Change(t.Name, t.Name),
		organizationtoken.FieldRevokedAt: events.Became(t.RevokedAt),
	}}
}

// AgentConnect is the agent connection made, named after the application.
func AgentConnect(t *ent.OrganizationToken) Entry {
	return Entry{action: ActionAgentConnect, diff: map[string]any{
		organizationtoken.FieldName:   events.Became(t.Name),
		organizationtoken.FieldScopes: events.Became(t.Scopes),
	}}
}

// AgentDisconnect is the agent connection ended.
func AgentDisconnect(t *ent.OrganizationToken) Entry {
	return Entry{action: ActionAgentDisconnect, diff: map[string]any{
		organizationtoken.FieldName:      events.Change(t.Name, t.Name),
		organizationtoken.FieldRevokedAt: events.Became(t.RevokedAt),
	}}
}

// OwnerAppoint is who made an Organization Owner.
func OwnerAppoint(who Person) Entry {
	return Entry{action: ActionOwnerAppoint, diff: map[string]any{ownerField: events.Became(who)}}
}

// OwnerRemove is who ceased to be an Organization Owner.
func OwnerRemove(who Person) Entry {
	return Entry{action: ActionOwnerRemove, diff: map[string]any{ownerField: map[string]any{events.DiffFrom: who}}}
}

// HandOver is the role moved from one person to another.
func HandOver(from, to Person) Entry {
	return Entry{action: ActionHandOver, diff: map[string]any{ownerField: events.Change(from, to)}}
}

// Delete is the Organization deleted: what is left of it is a tombstone.
func Delete() Entry {
	return Entry{action: ActionDelete, diff: map[string]any{deletedField: events.Change(false, true)}}
}

// Export is the log downloaded, narrowed by filters, each under its name; none for the whole log.
// An Edition records it, on the transaction it reads the log in: core exports nothing.
func Export(filters map[string]any) Entry {
	diff := map[string]any{}
	if len(filters) > 0 {
		diff[filterField] = filters
	}
	return Entry{action: ActionExport, diff: diff}
}

// Changes is the Diff of the entry as a reader is shown it: a person by the name the entry holds,
// without their id.
func Changes(e *ent.OrganizationAuditEntry) map[string]any {
	shown := make(map[string]any, len(e.Diff))
	for field, value := range e.Diff {
		if change, ok := value.(map[string]any); ok && (field == ownerField || field == billingMemberField) {
			value = lo.MapValues(change, func(side any, _ string) any {
				if person, ok := side.(map[string]any); ok {
					return person["name"]
				}
				return side
			})
		}
		shown[field] = value
	}
	return shown
}

// Log writes the Organization audit log. New builds one.
type Log struct{}

// New is the Log.
func New() *Log { return &Log{} }

// RecordInput is one change of an Organization and who made it.
type RecordInput struct {
	OrganizationID int64
	Actor          events.Actor
	Entry          Entry
}

// Record writes the entry of actor's change of the Organization in.OrganizationID in tx, the
// transaction of the change. The actor is kept as a snapshot (its kind, id and name), so the entry
// stays readable after the User is deleted.
func (l *Log) Record(ctx context.Context, tx *ent.Client, in RecordInput) error {
	return l.record(ctx, tx.OrganizationAuditEntry, in)
}

// RecordIn is Record for a change made through the access across Workspaces of its transaction.
func (l *Log) RecordIn(ctx context.Context, u *scoped.Unscoped, in RecordInput) error {
	return l.record(ctx, u.OrganizationAuditEntry, in)
}

func (l *Log) record(ctx context.Context, entries *ent.OrganizationAuditEntryClient, in RecordInput) error {
	err := entries.Create().
		SetOrganizationID(in.OrganizationID).
		SetActorKind(auditactor.Kind(in.Actor.Kind)).
		SetNillableActorID(lo.EmptyableToPtr(in.Actor.ID)).
		SetNillableActorName(lo.EmptyableToPtr(in.Actor.Name)).
		SetAction(in.Entry.action).
		SetDiff(in.Entry.diff).
		Exec(ctx)
	if err != nil {
		return fmt.Errorf("record %s: %w", in.Entry.action, err)
	}
	return nil
}
