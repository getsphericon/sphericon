// Package notifies is the Notify (ADR 0125): the one place that mails chosen Members of a Workspace
// a Notice about a Contact, for a Rule's Action and, later, for an Automation's Step. A Notify
// writes a Notify row, unique on its source so a second run does nothing, and publishes a Workspace
// event that Notice delivery answers (ADR 0105); it never mails anyone itself.
//
// The recipients are Memberships, never addresses. The module checks them and the author's text
// when a version is saved or published (Check, CheckSender), and decides at the effect (Notify):
// no Member left, no System sender and the Workspace's hourly cap are each a skip with its reason,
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
	"unicode/utf8"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/membership"
	"github.com/getsphericon/sphericon/ent/notify"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/bounds"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/liquid"
)

// The unique constraint of the Notify rows (ADR 0106).
var _ = db.Declare(
	db.Fault("notifies_workspace_firing_action", "a Notify row is written with ON CONFLICT DO NOTHING: an Action of a Firing notifies once"),
)

// InvalidError is a Notify that cannot be saved: the request field and what is wrong with it. The
// caller (the Rules module) makes it its own refusal.
type InvalidError struct {
	Field  string
	Detail string
}

func (e *InvalidError) Error() string { return e.Detail }

// ErrRender is the author's text failing to render at the effect (a budget it passes only with
// this Contact's data): the Action is Failed, not retried.
var ErrRender = errors.New("the text of a notify cannot be rendered")

// Module is the Notify.
type Module struct {
	bus *events.Bus
	now func() time.Time
	// capPerHour is how many queued Notifies a Workspace may have in an hour; at least 1.
	capPerHour int
	// systemSender says the Instance has outbound mail: a System sender.
	systemSender bool
}

// New builds the Notify over the bus whose transaction carries a Notify's row and event. capPerHour
// is the Instance's hourly cap of queued Notifies per Workspace, systemSender whether the Instance
// has a System sender, and now the Instance clock.
func New(bus *events.Bus, now func() time.Time, capPerHour int, systemSender bool) *Module {
	return &Module{bus: bus, now: now, capPerHour: max(capPerHour, 1), systemSender: systemSender}
}

// Check refuses a Notify that cannot be saved or published: not one to ten Memberships, one twice,
// a Membership that is not the Workspace's (a Member who left must be dropped), or a text over the
// bound or that does not parse. The first problem is returned as an *InvalidError.
func (m *Module) Check(ctx context.Context, s *ent.Scoped, membershipIDs []int64, text string) error {
	if n := len(membershipIDs); n < bounds.NotifyMembersMinItems || n > bounds.NotifyMembersMaxItems {
		return &InvalidError{Field: fieldname.MembershipIDs, Detail: fmt.Sprintf("a notify action mails %d to %d members, this one has %d",
			bounds.NotifyMembersMinItems, bounds.NotifyMembersMaxItems, n)}
	}
	if len(lo.Uniq(membershipIDs)) != len(membershipIDs) {
		return &InvalidError{Field: fieldname.MembershipIDs, Detail: "a notify action names a member once"}
	}
	if n := utf8.RuneCountInString(text); n > bounds.NotifyTextMaxLength {
		return &InvalidError{Field: fieldname.Text, Detail: fmt.Sprintf("the text of a notify action has at most %d characters, this one has %d", bounds.NotifyTextMaxLength, n)}
	}
	if _, err := liquid.Render(text, outboundmessages.Bindings(nil, outboundmessages.EventVariables("", nil))); err != nil {
		return &InvalidError{Field: fieldname.Text, Detail: "the text of a notify action does not parse: " + err.Error()}
	}
	found, err := s.Membership().Query().Where(membership.IDIn(membershipIDs...)).IDs(ctx)
	if err != nil {
		return fmt.Errorf("read the memberships of a notify: %w", err)
	}
	if missing, ok := lo.Find(membershipIDs, func(id int64) bool { return !slices.Contains(found, id) }); ok {
		return &InvalidError{Field: fieldname.MembershipIDs, Detail: "membership " + strconv.FormatInt(missing, 10) + " is not a member of this workspace"}
	}
	return nil
}

// CheckSender refuses a Publish of a version holding a Notify on an Instance with no System sender.
func (m *Module) CheckSender() error {
	if !m.systemSender {
		return &InvalidError{Field: "actions", Detail: "this instance has no outbound mail, so a notify action cannot be published"}
	}
	return nil
}

// SkipReason is why a Notify did nothing.
type SkipReason = notify.SkipReason

// The reasons a Notify is skipped.
const (
	NoMembers      = notify.SkipReasonNoMembers
	NoSystemSender = notify.SkipReasonNoSystemSender
	NotifyCap      = notify.SkipReasonNotifyCap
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

// Outcome is how a Notify ended: Skipped is "" when its Notice was queued.
type Outcome struct {
	Skipped SkipReason
}

// Queued reports whether the Notify queued its Notice.
func (o Outcome) Queued() bool { return o.Skipped == "" }

// ForRule runs a Rule's Notify Action in one transaction: it finds the row of this Firing and
// Action, which a second run leaves as it is, or decides (no Member left, no System sender, the
// hourly cap) and writes the row, with the Workspace event of the Notice when it is queued. The cap
// counts the Workspace's queued rows of the last hour with no lock of its own: two runs at once may
// pass it by a few, a safety valve and not a promise. A text that cannot be rendered is an error
// and writes nothing.
func (m *Module) ForRule(ctx context.Context, s *ent.Scoped, in RuleNotify) (Outcome, error) {
	var out Outcome
	err := m.bus.WithinScopedTx(ctx, s, func(ts *ent.Scoped, pub events.Publisher) error {
		existing, err := ts.Notify().Query().Where(notify.FiringID(in.FiringID), notify.ActionIndex(in.ActionIndex)).Only(ctx)
		if err == nil {
			out = outcomeOf(existing)
			return nil
		}
		if !ent.IsNotFound(err) {
			return err
		}
		out, err = m.decide(ctx, ts, pub, in)
		return err
	})
	return out, err
}

func outcomeOf(n *ent.Notify) Outcome {
	if n.SkipReason == nil {
		return Outcome{}
	}
	return Outcome{Skipped: *n.SkipReason}
}

func (m *Module) decide(ctx context.Context, ts *ent.Scoped, pub events.Publisher, in RuleNotify) (Outcome, error) {
	// record writes the row; raced is the row another transaction wrote first, which the run leaves
	// as it is.
	record := func(reason *SkipReason) (raced *ent.Notify, err error) {
		create := ts.Notify().Create().SetContactID(in.ContactID).SetFiringID(in.FiringID).SetActionIndex(in.ActionIndex).SetCreatedAt(m.now())
		if reason == nil {
			create.SetOutcome(notify.OutcomeQueued)
		} else {
			create.SetOutcome(notify.OutcomeSkipped).SetSkipReason(*reason)
		}
		inserted, err := db.Inserted(create.OnConflictColumns(notify.FieldWorkspaceID, notify.FieldFiringID, notify.FieldActionIndex).DoNothing().Exec(ctx))
		if err != nil || inserted {
			return nil, err
		}
		return ts.Notify().Query().Where(notify.FiringID(in.FiringID), notify.ActionIndex(in.ActionIndex)).Only(ctx)
	}
	skip := func(reason SkipReason) (Outcome, error) {
		raced, err := record(&reason)
		if raced != nil {
			return outcomeOf(raced), err
		}
		return Outcome{Skipped: reason}, err
	}

	members, err := ts.Membership().Query().Where(membership.IDIn(in.MembershipIDs...)).IDs(ctx)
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
		Where(notify.OutcomeEQ(notify.OutcomeQueued), notify.CreatedAtGT(m.now().Add(-time.Hour))).Count(ctx)
	if err != nil {
		return Outcome{}, err
	}
	if recent >= m.capPerHour {
		return skip(NotifyCap)
	}
	contact, err := ts.Contact().Get(ctx, in.ContactID)
	if err != nil {
		return Outcome{}, err
	}
	bindings, ok := inertBindings(outboundmessages.Bindings(contact, outboundmessages.EventVariables(in.EventAction, in.EventProperties))).(map[string]any)
	if !ok {
		return Outcome{}, fmt.Errorf("%w: the bindings are no map", ErrRender)
	}
	text, err := liquid.Render(in.Text, bindings)
	if err != nil {
		return Outcome{}, fmt.Errorf("%w: %w", ErrRender, err)
	}
	raced, err := record(nil)
	if err != nil {
		return Outcome{}, err
	}
	if raced != nil {
		return outcomeOf(raced), nil
	}
	err = pub.Publish(ctx, &events.NotifyQueued{
		WorkspaceID: ts.WorkspaceID(), ContactID: contact.ID, Source: events.NotifySourceRule, SourceName: in.RuleName,
		ContactLabel: contactLabel(contact), MembershipIDs: members, Text: strings.TrimSpace(text),
	})
	return Outcome{}, err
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
func (m *Module) CapReachedSince(ctx context.Context, s *ent.Scoped) (*time.Time, error) {
	first, err := s.Notify().Query().
		Where(notify.SkipReasonEQ(notify.SkipReasonNotifyCap), notify.CreatedAtGT(m.now().Add(-time.Hour))).
		Order(ent.Asc(notify.FieldCreatedAt)).First(ctx)
	if ent.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &first.CreatedAt, nil
}
