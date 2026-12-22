package broadcasts

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/broadcast"
	"github.com/getsphericon/sphericon/ent/broadcastrecipient"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/internal/domain/contacts/condition"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/domain/contacts/segments"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/stateless/localdue"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/stateless/pacing"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"
)

// recipientInsertChunk bounds a single CreateBulk so a very large audience is planned in
// batches rather than one giant statement.
const recipientInsertChunk = 1000

// Send is one recipient's send to schedule. A zero At means as soon as possible: the
// Broadcast is not paced.
type Send struct {
	RecipientID int64
	At          time.Time
	// Resumed marks the send of a Continue's wake: a job of the same recipient that the hold
	// snoozed is still queued, and this one is not dropped as its duplicate.
	Resumed bool
}

// Scheduler is the seam of the Broadcast lifecycle: "schedule this recipient's send at time
// T". The river adapter inserts a job per send at its time, named by the Broadcast's Workspace, on
// the queue's client of the job it runs in (which the context carries); a synchronous adapter would
// send in order at once. The module computes the times either way, so both run one sequence.
type Scheduler interface {
	Schedule(ctx context.Context, workspaceID, broadcastID int64, sends []Send) error
}

// ErrPlanFailed marks a plan that failed the Broadcast for good (a template that does not
// render, a broken segment): the Broadcast is failed, and running it again cannot help.
var ErrPlanFailed = errors.New("broadcasts: the plan failed the broadcast")

// failPlan moves the Broadcast to failed and reports cause as ErrPlanFailed. If the move
// itself fails the error carries no ErrPlanFailed, so the caller retries until it is recorded.
func (d *Delivery) failPlan(ctx context.Context, s *ent.Scoped, id int64, cause error, at time.Time) error {
	if err := d.failBroadcast(ctx, s, id, at); err != nil {
		// The cause is kept as text: a refusal in it (content that cannot render) would end the job,
		// and the Broadcast is not failed yet, so the job has to run again.
		return fmt.Errorf("fail broadcast %d (%s): %w", id, cause.Error(), err)
	}
	return fmt.Errorf("%w: %w", ErrPlanFailed, cause)
}

// Run is the whole delivery sequence of a Broadcast: plan the audience, pace the recipients
// and hand each send to the Delivery's scheduler. It returns *HeldError when the Broadcast is held (it
// keeps its status and records why, to be run again), lifecycle.ErrInvalidTransition when it
// is past its plan (a stale job), and a plain error on a fault. A plan that failed the
// Broadcast (see ErrPlanFailed) is recorded and returns nil. An empty audience
// settles the Broadcast and schedules nothing. Eligibility is still checked per message at
// send time, so an unsubscribe or Suppression that lands after planning is honoured. The pace
// starts at the Instance clock, the one its Deferrals of the same recipients read.
func (d *Delivery) Run(ctx context.Context, s *ent.Scoped, id int64) error {
	return d.run(ctx, s, id, change{trigger: triggerPlan})
}

func (d *Delivery) run(ctx context.Context, s *ent.Scoped, id int64, c change) error {
	ids, err := d.plan(ctx, s, id, c)
	if errors.Is(err, ErrPlanFailed) {
		return nil // the Broadcast failed once, recorded as such: a retry would only fail again
	}
	if err != nil || len(ids) == 0 {
		return err
	}
	return d.schedule(ctx, s, id, ids, false)
}

// schedule paces the recipients and hands their sends to the scheduler; resumed marks them as the
// wake of a Continue (Send.Resumed).
func (d *Delivery) schedule(ctx context.Context, s *ent.Scoped, id int64, ids []int64, resumed bool) error {
	times, err := d.Pace(ctx, s, id, ids)
	if err != nil {
		return err
	}
	sends := make([]Send, len(ids))
	for i, rid := range ids {
		sends[i].RecipientID, sends[i].Resumed = rid, resumed
		if times != nil {
			sends[i].At = times[i]
		}
	}
	return d.sched.Schedule(ctx, s.WorkspaceID(), id, sends)
}

// The unique constraint of the Broadcast's recipients (ADR 0106): no client can break it.
var _ = db.Declare(
	db.Fault("broadcast_recipients_workspace_id_broadcast_id_contact_id",
		"the recipients are written with ON CONFLICT: a re-planned Broadcast converges on the rows it has"),
)

// Plan resolves the Broadcast's eligible audience, creates one pending recipient row per
// contact (idempotent through the unique (broadcast, contact) index, so a re-planned job
// converges) and returns the recipient ids to send. It refuses a Broadcast past its plan
// (lifecycle.ErrInvalidTransition) and holds one that cannot send now (*HeldError) before
// any row exists; a template that cannot render, or a broken segment, fails the Broadcast
// once, before any recipient row exists. An empty audience settles the Broadcast.
func (d *Delivery) Plan(ctx context.Context, s *ent.Scoped, id int64) ([]int64, error) {
	return d.plan(ctx, s, id, change{trigger: triggerPlan})
}

func (d *Delivery) plan(ctx context.Context, s *ent.Scoped, id int64, c change) ([]int64, error) {
	b, err := load(ctx, s, id)
	if err != nil {
		return nil, err
	}
	// A sent or failed Broadcast is past its plan: a late or retried job is refused here,
	// before a Hold reason is recorded on it.
	if err := canTransition(ctx, b, c); err != nil {
		return nil, err
	}

	// Ask Outbound send whether this workspace can send now, before any recipient row
	// exists: a Workspace freeze, no Integration, or an unverified From domain is a
	// reversible hold (ADR 0015): the broadcast keeps its status, records why, and the
	// plan is retried later; it is not failed.
	content, err := contentOf(b)
	if err != nil {
		return nil, err
	}
	hold, err := d.out.Preflight(ctx, s, content, b.IntegrationID)
	if err != nil {
		return nil, fmt.Errorf("preflight broadcast %d: %w", b.ID, err)
	}
	if hold != "" {
		if err := setHold(ctx, s, b.ID, hold); err != nil {
			return nil, err
		}
		return nil, &HeldError{Reason: hold}
	}

	// The move wins the compare-and-swap before the hold is cleared, so a stale plan never
	// touches a Broadcast it lost.
	if err := d.begin(ctx, s, b.ID, c); err != nil {
		return nil, err
	}
	if err := clearHold(ctx, s, b.ID); err != nil {
		return nil, err
	}

	// Content that cannot render would fail every recipient: fail the broadcast once, here,
	// before any recipient row exists (ADR 0015).
	linkLength, err := d.out.ShortLinkLength(ctx, s)
	if err != nil {
		return nil, err
	}
	// The content's own check on what is written, the one its save made (Content.Check).
	if verr := content.Check(linkLength); verr != nil {
		return nil, d.failPlan(ctx, s, b.ID, fmt.Errorf("broadcast %d: content does not render: %w", b.ID, verr), d.now())
	}

	// The Broadcast is read again: begin has pinned the version of a draft's Segment. An audience
	// that cannot be resolved fails the Broadcast.
	current, err := s.Broadcast().Get(ctx, b.ID)
	if err != nil {
		return nil, fmt.Errorf("load broadcast %d: %w", b.ID, err)
	}
	err = d.freezeAudience(ctx, s, current)
	if errors.Is(err, ErrNoAudience) {
		return nil, d.failPlan(ctx, s, b.ID, err, d.now())
	}
	if err != nil {
		return nil, err
	}

	// Re-read the full row set so the returned ids are complete and retry-safe
	// (independent of which rows this attempt actually inserted), in the order they are due.
	ids, err := s.BroadcastRecipient().Query().
		Where(broadcastrecipient.BroadcastID(b.ID)).
		Order(ent.Asc(broadcastrecipient.FieldDueAt), ent.Asc(broadcastrecipient.FieldID)).
		IDs(ctx)
	if err != nil {
		return nil, err
	}

	// A Cancel that landed while the rows were written stops the plan here (ADR 0150): nothing is
	// paced or scheduled, and the rows read as cancelled. Asked after the rows are written, as a
	// claim asks, so a Cancel that misses them in its count is seen here.
	live, err := stillSending(ctx, s, b.ID)
	if err != nil {
		return nil, fmt.Errorf("read broadcast %d: %w", b.ID, err)
	}
	if !live {
		return nil, fmt.Errorf("%w: broadcast %d was cancelled while it was planned", lifecycle.ErrInvalidTransition, b.ID)
	}

	if len(ids) == 0 {
		if err := finalize(ctx, s, d.bus, d.segments, b.ID, d.now()); err != nil {
			return nil, err
		}
	}
	return ids, nil
}

// A local-time plan commits all batches and the span together. The row lock
// makes a concurrent retry see the first plan's frozen span (ADR 0157).
func (d *Delivery) freezeAudience(ctx context.Context, s *ent.Scoped, b *ent.Broadcast) error {
	if b.LocalDate == nil {
		return d.insertRecipients(ctx, s, b)
	}
	return d.bus.WithinScopedTx(ctx, s, func(ts *ent.Scoped, _ events.Publisher) error {
		current, err := ts.Broadcast().Query().Where(broadcast.ID(b.ID)).ForUpdate().Only(ctx)
		if err != nil {
			return err
		}
		if current.SendState != sendstate.Sending {
			return lifecycle.ErrInvalidTransition
		}
		if current.FirstDueAt != nil {
			return nil
		}
		return d.insertRecipients(ctx, ts, current)
	})
}

func (d *Delivery) insertRecipients(ctx context.Context, s *ent.Scoped, current *ent.Broadcast) error {
	// The audience is read in one transaction with the sets its Condition's tests are answered with
	// (ADR 0347); the rows are written after it, through s.
	var planned []plannedRecipient
	err := d.audiences.reading(ctx, s, func(ts *ent.Scoped) error {
		audience, err := d.audiences.of(ctx, ts, current)
		if err != nil {
			return err
		}
		// Each Recipient is created with its due moment under a Local-time schedule (ADR 0157), in the
		// order they fall due, so the ids follow the timeline. Under a moment there is none.
		planned, err = d.recipientsOf(ctx, ts, current, audience)
		return err
	})
	if err != nil {
		return err
	}

	// Create one pending row per recipient, batched. OnConflict-ignore makes a
	// re-planned (retried) job converge instead of tripping the unique index: a row that exists
	// keeps the due moment it was frozen with, which is never computed again.
	for chunk := range slices.Chunk(planned, recipientInsertChunk) {
		builders := lo.Map(chunk, func(r plannedRecipient, _ int) *ent.BroadcastRecipientScopedCreate {
			create := s.BroadcastRecipient().Create().SetBroadcastID(current.ID).SetContactID(r.contactID)
			if r.dueAt != nil {
				create.SetDueAt(*r.dueAt)
			}
			return create
		})
		if err := s.BroadcastRecipient().CreateBulk(builders...).
			OnConflictColumns("workspace_id", "broadcast_id", "contact_id").
			Ignore().
			Exec(ctx); err != nil {
			return err
		}
	}
	return freezeSpan(ctx, s, current)
}

// plannedRecipient is a Contact the plan takes as a Recipient, with the moment it is due when the
// Broadcast is scheduled by a local time.
type plannedRecipient struct {
	contactID int64
	dueAt     *time.Time
}

// recipientsOf is the Contacts of the audience as the plan takes them. Under a Local-time schedule
// (ADR 0157) each is due at the schedule's time on its date in its own time zone, else the
// Workspace's, else UTC (timezone.Zone: a zone the database does not know is the Workspace's),
// by the local calendar's rules for a time a daylight-saving change skips or repeats, and they are
// listed in the order they fall due, by id among those due together. Otherwise they are listed by id.
func (d *Delivery) recipientsOf(ctx context.Context, s *ent.Scoped, b *ent.Broadcast, audience *ent.ContactQuery) ([]plannedRecipient, error) {
	var rows []struct {
		ID       int64   `json:"id"`
		TimeZone *string `json:"time_zone"`
	}
	if err := audience.Order(ent.Asc(contact.FieldID)).Select(contact.FieldID, contact.FieldTimeZone).Scan(ctx, &rows); err != nil {
		return nil, err
	}
	planned := make([]plannedRecipient, len(rows))
	for i, r := range rows {
		planned[i].contactID = r.ID
	}
	schedule, ok := localTimeOf(b)
	if !ok {
		return planned, nil
	}
	ws, err := s.Workspace(ctx)
	if err != nil {
		return nil, err
	}
	for i, r := range rows {
		at, err := localdue.For(schedule.Date, schedule.Time, r.TimeZone, ws.Timezone)
		if err != nil {
			return nil, fmt.Errorf("broadcasts: broadcast %d: %w", b.ID, err)
		}
		planned[i].dueAt = &at
	}
	slices.SortStableFunc(planned, func(a, b plannedRecipient) int { return a.dueAt.Compare(*b.dueAt) })
	return planned, nil
}

// freezeSpan writes the first and the last due moment of a Local-time Broadcast's Recipients on it
// (ADR 0157), read from the rows the plan has written, so a re-plan writes the same.
func freezeSpan(ctx context.Context, s *ent.Scoped, b *ent.Broadcast) error {
	if b.LocalDate == nil {
		return nil
	}
	recipients := func() *ent.BroadcastRecipientQuery {
		return s.BroadcastRecipient().Query().Where(broadcastrecipient.BroadcastID(b.ID), broadcastrecipient.DueAtNotNil())
	}
	first, err := recipients().Order(ent.Asc(broadcastrecipient.FieldDueAt)).First(ctx)
	if ent.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}
	last, err := recipients().Order(ent.Desc(broadcastrecipient.FieldDueAt)).First(ctx)
	if err != nil {
		return err
	}
	return s.Broadcast().UpdateOneID(b.ID).SetFirstDueAt(*first.DueAt).SetLastDueAt(*last.DueAt).Exec(ctx)
}

// ErrNoAudience marks a Broadcast whose audience cannot be resolved: a Segment Broadcast without
// a pinned version, or a pinned Condition that no longer compiles. Its plan fails it.
var ErrNoAudience = errors.New("broadcasts: the audience of the broadcast cannot be resolved")

// audiences resolves the audience of a Broadcast's plan: eligibility narrows it to the reachable
// Contacts, and its Condition compiles over the Instance clock, which a relative date counts back
// from.
type audiences struct {
	bus        *events.Bus
	conditions *condition.Module
}

func newAudiences(bus *events.Bus, now func() time.Time) audiences {
	return audiences{bus: bus, conditions: condition.New(now)}
}

// useEventSets is a reading the Event and Order tests of a plan's and a count's Condition from src
// (ADR 0347); without it every test is read from Postgres.
func (a audiences) useEventSets(src condition.EventSets) audiences {
	a.conditions = a.conditions.UseSets(src)
	return a
}

// reading runs fn, which reads an audience through of, in one transaction: the temporary tables
// holding the sets that of copies live in it, and the count and the rows read one snapshot, with the
// store or Postgres throughout. s already in a transaction is read in it.
func (a audiences) reading(ctx context.Context, s *ent.Scoped, fn func(ts *ent.Scoped) error) error {
	if _, ok := s.Underlying(); ok {
		return fn(s)
	}
	return a.bus.WithinSnapshotTx(ctx, s, fn)
}

// of is the Contacts the plan of the Broadcast b, which has left draft, takes: the
// Workspace's Contacts narrowed by the Condition of the Segment version it pinned when it left draft
// (ADR 0316) and by its Channel's Destination: they have
// one, and it is eligible. Eligibility is derived (ADR 0001): suppressed destinations and ones
// unsubscribed from the "broadcasts" source (or from everything) are excluded at the query level.
// A Contact without a Destination (on Telegram, an eligible Binding on the routed Integration) is left out, so no row is created that could never send and
// would block finalization forever.
func (a audiences) of(ctx context.Context, s *ent.Scoped, b *ent.Broadcast) (*ent.ContactQuery, error) {
	if b.SegmentID == nil || b.SegmentVersion == nil {
		return nil, fmt.Errorf("%w: broadcast %d: it pinned no version of its segment", ErrNoAudience, b.ID)
	}
	cond, err := segments.NewVersions().ConditionOf(ctx, s, *b.SegmentID, b.SegmentVersion)
	if errors.Is(err, segments.ErrNotFound) || errors.Is(err, segments.ErrVersionNotFound) {
		return nil, fmt.Errorf("%w: broadcast %d: %w", ErrNoAudience, b.ID, err)
	}
	if err != nil {
		return nil, err
	}
	// The sets of its tests, which the query it returns reads: s must be the scope of reading.
	conditions, err := a.conditions.WithSetsOf(ctx, s, cond)
	if errors.Is(err, condition.ErrInvalid) {
		return nil, fmt.Errorf("broadcasts: broadcast %d: %w: condition: %w", b.ID, ErrNoAudience, err)
	}
	if err != nil {
		return nil, err
	}
	audience, err := a.audience(ctx, s, conditions, b.Channel, b.IntegrationID, lo.FromPtr(b.TopicID), cond)
	if err != nil {
		return nil, fmt.Errorf("broadcasts: broadcast %d: %w", b.ID, err)
	}
	return audience, nil
}

// matching is the Contacts a Broadcast on the Channel ch, routed through the Integration
// integrationID (nil: the Channel's default), under the Topic topicID (0 for none, ADR 0276), takes from
// those cond matches: the ones with an eligible Destination on ch, whom no opt-out of `broadcasts` or of
// the Topic stops, as the check of each send decides (eligibility.BroadcastMode). A cond that does not compile is ErrNoAudience. The
// plan and the share outside the Sending window both read the audience through it, so the two
// cannot drift.
func (a audiences) matching(ctx context.Context, s *ent.Scoped, ch channels.Channel, integrationID *int64, topicID int64, cond conditiontree.Segment) (*ent.ContactQuery, error) {
	return a.audience(ctx, s, a.conditions, ch, integrationID, topicID, cond)
}

// audience is matching with the Condition compiled by conditions: a module that reads the sets of
// the Condition's tests (of), or the one that reads every test from Postgres.
func (a audiences) audience(ctx context.Context, s *ent.Scoped, conditions *condition.Module, ch channels.Channel, integrationID *int64, topicID int64, cond conditiontree.Segment) (*ent.ContactQuery, error) {
	resolvedID, err := integrations.NewRoutes().AudienceIntegrationID(ctx, s, ch, integrationID)
	if err != nil {
		return nil, err
	}
	reached, err := eligibility.BroadcastAudience(ch, resolvedID, topicID)
	if err != nil {
		return nil, err
	}
	audience := s.Contact().Query().Where(reached)
	pred, err := conditions.Compile(ctx, s, cond)
	if errors.Is(err, condition.ErrInvalid) {
		return nil, fmt.Errorf("%w: condition: %w", ErrNoAudience, err)
	}
	if err != nil {
		return nil, err
	}
	return audience.Where(pred), nil
}

// AudienceSize is how many Contacts the plan of the Broadcast b, which has left draft, would take
// if it ran now, on the Instance clock: an estimate for a scheduled Broadcast, whose audience is
// taken when it starts. ErrNoAudience when its plan would fail it instead.
func (m *Module) AudienceSize(ctx context.Context, s *ent.Scoped, b *ent.Broadcast) (int, error) {
	var n int
	err := m.audiences.reading(ctx, s, func(ts *ent.Scoped) error {
		audience, err := m.audiences.of(ctx, ts, b)
		if err != nil {
			return err
		}
		n, err = audience.Count(ctx)
		return err
	})
	return n, err
}

// callsPerRecipient is how many calls to the provider each of the recipients makes, in their
// order (outboundmessages.Module.CallsPerContact): the Provider limit counts calls, not messages.
func (d *Delivery) callsPerRecipient(ctx context.Context, s *ent.Scoped, b *ent.Broadcast, route outboundmessages.Route, recipientIDs []int64) ([]int, error) {
	// Read by the Broadcast, not by an IN list of the ids: one bind parameter per recipient would not
	// fit a large audience in a statement.
	rows, err := s.BroadcastRecipient().Query().
		Where(broadcastrecipient.BroadcastID(b.ID)).
		Select(broadcastrecipient.FieldContactID).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("broadcasts: recipients of broadcast %d: %w", b.ID, err)
	}
	contactOf := make(map[int64]int64, len(rows))
	for _, r := range rows {
		contactOf[r.ID] = r.ContactID
	}
	contactIDs := make([]int64, len(recipientIDs))
	for i, id := range recipientIDs {
		contactIDs[i] = contactOf[id]
	}
	return d.out.CallsPerContact(ctx, s, outboundmessages.CallsPerContactInput{Channel: b.Channel, Route: route, ContactIDs: contactIDs})
}

// Pace spreads the sends to the recipients over time at the Provider limit of the Broadcast's Send
// route (ADR 0023). Each send has an earliest moment: its due moment under a Local-time schedule (ADR
// 0157), else the start, never before now; a send goes at its earliest or one step after the one
// before it, whichever is later, so the Provider limit holds across the earliest moments. A
// Local-time schedule is given its due moments even when nothing limits the route.
// A send is scheduled one step after the one before it per call that one makes
// to the provider (a Telegram Contact with several chats makes one per chat), a step being one over
// the effective rate, so the limiter is a guard and a Deferral the rare case. The start is now on
// the Instance clock, the one its Deferrals of the same recipients read, or the Broadcast's
// scheduled time when that is later. It records the last scheduled time on the
// Broadcast, from which the progress estimate is derived, and returns nil (every send at once)
// when nothing limits the route and the schedule is a moment. A route that cannot send is not paced: the Broadcast is held
// (*HeldError, its reason recorded), as Send would hold each of its messages, so the pace and the
// hold never disagree. Pacing decides only when a send runs: eligibility is still checked per
// message at send time.
func (d *Delivery) Pace(ctx context.Context, s *ent.Scoped, id int64, recipientIDs []int64) ([]time.Time, error) {
	b, err := s.Broadcast().Get(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("load broadcast %d: %w", id, err)
	}
	channel := b.Channel
	route, err := d.out.Route(ctx, s, channel, b.IntegrationID)
	if err != nil {
		return nil, err
	}
	if route.Held() {
		if err := setHold(ctx, s, b.ID, route.Hold); err != nil {
			return nil, err
		}
		return nil, &HeldError{Reason: route.Hold}
	}
	step := route.Interval()
	n := len(recipientIDs)
	local := b.LocalDate != nil
	if n == 0 || step <= 0 && !local {
		return nil, s.Broadcast().UpdateOneID(b.ID).ClearLastScheduledAt().Exec(ctx)
	}
	now := d.now()
	start := now
	if b.ScheduledAt != nil && b.ScheduledAt.After(start) {
		start = *b.ScheduledAt
	}
	earliest, err := earliestOf(ctx, s, b, recipientIDs, start, now)
	if err != nil {
		return nil, err
	}
	var times []time.Time
	if step > 0 {
		calls, err := d.callsPerRecipient(ctx, s, b, route, recipientIDs)
		if err != nil {
			return nil, err
		}
		times = pacing.Spread(earliest, step, calls)
	} else {
		// Nothing limits the route, and a Local-time schedule still gives each send its due moment.
		times = earliest
	}
	last := slices.MaxFunc(times, time.Time.Compare)
	return times, s.Broadcast().UpdateOneID(b.ID).SetLastScheduledAt(last).Exec(ctx)
}

// earliestOf is the earliest moment each of the recipients may be sent at: its due moment under a
// Local-time schedule (ADR 0157), else start, in either case never before now.
func earliestOf(ctx context.Context, s *ent.Scoped, b *ent.Broadcast, recipientIDs []int64, start, now time.Time) ([]time.Time, error) {
	due := map[int64]time.Time{}
	if b.LocalDate != nil {
		// Read by the Broadcast, not by an IN list of the ids, as the Telegram calls are.
		rows, err := s.BroadcastRecipient().Query().
			Where(broadcastrecipient.BroadcastID(b.ID), broadcastrecipient.DueAtNotNil()).
			Select(broadcastrecipient.FieldID, broadcastrecipient.FieldDueAt).
			All(ctx)
		if err != nil {
			return nil, fmt.Errorf("broadcasts: due moments of broadcast %d: %w", b.ID, err)
		}
		for _, r := range rows {
			due[r.ID] = *r.DueAt
		}
	}
	earliest := make([]time.Time, len(recipientIDs))
	for i, id := range recipientIDs {
		at, ok := due[id]
		if !ok {
			at = start
		}
		earliest[i] = at
		if at.Before(now) {
			earliest[i] = now
		}
	}
	return earliest, nil
}
