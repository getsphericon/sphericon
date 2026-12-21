// Package instanceauditentries owns the Instance audit log (ADR 0070): the record of the changes a Staff
// member makes to the Instance's own settings, who made each and the old and the new values. It is
// the Instance's counterpart of a Workspace's Audit log, and it is core: written on every Instance,
// whatever the License key. Nothing in it belongs to a Workspace, so it holds the raw ent client,
// and Workspace deletion never touches it.
//
// A change is recorded with Log.Record, on the transaction client of the change itself, so the
// setting and its entry commit together or not at all. Each Instance-level Staff change names its action
// here.
package instanceauditentries

import (
	"context"
	"fmt"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/instanceauditentry"
	"github.com/getsphericon/sphericon/internal/domain/identity/signupitems"
	"github.com/getsphericon/sphericon/internal/domain/identity/staffmembers"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

// ActionDefaultSendCapChange records a change of the default Send cap of new Workspaces
// (ADR 0067).
const ActionDefaultSendCapChange = "instance.default_send_cap_change"

// ActionSignUpChange records a Staff member opening or closing sign-up (ADR 0237).
const ActionSignUpChange = "instance.sign_up_change"

// ActionActivityDestinationChange records a change to the Instance activity destination.
const ActionActivityDestinationChange = "instance.activity_destination_change"

// Actions is every action the log records, which the Staff contract declares: its own, and those
// the Sign-up items and Staff access modules record through their injected recorders.
var Actions = append([]string{
	ActionDefaultSendCapChange,
	ActionSignUpChange,
	ActionActivityDestinationChange,
	staffmembers.ActionInvitationCreate,
	staffmembers.ActionInvitationReissue,
	staffmembers.ActionInvitationCancel,
	staffmembers.ActionInvitationActivate,
	staffmembers.ActionGrantGrant,
	staffmembers.ActionGrantRevoke,
	staffmembers.ActionMemberDisable,
}, signupitems.AuditActions...)

// Log is the Instance audit log, read over the raw client.
type Log struct {
	client *ent.Client
}

// New builds the log over the raw client it reads the entries through.
func New(client *ent.Client) *Log { return &Log{client: client} }

// RecordInput is one entry of the log: the Staff member StaffMemberID made the change Action, with
// Diff the old and the new value of each changed field (events.Change, events.ChangeOf).
// StaffMemberID is 0 for a change the Instance made itself.
type RecordInput struct {
	StaffMemberID int64
	Action        string
	Diff          map[string]any
}

// Record writes the entry in; the log sets the rest. tx is the transaction client of the change, so
// a rolled-back change leaves no entry.
func (l *Log) Record(ctx context.Context, tx *ent.Client, in RecordInput) error {
	err := tx.InstanceAuditEntry.Create().
		SetNillableStaffMemberID(lo.EmptyableToPtr(in.StaffMemberID)).
		SetAction(in.Action).
		SetDiff(in.Diff).
		Exec(ctx)
	if err != nil {
		return fmt.Errorf("record %s: %w", in.Action, err)
	}
	return nil
}

// RecordSignupItem is Record of a change of the Sign-up items (signupitems.AuditRecorder): that
// module sits below the log and names the entry's fields with a type of its own.
func (l *Log) RecordSignupItem(ctx context.Context, tx *ent.Client, entry signupitems.AuditEntry) error {
	return l.Record(ctx, tx, RecordInput(entry))
}

// RecordStaffAccess is Record of a Staff access change.
func (l *Log) RecordStaffAccess(ctx context.Context, tx *ent.Client, entry staffmembers.AuditEntry) error {
	return l.Record(ctx, tx, RecordInput(entry))
}

// EntriesInput selects a page by number and, optionally, one action.
type EntriesInput struct {
	Action string
	Page   pagination.Params
}

// Entries is a page of the log, newest first by id, each entry with the Staff member who made it,
// and the exact total of the entries that match (ADR 0342).
func (l *Log) Entries(ctx context.Context, in EntriesInput) (pagination.Page[*ent.InstanceAuditEntry], error) {
	q := l.client.InstanceAuditEntry.Query().
		WithStaffMember().
		Order(ent.Desc(instanceauditentry.FieldID))
	if in.Action != "" {
		q.Where(instanceauditentry.Action(in.Action))
	}
	page, err := pagination.List(ctx, in.Page, q)
	if err != nil {
		return pagination.Page[*ent.InstanceAuditEntry]{}, fmt.Errorf("read the instance audit log: %w", err)
	}
	return page, nil
}
