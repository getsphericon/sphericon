package broadcasts

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	entbinding "github.com/getsphericon/sphericon/ent/binding"
	"github.com/getsphericon/sphericon/ent/broadcastrecipient"
	"github.com/getsphericon/sphericon/internal/domain/contacts/condition"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/kernel/channels"
	"github.com/getsphericon/sphericon/internal/kernel/conditiontree"
	"github.com/getsphericon/sphericon/internal/kernel/emailrender"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/kernel/smsrender"
	"github.com/getsphericon/sphericon/internal/kernel/telegramrender"
)

// recipientInsertChunk bounds a single CreateBulk so a very large audience is planned in
// batches rather than one giant statement.
const recipientInsertChunk = 1000

// Send is one recipient's send to schedule. A zero At means as soon as possible: the
// Broadcast is not paced.
type Send struct {
	RecipientID int64
	At          time.Time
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
func failPlan(ctx context.Context, s *ent.Scoped, id int64, cause error, at time.Time) error {
	if err := fail(ctx, s, id, at); err != nil {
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
// starts at Outbound send's clock, the one its Deferrals of the same recipients read.
func (d *Delivery) Run(ctx context.Context, s *ent.Scoped, id int64) error {
	return d.run(ctx, s, id, triggerPlan)
}

func (d *Delivery) run(ctx context.Context, s *ent.Scoped, id int64, t trigger) error {
	ids, err := d.plan(ctx, s, id, t)
	if errors.Is(err, ErrPlanFailed) {
		return nil // the Broadcast failed once, recorded as such: a retry would only fail again
	}
	if err != nil || len(ids) == 0 {
		return err
	}
	times, err := d.Pace(ctx, s, id, ids)
	if err != nil {
		return err
	}
	sends := make([]Send, len(ids))
	for i, rid := range ids {
		sends[i].RecipientID = rid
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
	return d.plan(ctx, s, id, triggerPlan)
}

func (d *Delivery) plan(ctx context.Context, s *ent.Scoped, id int64, t trigger) ([]int64, error) {
	// A sent or failed Broadcast is past its plan: a late or retried job is refused here,
	// before a Hold reason is recorded on it.
	if err := canBegin(ctx, s, id, t); err != nil {
		return nil, err
	}
	b, err := s.Broadcast().Get(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("load broadcast %d: %w", id, err)
	}

	// Ask Outbound send whether this workspace can send now, before any recipient row
	// exists: a Workspace freeze, no Integration, or an unverified From domain is a
	// reversible hold (ADR 0015): the broadcast keeps its status, records why, and the
	// plan is retried later; it is not failed.
	content, err := outboundmessages.BroadcastContent(b)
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
	if err := begin(ctx, s, b.ID, t, d.out.Now()); err != nil {
		return nil, err
	}
	if err := clearHold(ctx, s, b.ID); err != nil {
		return nil, err
	}

	// Content that cannot render would fail every recipient: fail the broadcast once, here,
	// before any recipient row exists (ADR 0015).
	if verr := renderable(content); verr != nil {
		return nil, failPlan(ctx, s, b.ID, fmt.Errorf("broadcast %d: content does not render: %w", b.ID, verr), d.out.Now())
	}

	// The Broadcast is read again: begin has taken the copy of a draft's Condition. An audience
	// that cannot be resolved fails the Broadcast.
	armed, err := s.Broadcast().Get(ctx, b.ID)
	if err != nil {
		return nil, fmt.Errorf("load broadcast %d: %w", b.ID, err)
	}
	audience, err := d.audiences.of(ctx, s, armed)
	if errors.Is(err, ErrNoAudience) {
		return nil, failPlan(ctx, s, b.ID, err, d.out.Now())
	}
	if err != nil {
		return nil, err
	}

	contactIDs, err := audience.IDs(ctx)
	if err != nil {
		return nil, err
	}

	// Create one pending row per recipient, batched. OnConflict-ignore makes a
	// re-planned (retried) job converge instead of tripping the unique index.
	for chunk := range slices.Chunk(contactIDs, recipientInsertChunk) {
		builders := lo.Map(chunk, func(cid int64, _ int) *ent.BroadcastRecipientScopedCreate {
			return s.BroadcastRecipient().Create().SetBroadcastID(b.ID).SetContactID(cid)
		})
		if err := s.BroadcastRecipient().CreateBulk(builders...).
			OnConflictColumns("workspace_id", "broadcast_id", "contact_id").
			Ignore().
			Exec(ctx); err != nil {
			return nil, err
		}
	}

	// Re-read the full row set so the returned ids are complete and retry-safe
	// (independent of which rows this attempt actually inserted).
	ids, err := s.BroadcastRecipient().Query().
		Where(broadcastrecipient.BroadcastID(b.ID)).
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
		if err := finalize(ctx, s, b.ID, d.out.Now()); err != nil {
			return nil, err
		}
	}
	return ids, nil
}

// renderable is the Channel's own check that content renders at all, before anything is sent: on
// email a subject and body that Liquid and the HTML parser take.
func renderable(content outboundmessages.Content) error {
	switch c := content.(type) {
	case outboundmessages.EmailContent:
		return emailrender.Check(c.Subject, c.Body)
	case outboundmessages.TelegramContent:
		return telegramrender.Check(c.Text)
	case outboundmessages.SMSContent:
		return smsrender.Check(c.Text)
	default:
		return fmt.Errorf("broadcasts: no render check for %T", content)
	}
}

// ErrNoAudience marks a Broadcast whose audience cannot be resolved: a Segment Broadcast without
// the copy of its Condition, or a copy that no longer compiles. Its plan fails it.
var ErrNoAudience = errors.New("broadcasts: the audience of the broadcast cannot be resolved")

// audiences resolves the audience of a Broadcast's plan: eligibility narrows it to the reachable
// Contacts, and its Condition compiles over Outbound send's clock, which a relative date counts back
// from.
type audiences struct {
	conditions *condition.Module
}

func newAudiences(out *outboundmessages.Module) audiences {
	return audiences{conditions: condition.New(out.Now)}
}

// of is the Contacts the plan of the Broadcast b, which has left draft, takes: the
// Workspace's Contacts narrowed by the Condition copied from its Segment when it left draft (ADR
// 0065; a Broadcast to all contacts is not narrowed) and by its Channel's Destination: they have
// one, and it is eligible. Eligibility is derived (ADR 0001): suppressed destinations and ones
// unsubscribed from the "broadcasts" source (or from everything) are excluded at the query level.
// A Contact without a Destination (on Telegram, an eligible Binding on the routed Integration) is left out, so no row is created that could never send and
// would block finalization forever.
func (a audiences) of(ctx context.Context, s *ent.Scoped, b *ent.Broadcast) (*ent.ContactQuery, error) {
	var cond *conditiontree.Segment
	if b.SegmentID != nil {
		if b.Condition == nil {
			return nil, fmt.Errorf("%w: broadcast %d: the condition of segment %d was not copied", ErrNoAudience, b.ID, *b.SegmentID)
		}
		cond = b.Condition
	}
	audience, err := a.matching(ctx, s, b.Channel, b.IntegrationID, cond)
	if err != nil {
		return nil, fmt.Errorf("broadcasts: broadcast %d: %w", b.ID, err)
	}
	return audience, nil
}

// matching is the Contacts a Broadcast on the Channel ch, routed through the Integration
// integrationID (nil: the Channel's default), takes from those cond matches (nil: every Contact):
// the ones with an eligible Destination on ch. A cond that does not compile is ErrNoAudience. The
// plan and the share outside the Sending window both read the audience through it, so the two
// cannot drift.
func (a audiences) matching(ctx context.Context, s *ent.Scoped, ch channels.Channel, integrationID *int64, cond *conditiontree.Segment) (*ent.ContactQuery, error) {
	resolvedID, err := integrations.NewRoutes().AudienceIntegrationID(ctx, s, ch, integrationID)
	if err != nil {
		return nil, err
	}
	reached, err := eligibility.BroadcastAudience(ch, resolvedID)
	if err != nil {
		return nil, err
	}
	audience := s.Contact().Query().Where(reached)
	if cond == nil {
		return audience, nil
	}
	pred, err := a.conditions.Compile(ctx, s, *cond)
	if errors.Is(err, condition.ErrInvalid) {
		return nil, fmt.Errorf("%w: condition: %w", ErrNoAudience, err)
	}
	if err != nil {
		return nil, err
	}
	return audience.Where(pred), nil
}

// AudienceSize is how many Contacts the plan of the Broadcast b, which has left draft, would take
// if it ran now, on Outbound send's clock: an estimate for a scheduled Broadcast, whose audience is
// taken when it starts. ErrNoAudience when its plan would fail it instead.
func (m *Module) AudienceSize(ctx context.Context, s *ent.Scoped, b *ent.Broadcast) (int, error) {
	audience, err := m.audiences.of(ctx, s, b)
	if err != nil {
		return 0, err
	}
	return audience.Count(ctx)
}

// spread is each send's time: a send starts as many steps after start as the calls to the provider
// the sends before it make, a step being one call's share of the limit.
func spread(start time.Time, step time.Duration, calls []int) []time.Time {
	times := make([]time.Time, len(calls))
	before := 0
	for i, n := range calls {
		times[i] = start.Add(time.Duration(before) * step)
		before += n
	}
	return times
}

// callsPerRecipient is how many calls to the provider each of the recipients makes, in their
// order: the Provider limit counts calls, not messages. On email it is one, on Telegram one per
// Binding the Contact has on the routed Integration. A Binding that
// turns out ineligible at send time still counts, so the estimate errs on the slow side. It is at
// least one: a recipient with no Binding left makes none, but is still paced.
func callsPerRecipient(ctx context.Context, s *ent.Scoped, b *ent.Broadcast, route outboundmessages.Route, recipientIDs []int64) ([]int, error) {
	calls := make([]int, len(recipientIDs))
	for i := range calls {
		calls[i] = 1
	}
	switch b.Channel {
	case channels.Telegram:
		if route.Integration == nil || len(recipientIDs) == 0 {
			return calls, nil
		}
		return telegramCallsPerRecipient(ctx, s, b, route, recipientIDs, calls)
	case channels.Email, channels.SMS: // Each recipient accounts for one call.
	}
	return calls, nil
}

func telegramCallsPerRecipient(ctx context.Context, s *ent.Scoped, b *ent.Broadcast, route outboundmessages.Route, recipientIDs []int64, calls []int) ([]int, error) {
	contacts, err := s.BroadcastRecipient().Query().
		Where(broadcastrecipient.IDIn(recipientIDs...)).
		Select(broadcastrecipient.FieldContactID).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("broadcasts: recipients of broadcast %d: %w", b.ID, err)
	}
	contactOf := make(map[int64]int64, len(contacts))
	owned := make([]int64, 0, len(contacts))
	for _, r := range contacts {
		contactOf[r.ID] = r.ContactID
		owned = append(owned, r.ContactID)
	}
	bound := make(map[int64]int, len(owned))
	for chunk := range slices.Chunk(owned, recipientInsertChunk) {
		rows, err := s.Binding().Query().
			Where(
				entbinding.IntegrationID(route.Integration.ID),
				entbinding.ContactIDIn(chunk...),
			).
			All(ctx)
		if err != nil {
			return nil, fmt.Errorf("broadcasts: bindings of broadcast %d: %w", b.ID, err)
		}
		for _, row := range rows {
			bound[*row.ContactID]++
		}
	}
	for i, id := range recipientIDs {
		calls[i] = max(1, bound[contactOf[id]])
	}
	return calls, nil
}

// Pace spreads the sends to the recipients over time at the Provider limit of the Broadcast's Send
// route (ADR 0023): a send is scheduled one step after the one before it per call that one makes
// to the provider (a Telegram Contact with several chats makes one per chat), a step being one over
// the effective rate, so the limiter is a guard and a Deferral the rare case. The start is now on
// Outbound send's clock, the one its Deferrals of the same recipients read, or the Broadcast's
// scheduled time when that is later. It records the last scheduled time on the
// Broadcast, from which the progress estimate is derived, and returns nil (every send at once)
// when nothing limits the route. A route that cannot send is not paced: the Broadcast is held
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
	if step <= 0 || n == 0 {
		return nil, s.Broadcast().UpdateOneID(b.ID).ClearLastScheduledAt().Exec(ctx)
	}
	start := d.out.Now()
	if b.ScheduledAt != nil && b.ScheduledAt.After(start) {
		start = *b.ScheduledAt
	}
	calls, err := callsPerRecipient(ctx, s, b, route, recipientIDs)
	if err != nil {
		return nil, err
	}
	times := spread(start, step, calls)
	return times, s.Broadcast().UpdateOneID(b.ID).SetLastScheduledAt(times[n-1]).Exec(ctx)
}
