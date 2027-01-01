// Package notifies is the Notify (ADR 0125): the one place that mails chosen Members of a Workspace
// a Notice about a Contact, for a Rule's Action and, later, for an Automation's Step. A Notify
// writes a Notify row, unique on its source so a second run does nothing, and publishes a Workspace
// event that Notice delivery answers (ADR 0105); it never mails anyone itself.
//
// The recipients are Memberships, never addresses. The module checks them and the author's text
// when a version is saved or published (Check), and decides at the effect (Notify):
// no Member left, no System sender, the Workspace's hourly cap and a text that cannot be rendered are each a skip with its reason,
// recorded in the row. Whatever a Contact, an Event or a response supplied is inert in the text and
// the frame (Inert).
package notifies

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/notify"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/orchestrationevents"
	"github.com/getsphericon/sphericon/internal/kernel/bounds/notifiesbounds"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/notifyoutcome"
	"github.com/getsphericon/sphericon/libs/liquid"
)

// The unique constraint of the Notify rows (ADR 0106).
var _ = db.Declare(
	db.Fault("notifies_workspace_firing_action", "a Notify row is written with ON CONFLICT DO NOTHING: an Action of a Firing notifies once"),
	db.Fault("notifies_workspace_run_step", "a Notify row is written with ON CONFLICT DO NOTHING: a Notify step of an Enrollment notifies once"),
)

// The refusals of a Notify that cannot be saved or published. A bound of the contract (how many
// Members, how long a text) is the kernel's refusal of its field (validation.Items, MaxLength); the
// caller reports each under the Action or the Step that holds the Notify.
var (
	// ErrMembersRepeated: a Member named twice.
	ErrMembersRepeated = validation.RefuseField(fieldname.MembershipIDs, "notifies: a member is named twice", i18n.ErrorsNotifyMembersRepeated)
	// ErrNotAMember: a Membership that is not the Workspace's; a Member who left must be dropped.
	ErrNotAMember = validation.RefuseField(fieldname.MembershipIDs, "notifies: not a member of the workspace", i18n.ErrorsNotifyNotAMember)
	// ErrTextUnparsable: a text that does not parse as Liquid.
	ErrTextUnparsable = validation.RefuseField(fieldname.Text, "notifies: the text does not parse", i18n.ErrorsNotifyTextUnparsable)
	// ErrNoSystemSender: a Publish on an Instance with no outbound mail; it names no field.
	ErrNoSystemSender = validation.Refuse("notifies: the instance has no system sender", i18n.ErrorsNotifyNoSystemSender)
)

// Module is the Notify.
type Module struct {
	bus         *events.Bus
	memberships *memberships.Module
	now         func() time.Time
	// capPerHour is how many queued Notifies a Workspace may have in an hour; at least 1.
	capPerHour int
	// systemSender says the Instance has outbound mail: a System sender.
	systemSender bool
}

// New builds the Notify over the bus whose transaction carries a Notify's row and event, and the
// Memberships that say who of its recipients is still a Member. capPerHour
// is the Instance's hourly cap of queued Notifies per Workspace, systemSender whether the Instance
// has a System sender, and now the Instance clock.
func New(bus *events.Bus, ms *memberships.Module, now func() time.Time, capPerHour int, systemSender bool) *Module {
	return &Module{bus: bus, memberships: ms, now: now, capPerHour: max(capPerHour, 1), systemSender: systemSender}
}

// CheckInput is a Notify as a version holds it; Publish says the version is being published.
type CheckInput struct {
	MembershipIDs []int64
	Text          string
	Publish       bool
}

// Check refuses a Notify that cannot be saved or published: not one to ten Memberships, one twice,
// a Membership that is not the Workspace's (a Member who left must be dropped), a text over the
// bound or that does not parse, or, at Publish, an Instance with no System sender. The first problem
// is returned, as a refusal of its field where it names one.
func (m *Module) Check(ctx context.Context, s *scoped.Scoped, in CheckInput) error {
	membershipIDs, text := in.MembershipIDs, in.Text
	if err := validation.Items(fieldname.MembershipIDs, len(membershipIDs), notifiesbounds.NotifyMembersMinItems, notifiesbounds.NotifyMembersMaxItems); err != nil {
		return err
	}
	if len(lo.Uniq(membershipIDs)) != len(membershipIDs) {
		return ErrMembersRepeated
	}
	if err := validation.MaxLength(fieldname.Text, text, notifiesbounds.NotifyTextMaxLength); err != nil {
		return err
	}
	if _, err := liquid.Render(text, outboundmessages.Bindings(nil, outboundmessages.EventVariables("", nil))); err != nil {
		return ErrTextUnparsable.Args(map[string]any{"Reason": err.Error()})
	}
	found, err := m.memberships.Known(ctx, s, membershipIDs)
	if err != nil {
		return fmt.Errorf("read the memberships of a notify: %w", err)
	}
	if missing, ok := lo.Find(membershipIDs, func(id int64) bool { return !slices.Contains(found, id) }); ok {
		return ErrNotAMember.Args(map[string]any{"ID": missing})
	}
	if in.Publish && !m.systemSender {
		return ErrNoSystemSender
	}
	return nil
}

// SkipReason is why a Notify did nothing.
type SkipReason = notifyoutcome.SkipReason

// The reasons a Notify is skipped.
const (
	NoMembers      = notifyoutcome.SkipNoMembers
	NoSystemSender = notifyoutcome.SkipNoSystemSender
	NotifyCap      = notifyoutcome.SkipNotifyCap
	// RenderFailed: the author's text cannot be rendered with this Contact's data (a budget it passes
	// only with other data): missing data never fails a flow.
	RenderFailed = notifyoutcome.SkipRenderFailed
)

// RuleNotify is a Rule's Notify Action as a Firing runs it: the Action's position in the version
// the Firing ran, the Rule's name for the Notice and what the Event the Rule fired on carried.
type RuleNotify struct {
	FiringID    int64
	ActionIndex int
	ContactID   int64
	RuleName    string
	// EventAction and EventProperties are the Event the Rule fired on, bound as `event`.
	EventAction     string
	EventProperties map[string]any
	MembershipIDs   []int64
	Text            string
}

// StepNotify is an Automation's Notify step as an Enrollment runs it: the Enrollment and the Step,
// which are the row's source, the Automation's name for the Notice and what the Event the
// Enrollment began with carried.
type StepNotify struct {
	RunID          int64
	StepID         automationstep.ID
	ContactID      int64
	AutomationName string
	// Variables are the merge tags the Enrollment binds besides the Contact's: `event`, `awaited`
	// and `http` (outboundmessages.EnrollmentVariables, bound by automations).
	Variables     map[string]any
	MembershipIDs []int64
	Text          string
}

// Outcome is how a Notify ended: Skipped is "" when its Notice was queued.
type Outcome struct {
	Skipped      SkipReason
	RecipientIDs []int64
	Text         *string
}

// StepReason is the reason the Notify was skipped as a Step record and a Firing's result keep it
// (automationstep.SkipReason); "" when its Notice was queued.
func (o Outcome) StepReason() automationstep.SkipReason {
	switch o.Skipped {
	case "":
		return ""
	case NoMembers:
		return automationstep.SkipNoMembers
	case NoSystemSender:
		return automationstep.SkipNoSystemSender
	case NotifyCap:
		return automationstep.SkipNotifyCap
	case RenderFailed:
		return automationstep.SkipRenderFailed
	}
	return ""
}

// Queued reports whether the Notify queued its Notice.
func (o Outcome) Queued() bool { return o.Skipped == "" }

// request is a Notify as the module decides it, whatever ran it: where its row is unique, and what
// the Notice is about.
type request struct {
	// source is the row's source, a kind of its own for a Rule and for a Step.
	source    source
	contactID int64
	// kind and name say what ran, for the Notice's frame.
	kind orchestrationevents.NotifySource
	name string
	// variables are the merge tags bound besides the Contact's.
	variables     map[string]any
	membershipIDs []int64
	text          string
}

// source is what a Notify row is unique on: its columns, the columns the conflict is on, and the
// predicate that finds the row of the same source.
type source struct {
	set      func(*scoped.NotifyScopedCreate) *scoped.NotifyScopedCreate
	conflict []string
	find     []predicate.Notify
}

// ForRule runs a Rule's Notify Action in one transaction: it finds the row of this Firing and
// Action, which a second run leaves as it is, or decides (no Member left, no System sender, the
// hourly cap) and writes the row, with the Workspace event of the Notice when it is queued. The cap
// counts the Workspace's queued rows of the last hour with no lock of its own: two runs at once may
// pass it by a few, a safety valve and not a promise. A text that cannot be rendered with this
// Contact's data is a skip, `render_failed`.
func (m *Module) ForRule(ctx context.Context, s *scoped.Scoped, in RuleNotify) (Outcome, error) {
	var out Outcome
	err := m.bus.WithinScopedTx(ctx, s, func(ts *scoped.Scoped) error {
		var err error
		out, err = m.run(ctx, ts, request{
			source: source{
				set: func(c *scoped.NotifyScopedCreate) *scoped.NotifyScopedCreate {
					return c.SetFiringID(in.FiringID).SetActionIndex(in.ActionIndex)
				},
				conflict: []string{notify.FieldWorkspaceID, notify.FieldFiringID, notify.FieldActionIndex},
				find:     []predicate.Notify{notify.FiringID(in.FiringID), notify.ActionIndex(in.ActionIndex)},
			},
			contactID: in.ContactID, kind: orchestrationevents.NotifySourceRule, name: in.RuleName,
			variables: outboundmessages.EventVariables(in.EventAction, in.EventProperties), membershipIDs: in.MembershipIDs, text: in.Text,
		})
		return err
	})
	return out, err
}

// ForStep runs an Automation's Notify step inside the transaction ts is bound to, which the caller
// opened : the one that moves the Enrollment on, so the row and the Notice's
// event commit with the move and a Step that lost a race notifies nobody. It finds the row of this
// Enrollment and Step, which a second run leaves as it is, or decides as ForRule does.
func (m *Module) ForStep(ctx context.Context, ts *scoped.Scoped, in StepNotify) (Outcome, error) {
	return m.run(ctx, ts, request{
		source: source{
			set: func(c *scoped.NotifyScopedCreate) *scoped.NotifyScopedCreate {
				return c.SetRunID(in.RunID).SetStepID(in.StepID)
			},
			conflict: []string{notify.FieldWorkspaceID, notify.FieldRunID, notify.FieldStepID},
			find:     []predicate.Notify{notify.RunID(in.RunID), notify.StepID(in.StepID)},
		},
		contactID: in.ContactID, kind: orchestrationevents.NotifySourceAutomation, name: in.AutomationName,
		variables: in.Variables, membershipIDs: in.MembershipIDs, text: in.Text,
	})
}

// run finds the row of the request's source or decides it. The read before the insert is for the
// common retry: it returns the earlier outcome, whatever the hour's cap or the Members are now,
// where the insert's ON CONFLICT DO NOTHING alone would only keep the row and decide again. Two runs
// that both miss the read meet at the insert, and the one that loses returns the winner's row.
func (m *Module) run(ctx context.Context, ts *scoped.Scoped, in request) (Outcome, error) {
	existing, err := ts.Notify().Query().Where(in.source.find...).Only(ctx)
	if err == nil {
		return outcomeOf(existing), nil
	}
	if !ent.IsNotFound(err) {
		return Outcome{}, err
	}
	return m.decide(ctx, ts, in)
}

func outcomeOf(n *ent.Notify) Outcome {
	if n.SkipReason == nil {
		return Outcome{}
	}
	return Outcome{Skipped: *n.SkipReason}
}

func (m *Module) decide(ctx context.Context, ts *scoped.Scoped, in request) (Outcome, error) {
	// record writes the row; raced is the row another transaction wrote first, which the run leaves
	// as it is.
	record := func(reason *SkipReason) (raced *ent.Notify, err error) {
		create := in.source.set(ts.Notify().Create().SetContactID(in.contactID).SetCreatedAt(m.now()))
		if reason == nil {
			create.SetOutcome(notifyoutcome.OutcomeQueued)
		} else {
			create.SetOutcome(notifyoutcome.OutcomeSkipped).SetSkipReason(*reason)
		}
		inserted, err := db.Inserted(create.OnConflictColumns(in.source.conflict...).DoNothing().Exec(ctx))
		if err != nil || inserted {
			return nil, err
		}
		return ts.Notify().Query().Where(in.source.find...).Only(ctx)
	}
	skip := func(reason SkipReason) (Outcome, error) {
		raced, err := record(&reason)
		if raced != nil {
			return outcomeOf(raced), err
		}
		return Outcome{Skipped: reason}, err
	}

	members, err := m.memberships.Known(ctx, ts, in.membershipIDs)
	if err != nil {
		return Outcome{}, err
	}
	if len(members) == 0 {
		return skip(NoMembers)
	}
	if !m.systemSender {
		return skip(NoSystemSender)
	}
	recent, err := ts.Notify().Query().
		Where(notify.OutcomeEQ(notifyoutcome.OutcomeQueued), notify.CreatedAtGT(m.now().Add(-time.Hour))).Count(ctx)
	if err != nil {
		return Outcome{}, err
	}
	if recent >= m.capPerHour {
		return skip(NotifyCap)
	}
	contact, err := ts.Contact().Get(ctx, in.contactID)
	if err != nil {
		return Outcome{}, err
	}
	text, err := renderText(contact, in.variables, in.text)
	if err != nil {
		return skip(RenderFailed)
	}
	raced, err := record(nil)
	if err != nil {
		return Outcome{}, err
	}
	if raced != nil {
		return outcomeOf(raced), nil
	}
	err = m.bus.PublishIn(ctx, ts, &orchestrationevents.NotifyQueued{
		WorkspaceID: ts.WorkspaceID(), ContactID: contact.ID, Source: in.kind, SourceName: in.name,
		ContactLabel: contactLabel(contact), MembershipIDs: members, Text: text,
	})
	return Outcome{RecipientIDs: members, Text: &text}, err
}

// contactLabel is how a Notice names the Contact: its name, else its address, else its id, inert.
func contactLabel(c *ent.Contact) string {
	name := strings.TrimSpace(lo.FromPtr(c.FirstName) + " " + lo.FromPtr(c.LastName))
	switch {
	case name != "" && c.Email != nil:
		return Inert(name + " <" + c.Email.String() + ">")
	case name != "":
		return Inert(name)
	case c.Email != nil:
		return Inert(c.Email.String())
	}
	return "#" + strconv.FormatInt(c.ID, 10)
}

// CapReachedSince is when the Workspace's first Notify skipped for the cap in the last hour began,
// nil when none lies in it: Needs attention shows the cap while it does (ADR 0187), read live from
// the rows.
func (m *Module) CapReachedSince(ctx context.Context, s *scoped.Scoped) (*time.Time, error) {
	first, err := s.Notify().Query().
		Where(notify.SkipReasonEQ(NotifyCap), notify.CreatedAtGT(m.now().Add(-time.Hour))).
		Order(ent.Asc(notify.FieldCreatedAt)).First(ctx)
	if ent.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &first.CreatedAt, nil
}

// PreviewStep reads the existing Members and renders the text in the same way as a queued Notify.
func (m *Module) PreviewStep(ctx context.Context, s *scoped.Scoped, contact *ent.Contact, in StepNotify) (Outcome, error) {
	members, err := m.memberships.Known(ctx, s, in.MembershipIDs)
	if err != nil {
		return Outcome{}, err
	}
	text, err := renderText(contact, in.Variables, in.Text)
	if err == nil {
		return Outcome{RecipientIDs: members, Text: &text}, nil
	}
	return Outcome{Skipped: RenderFailed}, nil
}

func renderText(contact *ent.Contact, variables map[string]any, template string) (string, error) {
	bindings, ok := inertBindings(outboundmessages.Bindings(contact, variables)).(map[string]any)
	if !ok {
		return "", errors.New("the bindings of a notify are no map")
	}
	text, err := liquid.Render(template, bindings)
	return strings.TrimSpace(text), err
}
