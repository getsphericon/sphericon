package broadcasts

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/broadcast"
	"github.com/getsphericon/sphericon/ent/broadcastrecipient"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/condition"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/domain/contacts/segments"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/stateless/localdue"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/stateless/pacing"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/stateless/testshare"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"
)

// recipientInsertChunk bounds a single CreateBulk so a very large audience is planned in
// batches rather than one giant statement.
const recipientInsertChunk = 1000

// ErrPlanFailed marks a plan that failed the Broadcast for good (a template that does not
// render, a broken segment): the Broadcast is failed, and running it again cannot help.
var ErrPlanFailed = errors.New("broadcasts: the plan failed the broadcast")

// failPlan moves the Broadcast to failed and reports cause as ErrPlanFailed. If the move
// itself fails the error carries no ErrPlanFailed, so the caller retries until it is recorded.
func (d *Delivery) failPlan(ctx context.Context, s *scoped.Scoped, id int64, cause error, at time.Time) error {
	if err := d.failBroadcast(ctx, s, id, at); err != nil {
		// The cause is kept as text: a refusal in it (content that cannot render) would end the job,
		// and the Broadcast is not failed yet, so the job has to run again.
		return fmt.Errorf("fail broadcast %d (%s): %w", id, cause.Error(), err)
	}
	return fmt.Errorf("%w: %w", ErrPlanFailed, cause)
}

// Run is the whole delivery sequence of a Broadcast: plan the audience, record when the last
// send is expected and fill the places of its sending account (ADR 0398). It returns *HeldError when the Broadcast is held (it
// keeps its status and records why, to be run again), lifecycle.ErrInvalidTransition when it
// is past its plan (a stale job), and a plain error on a fault. A plan that failed the
// Broadcast (see ErrPlanFailed) is recorded and returns nil. An empty audience
// settles the Broadcast and schedules nothing. Eligibility is still checked per message at
// send time, so an unsubscribe or Suppression that lands after planning is honoured. The pace
// starts at the Instance clock, the one its Deferrals of the same recipients read.
func (d *Delivery) Run(ctx context.Context, s *scoped.Scoped, id int64) error {
	return d.run(ctx, s, id, change{trigger: triggerPlan})
}

func (d *Delivery) run(ctx context.Context, s *scoped.Scoped, id int64, c change) error {
	ids, err := d.plan(ctx, s, id, c)
	if errors.Is(err, ErrPlanFailed) {
		return nil // the Broadcast failed once, recorded as such: a retry would only fail again
	}
	if err != nil || len(ids) == 0 {
		return err
	}
	return d.schedule(ctx, s, id, ids)
}

// schedule records when the last of the recipients is expected to go, holding a route that cannot
// send, and queues what the account has places for (ADR 0398).
func (d *Delivery) schedule(ctx context.Context, s *scoped.Scoped, id int64, ids []int64) error {
	if err := d.Pace(ctx, s, id, ids); err != nil {
		return err
	}
	return d.Fill(ctx, s, id)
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
func (d *Delivery) Plan(ctx context.Context, s *scoped.Scoped, id int64) ([]int64, error) {
	return d.plan(ctx, s, id, change{trigger: triggerPlan})
}

func (d *Delivery) plan(ctx context.Context, s *scoped.Scoped, id int64, c change) ([]int64, error) {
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
	// The content's own check on what is written, the one its save made (Content.Check), for each
	// Variant.
	contents, err := contentsOf(b)
	if err != nil {
		return nil, err
	}
	for _, content := range contents {
		if verr := content.Check(linkLength); verr != nil {
			return nil, d.failPlan(ctx, s, b.ID, fmt.Errorf("broadcast %d: content does not render: %w", b.ID, verr), d.now())
		}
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
	// A Winner picked while the rows were written is given to those the pick did not see; the rows
	// still waiting for one are no part of what is sent now.
	waiting, err := d.releaseWaiting(ctx, s, b.ID)
	if err != nil {
		return nil, err
	}
	where := []predicate.BroadcastRecipient{broadcastrecipient.BroadcastID(b.ID)}
	if waiting {
		where = append(where, broadcastrecipient.Not(waitingRest()))
	}
	ids, err := s.BroadcastRecipient().Query().
		Where(where...).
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

	// A test share nobody fell into starts its window now.
	if err := settleTestWindow(ctx, d.bus, s, b.ID, d.now()); err != nil {
		return nil, err
	}
	if len(ids) == 0 {
		if err := finalize(ctx, s, d.bus, d.segments, b.ID, d.now()); err != nil {
			return nil, err
		}
	}
	return ids, nil
}

// releaseWaiting gives the Winner of Broadcast id, once one is picked, to the recipients still
// waiting for it, and reports whether the Broadcast is a Split test with its rest still waiting.
func (d *Delivery) releaseWaiting(ctx context.Context, s *scoped.Scoped, id int64) (bool, error) {
	b, err := getWithVariants(ctx, s, id)
	if err != nil {
		return false, fmt.Errorf("load broadcast %d: %w", id, err)
	}
	if !isSplitTest(b) {
		return false, nil
	}
	winner := WinnerOf(b.Edges.Variants)
	if winner == nil {
		return true, nil
	}
	_, err = releaseRest(ctx, s, id, winner.ID, d.now())
	return false, err
}

// A local-time plan commits all batches and the span together. The row lock
// makes a concurrent retry see the first plan's frozen span (ADR 0157).
func (d *Delivery) freezeAudience(ctx context.Context, s *scoped.Scoped, b *ent.Broadcast) error {
	if b.LocalDate == nil {
		return d.insertRecipients(ctx, s, b)
	}
	return d.bus.WithinScopedTx(ctx, s, func(ts *scoped.Scoped) error {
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

func (d *Delivery) insertRecipients(ctx context.Context, s *scoped.Scoped, current *ent.Broadcast) error {
	// The audience is read in one transaction with the sets its Condition's tests are answered with
	// (ADR 0347); the rows are written after it, through s.
	var planned []plannedRecipient
	err := d.audiences.reading(ctx, s, func(ts *scoped.Scoped) error {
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

	// The rows are committed together. A job ending on the account or the top-up queues a row as soon
	// as it is seen, and a Broadcast whose queued rows are all decided ends as sent: a plan that died
	// with part of them committed would leave the rest of the audience out.
	if _, ok := s.Underlying(); ok {
		return d.writeRecipients(ctx, s, current, planned)
	}
	return d.bus.WithinScopedTx(ctx, s, func(ts *scoped.Scoped) error {
		return d.writeRecipients(ctx, ts, current, planned)
	})
}

// writeRecipients creates one pending row per recipient, batched. OnConflict-ignore makes a
// re-planned (retried) job converge instead of tripping the unique index: a row that exists keeps the
// due moment it was frozen with, which is never computed again. Each new row waits in the backlog
// for its job (ADR 0398), from its due moment, else from the start: now, or the Broadcast's
// scheduled time when that is later.
func (d *Delivery) writeRecipients(ctx context.Context, s *scoped.Scoped, current *ent.Broadcast, planned []plannedRecipient) error {
	start := lo.Latest(d.now(), lo.FromPtr(current.ScheduledAt))
	b, err := getWithVariants(ctx, s, current.ID)
	if err != nil {
		return err
	}
	variants, err := variantsOf(b)
	if err != nil {
		return err
	}
	// The Variant each recipient is sent, and whether it is in the test share of a Split test (ADR
	// 0152). Outside the share it waits for the Winner, with no place in the backlog, unless one is
	// picked already.
	winner := WinnerOf(variants)
	share := testshare.Share{BroadcastID: b.ID, Percent: lo.FromPtr(b.TestShare), Variants: len(variants)}
	assign := func(contactID int64) (variant *ent.BroadcastVariant, inTest bool) {
		if len(variants) == 1 {
			return variants[0], false
		}
		if in, i := share.Assign(contactID); in {
			return variants[i], true
		}
		return winner, false
	}
	for chunk := range slices.Chunk(planned, recipientInsertChunk) {
		builders := lo.Map(chunk, func(r plannedRecipient, _ int) *scoped.BroadcastRecipientScopedCreate {
			create := s.BroadcastRecipient().Create().SetBroadcastID(current.ID).SetContactID(r.contactID)
			variant, inTest := assign(r.contactID)
			create.SetInTest(inTest)
			if variant != nil {
				create.SetVariantID(variant.ID).SetQueueAt(lo.FromPtrOr(r.dueAt, start))
			}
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
func (d *Delivery) recipientsOf(ctx context.Context, s *scoped.Scoped, b *ent.Broadcast, audience *ent.ContactQuery) ([]plannedRecipient, error) {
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
func freezeSpan(ctx context.Context, s *scoped.Scoped, b *ent.Broadcast) error {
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

// uncountable answers ErrNoAudience as ErrAudienceUncountable; every other answer is its own.
func uncountable(err error) error {
	if errors.Is(err, ErrNoAudience) {
		return ErrAudienceUncountable.With(validation.TextOf(err))
	}
	return err
}

// audiences resolves the audience of a Broadcast's plan: eligibility narrows it to the reachable
// Contacts, and its Condition compiles over the Instance clock, which a relative date counts back
// from.
type audiences struct {
	bus        *events.Bus
	conditions *condition.Module
	// out tells the Send route, whose sender says whether the message delivers outside.
	out *outboundmessages.Module
}

func newAudiences(bus *events.Bus, out *outboundmessages.Module, conditions *condition.Module) audiences {
	return audiences{bus: bus, out: out, conditions: conditions}
}

// reading runs fn, which reads an audience through of, in one transaction: the temporary tables
// holding the sets that of copies live in it, and the count and the rows read one snapshot, with the
// store or Postgres throughout. s already in a transaction is read in it.
func (a audiences) reading(ctx context.Context, s *scoped.Scoped, fn func(ts *scoped.Scoped) error) error {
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
func (a audiences) of(ctx context.Context, s *scoped.Scoped, b *ent.Broadcast) (*ent.ContactQuery, error) {
	audience, _, err := a.pinned(ctx, s, b, false)
	return audience, err
}

// pinned is of, and with apart, on email, the audience beside those left out of it as unverified
// alone, with what tells them apart (matching).
func (a audiences) pinned(ctx context.Context, s *scoped.Scoped, b *ent.Broadcast, apart bool) (*ent.ContactQuery, leftOut, error) {
	if b.SegmentID == nil || b.SegmentVersion == nil {
		return nil, nil, fmt.Errorf("%w: broadcast %d: it pinned no version of its segment", ErrNoAudience, b.ID)
	}
	cond, err := segments.NewVersions().ConditionOf(ctx, s, *b.SegmentID, b.SegmentVersion)
	if errors.Is(err, segments.ErrNotFound) || errors.Is(err, segments.ErrVersionNotFound) {
		return nil, nil, fmt.Errorf("%w: broadcast %d: %w", ErrNoAudience, b.ID, err)
	}
	if err != nil {
		return nil, nil, err
	}
	// The sets of its tests, which the query it returns reads: s must be the scope of reading.
	conditions, err := a.conditions.WithSetsOf(ctx, s, cond)
	if errors.Is(err, condition.ErrInvalid) {
		return nil, nil, fmt.Errorf("broadcasts: broadcast %d: %w: condition: %w", b.ID, ErrNoAudience, err)
	}
	if err != nil {
		return nil, nil, err
	}
	audience, unverified, err := audiences{bus: a.bus, out: a.out, conditions: conditions}.matching(ctx, s, audienceQuery{
		channel: b.Channel, integrationID: b.IntegrationID, topicID: lo.FromPtr(b.TopicID), condition: cond, apart: apart,
	})
	if err != nil {
		return nil, nil, fmt.Errorf("broadcasts: broadcast %d: %w", b.ID, err)
	}
	return audience, unverified, nil
}

// audienceQuery is what an audience is read for: the Channel, the Integration it routes through
// (nil: the Channel's default), the Topic it is sent under (0 for none, ADR 0276), the Condition of
// its Segment, and whether those left out as unverified are asked for apart.
type audienceQuery struct {
	channel       channels.Channel
	integrationID *int64
	topicID       int64
	condition     conditiontree.Segment
	apart         bool
}

// matching is the Contacts a Broadcast of in takes from those its Condition matches: the ones with
// an eligible Destination on its Channel, whom no opt-out of `broadcasts` or of
// the Topic stops, as the check of each send decides (eligibility.BroadcastMode). A Condition that does not compile is ErrNoAudience. The
// plan and the share outside the Sending window both read the audience through it, so the two
// cannot drift. With apart, on email, the query also takes those the verified address rule alone
// leaves out, and the leftOut answered tells them apart; it is nil otherwise.
func (a audiences) matching(ctx context.Context, s *scoped.Scoped, in audienceQuery) (*ent.ContactQuery, leftOut, error) {
	resolvedID, err := integrations.NewRoutes().AudienceIntegrationID(ctx, s, in.channel, in.integrationID)
	if err != nil {
		return nil, nil, err
	}
	route, err := a.out.Route(ctx, s, in.channel, in.integrationID)
	if err != nil {
		return nil, nil, err
	}
	reached, err := eligibility.BroadcastAudience(in.channel, resolvedID, in.topicID, route.Captures())
	if err != nil {
		return nil, nil, err
	}
	var unverified leftOut
	switch in.channel {
	case channels.Email:
		if in.apart {
			reached, unverified = eligibility.BroadcastAudienceBesideUnverified(in.topicID, route.Captures())
		}
	case channels.SMS, channels.WhatsApp, channels.Telegram: // No address to verify.
	}
	audience := s.Contact().Query().Where(reached)
	pred, err := a.conditions.Compile(ctx, s, in.condition)
	if errors.Is(err, condition.ErrInvalid) {
		return nil, nil, fmt.Errorf("%w: condition: %w", ErrNoAudience, err)
	}
	if err != nil {
		return nil, nil, err
	}
	return audience.Where(pred), unverified, nil
}

// leftOut is true of a Contact of an audience query that the verified address rule leaves out of the
// audience (eligibility.BroadcastAudienceBesideUnverified).
type leftOut = func(*sql.Selector) *sql.Predicate

// AudienceSize is how many Contacts the plan of the Broadcast b, which has left draft, would take
// if it ran now, on the Instance clock: an estimate for a scheduled Broadcast, whose audience is
// taken when it starts. ErrNoAudience when its plan would fail it instead.
func (m *Module) AudienceSize(ctx context.Context, s *scoped.Scoped, b *ent.Broadcast) (int, error) {
	count, err := m.audienceCount(ctx, s, b, false)
	return count.Recipients, err
}

// AudienceCount is the Contacts a plan would take (ADR 0149).
type AudienceCount struct {
	Recipients int
	// TestRecipients is how many of them would be in the test share of a Split test (ADR 0152); nil
	// for a Broadcast that is none.
	TestRecipients *int
	// LeftOutUnverified is how many the verified address rule alone leaves out of Recipients (ADR
	// 0428), 0 unless it was asked for.
	LeftOutUnverified int
}

// audienceCount is AudienceSize with the size of a Split test's test share and, with apart, of those
// left out as unverified, counted in the same read of the audience. b is loaded with its Variants.
func (m *Module) audienceCount(ctx context.Context, s *scoped.Scoped, b *ent.Broadcast, apart bool) (AudienceCount, error) {
	var count AudienceCount
	err := m.audiences.reading(ctx, s, func(ts *scoped.Scoped) error {
		audience, unverified, err := m.audiences.pinned(ctx, ts, b, apart)
		if err != nil {
			return err
		}
		if !isSplitTest(b) || b.TestShare == nil {
			if unverified == nil {
				count.Recipients, err = audience.Count(ctx)
				return err
			}
			count.Recipients, count.LeftOutUnverified, err = countApart(ctx, audience, unverified)
			return err
		}
		// The share is decided Contact by Contact, as the plan decides it, so the two agree.
		var ids []int64
		if unverified == nil {
			ids, err = audience.IDs(ctx)
		} else {
			ids, count.LeftOutUnverified, err = idsApart(ctx, audience, unverified)
		}
		if err != nil {
			return err
		}
		share := testshare.Share{BroadcastID: b.ID, Percent: *b.TestShare, Variants: len(b.Edges.Variants)}
		count.Recipients = len(ids)
		count.TestRecipients = new(lo.CountBy(ids, func(id int64) bool {
			in, _ := share.Assign(id)
			return in
		}))
		return nil
	})
	return count, err
}

// countApart counts the Contacts of audience that are its Recipients and the ones unverified leaves
// out, in one query.
func countApart(ctx context.Context, audience *ent.ContactQuery, unverified leftOut) (recipients, left int, err error) {
	var rows []struct {
		Recipients int `sql:"recipients"`
		Left       int `sql:"left_out"`
	}
	err = audience.Modify(func(sel *sql.Selector) {
		sel.Select()
		// raw sql: one aggregate with a FILTER on each side of the verified address layer; ent has no
		// FILTER clause.
		sel.AppendSelectExprAs(sql.ExprFunc(func(b *sql.Builder) {
			b.WriteString("COUNT(*) FILTER (WHERE NOT ").Wrap(func(b *sql.Builder) { b.Join(unverified(sel)) }).WriteString(")")
		}), "recipients")
		// raw sql: as above.
		sel.AppendSelectExprAs(sql.ExprFunc(func(b *sql.Builder) {
			b.WriteString("COUNT(*) FILTER (WHERE ").Join(unverified(sel)).WriteString(")")
		}), "left_out")
	}).Scan(ctx, &rows)
	if err != nil {
		return 0, 0, fmt.Errorf("broadcasts: count the audience: %w", err)
	}
	if len(rows) != 1 {
		return 0, 0, fmt.Errorf("broadcasts: count the audience: expected one row, got %d", len(rows))
	}
	return rows[0].Recipients, rows[0].Left, nil
}

// idsApart is the ids of the Recipients of audience, and how many unverified leaves out, in one query.
func idsApart(ctx context.Context, audience *ent.ContactQuery, unverified leftOut) (recipients []int64, left int, err error) {
	var rows []struct {
		ID         int64 `sql:"id"`
		Unverified bool  `sql:"unverified"`
	}
	err = audience.Modify(func(sel *sql.Selector) {
		sel.Select(sql.As(sel.C(contact.FieldID), "id"))
		// raw sql: the verified address layer selected as a column; ent has no expression to select.
		sel.AppendSelectExprAs(sql.ExprFunc(func(b *sql.Builder) { b.Join(unverified(sel)) }), "unverified")
	}).Scan(ctx, &rows)
	if err != nil {
		return nil, 0, fmt.Errorf("broadcasts: read the audience: %w", err)
	}
	for _, r := range rows {
		if r.Unverified {
			left++
			continue
		}
		recipients = append(recipients, r.ID)
	}
	return recipients, left, nil
}

// callsPerRecipient is how many calls to the provider each of the recipients makes, in their
// order (outboundmessages.Module.CallsPerContact): the Provider limit counts calls, not messages.
func (d *Delivery) callsPerRecipient(ctx context.Context, s *scoped.Scoped, b *ent.Broadcast, route outboundmessages.Route, recipientIDs []int64) ([]int, error) {
	contactIDs := make([]int64, len(recipientIDs))
	switch b.Channel {
	case channels.Telegram:
		// Read by the Broadcast, not by an IN list of the ids: one bind parameter per recipient would
		// not fit a large audience in a statement.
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
		for i, id := range recipientIDs {
			contactIDs[i] = contactOf[id]
		}
	case channels.Email, channels.SMS, channels.WhatsApp: // One call each, whoever the recipient is: their number is enough.
	}
	return d.out.CallsPerContact(ctx, s, outboundmessages.CallsPerContactInput{Channel: b.Channel, Route: route, ContactIDs: contactIDs})
}

// Pace records when the last send to the recipients is expected to go at the Provider limit of the
// Broadcast's Send route (ADR 0023), which the estimate of its end reads. It times no job: a send
// keeps the limit where it spends it (ADR 0409). Each send has an earliest moment: its due moment
// under a Local-time schedule (ADR 0157), else the start, never before now; on this timeline a send
// goes at its earliest or one step per call of the one before it after that one, whichever is later,
// a step being one over the rate per second (a Telegram Contact with several chats makes one call per
// chat). The maximum per 24 hours is no part of it (ADR 0406). The start is now on the Instance
// clock, or the Broadcast's scheduled time when that is later. Nothing is recorded when nothing
// limits the route and the schedule is a moment. A route that cannot send holds the Broadcast
// (*HeldError, its reason recorded), as Send would hold each of its messages.
func (d *Delivery) Pace(ctx context.Context, s *scoped.Scoped, id int64, recipientIDs []int64) error {
	b, err := s.Broadcast().Get(ctx, id)
	if err != nil {
		return fmt.Errorf("load broadcast %d: %w", id, err)
	}
	channel := b.Channel
	route, err := d.out.Route(ctx, s, channel, b.IntegrationID)
	if err != nil {
		return err
	}
	if route.Held() {
		if err := setHold(ctx, s, b.ID, route.Hold); err != nil {
			return err
		}
		return &HeldError{Reason: route.Hold}
	}
	step := route.Interval()
	n := len(recipientIDs)
	local := b.LocalDate != nil
	if n == 0 || step <= 0 && !local {
		return s.Broadcast().UpdateOneID(b.ID).ClearLastScheduledAt().Exec(ctx)
	}
	now := d.now()
	start := lo.Latest(now, lo.FromPtr(b.ScheduledAt))
	earliest, err := earliestOf(ctx, s, b, recipientIDs, start, now)
	if err != nil {
		return err
	}
	var times []time.Time
	if step > 0 {
		calls, err := d.callsPerRecipient(ctx, s, b, route, recipientIDs)
		if err != nil {
			return err
		}
		times = pacing.Spread(earliest, step, calls)
	} else {
		// Nothing limits the route, and a Local-time schedule still gives each send its due moment.
		times = earliest
	}
	last := slices.MaxFunc(times, time.Time.Compare)
	return s.Broadcast().UpdateOneID(b.ID).SetLastScheduledAt(last).Exec(ctx)
}

// earliestOf is the earliest moment each of the recipients may be sent at: its due moment under a
// Local-time schedule (ADR 0157), else start, in either case never before now.
func earliestOf(ctx context.Context, s *scoped.Scoped, b *ent.Broadcast, recipientIDs []int64, start, now time.Time) ([]time.Time, error) {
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
		earliest[i] = lo.Latest(at, now)
	}
	return earliest, nil
}
