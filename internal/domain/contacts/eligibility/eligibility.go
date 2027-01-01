// Package eligibility derives whether a message on a channel from a sending
// source may reach a destination (ADR 0001, 0013). Eligibility is never a stored
// flag on the Contact; it is computed in layers against three destination-keyed
// stores and the Workspace's Control group:
//
//  1. (channel, destination) in Suppression            → never (global hard floor)
//  2. (channel, destination) unsubscribed "everything"  → never
//  3. (channel, destination) unsubscribed from a source covering the message → never
//  4. the Contact in the Workspace's Control group      → never (ADR 0163)
//  5. no Confirmation, where the Channel asks for one     → never
//  6. on email, no Verified address, where the Workspace asks for one → never (ADR 0428)
//  7. otherwise                                         → send
//
// SMS always requires a Confirmation. Marketing email requires one for a Contact created
// by a Data source (ADR 0077, ADR 0339), whatever the Workspace's verified address rule.
// A Binding itself records the opt-in for its Channel.
//
// The layers are defined exactly once (see layers) and consumed in two shapes that
// therefore cannot drift: Check decides one (workspace, destination) pair, and
// Audience narrows a Contact query to the Contacts with an eligible Destination. The rule is
// keyed by destination — a transactional destination may have no Contact — but for the Control
// group, the one layer keyed by the Contact: a check that names no Contact skips it, and so does a
// marketing message's Destination checked for itself (Reachable, the Channel states).
//
// Consent given through the link of a Captured message counts only for a mode that says the message
// is captured too (Mode.Captured): for every other one its Confirmation is not there, the opt-out
// it returned from stands and the address it verified is not verified. Reads that are no send take the mode as it is made, delivering outside.
//
// Which layers apply is the Mode a message is checked in (mode.go): a marketing message all of
// them under its Sending source, the Control group included; a transactional send (ADR 0005) Suppression only (you cannot opt out
// of, nor must you confirm, your own password reset); a confirmation email (ADR 0013) Suppression,
// and an opt-out of everything when the Workspace asked for it. Whether the Workspace sends marketing
// email only to a Verified address is read inside the rule, so no caller can forget it.
//
// Stored destinations and contact.email are both in their Email case (internal/vocabulary/emailaddress),
// so the Contact-side comparison is a plain equality,
// while Check puts its input in its Email case too.
package eligibility

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"entgo.io/ent/dialect/sql"
	"github.com/samber/lo"

	entbinding "github.com/getsphericon/sphericon/ent/binding"
	"github.com/getsphericon/sphericon/ent/confirmation"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
	entsuppression "github.com/getsphericon/sphericon/ent/suppression"
	"github.com/getsphericon/sphericon/ent/unsubscribe"
	"github.com/getsphericon/sphericon/ent/workspace"
	"github.com/getsphericon/sphericon/internal/kernel/destkey"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/createdvia"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/skipreason"
)

// Decision is the outcome of a single eligibility Check.
type Decision struct {
	Eligible bool
	// Reason is empty when Eligible; otherwise the Skipped reason Send-eligibility gives (one of
	// skipreason's first six).
	Reason skipreason.Reason
}

// Module decides eligibility. It holds nothing: every call takes the Workspace's scope.
type Module struct{}

// New builds the module.
func New() *Module { return &Module{} }

// CheckInput is the one destination Check decides for.
type CheckInput struct {
	Channel     channels.Channel
	Destination string
	// ContactID is the Contact the Destination reaches, 0 for none (a Transactional address of no
	// one): a marketing message to a Contact in the Workspace's Control group is Skipped
	// (skipreason.ControlGroup), and with no Contact that layer is not met.
	ContactID int64
	// Mode is what the message is checked for (Marketing, Transactional, a confirmation's).
	Mode Mode
}

// Check decides eligibility for one destination in the scoped Workspace, in the mode in.Mode; a
// Mode no constructor made is an error. An empty destination is treated as eligible — the caller decides what a missing
// address means (there is nothing to suppress against).
//
// The rule is one SQL expression (layers) whose Workspace comes from s; the
// check fails closed (an error) for a Workspace that does not exist; the
// verified address rule reads the Workspace's setting inside it, so no caller can forget it.
// It is anchored on the Workspace's Suppression query so it runs through the scoped
// client; HAVING TRUE turns the select into a single-group one, so exactly one row
// comes back whether or not the Workspace has any Suppression.
func (m *Module) Check(ctx context.Context, s *scoped.Scoped, in CheckInput) (Decision, error) {
	channel, mode := in.Channel, in.Mode
	if !mode.valid() {
		return Decision{}, errNoMode
	}
	d := destinationOf(channel, in.Destination)
	if d == "" {
		return Decision{Eligible: true}, nil
	}
	r := ref{
		workspace:   func(b *sql.Builder) { b.Arg(s.WorkspaceID()) },
		destination: func(b *sql.Builder) { b.Arg(d) },
	}
	switch channel {
	case channels.Email:
		if mode.Kind() == ModeMarketing {
			r.dataSource = emailContact(r, isDataSource)
			r.verified = func(m Mode) *sql.Predicate { return emailContact(r, m.verifies) }
		}
	case channels.SMS, channels.WhatsApp, channels.Telegram:
	}
	if in.ContactID != 0 {
		r.contact = func(b *sql.Builder) { b.Arg(in.ContactID) }
	}
	var reason []string
	err := s.Suppression().Query().
		Modify(func(sel *sql.Selector) {
			// raw sql: one CASE over correlated EXISTS subqueries, selected as a column; ent has no
			// conditional expression or subquery select.
			sel.SelectExpr(sql.ExprFunc(func(b *sql.Builder) {
				b.WriteString("CASE WHEN NOT EXISTS (SELECT 1 FROM ").Ident(workspace.Table).
					WriteString(" WHERE ").Ident(workspace.FieldID).WriteString(" = ").Arg(s.WorkspaceID()).
					WriteString(") THEN ").Arg(workspaceMissing).WriteString(" ELSE ")
				firstBlocking(b, layers(r, channel, mode), func(l layer) string { return string(l.reason) }, "")
				b.WriteString(" END")
			}))
			// raw sql: a constant HAVING turns the select into one group; ent has no HAVING TRUE.
			sel.Having(sql.P(func(b *sql.Builder) { b.WriteString("TRUE") }))
		}).
		Scan(ctx, &reason)
	if err != nil {
		return Decision{}, fmt.Errorf("eligibility check: %w", err)
	}
	if len(reason) != 1 {
		return Decision{}, fmt.Errorf("eligibility check: expected one row, got %d", len(reason))
	}
	if reason[0] == workspaceMissing {
		return Decision{}, fmt.Errorf("eligibility check: workspace %d not found", s.WorkspaceID())
	}
	if reason[0] == "" {
		return Decision{Eligible: true}, nil
	}
	refused, ok := skipreason.Parse(reason[0])
	if !ok {
		return Decision{}, fmt.Errorf("eligibility check: %q is no Skipped reason", reason[0])
	}
	return Decision{Reason: refused}, nil
}

// workspaceMissing is the sentinel the check expression yields when the scoped
// Workspace does not exist: the check fails closed instead of reporting eligible.
const workspaceMissing = "!workspace"

// A Destination is where a Channel reaches a Contact, as the audience predicate sees it (ADR
// 0075): on email the Contact's own address. The Destination keys the eligibility stores, so the
// predicate correlates on it, never on the Contact's id. A Channel of Bindings reaches a Contact
// at each of its Bindings on the routed Integration, and its Destination adds itself here.
type Destination interface {
	// channel is the Channel whose stores the layers read.
	channel() channels.Channel
	// reach narrows the outer contacts query to the Contacts that have a Destination for which
	// eligible holds, given the Destination as a ref.
	reach(s *sql.Selector, eligible func(ref) *sql.Predicate)
}

// EmailDestination is the email Destination: the Contact's address, which it must have.
func EmailDestination() Destination { return emailDestination{} }

type emailDestination struct{}

func (emailDestination) channel() channels.Channel { return channels.Email }

func (emailDestination) reach(s *sql.Selector, eligible func(ref) *sql.Predicate) {
	s.Where(sql.And(sql.NotNull(s.C(contact.FieldEmail)), eligible(contactRef(s))))
}

// PhoneDestination is the sms Destination: the Contact's phone, which it must have. It is stored in
// E.164 on every door (ADR 0075), so the stores are matched on it as it is, or on its hash, which
// an erased Contact's opt-outs and Suppressions keep instead (ADR 0021); every layer on sms is keyed
// by the number, never by a sender number.
func PhoneDestination() Destination { return phoneDestination{ch: channels.SMS} }

// WhatsAppDestination is WhatsApp's: the same phone, with WhatsApp's own Confirmations, opt-outs and
// Suppressions.
func WhatsAppDestination() Destination { return phoneDestination{ch: channels.WhatsApp} }

type phoneDestination struct{ ch channels.Channel }

func (d phoneDestination) channel() channels.Channel { return d.ch }

func (phoneDestination) reach(s *sql.Selector, eligible func(ref) *sql.Predicate) {
	r := ref{
		workspace:   func(b *sql.Builder) { b.WriteString(s.C(contact.FieldWorkspaceID)) },
		destination: func(b *sql.Builder) { b.WriteString(s.C(contact.FieldPhone)) },
		contact:     contactID(s),
	}
	s.Where(sql.And(sql.NotNull(s.C(contact.FieldPhone)), eligible(r)))
}

// BindingDestination is the Destination of a Channel of Bindings (ADR 0075): the Contact is reached
// at each of its own Bindings on the Integration (a Visitor's is no Contact's, ADR 0171), and each
// one's Destination is checked on its own, so a Contact with one eligible Binding is in the audience
// however many it has. An Integration of 0 names none and reaches nobody.
func BindingDestination(channel channels.Channel, integrationID int64) Destination {
	return bindingDestination{ch: channel, integrations: []int64{integrationID}}
}

// AnyBindingDestination is BindingDestination over several Integrations of the Channel: the
// Contact is reached at each of its own Bindings on any of them, so a Contact with one eligible
// Binding on any is in the audience once, however many Bindings and Integrations it has. It is the
// audience of a Channel whose Broadcast goes out through one bot, counted across every bot that can
// send (Subscribed people, ADR 0211). No Integration reaches nobody.
func AnyBindingDestination(channel channels.Channel, integrationIDs []int64) Destination {
	return bindingDestination{ch: channel, integrations: integrationIDs}
}

type bindingDestination struct {
	ch           channels.Channel
	integrations []int64
}

func (d bindingDestination) channel() channels.Channel { return d.ch }

func (d bindingDestination) reach(s *sql.Selector, eligible func(ref) *sql.Predicate) {
	b := sql.Table(entbinding.Table)
	sub := sql.Select(b.C(entbinding.FieldID)).From(b)
	r := ref{
		workspace:   func(w *sql.Builder) { w.WriteString(b.C(entbinding.FieldWorkspaceID)) },
		destination: func(w *sql.Builder) { w.WriteString(b.C(entbinding.FieldDestination)) },
		contact:     contactID(s),
	}
	sub.Where(sql.And(
		// No Integration is IN of nothing, which ent writes as FALSE.
		sql.In(b.C(entbinding.FieldIntegrationID), lo.ToAnySlice(d.integrations)...),
		sql.ColumnsEQ(b.C(entbinding.FieldContactID), s.C(contact.FieldID)),
		eligible(r),
	))
	s.Where(sql.Exists(sub))
}

// Audience narrows a Contact query to the Contacts a message in mode reaches at dest on its
// Channel: they have the Destination, it is eligible, and a marketing message's Contact is outside
// the Workspace's Control group. A Mode no constructor made keeps nobody. It composes with a Segment
// predicate (both are predicate.Contact).
func Audience(dest Destination, mode Mode) predicate.Contact {
	return audience(dest, mode, true)
}

// Reachable is Audience for the Destination alone: the Control group, a layer of the Contact, is
// left to the send. It is what a Segment condition on a Destination's standing tests (a phone that
// can be texted), which a Contact keeps whatever group it falls in.
func Reachable(dest Destination, mode Mode) predicate.Contact {
	return audience(dest, mode, false)
}

// audience narrows to the Contacts with an eligible Destination, meeting the Control group when
// byContact.
func audience(dest Destination, mode Mode, byContact bool) predicate.Contact {
	return func(s *sql.Selector) {
		if !mode.valid() {
			s.Where(sql.False())
			return
		}
		dest.reach(s, func(r ref) *sql.Predicate {
			if !byContact {
				r.contact = nil
			}
			ls := layers(r, dest.channel(), mode)
			kept := make([]*sql.Predicate, len(ls))
			for i, l := range ls {
				kept[i] = sql.Not(l.blocks)
			}
			return sql.And(kept...)
		})
	}
}

// BroadcastAudience narrows a Contact query to the Contacts a Broadcast on the channel reaches (ADR
// 0080): those reachable at the Channel's Destination from the "broadcasts" source, and from the
// Broadcast's Topic when it has one on email or Telegram (ADR 0276, BroadcastTopic). On email the
// Contact's address, on SMS its phone, on Telegram its Bindings on the Integration the Broadcast
// routes through, named by the resolved integrationID; a route with none (0)
// reaches nobody. topicID is the Broadcast's Topic, 0 for none. captured says the Broadcast's Send route
// keeps its messages (Mode.Captured). A Broadcast's plan and its counts take this audience for their
// route. A Segment preview, which is no send, always takes it for a route that delivers outside, so for
// a Test inbox it leaves out who consented through a Captured message alone (ADR 0058).
func BroadcastAudience(channel channels.Channel, integrationID, topicID int64, captured bool) (predicate.Contact, error) {
	var dest Destination
	switch channel {
	case channels.Email:
		dest = EmailDestination()
	case channels.SMS:
		dest = PhoneDestination()
	case channels.WhatsApp:
		dest = WhatsAppDestination()
	case channels.Telegram:
		dest = BindingDestination(channels.Telegram, integrationID)
	}
	if dest == nil {
		return nil, fmt.Errorf("channel %q has no destination", channel)
	}
	return Audience(dest, BroadcastMode(BroadcastTopic(channel, topicID)).Captured(captured)), nil
}

// BroadcastAudienceBesideUnverified is the audience of an email Broadcast under the Topic topicID (0
// for none) read beside those the verified address rule alone leaves out of it (ADR 0428), so that one
// query counts both: within keeps the Contacts that no layer but that one blocks, and unverified is
// true of those of them it blocks. The ones it is false of are BroadcastAudience's. A Contact an
// earlier layer blocks is not within. unverified is written over the Contacts query of s, which
// within narrows.
func BroadcastAudienceBesideUnverified(topicID int64, captured bool) (within predicate.Contact, unverified func(s *sql.Selector) *sql.Predicate) {
	mode := BroadcastMode(topicID).Captured(captured)
	within = func(s *sql.Selector) {
		EmailDestination().reach(s, func(r ref) *sql.Predicate {
			return sql.And(lo.FilterMap(layers(r, channels.Email, mode), func(l layer, _ int) (*sql.Predicate, bool) {
				if l.reason == skipreason.AddressNotVerified {
					return nil, false
				}
				return sql.Not(l.blocks), true
			})...)
		})
	}
	unverified = func(s *sql.Selector) *sql.Predicate {
		l, _ := lo.Find(layers(contactRef(s), channels.Email, mode), func(l layer) bool { return l.reason == skipreason.AddressNotVerified })
		return l.blocks
	}
	return within, unverified
}

// BroadcastTopic is the Topic a Broadcast on the channel is sent under (ADR 0276): its own on email
// and on Telegram, whose message then carries the Topic's unsubscribe link or button, and none on
// SMS, which stays Channel-wide (ADR 0179). topicID is the Broadcast's, 0 for none.
func BroadcastTopic(channel channels.Channel, topicID int64) int64 {
	switch channel {
	case channels.Email, channels.Telegram:
		return topicID
	case channels.SMS, channels.WhatsApp:
		return 0
	}
	return 0
}

// AutomationTopic is the Topic an Automation's message on the channel is sent under (ADR 0276): its
// own on email and on Telegram, and none on SMS, as BroadcastTopic. topicID is the Automation's, 0
// for none.
func AutomationTopic(channel channels.Channel, topicID int64) int64 {
	return BroadcastTopic(channel, topicID)
}

// BroadcastMode is the mode of a Broadcast's message sent under the Topic topicID (0 for none, see
// BroadcastTopic): its Sending source is `broadcasts`, and under a Topic the Topic is the message's own
// source, which covers it with `broadcasts`: an opt-out of either stops it. The send of a message, the
// audience of a plan and its count are all decided by this one mode.
func BroadcastMode(topicID int64) Mode {
	if topicID != 0 {
		return Marketing(sendingsource.Topic(topicID), sendingsource.Broadcasts())
	}
	return Marketing(sendingsource.Broadcasts())
}

// Advertisable matches the Contacts whose identifiers may be passed to an Ad platform (ADR 0402): they
// have an email address or a phone, neither of the two is suppressed or unsubscribed from
// everything, and they are outside the Workspace's Control group. One such address leaves the whole
// Contact out. An Unsubscribe of one source or Topic says nothing of ads.
func Advertisable() predicate.Contact {
	return func(s *sql.Selector) {
		phone := ref{
			workspace:   func(b *sql.Builder) { b.WriteString(s.C(contact.FieldWorkspaceID)) },
			destination: func(b *sql.Builder) { b.WriteString(s.C(contact.FieldPhone)) },
			contact:     contactID(s),
		}
		kept := []*sql.Predicate{sql.Or(sql.NotNull(s.C(contact.FieldEmail)), sql.NotNull(s.C(contact.FieldPhone)))}
		mode := Marketing(sendingsource.Everything())
		leavesOut := []skipreason.Reason{skipreason.Suppressed, skipreason.UnsubscribedEverything, skipreason.ControlGroup}
		for _, l := range append(layers(contactRef(s), channels.Email, mode), layers(phone, channels.SMS, mode)...) {
			if slices.Contains(leavesOut, l.reason) {
				kept = append(kept, sql.Not(l.blocks))
			}
		}
		s.Where(sql.And(kept...))
	}
}

// ref names the (workspace, destination) a layer is evaluated for, as SQL
// expression writers: a correlated Contact column pair for the batch form, bound
// arguments for a single Check. contact names the Contact the Destination reaches, for the one
// layer keyed by it (the Control group); nil when there is none to name, and that layer is then
// not met.
type ref struct {
	workspace   func(*sql.Builder)
	destination func(*sql.Builder)
	contact     func(*sql.Builder)
	// dataSource is that a Data source made the Contact of the email address, and verified that it is a
	// Verified address for a message of the mode: both nil off email, whose layers alone read them.
	dataSource *sql.Predicate
	verified   func(Mode) *sql.Predicate
}

// inWorkspace is true when the Workspace column that column names is r's. column is rendered when
// the query is built, so it is quoted in its dialect.
func (r ref) inWorkspace(column func() string) *sql.Predicate {
	// raw sql: correlates a subquery with the outer query's workspace column (or a bound value), a
	// correlation ent predicates cannot name.
	return sql.P(func(b *sql.Builder) {
		b.WriteString(column()).WriteString(" = ")
		r.workspace(b)
	})
}

// contactRef correlates to the outer contacts row and its (lower-cased) email. Writers defer
// column rendering to build time so the outer selector's dialect is applied — eager string
// formatting would emit mis-quoted identifiers.
func contactRef(s *sql.Selector) ref {
	return ref{
		workspace:   func(b *sql.Builder) { b.WriteString(s.C(contact.FieldWorkspaceID)) },
		destination: func(b *sql.Builder) { b.WriteString(s.C(contact.FieldEmail)) },
		contact:     contactID(s),
		dataSource:  isDataSource(s.C),
		verified:    func(m Mode) *sql.Predicate { return m.verifies(s.C) },
	}
}

// contactID writes the outer contacts row's id.
func contactID(s *sql.Selector) func(*sql.Builder) {
	return func(b *sql.Builder) { b.WriteString(s.C(contact.FieldID)) }
}

// layer is one rule of the eligibility model: blocks is true when the layer
// forbids the send, reason is what the Decision reports, and state the Channel state a
// Destination it blocks is in (ChannelStates).
type layer struct {
	reason skipreason.Reason
	state  State
	blocks *sql.Predicate
}

// firstBlocking writes a CASE that yields the label of the first of ls that blocks, in their
// precedence, and otherwise when none does: the one expression a single Check and the Channel
// states select.
func firstBlocking(b *sql.Builder, ls []layer, label func(layer) string, otherwise string) {
	b.WriteString("CASE")
	for _, l := range ls {
		b.WriteString(" WHEN ")
		b.Join(l.blocks)
		b.WriteString(" THEN ").Arg(label(l))
	}
	b.WriteString(" ELSE ").Arg(otherwise).WriteString(" END")
}

// store names the columns of one destination-keyed table a layer reads.
// liveWhenNull lists the columns that are NULL while a row still counts (lifted_at on
// Suppression); a store whose rows never end has none.
type store struct {
	table, id, workspace, destination, channel string
	liveWhenNull                               []string
}

var (
	suppressionStore = store{entsuppression.Table, entsuppression.FieldID, entsuppression.FieldWorkspaceID, entsuppression.FieldDestination, entsuppression.FieldChannel, []string{entsuppression.FieldLiftedAt}}
	unsubscribeStore = store{unsubscribe.Table, unsubscribe.FieldID, unsubscribe.FieldWorkspaceID, unsubscribe.FieldDestination, unsubscribe.FieldChannel, nil}
	confirmations    = store{confirmation.Table, confirmation.FieldID, confirmation.FieldWorkspaceID, confirmation.FieldDestination, confirmation.FieldChannel, nil}
)

// layers is the single definition of the eligibility rule, in precedence order
// (negatives first, then what the address must have, its consent before its verification, so the
// negatives always dominate), as mode takes it; the caller has checked that mode is valid.
func layers(r ref, channel channels.Channel, mode Mode) []layer {
	suppressed := layer{
		reason: skipreason.Suppressed,
		state:  StateSuppressed,
		blocks: sql.Exists(match(r, suppressionStore, channel)),
	}
	everything := layer{
		reason: skipreason.UnsubscribedEverything,
		state:  StateOptedOut,
		blocks: sql.Exists(match(r, unsubscribeStore, channel, fromSource(sendingsource.Everything()), mode.stands())),
	}
	switch mode.Kind() {
	case ModeTransactional, ModeConfirmationByPerson:
		return []layer{suppressed}
	case ModeConfirmationByWorkspace:
		return []layer{suppressed, everything}
	case ModePreference:
		if channel == channels.Telegram {
			return []layer{suppressed, everything}
		}
		return []layer{suppressed}
	case ModeMarketing:
	}
	out := make([]layer, 0, 6)
	out = append(out, suppressed, everything,
		layer{
			reason: skipreason.UnsubscribedSource,
			state:  StateOptedOut,
			blocks: sql.Or(lo.Map(mode.Covering(), func(src sendingsource.Source, _ int) *sql.Predicate {
				return sql.Exists(match(r, unsubscribeStore, channel, fromSource(src), mode.stands()))
			})...),
		})
	if r.contact != nil {
		// Before the Channel's Confirmation, and before a Channel of Bindings returns: no marketing
		// message reaches the group, on any Channel (ADR 0163). It names no Channel state, being the
		// Contact's and not the Destination's, and the Channel states name no Contact.
		out = append(out, layer{reason: skipreason.ControlGroup, blocks: inOpenControlGroup(r)})
	}
	unconfirmed := sql.NotExists(match(r, confirmations, channel, mode.confirms()))
	switch channel {
	case channels.Telegram:
		// A Binding is the opt-in of a Channel of Bindings: there is no Confirmation to ask for.
		return out
	case channels.SMS, channels.WhatsApp:
		// A text asks for a Confirmation always (ADR 0077): the Workspace's verified address rule
		// is about email only. It takes the layer below.
	case channels.Email:
		return append(out, layer{
			reason: skipreason.NoConfirmation,
			state:  StateNeedsConfirmation,
			blocks: sql.And(r.dataSource, unconfirmed),
		}, layer{
			reason: skipreason.AddressNotVerified,
			state:  StateNotVerified,
			blocks: sql.And(requiresVerified(r), sql.Not(r.verified(mode))),
		})
	}
	// A Channel that asks for a Confirmation always: sms, and one no case names yet, closed until its
	// rule is written.
	return append(out, layer{reason: skipreason.NoConfirmation, state: StateNeedsConfirmation, blocks: unconfirmed})
}

// stands is the opt-outs that stop a message of the mode: all of them, but a captured message is not
// stopped by one the person returned from through a Captured message's link.
func (m Mode) stands() func(sub *sql.Selector) *sql.Predicate {
	return func(sub *sql.Selector) *sql.Predicate {
		if !m.captured {
			// raw sql: ent has no predicate that is true, and this one restricts nothing
			return sql.P(func(b *sql.Builder) { b.WriteString("TRUE") })
		}
		return sql.EQ(sub.C(unsubscribe.FieldReturnedByCapture), false)
	}
}

// confirms is the Confirmations that count for a message of the mode: one given through a Captured
// message's link counts only for a captured message.
func (m Mode) confirms() func(sub *sql.Selector) *sql.Predicate {
	return func(sub *sql.Selector) *sql.Predicate {
		if m.captured {
			// raw sql: ent has no predicate that is true, and this one restricts nothing
			return sql.P(func(b *sql.Builder) { b.WriteString("TRUE") })
		}
		return sql.EQ(sub.C(confirmation.FieldCaptured), false)
	}
}

// verifies is that a contacts row, whose columns column names, holds a Verified address for a message
// of the mode: one verified through a Captured message's link is such only for a captured message. It
// is emailverification.Verification.CountsFor in SQL, which decides the same of one Contact.
func (m Mode) verifies(column func(string) string) *sql.Predicate {
	verified := sql.NotNull(column(contact.FieldEmailVerifiedAt))
	if m.captured {
		return verified
	}
	return sql.And(verified, sql.EQ(column(contact.FieldEmailVerifiedCaptured), false))
}

// match builds SELECT id FROM store WHERE workspace/destination/channel equal the
// ref [AND extraCol = extraVal]. Columns of the store's own table are qualified
// eagerly; the ref (outer) side is rendered lazily so the dialect is applied.
func match(r ref, st store, channel channels.Channel, where ...func(sub *sql.Selector) *sql.Predicate) *sql.Selector {
	sub := sql.Select(st.id).From(sql.Table(st.table))
	conds := make([]*sql.Predicate, 0, 3+len(st.liveWhenNull)+len(where))
	conds = append(conds,
		r.inWorkspace(func() string { return sub.C(st.workspace) }),
		// The same correlation, on the destination: on sms by the number or, once its Contact was
		// erased, by its hash, so an erased person's refusal holds when the number comes back.
		destkey.Match(channel, func() string { return sub.C(st.destination) }, r.destination),
		sql.EQ(sub.C(st.channel), string(channel)),
	)
	for _, col := range st.liveWhenNull {
		conds = append(conds, sql.IsNull(sub.C(col)))
	}
	for _, w := range where {
		conds = append(conds, w(sub))
	}
	return sub.Where(sql.And(conds...))
}

// fromSource matches the opt-outs of the Sending source src: its kind, and the Automation of an
// `automation` source, the Topic of a `topic` one, or none of any other.
func fromSource(src sendingsource.Source) func(sub *sql.Selector) *sql.Predicate {
	return func(sub *sql.Selector) *sql.Predicate {
		kind := sql.EQ(sub.C(unsubscribe.FieldSendingSource), string(src.Kind()))
		if id, ok := src.AutomationID(); ok {
			return sql.And(kind, sql.EQ(sub.C(unsubscribe.FieldAutomationID), id), sql.IsNull(sub.C(unsubscribe.FieldTopicID)))
		}
		if id, ok := src.TopicID(); ok {
			return sql.And(kind, sql.IsNull(sub.C(unsubscribe.FieldAutomationID)), sql.EQ(sub.C(unsubscribe.FieldTopicID), id))
		}
		return sql.And(kind, sql.IsNull(sub.C(unsubscribe.FieldAutomationID)), sql.IsNull(sub.C(unsubscribe.FieldTopicID)))
	}
}

// isDataSource is that a Data source made the Contact of a contacts row, whose columns column names.
func isDataSource(column func(string) string) *sql.Predicate {
	return sql.EQ(column(contact.FieldCreatedVia), string(createdvia.DataSource))
}

// emailContact is that the Workspace of r has a Contact with the email address of r for which holds is
// true: what an Audience reads of its own row, for a one-address Check. An address of no Contact has
// none, so it is no Verified address.
func emailContact(r ref, holds func(column func(string) string) *sql.Predicate) *sql.Predicate {
	table := sql.Table(contact.Table)
	sub := sql.Select(table.C(contact.FieldID)).From(table)
	return sql.Exists(sub.Where(sql.And(
		holds(table.C),
		r.inWorkspace(func() string { return table.C(contact.FieldWorkspaceID) }),
		// raw sql: the destination may be a bound value or a correlated column.
		sql.P(func(b *sql.Builder) { b.WriteString(table.C(contact.FieldEmail)).WriteString(" = "); r.destination(b) }),
	)))
}

// requiresVerified is that the Workspace of r sends marketing email only to a Verified address (ADR
// 0428). It is an EXISTS, not a scalar subquery: Postgres runs an EXISTS correlated on the outer
// workspace column as one hashed lookup of the Workspaces with the rule on, where a scalar subquery
// reruns for every row of an Audience.
func requiresVerified(r ref) *sql.Predicate {
	sub := sql.Select(workspace.FieldID).From(sql.Table(workspace.Table))
	return sql.Exists(sub.Where(sql.And(
		r.inWorkspace(func() string { return sub.C(workspace.FieldID) }),
		sql.EQ(sub.C(workspace.FieldRequireVerifiedAddress), true),
	)))
}

// destinationOf is raw as a stored Destination on the Channel is keyed: an email address in its
// Email case whichever form it was given in (ADR 0244), another Channel's trimmed. An email string
// that is no address is matched as typed, lower-cased, and "" is none.
func destinationOf(channel channels.Channel, raw string) string {
	switch channel {
	case channels.Email:
		if address, err := emailaddress.Parse(raw); err == nil {
			return address.String()
		}
		return strings.ToLower(strings.TrimSpace(raw))
	case channels.SMS, channels.WhatsApp, channels.Telegram:
	}
	return strings.TrimSpace(raw)
}
