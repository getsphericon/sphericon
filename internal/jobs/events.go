package jobs

import (
	"context"
	"fmt"
	"time"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/domain/instance/activityfacts"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
)

// The consumers of the domain events that core owns (ADR 0101). Each is an entry of EventConsumers,
// whose filter reads only the published event, and the job the publish queues for it: a job kind of its
// own whose args embed events.EventJob, with a worker, or the evaluation the event asks for
// (against the Automations, against the Rules), queued at once. The application registers the entries on the bus when it is wired, and the
// Enterprise Edition registers its own beside them; the events module knows none of them.

// EventConsumers are core's consumers of the domain events, for the bus to insert their jobs.
func EventConsumers() []events.Consumer {
	return []events.Consumer{
		{Wants: observesMessage, Job: observeMessage, Replay: events.RetainForReplay[MessageObservationArgs](1)},
		{Wants: isOrder, Job: projectOrder},
		{Wants: triggers, Job: evaluateTrigger},
		{Wants: firesRules, Job: evaluateRules},
		{Wants: events.ReachesWebhooks, Job: events.EnvelopeJob[WebhookEventArgs]},
		{Wants: countsOnBroadcast, Job: func(p events.Published) (river.JobArgs, error) {
			e, _ := p.Event.(*events.MessageUnsubscribed) // countsOnBroadcast established the type.
			return BroadcastUnsubscribeEventArgs{WorkspaceID: p.Envelope.WorkspaceID, MessageID: e.OutboundMessageID, ObservedAt: e.ObservedAt}, nil
		}, Replay: events.RetainForReplay[BroadcastUnsubscribeEventArgs](1)},
		{Wants: callsForNotices, Job: events.EnvelopeJob[NoticeEventArgs]},
		{Wants: func(p events.Published) bool { return activityfacts.Tells(p.Event) }, Job: events.EnvelopeJob[InstanceActivityEventArgs]},
		{Wants: withdrawsTracking, Job: withdrawTracking},
	}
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
// scope handed to the dispatcher is built here.
type WebhookEventWorker struct {
	river.WorkerDefaults[WebhookEventArgs]

	ent        *ent.Client
	dispatcher events.WebhookDispatcher
}

// NewWebhookEventWorker is the webhooks consumer's worker over the raw client and dispatcher.
func NewWebhookEventWorker(client *ent.Client, dispatcher events.WebhookDispatcher) *WebhookEventWorker {
	return &WebhookEventWorker{ent: client, dispatcher: dispatcher}
}

func (w *WebhookEventWorker) Work(ctx context.Context, job *river.Job[WebhookEventArgs]) error {
	env := job.Args.Envelope
	d, err := events.WebhookDeliveryOf(env)
	if err != nil {
		return err
	}
	return w.dispatcher.Dispatch(ctx, w.ent.Scoped(env.WorkspaceID), d)
}

// triggers wants an Event a Contact's Automations may react to: one with a Contact, live (history,
// a Backfill or an import's, enrolls nobody, ends no Enrollment and wakes no Wait for event:
// events.IsHistory) and made by a person (a scanner's open or click neither enrolls nor ends an
// Enrollment, ADR 0053). An administrative action (an Audit entry) is never one.
func triggers(p events.Published) bool {
	if events.IsHistory(p.Envelope) {
		return false
	}
	return p.Projected && p.Projection.ContactID != 0 && !p.Projection.Machine
}

// firesRules wants what triggers wants, except an event a Rule's Action published (its envelope
// carries CausedBy): Rules never chain (ADR 0054); and an event a write through an Agent connection
// without mcp:send published (its envelope carries SendLocked), which starts nothing that sends
// (ADR 0132).
func firesRules(p events.Published) bool {
	return p.Envelope.CausedBy == "" && !p.Envelope.SendLocked && triggers(p)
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
	return OrderEventArgs{WorkspaceID: p.Envelope.WorkspaceID, FinancialInput: in}, nil
}

// isOrder wants a collected order Event, loaded history included: a Backfill triggers no
// Automation and no Rule, but its Orders are revenue all the same.
func isOrder(p events.Published) bool {
	collected, ok := p.Event.(*events.CollectedEvent)
	return ok && orders.IsOrderAction(collected.Action)
}

// OrderEventWorker reads an order Event into the Workspace's Orders. Jobs run concurrently and in
// any order: events.RecordOrder takes a lock per Workspace, and an Event that arrives before the
// Order Completed it names is held until that one comes.
type OrderEventWorker struct {
	river.WorkerDefaults[OrderEventArgs]

	ent      *ent.Client
	recorder events.OrderRecorder
}

// NewOrderEventWorker is the orders consumer's worker over the raw client, which RecordOrder
// opens the Event's transaction on, and the Orders module.
func NewOrderEventWorker(client *ent.Client, recorder events.OrderRecorder) *OrderEventWorker {
	return &OrderEventWorker{ent: client, recorder: recorder}
}

func (w *OrderEventWorker) Work(ctx context.Context, job *river.Job[OrderEventArgs]) error {
	args := job.Args
	return events.RecordOrder(ctx, w.ent, w.recorder, args.WorkspaceID, args.SourceRowID, args.OrderEvent())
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
	e, ok := p.Event.(*events.MessageUnsubscribed)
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
