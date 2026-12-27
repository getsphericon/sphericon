package jobs

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/domain/contacts/visitors"
	"github.com/getsphericon/sphericon/internal/domain/instance/activityfacts"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/reactions"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/rules"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/workspaceresults"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
	"github.com/getsphericon/sphericon/internal/usecase/orderrecording"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// The consumers of the domain events that core owns (ADR 0101). Each is an entry of EventConsumers,
// whose filter reads only the published event, and the job the publish queues for it: a job kind of its
// own whose args embed events.EventJob, with a worker, or the evaluation the event asks for
// (against the Automations, against the Rules), queued at once. The application registers the entries on the bus when it is wired, and the
// Edition registers its own beside them; the events module knows none of them.

// EventConsumers are core's consumers of the domain events, for the bus to insert their jobs.
func EventConsumers() []events.Consumer {
	return []events.Consumer{
		{Wants: observesMessage, Job: observeMessage, Replay: events.RetainForReplay[MessageObservationArgs](1)},
		{Wants: isOrder, Job: projectOrder},
		// An order Event's Rule and Trigger jobs are queued by the orders job (ADR 0235).
		{Wants: reactions.Reactive, Job: evaluateTrigger, QueuedBy: OrderEventArgs{}.Kind()},
		{Wants: rules.Fires, Job: evaluateRules, QueuedBy: OrderEventArgs{}.Kind()},
		{Wants: events.ReachesWebhooks, Job: events.EnvelopeJob[WebhookEventArgs]},
		{Wants: countsOnBroadcast, Job: func(p events.Published) (river.JobArgs, error) {
			e, _ := p.Event.(*contactevents.MessageUnsubscribed) // countsOnBroadcast established the type.
			return BroadcastUnsubscribeEventArgs{WorkspaceID: p.Envelope.WorkspaceID, MessageID: e.OutboundMessageID, ObservedAt: e.ObservedAt}, nil
		}, Replay: events.RetainForReplay[BroadcastUnsubscribeEventArgs](1)},
		{Wants: callsForNotices, Job: events.EnvelopeJob[NoticeEventArgs]},
		{Wants: func(p events.Published) bool { return activityfacts.Tells(p.Event) }, Job: events.EnvelopeJob[InstanceActivityEventArgs]},
		{Wants: withdrawsTracking, Job: withdrawTracking},
		{Wants: mayBeCredited, Job: creditResult, Many: creditResults},
	}
}

// mayBeCredited wants a stored Event of a known Contact that a Result may name (ADR 0404), loaded
// history included. An Event of an unknown Visitor is credited once Identify gives it a Contact.
// The Contact's creation, and what the write that created it says of it (Envelope.NewContact), can
// have no earlier click and ask for none, so an import of new Contacts queues no job. An Order
// Completed waits for its Order, so the orders job queues its credit (queueCredit); an order Event of
// the tracker is no Result (ADR 0404).
func mayBeCredited(p events.Published) bool {
	if e, ok := p.Event.(*events.CollectedEvent); ok && orders.IsOrderAction(e.Action) &&
		(!orders.Reports(e) || e.Action == orders.ActionCompleted) {
		return false
	}
	return p.EventRowID != 0 && p.Projection.ContactID != 0 &&
		p.Projection.Action != systemevent.ContactCreated && !p.Envelope.NewContact &&
		workspaceresults.MayCount(p.Projection.Action)
}

func creditResult(p events.Published) (river.JobArgs, error) {
	return creditResults([]events.Published{p})
}

// creditResults is the one job for the events of one Workspace.
func creditResults(ps []events.Published) (river.JobArgs, error) {
	return ResultCreditEventArgs{
		WorkspaceID: ps[0].Envelope.WorkspaceID,
		EventRowIDs: lo.Map(ps, func(p events.Published, _ int) int64 { return p.EventRowID }),
	}, nil
}

// ResultCreditEventArgs is the job that credits stored Events to the Results they match. It names
// the Events' rows and nothing of a person.
type ResultCreditEventArgs struct {
	jobkind.Workspace

	EventRowIDs []int64 `json:"eventRowIds"`
}

func (ResultCreditEventArgs) Kind() string { return "event_result_credit" }
func (ResultCreditEventArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{Queue: events.QueueEvents}
}

// ResultCreditWorker credits Events to the Results of its Workspace (workspaceresults.Credit).
type ResultCreditWorker struct {
	river.WorkerDefaults[ResultCreditEventArgs]

	ent     *ent.Client
	results *workspaceresults.Module
}

// NewResultCreditWorker is the Result credit consumer's worker over the raw client, which it scopes
// to the job's Workspace.
func NewResultCreditWorker(client *ent.Client, results *workspaceresults.Module) *ResultCreditWorker {
	return &ResultCreditWorker{ent: client, results: results}
}

func (w *ResultCreditWorker) Work(ctx context.Context, job *river.Job[ResultCreditEventArgs]) error {
	return w.results.Credit(ctx, w.ent.Scoped(job.Args.WorkspaceID), job.Args.EventRowIDs)
}

// VisitorResultCreditWorker credits the Events an Identify stitched onto a Contact to the Results of
// its Workspace (workspaceresults.CreditStitched).
type VisitorResultCreditWorker struct {
	river.WorkerDefaults[visitors.EventsStitchedArgs]

	ent     *ent.Client
	results *workspaceresults.Module
}

// NewVisitorResultCreditWorker is the worker of visitors.EventsStitchedArgs over the raw client, which
// it scopes to the job's Workspace.
func NewVisitorResultCreditWorker(client *ent.Client, results *workspaceresults.Module) *VisitorResultCreditWorker {
	return &VisitorResultCreditWorker{ent: client, results: results}
}

func (w *VisitorResultCreditWorker) Work(ctx context.Context, job *river.Job[visitors.EventsStitchedArgs]) error {
	return w.results.CreditStitched(ctx, w.ent.Scoped(job.Args.WorkspaceID), job.Args)
}

// WebhookEventArgs is the webhooks consumer's job (ADR 0039): an event to fan out to the
// Workspace's Webhook endpoints. The producer never reads the endpoints; the job does.
type WebhookEventArgs struct {
	events.EventJob
}

func (WebhookEventArgs) Kind() string { return "event_webhook" }

// WebhookEventWorker serializes an event into its public webhook body (events.WebhookDeliveryOf)
// and hands it to the dispatcher, which queues one delivery job per enabled endpoint whose filter
// matches. It is a raw-client entry (ADR 0017): the envelope carries only a Workspace id, so the
// scope handed to the dispatcher is built here. An event that names a Contact by id is delivered
// only while the Contact exists: one erased since the event was published gets no delivery queued
// (ADR 0021). An event that names only a Destination, and contact.erased, have no Contact to load
// and are delivered as published.
type WebhookEventWorker struct {
	river.WorkerDefaults[WebhookEventArgs]

	ent        *ent.Unscoped
	dispatcher events.WebhookDispatcher
	registry   *events.Registry
}

// NewWebhookEventWorker is the webhooks consumer's worker over the access across Workspaces and the
// dispatcher.
func NewWebhookEventWorker(unscoped *ent.Unscoped, dispatcher events.WebhookDispatcher, registry *events.Registry) *WebhookEventWorker {
	return &WebhookEventWorker{ent: unscoped, dispatcher: dispatcher, registry: registry}
}

func (w *WebhookEventWorker) Work(ctx context.Context, job *river.Job[WebhookEventArgs]) error {
	env := job.Args.Envelope
	d, allowed, err := w.registry.LiveWebhookDeliveryOf(env)
	if err != nil || !allowed {
		return err
	}
	if d.ContactID == 0 {
		return w.dispatcher.Dispatch(ctx, w.ent.Scoped(env.WorkspaceID), d)
	}
	s, err := contactScope(ctx, w.ent, d.ContactID, env.WorkspaceID)
	if err != nil || s == nil {
		return err // erased after the event was published: nothing about it leaves
	}
	return w.dispatcher.Dispatch(ctx, s, d)
}

// evaluateTrigger is the automations consumer's job: the evaluation of the Event against the
// Automations (EvaluateTriggerArgs), on its semantic action, so a Trigger can be "contact.created"
// or a customer's "page_view". The Event's row is stored by the publish that queues it, so the
// evaluation finds it among the Contact's.
// A marked Event (Envelope.SendLocked) is evaluated too: it enrolls no one, but it still ends an
// Enrollment as an exit or goal event.
func evaluateTrigger(p events.Published) (river.JobArgs, error) {
	env := p.Envelope
	return EvaluateTriggerArgs{
		WorkspaceID: env.WorkspaceID,
		ContactID:   p.Projection.ContactID,
		Action:      p.Projection.Action,
		OccurredAt:  env.OccurredAt,
		SourceID:    env.SourceID(),
		SendLocked:  env.SendLocked,
	}, nil
}

// evaluateRules is the rules consumer's job (ADR 0054): the evaluation of the Event against the
// Workspace's Rules (EvaluateRulesArgs). The Event's row is stored by the publish that queues it, so
// a Condition that counts the Contact's Events counts the one that fired the Rule. A Firing is
// unique on the Event's source id, so a retried job fires a Rule once.
func evaluateRules(p events.Published) (river.JobArgs, error) {
	env := p.Envelope
	return EvaluateRulesArgs{
		WorkspaceID: env.WorkspaceID,
		ContactID:   p.Projection.ContactID,
		Action:      p.Projection.Action,
		SourceID:    env.SourceID(),
		// Rules act only on events recorded after they were activated (ADR 0054).
		RecordedAt: env.RecordedAt,
		Properties: events.BoundedProperties(p.Projection.Properties),
	}, nil
}

// OrderEventArgs keeps the financial input even when a pending personal envelope is erased.
type OrderEventArgs struct {
	jobkind.Workspace
	orders.FinancialInput

	// Reactions says which of the Event's Rule and Trigger jobs the orders job queues once the
	// Event is recorded (ADR 0235); nil when none waits for it.
	Reactions *OrderReactionInput `json:"reactions,omitempty"`
}

// OrderReactionInput is what the orders job needs to queue the Rule and Trigger jobs the producer
// would have queued for the Event. It holds no personal identifier, as the rest of the job: the
// Contact, the properties and the source id are read from the Event's row when the jobs are queued, and an Event
// whose row Erasure removed queues none.
type OrderReactionInput struct {
	RowID      int64     `json:"rowId"`
	RecordedAt time.Time `json:"recordedAt"`
	SendLocked bool      `json:"sendLocked,omitempty"`
	Rules      bool      `json:"rules,omitempty"`
	Triggers   bool      `json:"triggers,omitempty"`
}

func (OrderEventArgs) Kind() string { return "event_order" }
func (OrderEventArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{Queue: events.QueueEvents}
}

func (OrderEventArgs) Plugins() []rivertype.Plugin {
	return []rivertype.Plugin{river.HookInsertBeginFunc(events.AnonymousJobMetadata)}
}

func projectOrder(p events.Published) (river.JobArgs, error) {
	in, err := orders.FinancialInputOf(p)
	if err != nil {
		return nil, err
	}
	args := OrderEventArgs{WorkspaceID: p.Envelope.WorkspaceID, FinancialInput: in}
	// The producer's own filters decide which jobs wait: a loaded history starts no Rule and no
	// Automation.
	evaluateRules, triggersToo := rules.Fires(p), reactions.Reactive(p)
	if evaluateRules || triggersToo {
		args.Reactions = &OrderReactionInput{
			RowID: p.EventRowID, RecordedAt: p.Envelope.RecordedAt,
			SendLocked: p.Envelope.SendLocked, Rules: evaluateRules, Triggers: triggersToo,
		}
	}
	return args, nil
}

// queueReactions queues the Rule and Trigger jobs of the order Event args name, in the transaction s
// is bound to, for the Contact the Event's row names (events.ReactionTo).
func queueReactions(ctx context.Context, s *ent.Scoped, q events.Enqueuer, args OrderEventArgs) error {
	r := args.Reactions
	if r == nil {
		return nil
	}
	reaction, err := events.ReactionTo(ctx, s, r.RowID)
	if err != nil || reaction == nil {
		return err
	}
	// River redelivers a job (a rescue, a retry of one that completed), and a worked orders job
	// runs this again: the same args are queued once (River's unique jobs), so each order Event
	// queues its reactions exactly once, whatever the number of attempts.
	once := &river.InsertOpts{UniqueOpts: river.UniqueOpts{ByArgs: true}}
	if r.Triggers {
		err = q.Enqueue(ctx, EvaluateTriggerArgs{
			WorkspaceID: args.WorkspaceID, ContactID: reaction.ContactID, Action: args.Action,
			OccurredAt: args.OccurredAt, SourceID: reaction.SourceID, SendLocked: r.SendLocked,
		}, once)
		if err != nil {
			return fmt.Errorf("queue the Automations' evaluation of the order Event: %w", err)
		}
	}
	if r.Rules {
		err = q.Enqueue(ctx, EvaluateRulesArgs{
			WorkspaceID: args.WorkspaceID, ContactID: reaction.ContactID, Action: args.Action,
			SourceID: reaction.SourceID, RecordedAt: r.RecordedAt, Properties: reaction.Properties,
		}, once)
		if err != nil {
			return fmt.Errorf("queue the Rules' evaluation of the order Event: %w", err)
		}
	}
	return nil
}

// OrderReactions is River's end-of-job hook of the orders job: a job that ends without recording its
// Event (discarded past its attempts, or cancelled by a refusal) still queues the Event's Rule and
// Trigger jobs, since a Rule reacts to the stored Event and a failure to record the Order must not
// swallow it (ADR 0235).
type OrderReactions struct {
	river.HookDefaults

	ent *ent.Client
	bus *events.Bus
}

// isCancel reports whether err cancels the job (river.JobCancel), which ends it as a discard does.
func isCancel(err error) bool {
	_, ok := errors.AsType[*rivertype.JobCancelError](err)
	return ok
}

var _ rivertype.HookWorkEnd = (*OrderReactions)(nil)

// NewOrderReactions is the hook over the raw client and the bus its jobs are queued through.
func NewOrderReactions(client *ent.Client, bus *events.Bus) *OrderReactions {
	return &OrderReactions{ent: client, bus: bus}
}

// WorkEnd queues the reactions of an orders job that has no attempt left. It returns err as it
// found it, so the job ends as River decides; a failure to queue is logged, and the Event's Rules
// are then missed, as they were when the producer's own insert was lost.
func (h *OrderReactions) WorkEnd(ctx context.Context, job *rivertype.JobRow, err error) error {
	if err == nil || job.Kind != (OrderEventArgs{}).Kind() || (job.Attempt < job.MaxAttempts && !isCancel(err)) {
		return err
	}
	var args OrderEventArgs
	if decodeErr := json.Unmarshal(job.EncodedArgs, &args); decodeErr != nil {
		slog.ErrorContext(ctx, "decode the orders job to queue its reactions", "job_id", job.ID, "error", decodeErr)
		return err
	}
	queued := h.bus.WithinScopedEnqueueTx(ctx, h.ent.Scoped(args.WorkspaceID), func(s *ent.Scoped, _ events.Publisher, q events.Enqueuer) error {
		return queueReactions(ctx, s, q, args)
	})
	if queued != nil {
		slog.ErrorContext(ctx, "queue the reactions of the ended orders job", "job_id", job.ID, "error", queued)
	}
	return err
}

// isOrder wants an order Event the shop reported (orders.Reports), loaded history included: a Backfill triggers no
// Automation and no Rule, but its Orders are revenue all the same.
func isOrder(p events.Published) bool {
	collected, ok := p.Event.(*events.CollectedEvent)
	return ok && orders.Reports(collected)
}

// OrderEventWorker reads an order Event into the Workspace's Orders. Jobs run concurrently and in
// any order: orderrecording.UseCase.RecordFromEvent takes a lock per Workspace, and an Event that arrives before the
// Order Completed it names is held until that one comes.
type OrderEventWorker struct {
	river.WorkerDefaults[OrderEventArgs]

	ent      *ent.Client
	recorder *orderrecording.UseCase
}

// NewOrderEventWorker is the orders consumer's worker over the raw client, whose scope of the Event's
// Workspace the recording use case opens the Event's transaction on through the bus.
func NewOrderEventWorker(client *ent.Client, recorder *orderrecording.UseCase) *OrderEventWorker {
	return &OrderEventWorker{ent: client, recorder: recorder}
}

func (w *OrderEventWorker) Work(ctx context.Context, job *river.Job[OrderEventArgs]) error {
	args := job.Args
	return w.recorder.RecordFromEvent(ctx, w.ent.Scoped(args.WorkspaceID), orderrecording.RecordInput{
		SourceRowID: args.SourceRowID,
		Event:       args.OrderEvent(),
		After: func(ctx context.Context, s *ent.Scoped, q events.Enqueuer) error {
			if err := w.queueCredit(ctx, s, q, args); err != nil {
				return err
			}
			return queueReactions(ctx, s, q, args)
		},
	})
}

// queueCredit queues the Result credit of the Order Completed args name, in the transaction s is
// bound to, once its Order is recorded. An Order with no credit gives a Result with none (ADR 0404),
// so it queues nothing: a guest's Order, and most of a loaded history.
func (w *OrderEventWorker) queueCredit(ctx context.Context, s *ent.Scoped, q events.Enqueuer, args OrderEventArgs) error {
	if args.Action != orders.ActionCompleted || args.Anonymous {
		return nil
	}
	credited, err := w.recorder.HasCredit(ctx, s, args.OriginKey, args.OrderID)
	if err != nil || !credited {
		return err
	}
	// Once per Event, as its reactions are.
	err = q.Enqueue(ctx, ResultCreditEventArgs{WorkspaceID: args.WorkspaceID, EventRowIDs: []int64{args.SourceRowID}},
		&river.InsertOpts{UniqueOpts: river.UniqueOpts{ByArgs: true}})
	if err != nil {
		return fmt.Errorf("queue the Result credit of the order Event: %w", err)
	}
	return nil
}

// BroadcastUnsubscribeEventArgs carries anonymous attribution to a received message on any
// Channel. It has no envelope or request metadata and survives Contact Erasure.
type BroadcastUnsubscribeEventArgs struct {
	jobkind.Workspace

	MessageID  int64     `json:"messageId"`
	ObservedAt time.Time `json:"observedAt"`
}

func (BroadcastUnsubscribeEventArgs) Kind() string { return "event_broadcast_unsubscribe" }
func (BroadcastUnsubscribeEventArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{Queue: events.QueueEvents}
}

// countsOnBroadcast selects the internal, anonymous attribution fact.
func countsOnBroadcast(p events.Published) bool {
	e, ok := p.Event.(*contactevents.MessageUnsubscribed)
	return ok && e.OutboundMessageID != 0
}

// BroadcastUnsubscribeEventWorker updates the Broadcast owner through its anonymous message
// reference; neither a Contact lookup nor the original personal event is needed.
type BroadcastUnsubscribeEventWorker struct {
	river.WorkerDefaults[BroadcastUnsubscribeEventArgs]

	ent        *ent.Client
	broadcasts *broadcasts.Module
}

// NewBroadcastUnsubscribeEventWorker is the broadcasts consumer's worker over the raw client: the
// envelope names the Workspace, which Work scopes to, and the Broadcasts record the unsubscribe.
func NewBroadcastUnsubscribeEventWorker(client *ent.Client, mod *broadcasts.Module) *BroadcastUnsubscribeEventWorker {
	return &BroadcastUnsubscribeEventWorker{ent: client, broadcasts: mod}
}

// Work marks the received message's recipient as unsubscribed, without restoring identity.
func (w *BroadcastUnsubscribeEventWorker) Work(ctx context.Context, job *river.Job[BroadcastUnsubscribeEventArgs]) error {
	if job.Args.MessageID == 0 {
		return nil
	}
	if _, err := w.broadcasts.RecordUnsubscribe(ctx, w.ent.Scoped(job.Args.WorkspaceID), job.Args.MessageID, job.Args.ObservedAt); err != nil {
		return fmt.Errorf("count the unsubscribe for the broadcast: %w", err)
	}
	return nil
}
