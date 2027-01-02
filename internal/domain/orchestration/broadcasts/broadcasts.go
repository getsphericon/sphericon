// Package broadcasts owns the Broadcast send/schedule state machine (ADR 0016):
// draft -> scheduled -> sending and clearing a schedule; the claim and the send job it
// needs are one transaction. Every surface that sends or schedules a Broadcast
// (the /ui SPA today, /api and MCP next) calls it; none re-implements a
// transition. Handlers stay thin adapters: scope check, call, map errors.
//
// Every Broadcast status write goes through the transition table in status.go (ADR 0046):
// a stateless table with a compare-and-swap write, so an illegal move is
// lifecycle.ErrInvalidTransition. Delivery owns the rest of the lifecycle: plan, pace, send
// one recipient through Outbound send (ADR 0015), give up, finalize. It also decides what each
// run of a send job comes to (RunQueued, DeliverRecipient): done, a wait, a retry or a give-up on
// the last attempt (ADR 0111). The queue adapter (river) only
// turns that outcome (jobrun.Outcome) into its own snooze or retry.
package broadcasts

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/riverqueue/river"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/broadcast"
	"github.com/getsphericon/sphericon/ent/broadcastrecipient"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/condition"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/domain/contacts/segments"
	"github.com/getsphericon/sphericon/internal/domain/contacts/topics"
	"github.com/getsphericon/sphericon/internal/domain/content/brandkits"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/stateless/splitsettings"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/domain/sending/knownhosts"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/domain/sending/reputation"
	"github.com/getsphericon/sphericon/internal/domain/sending/sendingdomains"
	"github.com/getsphericon/sphericon/internal/domain/sending/sendingdomains/domaincheck"
	"github.com/getsphericon/sphericon/internal/domain/sending/sendingwindow"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/orchestrationevents"
	"github.com/getsphericon/sphericon/internal/kernel/bounds/broadcastsbounds"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"
	"github.com/getsphericon/sphericon/libs/calendar/localcalendar"
	"github.com/getsphericon/sphericon/libs/calendar/localspan"
)

var (
	// ErrNotFound: no such Broadcast in this Workspace.
	ErrNotFound = validation.NotFound("broadcasts: broadcast not found", i18n.ErrorsBroadcastNotFound)
	// ErrNotSendable: the Broadcast is past draft/scheduled (sending, sent, failed, cancelled), a
	// state that takes no send or schedule (409).
	ErrNotSendable = validation.Conflict("broadcasts: broadcast is not a draft or scheduled", i18n.ErrorsBroadcastNotSendable)
	// ErrNotArchivable: a scheduled or sending Broadcast is work in flight, Live use of itself
	// (ADR 0099), so it is not archived.
	ErrNotArchivable = validation.Conflict("broadcasts: a scheduled or sending broadcast cannot be archived", i18n.ErrorsBroadcastNotArchivable)
	// ErrArchived: the Broadcast is archived, so it is read-only to its owner until it is
	// unarchived (ADR 0100).
	ErrArchived = validation.Conflict("broadcasts: broadcast is archived", i18n.ErrorsBroadcastArchived).Coded(validation.CodeArchived)
	// ErrNotSending: only a sending Broadcast is cancelled (ADR 0150); a draft, a scheduled one and
	// a finished one (sent, failed, cancelled) are not.
	ErrNotSending = validation.Conflict("broadcasts: broadcast is not sending", i18n.ErrorsBroadcastNotSending)
	// ErrScheduleRequired refuses a missing schedule before dispatching to its variant.
	ErrScheduleRequired = validation.RefuseField(fieldname.Schedule, "broadcasts: schedule is required", i18n.ErrorsBroadcastScheduleRequired).Coded(validation.CodeRequired)
	// ErrNotScheduled: the Broadcast is not scheduled, so there is no schedule to clear (409).
	ErrNotScheduled = validation.Conflict("broadcasts: broadcast is not scheduled", i18n.ErrorsBroadcastNotScheduled)
)

// Queue is the river queue of the send jobs. A single blast queues a job for each recipient, a few at a
// time (ADR 0398); keeping them off the default queue stops a large broadcast from starving automation steps and
// welcome emails (the same isolation jobkind.QueueWebhooks gives outbound webhooks).
const Queue = "broadcasts"

// RecipientAttempts is how many attempts a recipient's send job is given: the last failed one
// gives the recipient up (Delivery.DeliverRecipient), and its failure stays on the recipient's
// row. A hard bounce does not recover, so a runner's default retry budget would only hold the
// Broadcast in sending; the runner's recipient job args carry this many attempts.
const RecipientAttempts = 3

// SendArgs is the fan-out (plan) job payload: which Broadcast to dispatch. The worker plans
// the audience and queues the first of its recipient jobs, so no single job carries the whole send.
type SendArgs struct {
	jobkind.Workspace

	BroadcastID int64 `json:"broadcast_id"`
	// ScheduledAt is the time a delayed job was queued for; nil for an immediate send.
	ScheduledAt *time.Time `json:"scheduled_at,omitempty"`
	// Resume is the wake of a Continue (ADR 0269): the job schedules the sends of the Recipients the
	// Broadcast has and plans no audience.
	Resume bool `json:"resume,omitempty"`
	// Release is the wake of a pick (ADR 0152): the job schedules the sends of the rest the pick gave a
	// place in the backlog, and plans no audience.
	Release bool `json:"release,omitempty"`
}

func (SendArgs) Kind() string { return "send_broadcast" }

// InsertOpts puts the plan job in the broadcasts queue, with its recipients' sends.
func (SendArgs) InsertOpts() river.InsertOpts { return river.InsertOpts{Queue: Queue} }

// Module is the Broadcast send/schedule state machine. It holds no client: every
// call receives the Workspace-scoped client (ADR 0017) built by the entry point, so
// the module writes no Workspace predicate and cannot name another Workspace.
type Module struct {
	now func() time.Time
	bus *events.Bus
	out *outboundmessages.Module
	// revenues reads what a Variant earned, which the pick at a Split test's end compares on revenue.
	revenues *orders.Revenues
	// kits reads the Brand kit, whose style an email Broadcast made without one takes (ADR 0218).
	kits *brandkits.Module
	// audiences resolves the Contacts a plan takes.
	audiences audiences
	// windows reads the Sending window an audience would meet (OutsideWindow).
	windows *sendingwindow.Module
	// hosts marks the hosts a review lists new and makes those of a confirmed claim known.
	hosts *knownhosts.Module
	// rates reads the busiest day of a Sending domain, the measure a jump in volume is judged by (ADR 0272).
	rates *reputation.Module
	// segments and topics are the owners of the rows a Broadcast points at: their Get and RefuseArchived
	// decide which one new work takes.
	segments *segments.Module
	topics   *topics.Module
}

// New builds the Broadcast authoring and arming operations. The bus runs a claim and its
// send job in one transaction, and out supplies the Send route. The conditions module
// resolves an audience and a Segment's Condition, and reads the Event and Order tests from the sets
// it was made to (ADR 0347).
func New(bus *events.Bus, out *outboundmessages.Module, conditions *condition.Module, owners ArmingOwners, now func() time.Time) *Module {
	return &Module{now: now, bus: bus, out: out, revenues: orders.NewRevenues(bus), kits: brandkits.New(), audiences: newAudiences(bus, out, conditions), windows: sendingwindow.New(), hosts: owners.Hosts, rates: owners.Rates, segments: owners.Segments, topics: topics.New(now)}
}

// ArmingOwners are the modules whose reads arming a Broadcast applies: the hosts a
// review lists new, the busiest day of a Sending domain, and the Segments of an audience.
type ArmingOwners struct {
	Hosts    *knownhosts.Module
	Rates    *reputation.Module
	Segments *segments.Module
}

// Send moves a draft or scheduled Broadcast to sending (dropping any schedule) and queues
// its send job in the same transaction: either both happen or neither does. revision is the one of
// what the sender was shown (ADR 0119): a Broadcast that moved past it is ErrRevisionChanged and
// nothing is sent, so a send never carries content the person has not seen. Sending arms the send
// as Schedule does (ADR 0233), counting no Recipients: an email Broadcast of a Workspace with no
// postal address is refused with outboundmessages.ErrPostalAddressRequired (ADR 0156), a Send route
// that cannot send with outboundmessages.ErrRouteHeld, a From on no verified Sending domain with
// ErrFromNotVerified, and content its Channel cannot send with ErrTextBlank or ErrTextTooLong.
func (m *Module) Send(ctx context.Context, s *scoped.Scoped, id, revision int64) (*ent.Broadcast, error) {
	if err := m.checkTemplate(ctx, s, id, revision); err != nil {
		return nil, err
	}
	claim := sendClaim{module: m, id: id, revision: revision, trigger: triggerSend, write: clearSchedule}
	return claim.commit(ctx, s, nil, m.armable)
}

// Schedule moves a draft or scheduled Broadcast to scheduled at the input's ScheduledAt and queues a
// delayed job in the same transaction. Scheduling arms the send, so a Broadcast whose Send route cannot
// send (its Integration is disabled or archived, or the Workspace has no default) is refused with
// outboundmessages.ErrRouteHeld and stays as it was; a route that stops sending after it holds the plan.
// An email Broadcast of a Workspace with no postal address is refused as Send refuses it. The
// input's Revision is the one of what the person scheduling was shown, as for Send. The answer carries the Recipients
// the Broadcast would take at that moment (ADR 0149), counted in the claim's transaction on the
// version it has just pinned, so a Broadcast whose audience cannot be resolved is not scheduled
// (ErrAudienceUncountable).
func (m *Module) Schedule(ctx context.Context, s *scoped.Scoped, id int64, in ScheduleInput) (Scheduled, error) {
	var recipients AudienceCount
	counted := func(ctx context.Context, l *scoped.WorkspaceLocked, b *ent.Broadcast) error {
		if err := m.armable(ctx, l, b); err != nil {
			return err
		}
		n, err := m.audienceCount(ctx, l.Scope(), b, false)
		recipients = n
		return uncountable(err)
	}
	if lo.IsNil(in.Schedule) {
		return Scheduled{}, ErrScheduleRequired
	}
	armed, err := in.Schedule.arm(m.now())
	if err != nil {
		return Scheduled{}, err
	}
	when := armed.runAt
	if err := m.checkTemplate(ctx, s, id, in.Revision); err != nil {
		return Scheduled{}, err
	}
	claim := sendClaim{module: m, id: id, revision: in.Revision, trigger: triggerSchedule, write: armed.write}
	b, err := claim.commit(ctx, s, &when, counted)
	if err != nil {
		return Scheduled{}, err
	}
	return Scheduled{Broadcast: b, AudienceCount: recipients}, nil
}

// ScheduleInput is how Schedule arms a Broadcast to send and the revision of what the person
// scheduling it was shown (ADR 0119).
type ScheduleInput struct {
	Revision int64
	Schedule Schedule
}

// Schedule is what a Broadcast is armed by (ADR 0157): a sum type sealed in this package, so a
// caller can only build the forms it offers: the Moment and the LocalTime.
type Schedule interface {
	// arm checks the schedule against now, the Instance's clock, and gives what it writes.
	arm(now time.Time) (armed, error)
	// start is the moment the send starts by this schedule.
	start() (time.Time, error)
}

// armed is a Schedule that holds at the moment it was checked: when the plan job runs (what
// `scheduled_at` stores) and the columns the schedule writes with the status.
type armed struct {
	runAt time.Time
	write update
}

// clearSchedule drops every column of a schedule: Send now and Unschedule write it.
func clearSchedule(u *scoped.BroadcastScopedUpdate) {
	u.ClearScheduledAt()
	clearLocalTime(u)
}

// clearLocalTime drops the columns only a Local-time schedule has, which a moment replaces it with.
func clearLocalTime(u *scoped.BroadcastScopedUpdate) {
	u.ClearLocalDate()
	u.ClearLocalTime()
}

// Moment is the Schedule of one instant.
type Moment struct{ At time.Time }

func (m Moment) arm(time.Time) (armed, error) {
	return armed{runAt: m.At, write: func(u *scoped.BroadcastScopedUpdate) {
		clearLocalTime(u)
		u.SetScheduledAt(m.At)
	}}, nil
}

func (m Moment) start() (time.Time, error) { return m.At, nil }

// LocalTime is the Schedule of a local time of day on a date, reached in each Recipient's time zone
// (ADR 0157). The send starts when the time comes in UTC+14 and ends when it comes in UTC-12
// (localspan): a Broadcast scheduled so stores the span's start as `scheduled_at`, which is when its
// plan runs, and the date and the time beside it.
type LocalTime struct {
	Date localcalendar.Date
	// Time is the local time of day, `HH:MM`.
	Time string
}

// Span is when the local time comes in the first zone to reach it and in the last (localspan.Of): the
// `startsAt` and `endsAt` the Broadcast's resource shows.
func (l LocalTime) Span() (localspan.Span, error) {
	return localspan.Of(l.Date, l.Time)
}

func (l LocalTime) start() (time.Time, error) {
	span, err := l.Span()
	return span.Start, err
}

// check refuses a time that is of no shape the contract allows, unless a caller built it by hand, on
// the field it was given at.
func (l LocalTime) check() error {
	_, err := validation.ParseMoment(validation.Nested(fieldname.Schedule, fieldname.Time), localspan.Value(l.Date, l.Time), time.UTC)
	return err
}

// localTimeOf is the Local-time schedule a Broadcast is armed by, if it is.
func localTimeOf(b *ent.Broadcast) (LocalTime, bool) {
	if b.LocalDate == nil || b.LocalTime == nil {
		return LocalTime{}, false
	}
	return LocalTime{Date: localcalendar.DateOf(*b.LocalDate), Time: *b.LocalTime}, true
}

// ScheduleOf is the Schedule a Broadcast is armed by, nil while it has none.
func ScheduleOf(b *ent.Broadcast) Schedule {
	if b.ScheduledAt == nil {
		return nil
	}
	if l, ok := localTimeOf(b); ok {
		return l
	}
	return Moment{At: *b.ScheduledAt}
}

// LocalSchedule is a schedule as the frontend names it (ADR 0206, ADR 0157): a moment as a local date
// and time on the Workspace's clock, or a local time in each Recipient's zone. The zero value is
// none: now.
type LocalSchedule struct {
	// At is the local date and time of a moment, `YYYY-MM-DDTHH:MM`.
	At string
	// LocalTime is the Local-time schedule, instead of At.
	LocalTime *LocalTime
}

// None reports that no schedule is named: the Broadcast would go out now.
func (l LocalSchedule) None() bool { return l.At == "" && l.LocalTime == nil }

// resolve reads the schedule on the Workspace's clock, whose time zone is workspaceZone (nil: none
// is set): the Moment its local date and time names, or the LocalTime, refused on its field when it
// is of no shape.
func (l LocalSchedule) resolve(workspaceZone *string) (Schedule, error) {
	if l.LocalTime != nil {
		if err := l.LocalTime.check(); err != nil {
			return nil, err
		}
		return *l.LocalTime, nil
	}
	at, err := onWorkspaceClock(validation.Nested(fieldname.Schedule, fieldname.At), l.At, workspaceZone)
	if err != nil {
		return nil, err
	}
	return Moment{At: at}, nil
}

func (l LocalTime) arm(now time.Time) (armed, error) {
	if err := l.check(); err != nil {
		return armed{}, err
	}
	span, err := l.Span()
	if err != nil {
		return armed{}, err
	}
	if !now.Before(span.Start) {
		return armed{}, ErrLocalTimePassed.With(i18n.Msg(i18n.ReasonsLocalTimeEarliest, map[string]any{"Time": l.Time, "Date": l.earliestDate(now).String()}))
	}
	return armed{runAt: span.Start, write: func(u *scoped.BroadcastScopedUpdate) {
		u.SetScheduledAt(span.Start)
		u.SetLocalDate(l.Date.Midnight())
		u.SetLocalTime(l.Time)
	}}, nil
}

// earliestDate is the first date the time of day can still be scheduled on at now: the first whose
// span has not started. The span starts at most 14 hours into the date before the date, so a date
// within three days of now's UTC date is found.
func (l LocalTime) earliestDate(now time.Time) localcalendar.Date {
	date := localcalendar.DateOf(now.UTC()).AddDays(-1)
	for {
		span, err := localspan.Of(date, l.Time)
		if err != nil || now.Before(span.Start) {
			return date
		}
		date = date.AddDays(1)
	}
}

// Scheduled is a Broadcast Schedule has armed and the Recipients it would take at that moment: the
// count at Schedule, not a promise, since its Recipients are resolved when it sends (ADR 0065).
type Scheduled struct {
	AudienceCount

	Broadcast *ent.Broadcast
}

// armable refuses a claimed Broadcast that cannot go out as written, with the first of the refusals
// armingRules lists.
func (m *Module) armable(ctx context.Context, l *scoped.WorkspaceLocked, b *ent.Broadcast) error {
	for _, check := range m.armingRules(ctx, l.Scope(), b, func(in outboundmessages.ArmingChecksInput) []func() error { return m.out.ArmingChecks(ctx, l, in) }) {
		if err := check(); err != nil {
			return err
		}
	}
	return nil
}

// armingRules are what refuses a claimed Broadcast that cannot go out as written, in the order
// Schedule meets them: its Workspace has no postal address for an email's footer or no Consent
// statement where one is required (ADR 0268), its Send route cannot send, its Topic was archived
// since it was chosen (ADR 0276), its From is on no verified Sending domain (ADR 0233), or its
// content breaks its Channel's written-length rule. Sending's own checks are
// outboundmessages.Module.ArmingChecks, the Topic's sits between them. Schedule and Send stop at
// the first; the review gathers them all (ADR 0272), so one rule decides each refusal and the two
// cannot drift. The Workspace is read in the claim's transaction, under the Workspace lock a
// clearing of the postal address takes too.
func (m *Module) armingRules(ctx context.Context, ts *scoped.Scoped, b *ent.Broadcast, checks func(outboundmessages.ArmingChecksInput) []func() error) []func() error {
	topic := func() error { return m.requireKeptTopic(ctx, ts, b) }
	unsubscribe := func() error { return m.requireSMSUnsubscribe(ctx, ts, b) }
	content, err := contentOf(b)
	if err != nil {
		return []func() error{func() error { return err }}
	}
	rules := fromRefusals(checks(outboundmessages.ArmingChecksInput{Content: content, IntegrationID: b.IntegrationID, Between: []func() error{topic}}))
	switch b.Channel {
	case channels.Email, channels.Telegram, channels.SMS:
		rules = append(rules, func() error { return checkWritten(b) })
	case channels.WhatsApp: // The template's check says what is missing (checkTemplate).
	}
	return append(rules, unsubscribe, func() error { return requireSplitTest(b) })
}

// fromRefusals are checks that answer a From on no verified Sending domain as fromRefusal does.
func fromRefusals(checks []func() error) []func() error {
	return lo.Map(checks, func(check func() error, _ int) func() error {
		return func() error { return fromRefusal(check()) }
	})
}

func (m *Module) requireSMSUnsubscribe(ctx context.Context, s *scoped.Scoped, b *ent.Broadcast) error {
	switch b.Channel {
	case channels.Email, channels.Telegram, channels.WhatsApp:
		return nil
	case channels.SMS:
		variants, err := variantsOf(b)
		if err != nil {
			return err
		}
		for i, v := range variants {
			err = m.out.CheckSMSUnsubscribe(ctx, s, b.IntegrationID, lo.FromPtr(v.Text))
			if refusal, ok := errors.AsType[*validation.RefusalError](err); ok {
				return refusal.On(validation.Nested(variantAtIndex(i), fieldname.Text))
			}
			if err != nil {
				return err
			}
		}
		return nil
	}
	return nil
}

// fromRefusal answers sending's refusal of a From on no verified Sending domain with the From save
// check's own refusal on its From field (ADR 0233, ADR 0010); every other answer is sending's own.
func fromRefusal(err error) error {
	if unverified, ok := errors.AsType[*domaincheck.UnverifiedFromError](err); ok {
		return ErrFromNotVerified.With(i18n.Raw(unverified.Address))
	}
	return err
}

// checkTemplate refuses to arm a WhatsApp Broadcast whose template Meta does not offer as written
// (outboundmessages.Module.CheckWhatsAppTemplate). It runs before the claim, since it calls Meta and
// the claim holds the Workspace's lock. A Broadcast the claim would refuse for where it stands is
// left to the claim.
func (m *Module) checkTemplate(ctx context.Context, s *scoped.Scoped, id, revision int64) error {
	b, err := m.Get(ctx, s, id)
	if errors.Is(err, ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	if b.ArchivedAt != nil || b.Revision != revision || b.SendState != sendstate.Draft && b.SendState != sendstate.Scheduled {
		return nil
	}
	return m.templateRefusal(ctx, s, b)
}

// templateRefusal is why the template of the WhatsApp Broadcast b refuses it, on its Variant's
// content; nil for another Channel.
func (m *Module) templateRefusal(ctx context.Context, s *scoped.Scoped, b *ent.Broadcast) error {
	contents, err := contentsOf(b)
	if err != nil {
		return err
	}
	for i, content := range contents {
		written, ok := content.(outboundmessages.WhatsAppContent)
		if !ok {
			return nil
		}
		_, err = m.out.CheckWhatsAppTemplate(ctx, s, b.IntegrationID, written)
		if refusal, ok := errors.AsType[*validation.RefusalError](err); ok {
			return refusal.On(validation.Nested(variantAtIndex(i), fieldname.Content))
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// checkWritten is the content's own rule at Schedule (Content.CheckWritten, ADR 0078), the one an
// Automation's Publish applies to its send steps: content with nothing to send is ErrTextBlank,
// a text over its Channel's limit as written ErrTextTooLong.
func checkWritten(b *ent.Broadcast) error {
	contents, err := contentsOf(b)
	if err != nil {
		return err
	}
	for i, content := range contents {
		err = content.CheckWritten()
		at := validation.Nested(variantAtIndex(i), fieldname.Text)
		switch {
		case err == nil:
		case errors.Is(err, outboundmessages.ErrNothingToSend):
			return ErrTextBlank.On(at)
		default:
			return ErrTextTooLong.On(at).With(validation.TextOf(err))
		}
	}
	return nil
}

// Unschedule returns a scheduled Broadcast to draft and drops its schedule. The
// delayed job stays queued; when it fires it finds a draft and does nothing. Anything but a
// scheduled Broadcast is ErrNotScheduled.
func (m *Module) Unschedule(ctx context.Context, s *scoped.Scoped, id int64) (*ent.Broadcast, error) {
	err := tableOn(m.bus, m.segments).fire(ctx, s, id, change{trigger: triggerUnschedule}, m.now(), clearSchedule)
	if err != nil {
		return nil, err
	}
	return load(ctx, s, id)
}

// Cancelled is what Cancel did: the cancelled Broadcast and how many of its Recipients it left
// unsent.
type Cancelled struct {
	Broadcast *ent.Broadcast
	// Unsent counts the Recipients with no Outbound message when Cancel landed: none is created for
	// them afterwards. A message already claimed goes out and is not counted, unless it still waits for its
	// slot under a Provider limit (ADR 0409).
	Unsent int
}

// Cancel ends a sending Broadcast, held or not, in cancelled (ADR 0150): a compare-and-swap on the
// status alone, which drops its hold reason. From then on no Recipient without an Outbound message
// gets one: the plan refuses a cancelled Broadcast and stops if the move overtakes it, and a send
// job's claim or failure is withdrawn once it sees the move (Delivery.SendRecipient). A message
// handed over before Cancel can finish. A content Hold also freezes claims that have yet to
// reach hand-over (ADR 0290). Anything but a sending Broadcast is ErrNotSending. Read the Unsent
// count after the move from the Recipients already placed by its plan.
func (m *Module) Cancel(ctx context.Context, s *scoped.Scoped, id int64) (Cancelled, error) {
	err := tableOn(m.bus, m.segments).fire(ctx, s, id, change{trigger: triggerCancel}, m.now(), func(u *scoped.BroadcastScopedUpdate) {
		u.SetCancelledAt(m.now()).ClearHoldReason()
	})
	if err != nil {
		return Cancelled{}, err
	}
	unsent, err := s.BroadcastRecipient().Query().
		Where(broadcastrecipient.BroadcastID(id), leftUnsent()).
		Count(ctx)
	if err != nil {
		return Cancelled{}, err
	}
	b, err := m.Get(ctx, s, id)
	if err != nil {
		return Cancelled{}, err
	}
	return Cancelled{Broadcast: b, Unsent: unsent}, nil
}

type sendClaim struct {
	module       *Module
	id, revision int64
	trigger      trigger
	write        update
}

// commit makes a move out of draft or scheduled through the transition table and queues the
// send job (at `at`, nil for as soon as possible) in the same transaction. The write is a
// compare-and-swap on the status, so two racing requests cannot both win, and a job that
// cannot be queued rolls the claim back with it. The claim approves the Broadcast's authors (ADR
// 0132): its next review starts from who writes after it; a claim by a User in their session also
// makes the hosts its messages reach known. check, when given, may refuse the claimed
// Broadcast after the move, which rolls the move back. An archived Broadcast is read-only and is
// ErrArchived, one past draft and scheduled ErrNotSendable, and one that moved past revision
// ErrRevisionChanged (ADR 0119). A claimed
// Broadcast is Live use, so the claim
// holds the Workspace's lock (ADR 0099): a removal that checks for Live use waits for it, or it for
// the removal, and the one that waits reads what the other committed.
func (c sendClaim) commit(ctx context.Context, s *scoped.Scoped, at *time.Time, check func(context.Context, *scoped.WorkspaceLocked, *ent.Broadcast) error) (*ent.Broadcast, error) {
	var claimed *ent.Broadcast
	err := c.module.bus.WithinWorkspaceLockTx(ctx, s, func(wl *scoped.WorkspaceLocked) error {
		if err := c.arm(ctx, wl); err != nil {
			return err
		}
		ts := wl.Scope()
		var err error
		if claimed, err = getWithVariants(ctx, ts, c.id); err != nil {
			return err
		}
		if check != nil {
			if err := check(ctx, wl, claimed); err != nil {
				return err
			}
		}
		if err := c.module.approve(ctx, ts, c.id); err != nil {
			return err
		}
		hosts, err := hostsOf(claimed)
		if err != nil {
			return err
		}
		if err := c.module.hosts.Confirm(ctx, ts, hosts); err != nil {
			return err
		}
		var opts *river.InsertOpts
		if at != nil {
			opts = &river.InsertOpts{ScheduledAt: *at}
		}
		if err := c.module.bus.EnqueueIn(ctx, wl, SendArgs{WorkspaceID: ts.WorkspaceID(), BroadcastID: c.id, ScheduledAt: at}, opts); err != nil {
			return err
		}
		return c.module.out.RecordMarketingArmedIn(ctx, wl, claimed.Channel)
	})
	if err != nil {
		return nil, err
	}
	return claimed, nil
}

// arm moves the Broadcast out of draft or scheduled by its trigger, the move that makes it Live use, so it
// takes the Workspace's lock (ADR 0108). The move lands only on a Broadcast that is not archived
// (ADR 0109) and still at the requested revision (ADR 0119): the table names each refusal (ErrArchived,
// ErrNotSendable, ErrRevisionChanged, in that order), and the write fences both again.
func (c sendClaim) arm(ctx context.Context, wl *scoped.WorkspaceLocked) error {
	fenced := func(u *scoped.BroadcastScopedUpdate) {
		u.Where(broadcast.ArchivedAtIsNil(), broadcast.Revision(c.revision))
		if c.write != nil {
			c.write(u)
		}
	}
	return tableOn(c.module.bus, c.module.segments).fire(ctx, wl.Scope(), c.id, change{trigger: c.trigger, revision: &c.revision}, c.module.now(), fenced)
}

// --- Authoring (ADR 0016): drafts, Segment, report ---

var (
	// ErrNotDraft: the Broadcast is past draft (scheduled, sending, sent, failed, cancelled) and
	// can no longer be edited or re-targeted through the authoring surface.
	ErrNotDraft = validation.Conflict("broadcasts: broadcast is not a draft", i18n.ErrorsBroadcastNotDraft)
	// ErrRevisionChanged: the edit, Send or Schedule was made on a revision the Broadcast has moved
	// past (ADR 0119): someone wrote it since the client read it. Nothing is written or sent.
	ErrRevisionChanged = validation.Conflict("broadcasts: broadcast changed since it was read", i18n.ErrorsBroadcastRevisionChanged).Coded(validation.CodeRevisionChanged)
	// ErrSegmentNotFound: the Segment does not exist in this Workspace.
	ErrSegmentNotFound = validation.Refuse("broadcasts: segment not found", i18n.ErrorsBroadcastSegmentNotFound)
	// ErrLocalTimePassed: a Local-time schedule's time has already come in UTC+14, the first time zone
	// to reach it (ADR 0157), so some zone would be sent late or skipped. Its detail names the earliest
	// date the time of day can still take.
	ErrLocalTimePassed = validation.Conflict("broadcasts: the local time has already come in the first time zone", i18n.ErrorsBroadcastLocalTimePassed).Coded(validation.CodeLocalTimePassed)
	// ErrAudienceUncountable: Schedule cannot count the Recipients of the Broadcast (ADR 0149), since
	// the Condition of the version it pinned no longer compiles (ErrNoAudience). Its plan would fail it, so it is
	// not scheduled; the refusal names the reason.
	ErrAudienceUncountable = validation.Refuse("broadcasts: the audience cannot be counted", i18n.ErrorsBroadcastAudienceUncountable)
	// ErrAudienceNotChosen: a draft leaves draft, or is reviewed to, before its Segment is chosen
	// (ADR 0149). It is not scheduled or sent: it names nobody. The refusal names the Broadcast's
	// segmentId even where the request carries none (Send, Schedule, the review), so the editor
	// places it on its field (ADR 0203).
	ErrAudienceNotChosen = validation.RefuseField(fieldname.SegmentID, "broadcasts: the audience is not chosen", i18n.ErrorsBroadcastAudienceNotChosen)
	// ErrSegmentArchived: a draft leaving draft, or a write that sets the Segment, names an archived
	// Segment, which takes no part in new work (ADR 0100); the refusal names it, under segmentId as
	// ErrAudienceNotChosen.
	ErrSegmentArchived = validation.RefuseField(fieldname.SegmentID, "broadcasts: segment archived", i18n.ErrorsBroadcastSegmentArchived)
	// ErrTopicNotFound: the Topic does not exist in this Workspace; the refusal names it, under topicId.
	ErrTopicNotFound = validation.RefuseField(fieldname.TopicID, "broadcasts: topic not found", i18n.ErrorsBroadcastTopicNotFound)
	// ErrTopicArchived: a write that sets the Topic names an archived one, or a draft that has one is
	// scheduled or sent: an archived Topic takes no new sender (ADR 0276). The refusal names it, under
	// topicId, which the editor places on its field.
	ErrTopicArchived = validation.RefuseField(fieldname.TopicID, "broadcasts: the topic is archived", i18n.ErrorsBroadcastTopicArchived)
	// ErrIntegrationNotFound: the Integration does not exist in this Workspace or is archived; the
	// refusal names it, under integrationId.
	ErrIntegrationNotFound = validation.RefuseField(fieldname.IntegrationID, "broadcasts: integration not found", i18n.ErrorsBroadcastIntegrationNotFound)
	// ErrFromNotVerified: the From email's domain is not a verified Sending domain of this
	// Workspace (ADR 0010).
	ErrFromNotVerified = validation.RefuseField(fromEmailField, "broadcasts: from email must be on a verified sending domain", i18n.ErrorsBroadcastFromNotVerified)

	// ErrNoChannel: a new Broadcast names no Channel: it has no content to take the shape of.
	ErrNoChannel = validation.Refuse("broadcasts: a broadcast needs a channel", i18n.ErrorsBroadcastNoChannel)
	// ErrChannelFixed: an edit carries content of another Channel than the Broadcast's, which is
	// fixed at creation: a Broadcast is never converted to another Channel (ADR 0080).
	ErrChannelFixed = validation.Refuse("broadcasts: the channel of a broadcast cannot change", i18n.ErrorsBroadcastChannelFixed)
	// ErrTextTooLong: the text of a Telegram Broadcast is over what Telegram takes, so it is not
	// scheduled (ADR 0078). The refusal names the Variant's text even where the request carries none
	// (Send, Schedule, the review), so the editor places it on the text, as ErrAudienceNotChosen
	// (ADR 0203).
	ErrTextTooLong = validation.RefuseField(textField, "broadcasts: the text is too long for Telegram", i18n.ErrorsBroadcastTextTooLong)
	// ErrTextBlank: a Broadcast has nothing to send (a blank text, and on Telegram no image), so it is
	// not scheduled: every recipient's message would fail. It names the text as ErrTextTooLong.
	ErrTextBlank = validation.RefuseField(textField, "broadcasts: the text is blank", i18n.ErrorsBroadcastTextBlank)
	// ErrChannelNoIntegration: an SMS or WhatsApp Broadcast is created in a Workspace with no Integration of its Channel,
	// which nothing could send it through (ADR 0080). An email draft needs none (the System sender
	// takes its Test send, ADR 0041), and a Telegram one is refused only at Schedule.
	ErrChannelNoIntegration = validation.Refuse("broadcasts: the workspace has no integration of the channel", i18n.ErrorsBroadcastChannelNoIntegration)
	// ErrIntegrationOtherChannel: the Integration is of another Channel than the Broadcast's, so
	// it can never send it (ADR 0074).
	ErrIntegrationOtherChannel = validation.Refuse("broadcasts: the integration is of another channel", i18n.ErrorsBroadcastIntegrationOtherChannel)
)

// CreateInput is a new draft Broadcast. A nil field is "not provided": it takes the schema
// default. Content is required: its Channel is the Broadcast's, fixed from then on (ADR 0080).
// SegmentID and IntegrationID reference rows of the same Workspace; the scoped client refuses a
// foreign one with scoped.ErrNotInWorkspace, and the Integration must be of the Broadcast's Channel.
// A nil SegmentID leaves the audience to be chosen later (ADR 0149): Send and Schedule refuse the
// draft with ErrAudienceNotChosen until an edit names its Segment.
type CreateInput struct {
	Name    *string
	Content ContentInput
	// MoreContent is the content of the Variants after the first, which make the Broadcast a Split
	// test (ADR 0152); each is of Content's Channel.
	MoreContent []ContentInput
	// Split is the Split test's settings; a clear and a keep take the defaults.
	Split SplitSettingsPatch
	// TopicID is the Topic the Broadcast belongs to (ADR 0276), nil for none: an opt-out of it stops
	// the Broadcast's email with `broadcasts`. An unknown or archived Topic is refused.
	TopicID       *int64
	SegmentID     *int64
	IntegrationID *int64
}

// UpdateInput is a patch of a draft Broadcast: a field that keeps leaves the stored value, a clear
// drops it. Name cannot be cleared. A cleared SegmentID leaves the audience to be chosen again
// (ADR 0149), and a cleared IntegrationID is the Channel's default. A nil Content keeps the
// content; one of another Channel is ErrChannelFixed.
type UpdateInput struct {
	// Revision is the Broadcast's revision the edit was made on (ADR 0119); nil names none, and
	// the last write wins (ADR 0205).
	Revision *int64
	Name     patch.Field[string]
	Content  ContentPatch
	// Variants, when not nil, is the whole list of the draft's Variants (ADR 0152): a Variant it
	// leaves out is removed. Content is then the part of the content that is the Broadcast's own.
	Variants []VariantEdit
	// Split is the edit of the Split test's settings.
	Split SplitSettingsPatch
	// TopicID is the Topic of the draft (ADR 0276): chosen while it can be edited and fixed with its
	// content, so a clear drops it and a Topic is checked as on Create when it changes.
	TopicID       patch.Field[int64]
	SegmentID     patch.Field[int64]
	IntegrationID patch.Field[int64]
}

// VariantEdit is one entry of the list of a draft's Variants: the edit of the Variant ID names,
// else of the one at its place while no entry names an id, else of a new Variant, which takes its
// Channel's defaults first.
type VariantEdit struct {
	ID      *int64
	Content ContentPatch
}

// fromEmailField is the request field of a Broadcast's From email.
const fromEmailField = fieldname.FromEmail

// textField is the request field of an SMS or a Telegram Broadcast's text, within its Variant.
var textField = variantField(fieldname.Text)

// ErrVariantNotFound refuses an edit that names a Variant the Broadcast does not have.
var ErrVariantNotFound = validation.RefuseField(variantField(fieldname.ID), "broadcasts: the broadcast has no such variant", i18n.ErrorsBroadcastVariantNotFound)

// checkFrom refuses a From email that is no single bare address, or one whose domain is not a verified Sending domain of the Workspace,
// by the same check the send gate uses (ADR 0010); the refusal names the domain. The caller asks
// only when a write sets or changes the From, so a Broadcast held for a domain that lost
// verification stays editable. The Integration plays no part: the identity is independent of it.
// It returns the From in its Email case, domain in ASCII (ADR 0244), which is what is stored.
func checkFrom(ctx context.Context, s *scoped.Scoped, from string) (emailaddress.Address, error) {
	address, err := validation.ParseEmail(fromEmailField, from)
	if err != nil {
		return "", err
	}
	ok, err := sendingdomains.NewVerification().HasFrom(ctx, s, address)
	if err != nil {
		return "", err
	}
	if !ok {
		return "", ErrFromNotVerified.With(i18n.Raw(address.Domain()))
	}
	return address, nil
}

// setsFrom reports whether a write sets a non-empty From other than the stored one (nil on create).
func setsFrom(from *string, stored *emailaddress.Address) bool {
	return from != nil && *from != "" && (stored == nil || stored.String() != *from)
}

// Create makes a draft Broadcast on the Channel of its content. Nothing here schedules or sends.
// The name is held to the name rule (validation.Name), no content is ErrNoChannel, an SMS Broadcast in a Workspace with no
// SMS Integration ErrChannelNoIntegration and an Integration of another Channel
// ErrIntegrationOtherChannel; content that cannot render is emailrender.ErrInvalidContent, and an
// email body is its document's render, stored as it renders.
func (m *Module) Create(ctx context.Context, s *scoped.Scoped, f CreateInput) (*ent.Broadcast, error) {
	// A Broadcast always has a name: one left out is refused as blank.
	name, err := validation.Name(lo.FromPtr(f.Name))
	if err != nil {
		return nil, err
	}
	if f.Content == nil {
		return nil, ErrNoChannel
	}
	channel := f.Content.Channel()
	contents := append([]ContentInput{f.Content}, f.MoreContent...)
	if err := checkVariantCount(len(contents)); err != nil {
		return nil, err
	}
	if lo.ContainsBy(contents, func(c ContentInput) bool { return c.Channel() != channel }) {
		return nil, ErrChannelFixed
	}
	split, err := editedSplit(f.Split, splitsettings.Settings{}, len(contents))
	if err != nil {
		return nil, err
	}
	if err := m.requireIntegration(ctx, s, channel); err != nil {
		return nil, err
	}
	if err := m.CheckRefs(ctx, s, channel, Refs{TopicID: f.TopicID, SegmentID: f.SegmentID, IntegrationID: f.IntegrationID}); err != nil {
		return nil, err
	}
	var created *ent.Broadcast
	err = m.bus.WithinOneEntryTx(ctx, s, func(ts *scoped.Scoped) (*scoped.AuditChange, error) {
		q := ts.Broadcast().Create().
			SetChannel(channel).
			SetName(name).
			SetSendState(sendstate.Draft).
			SetNillableTopicID(f.TopicID).
			SetNillableSegmentID(f.SegmentID).
			SetNillableIntegrationID(f.IntegrationID).
			SetNillableTestShare(split.TestShare).
			SetNillableWinnerMetric(split.WinnerMetric).
			SetNillableTestDuration(split.TestDuration)
		builders := make([]*scoped.BroadcastVariantScopedCreate, len(contents))
		for i, content := range contents {
			written, err := content.write(ctx, m, ts, variantAtIndex(i))
			if err != nil {
				return nil, err
			}
			builders[i] = variantIn(ts, i)
			newDraft{broadcast: q, variant: builders[i]}.set(channel, written)
		}
		var err error
		created, err = q.Save(ctx)
		if err != nil {
			return nil, err
		}
		rows := make([]*ent.BroadcastVariant, len(builders))
		for i, v := range builders {
			if rows[i], err = v.SetBroadcastID(created.ID).Save(ctx); err != nil {
				return nil, err
			}
		}
		userID, err := events.UserOf(ts.Actor())
		if err != nil {
			return nil, err
		}
		return contentChange(created, editedVariants{after: rows}), m.bus.PublishIn(ctx, ts, &orchestrationevents.BroadcastCreated{
			WorkspaceID: created.WorkspaceID, BroadcastID: created.ID, UserID: userID, OccurredAt: created.CreatedAt,
		})
	})
	if err != nil {
		return nil, err
	}
	return load(ctx, s, created.ID)
}

// requireIntegration refuses a Channel that needs an Integration to be written on and has none
// (ErrChannelNoIntegration).
func (m *Module) requireIntegration(ctx context.Context, s *scoped.Scoped, channel channels.Channel) error {
	switch channel {
	case channels.SMS, channels.WhatsApp:
		ok, err := integrations.NewRoutes().HasOn(ctx, s, channel)
		if err == nil && !ok {
			return ErrChannelNoIntegration
		}
		return err
	case channels.Email, channels.Telegram: // No integration check applies.
	}
	return nil
}

// checkVariantCount holds a Broadcast to the Variants the contract allows.
func checkVariantCount(n int) error {
	return validation.Items(fieldname.Variants, n, broadcastsbounds.BroadcastVariantsMinItems, broadcastsbounds.BroadcastVariantsMaxItems)
}

// Refs are the rows a write points a Broadcast or a series at, each nil when the write sets none (or keeps
// the one stored): what CheckRefs holds to the rules of new work.
type Refs struct {
	TopicID, SegmentID, IntegrationID *int64
}

// CheckRefs refuses a Topic, Segment or Integration that is missing or archived: an archived row
// leaves new work (ADR 0049, ADR 0276). A Broadcast already pointing at one keeps it as history. An
// Integration of another Channel than the Broadcast's never sends it (ADR 0074) and is refused too.
func (m *Module) CheckRefs(ctx context.Context, s *scoped.Scoped, channel channels.Channel, r Refs) error {
	if r.TopicID != nil {
		if err := keptTopic(ctx, m.topics, s, *r.TopicID); err != nil {
			return err
		}
	}
	if r.SegmentID != nil {
		if _, err := keptSegment(ctx, m.segments, s, *r.SegmentID); err != nil {
			return err
		}
	}
	if r.IntegrationID == nil {
		return nil
	}
	kept, err := integrations.NewRoutes().Kept(ctx, s, *r.IntegrationID)
	if err != nil {
		return err
	}
	if !kept {
		return ErrIntegrationNotFound
	}
	onChannel, err := integrations.NewRoutes().KeptOn(ctx, s, channel, *r.IntegrationID)
	if err != nil {
		return err
	}
	if !onChannel {
		return ErrIntegrationOtherChannel
	}
	return nil
}

// keptTopic checks the Topic new work of a Broadcast takes (a write that sets it, a draft that is
// armed), refusing one that is missing from the Workspace (ErrTopicNotFound) or archived
// (ErrTopicArchived): an archived Topic takes no new sender (ADR 0276). A Broadcast already pointing
// at one keeps it as history.
func keptTopic(ctx context.Context, owner *topics.Module, s *scoped.Scoped, id int64) error {
	t, err := owner.Get(ctx, s, id)
	if errors.Is(err, topics.ErrNotFound) {
		return ErrTopicNotFound
	}
	if err != nil {
		return err
	}
	if topics.RefuseArchived(t) != nil {
		return ErrTopicArchived.With(i18n.Raw(t.Name))
	}
	return nil
}

// requireKeptTopic refuses a Broadcast whose Topic was archived after it was chosen: a draft that has
// an archived Topic is neither scheduled nor sent (ADR 0276), until the Topic is restored or the
// draft has another. It holds the Workspace's lock, as the Topic's archive does, so the two cannot
// race.
func (m *Module) requireKeptTopic(ctx context.Context, s *scoped.Scoped, b *ent.Broadcast) error {
	if b.TopicID == nil {
		return nil
	}
	return keptTopic(ctx, m.topics, s, *b.TopicID)
}

// keptAudience is the Segment a draft Broadcast goes to, which leaving draft pins the latest version
// of: ErrAudienceNotChosen while it names none (ADR 0149), the refusal of keptSegment for one that is
// gone or archived. The move out of draft and the review both ask it, so they cannot drift.
func keptAudience(ctx context.Context, owner *segments.Module, s *scoped.Scoped, b *ent.Broadcast) (*ent.Segment, error) {
	if b.SegmentID == nil {
		return nil, ErrAudienceNotChosen
	}
	return keptSegment(ctx, owner, s, *b.SegmentID)
}

// keptSegment returns the Segment new work of a Broadcast takes (a write that sets it, a draft that
// is armed), refusing one that is missing from the Workspace (ErrSegmentNotFound) or archived
// (ErrSegmentArchived, naming it): an archived Segment leaves new work (ADR 0100). A Broadcast
// already pointing at one keeps it as history.
func keptSegment(ctx context.Context, owner *segments.Module, s *scoped.Scoped, id int64) (*ent.Segment, error) {
	seg, err := owner.Get(ctx, s, id)
	if errors.Is(err, segments.ErrNotFound) {
		return nil, ErrSegmentNotFound
	}
	if err != nil {
		return nil, err
	}
	if segments.RefuseArchived(seg) != nil {
		return nil, ErrSegmentArchived.With(i18n.Raw(seg.Name))
	}
	return seg, nil
}

// Get returns one Broadcast of the Workspace; ErrNotFound for an unknown id.
func (m *Module) Get(ctx context.Context, s *scoped.Scoped, id int64) (*ent.Broadcast, error) {
	return load(ctx, s, id)
}

// OnChannel names a Broadcast as a Channel's own pages and contract do (ADR 0210): its id and the
// Channel it must be on, so a Broadcast of another Channel is not found through them.
type OnChannel struct {
	Channel channels.Channel
	ID      int64
}

// GetOn returns one Broadcast of the Workspace on its Channel, archived or not: a Channel's own
// pages and contract read it so (ADR 0210). ErrNotFound for an unknown id, and for a Broadcast of
// another Channel, which is not found through this one's.
func (m *Module) GetOn(ctx context.Context, s *scoped.Scoped, on OnChannel) (*ent.Broadcast, error) {
	b, err := withVariants(s, s.Broadcast().QueryWithArchived().Where(broadcast.ID(on.ID), broadcast.ChannelEQ(on.Channel))).Only(ctx)
	return b, db.NotFoundAs(err, ErrNotFound)
}

// ByIDs returns the Workspace's Broadcasts of the ids, archived or not, keyed by id, each with its
// id, name and Channel only: an id the Workspace has no Broadcast of is not a key.
func (m *Module) ByIDs(ctx context.Context, s *scoped.Scoped, ids []int64) (map[int64]*ent.Broadcast, error) {
	if len(ids) == 0 {
		return map[int64]*ent.Broadcast{}, nil
	}
	found, err := s.Broadcast().QueryWithArchived().Where(broadcast.IDIn(ids...)).
		Select(broadcast.FieldID, broadcast.FieldName, broadcast.FieldChannel).All(ctx)
	if err != nil {
		return nil, fmt.Errorf("look up broadcasts: %w", err)
	}
	return lo.KeyBy(found, func(b *ent.Broadcast) int64 { return b.ID }), nil
}

// SendEmailTest sends the email Broadcast id of the Workspace to the one address an author names,
// with sample merge data, to preview it (outboundmessages.Module.SendEmailBroadcastTest): no
// recipient rows, never the audience, rendered as the marketing send with inert tokens (ADR 0256).
// It keeps the own-address rule and the System
// sender's cap while no Sending domain is verified (ADR 0041) and an Agent connection's one address
// (ADR 0132). ErrNotFound for an unknown id and for a Broadcast of another Channel (ADR 0210).
func (m *Module) SendEmailTest(ctx context.Context, s *scoped.Scoped, id int64, to outboundmessages.EmailTestAddress) (outboundmessages.Result, error) {
	b, err := m.GetOn(ctx, s, OnChannel{Channel: channels.Email, ID: id})
	if err != nil {
		return outboundmessages.Result{}, err
	}
	test, err := broadcastTest(b)
	if err != nil {
		return outboundmessages.Result{}, err
	}
	return m.out.SendEmailBroadcastTest(ctx, s, test, to)
}

// SendSMSTest sends the SMS Broadcast id of the Workspace to the one phone number an author names,
// with sample merge data, to preview it (outboundmessages.Module.SendSMSBroadcastTest): no recipient
// rows, no tracking, never the audience. ErrNotFound for an unknown id and for a Broadcast of
// another Channel (ADR 0210); a number that is no phone number with its country code is
// outboundmessages.ErrTestPhoneInvalid.
func (m *Module) SendSMSTest(ctx context.Context, s *scoped.Scoped, id int64, to outboundmessages.SMSTestAddress) error {
	b, err := m.GetOn(ctx, s, OnChannel{Channel: channels.SMS, ID: id})
	if err != nil {
		return err
	}
	test, err := broadcastTest(b)
	if err != nil {
		return err
	}
	return m.out.SendSMSBroadcastTest(ctx, s, test, to)
}

// ListFilter narrows the Broadcast list and orders it: the archived ones instead of the kept ones,
// only some statuses and Channels (every one when empty), in Order (the newest first when empty).
type ListFilter struct {
	Archived bool
	// Search keeps the Broadcasts whose name contains it, ignoring case.
	Search     string
	SendStates []sendstate.State
	Channels   []channels.Channel
	Order      Order
}

// List returns one page of the Workspace's Broadcasts that f lets through, in its order.
func (m *Module) List(ctx context.Context, s *scoped.Scoped, p pagination.Params, f ListFilter) (pagination.Page[*ent.Broadcast], error) {
	return pagination.List(ctx, p, withVariants(s, listQuery(s, f)).Order(f.Order.terms()...))
}

// listQuery is the Broadcasts f lets through.
func listQuery(s *scoped.Scoped, f ListFilter) *ent.BroadcastQuery {
	q := s.Broadcast().Query()
	if f.Archived {
		q = s.Broadcast().QueryArchived()
	}
	if f.Search != "" {
		q = q.Where(broadcast.NameContainsFold(f.Search))
	}
	if len(f.SendStates) > 0 {
		q = q.Where(broadcast.SendStateIn(f.SendStates...))
	}
	if len(f.Channels) > 0 {
		q = q.Where(broadcast.ChannelIn(f.Channels...))
	}
	return q
}

// Order is the order of the Broadcast list.
type Order string

const (
	// OrderNewest is the newest first.
	OrderNewest Order = "newest"
	// OrderScheduledSoonest is the one scheduled soonest first, the unscheduled after.
	OrderScheduledSoonest Order = "scheduledSoonest"
	// OrderSentLatest is the one sent last first, the unsent after.
	OrderSentLatest Order = "sentLatest"
)

// terms is the ORDER BY of o; the newest first breaks every tie, so a page is stable.
func (o Order) terms() []broadcast.OrderOption {
	newest := broadcast.ByID(sql.OrderDesc())
	switch o {
	case OrderScheduledSoonest:
		return []broadcast.OrderOption{broadcast.ByScheduledAt(sql.OrderAsc(), sql.OrderNullsLast()), newest}
	case OrderSentLatest:
		return []broadcast.OrderOption{broadcast.BySentAt(sql.OrderDesc(), sql.OrderNullsLast()), newest}
	case OrderNewest:
	}
	return []broadcast.OrderOption{newest}
}

// UpdateOn applies a patch to a draft on its Channel and returns it: a Channel's own contract saves
// it so (ADR 0210), and a Broadcast of another Channel is ErrNotFound, as GetOn reads it. The UPDATE
// only matches a draft row, so a Broadcast that was claimed for sending in the meantime is never
// edited. A new name is held to the name rule (validation.Name); a Segment or Integration changed
// here is checked as on Create, while an unchanged one is not checked again, so a draft whose
// Segment was archived since stays editable (as its From does); content of another Channel than
// the Broadcast's is ErrChannelFixed, since a Broadcast is never converted (ADR 0080). The UPDATE
// also matches only the revision the edit was made on (ADR 0119): a Broadcast that moved past it is
// ErrRevisionChanged and nothing is written. An edit that names none writes over whatever revision
// the draft is at (ADR 0205).
func (m *Module) UpdateOn(ctx context.Context, s *scoped.Scoped, on OnChannel, f UpdateInput) (*ent.Broadcast, error) {
	cur, err := m.GetOn(ctx, s, on)
	if err != nil {
		return nil, err
	}
	return m.update(ctx, s, cur, f)
}

// update applies a patch to the draft cur (UpdateOn).
func (m *Module) update(ctx context.Context, s *scoped.Scoped, cur *ent.Broadcast, f UpdateInput) (*ent.Broadcast, error) {
	id := cur.ID
	name, err := validation.NamePatch(f.Name)
	if err != nil {
		return nil, err
	}
	f.Name = name
	if err := refuseArchived(cur); err != nil {
		return nil, err
	}
	channel := cur.Channel
	otherChannel := func(c ContentPatch) bool { return c != nil && c.Channel() != channel }
	if otherChannel(f.Content) || lo.ContainsBy(f.Variants, func(e VariantEdit) bool { return otherChannel(e.Content) }) {
		return nil, ErrChannelFixed
	}
	if err := m.CheckRefs(ctx, s, channel, Refs{
		TopicID: changedRef(f.TopicID, cur.TopicID), SegmentID: changedRef(f.SegmentID, cur.SegmentID), IntegrationID: changedRef(f.IntegrationID, cur.IntegrationID),
	}); err != nil {
		return nil, err
	}
	if err := m.writeDraft(ctx, s, id, f); err != nil {
		return nil, err
	}
	return m.Get(ctx, s, id)
}

// writeDraft writes the patch of the draft id: its row and its Variants', in one transaction. The
// row is locked first, so two edits of one revision cannot both write the content.
func (m *Module) writeDraft(ctx context.Context, s *scoped.Scoped, id int64, f UpdateInput) error {
	return m.bus.WithinOneEntryTx(ctx, s, func(ts *scoped.Scoped) (*scoped.AuditChange, error) {
		cur, err := withVariants(ts, ts.Broadcast().QueryWithArchived().Where(broadcast.ID(id))).ForUpdate().Only(ctx)
		if err != nil {
			return nil, db.NotFoundAs(err, ErrNotFound)
		}
		rows, err := variantsOf(cur)
		if err != nil {
			return nil, err
		}
		update := editOfDraft(ts, id, f.Revision)
		count := len(rows)
		if f.Variants != nil {
			count = len(f.Variants)
			if err := checkVariantCount(count); err != nil {
				return nil, err
			}
		}
		split, err := editedSplit(f.Split, settingsOf(cur), count)
		if err != nil {
			return nil, err
		}
		if split.TestShare != nil {
			update.SetTestShare(*split.TestShare)
		}
		if split.WinnerMetric != nil {
			update.SetWinnerMetric(*split.WinnerMetric)
		}
		if split.TestDuration != nil {
			update.SetTestDuration(*split.TestDuration)
		}
		f.Name.ApplySet(update.SetName)
		f.TopicID.Apply(update.SetTopicID, update.ClearTopicID)
		f.SegmentID.Apply(update.SetSegmentID, update.ClearSegmentID)
		f.IntegrationID.Apply(update.SetIntegrationID, update.ClearIntegrationID)
		edited := editedVariants{before: rows}
		edited.after, err = m.writeVariants(ctx, ts, cur, update, f)
		if err != nil {
			return nil, err
		}
		saved, err := update.Save(ctx)
		if err != nil {
			return nil, err
		}
		if !edited.changed() {
			return nil, nil
		}
		// A change of the content moves the Broadcast's revision (ADR 0119), which the edit of its
		// row did not when it changed nothing of it.
		if saved.Revision == cur.Revision {
			if err := ts.Broadcast().UpdateOneID(id).SetUpdatedAt(m.now()).Exec(ctx); err != nil {
				return nil, err
			}
		}
		return contentChange(saved, edited), nil
	})
}

// writeVariants applies the patch's content to the Variants of the draft cur, adding and removing
// those of a patch of the whole list, and returns them as written. The parts of the content that are
// the Broadcast's own it sets on update.
func (m *Module) writeVariants(ctx context.Context, s *scoped.Scoped, cur *ent.Broadcast, update *scoped.BroadcastScopedUpdateOne, f UpdateInput) ([]*ent.BroadcastVariant, error) {
	rows := cur.Edges.Variants
	apply := func(i int, row *ent.BroadcastVariant, content ContentPatch) (*ent.BroadcastVariant, error) {
		edit := s.BroadcastVariant().UpdateOneID(row.ID)
		if content != nil {
			if err := content.update(ctx, m, s, draftEdit{cur: cur, variant: row, broadcast: update, content: edit, at: variantAtIndex(i)}); err != nil {
				return nil, err
			}
		}
		return edit.Save(ctx)
	}
	if f.Variants == nil {
		written, err := apply(0, rows[0], f.Content)
		if err != nil {
			return nil, err
		}
		after := slices.Clone(rows)
		after[0] = written
		return after, nil
	}
	matched, err := matchVariants(rows, f.Variants)
	if err != nil {
		return nil, err
	}
	// The removed ones go first: a new one takes the position after the last that stays.
	kept := lo.SliceToMap(lo.Compact(matched), func(v *ent.BroadcastVariant) (int64, bool) { return v.ID, true })
	next := 0
	for _, row := range rows {
		if !kept[row.ID] {
			if err := s.BroadcastVariant().DeleteOneID(row.ID).Exec(ctx); err != nil {
				return nil, err
			}
			continue
		}
		next = row.Position + 1
	}
	after := make([]*ent.BroadcastVariant, len(f.Variants))
	for i, e := range f.Variants {
		row := matched[i]
		content := e.Content
		if row == nil {
			if row, err = m.newVariant(ctx, s, cur, i, next); err != nil {
				return nil, err
			}
			next++
		}
		if after[i], err = apply(i, row, content); err != nil {
			return nil, err
		}
	}
	// What the request says of the Broadcast beside its Variants, such as email's From.
	if f.Content != nil {
		if _, err := apply(0, after[0], f.Content); err != nil {
			return nil, err
		}
	}
	slices.SortFunc(after, func(a, b *ent.BroadcastVariant) int { return a.Position - b.Position })
	return after, nil
}

// matchVariants is the stored Variant each entry of the list writes, nil for a new one.
func matchVariants(rows []*ent.BroadcastVariant, edits []VariantEdit) ([]*ent.BroadcastVariant, error) {
	named := lo.ContainsBy(edits, func(e VariantEdit) bool { return e.ID != nil })
	matched := make([]*ent.BroadcastVariant, len(edits))
	taken := map[int64]bool{}
	for i, e := range edits {
		switch {
		case e.ID != nil:
			row, ok := lo.Find(rows, func(v *ent.BroadcastVariant) bool { return v.ID == *e.ID })
			if !ok || taken[row.ID] {
				return nil, ErrVariantNotFound.On(validation.Nested(variantAtIndex(i), fieldname.ID))
			}
			matched[i], taken[row.ID] = row, true
		case !named && i < len(rows):
			matched[i] = rows[i]
		}
	}
	return matched, nil
}

// newVariant adds a Variant with its Channel's defaults at position, the one at index i of the
// request.
func (m *Module) newVariant(ctx context.Context, s *scoped.Scoped, cur *ent.Broadcast, i, position int) (*ent.BroadcastVariant, error) {
	var content ContentInput
	switch cur.Channel {
	case channels.Email:
		content = EmailContentInput{}
	case channels.SMS:
		content = SMSContentInput{}
	case channels.Telegram:
		content = TelegramContentInput{}
	case channels.WhatsApp:
		content = WhatsAppContentInput{}
	}
	// The Broadcast's own parts are the stored ones: a default content sets none.
	written, err := content.write(ctx, m, s, variantAtIndex(i))
	if err != nil {
		return nil, err
	}
	q := variantIn(s, position).SetBroadcastID(cur.ID)
	newDraft{broadcast: s.Broadcast().Create(), variant: q}.set(cur.Channel, written)
	return q.Save(ctx)
}

// variantIn starts a Variant at position: both its link settings start on.
func variantIn(s *scoped.Scoped, position int) *scoped.BroadcastVariantScopedCreate {
	return s.BroadcastVariant().Create().SetPosition(position).SetLinkPreview(true).SetLinkTracking(true)
}

// changedRef is the reference an edit sets in place of the stored one, for checkRefs: nil when it
// keeps, clears or writes the stored one again.
func changedRef(f patch.Field[int64], stored *int64) *int64 {
	v, ok := f.Get()
	if !ok || (stored != nil && *stored == v) {
		return nil
	}
	return &v
}

// SetSegmentInput is the Segment a draft is pointed at and the revision the change was made on, as
// for Update (ADR 0119).
type SetSegmentInput struct {
	Revision  int64
	SegmentID int64
}

// SetSegment points a draft at a Segment, which chooses its audience (ADR 0149). It never schedules
// or sends.
func (m *Module) SetSegment(ctx context.Context, s *scoped.Scoped, id int64, in SetSegmentInput) (*ent.Broadcast, error) {
	if _, err := keptSegment(ctx, m.segments, s, in.SegmentID); err != nil {
		// A foreign or unknown broadcast is still reported as such first.
		if _, getErr := m.Get(ctx, s, id); getErr != nil {
			return nil, getErr
		}
		return nil, err
	}
	return m.editDraft(ctx, s, id, editOfDraft(s, id, &in.Revision).SetSegmentID(in.SegmentID))
}

// ClearSegment leaves a draft's audience to be chosen again (ADR 0149), on the Revision the change
// was made on: Send and Schedule refuse it until a Segment is set. Clearing a cleared Segment
// changes nothing but the Revision it is checked against.
func (m *Module) ClearSegment(ctx context.Context, s *scoped.Scoped, id, revision int64) (*ent.Broadcast, error) {
	return m.editDraft(ctx, s, id, editOfDraft(s, id, &revision).ClearSegmentID())
}

// archivable is the statuses a Broadcast is archived in: a draft and a finished one. A scheduled
// or sending Broadcast is work in flight, Live use of itself (ADR 0099).
var archivable = []sendstate.State{sendstate.Draft, sendstate.Sent, sendstate.Failed, sendstate.Cancelled}

// Archive puts a draft, sent, failed or cancelled Broadcast aside (ADR 0100) and returns it: it leaves the
// lists for the archived view, its Recipients, report, tracking and figures stay, and it is
// read-only until unarchived. A Broadcast is never deleted. A scheduled or sending one is
// ErrNotArchivable. Archiving an archived Broadcast changes nothing. It holds the Workspace's
// lock, as a claim does, and the claim refuses an archived draft, so an Archive and a Schedule
// that race cannot leave an archived Broadcast scheduled.
func (m *Module) Archive(ctx context.Context, s *scoped.Scoped, id int64) (*ent.Broadcast, error) {
	var archived *ent.Broadcast
	err := m.bus.WithinWorkspaceLockTx(ctx, s, func(wl *scoped.WorkspaceLocked) error {
		err := wl.Broadcast().Archive(ctx, id, m.now(), broadcast.SendStateIn(archivable...))
		if err != nil && !ent.IsNotFound(err) {
			return err
		}
		got, err := m.Get(ctx, wl.Scope(), id)
		if err != nil {
			return err
		}
		archived = got
		if !lo.Contains(archivable, archived.SendState) {
			return ErrNotArchivable
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return archived, nil
}

// Unarchive brings an archived Broadcast back to the lists, in the status it had, and returns it.
// Unarchiving a Broadcast that is not archived changes nothing.
func (m *Module) Unarchive(ctx context.Context, s *scoped.Scoped, id int64) (*ent.Broadcast, error) {
	err := s.Broadcast().Unarchive(ctx, id)
	if err != nil {
		return nil, db.NotFoundAs(err, ErrNotFound)
	}
	return m.Get(ctx, s, id)
}

// editOfDraft is the edit of the Broadcast made on revision (ADR 0119), which writes only while it is
// a draft its owner may edit, not archived (ADR 0109). One that matches no row is refused in order:
// the Broadcast is not the Workspace's (ErrNotFound), archived, past draft (ErrNotDraft, whatever its
// revision: reading it again changes nothing), or a draft someone wrote since (ErrRevisionChanged).
// A nil revision names none (ADR 0205).
func editOfDraft(s *scoped.Scoped, id int64, revision *int64) *scoped.BroadcastScopedUpdateOne {
	return s.Broadcast().EditAt(id, revision).Where(broadcast.SendStateEQ(sendstate.Draft), broadcast.ArchivedAtIsNil()).
		Refusing(ErrNotFound, ErrRevisionChanged, refuseArchived, refuseNotDraft)
}

// editDraft writes the edit of a draft (editOfDraft) and returns the draft.
func (m *Module) editDraft(ctx context.Context, s *scoped.Scoped, id int64, u *scoped.BroadcastScopedUpdateOne) (*ent.Broadcast, error) {
	_, err := u.Save(ctx)
	if err != nil {
		return nil, err
	}
	return m.Get(ctx, s, id)
}

// refuseNotDraft is ErrNotDraft for a Broadcast past draft: only a draft is edited.
func refuseNotDraft(b *ent.Broadcast) error {
	if b.SendState != sendstate.Draft {
		return ErrNotDraft
	}
	return nil
}

// refuseArchived is ErrArchived for an archived Broadcast: it is read-only to its owner until it
// is unarchived (ADR 0100).
func refuseArchived(b *ent.Broadcast) error {
	if b.ArchivedAt != nil {
		return ErrArchived
	}
	return nil
}
