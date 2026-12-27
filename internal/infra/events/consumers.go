package events

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"slices"

	"github.com/riverqueue/river"

	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
)

// A domain event reaches its consumers as River jobs (ADR 0101): Publish inserts, in the
// producer's transaction, one job for every consumer that wants the event, so a job exists iff
// the state change that published its event commits. River retries a failing job on its own,
// without holding up the other consumers or the other events, keeps it as discarded when its
// attempts run out, and an operator retries it from River UI. There is no ordering between the
// jobs: a consumer that needs one takes a lock of its own.

// QueueEvents is the queue every event consumer's job runs in.
const QueueEvents = "events"

// Published is one event as Publish hands it to the consumers: the envelope it was stamped with,
// the event, and its projection onto its Event row, which Publish computes once for the row and
// every consumer.
type Published struct {
	Envelope Envelope
	Event    DomainEvent
	// Projection is the event's projection (ProjectionOf), the zero Projection when Projected is
	// false: an event with no Event row (an Audit entry, an account's event).
	Projection Projection
	Projected  bool
	// EventRowID identifies the stored projection within the Workspace. An event without a row has none.
	EventRowID int64
}

// PublishedOf is ev, published as env, as Publish hands it to the consumers.
func PublishedOf(env Envelope, ev DomainEvent) Published {
	projection, projected := ProjectionOf(ev)
	return Published{Envelope: env, Event: ev, Projection: projection, Projected: projected}
}

// Consumer is one consumer of the domain events: which events it wants and the job it is handed
// for each. Producers never learn about it: the consumers are registered on the Bus when the
// application is wired (UseConsumers), core's and the Edition's alike.
type Consumer struct {
	// Wants reports whether the consumer handles the event. It reads only the published event
	// (its envelope, the event and its projection), never the database, so deciding who gets an
	// event costs no query.
	Wants func(p Published) bool
	// Job is the args of the consumer's job for the event: an args type of the consumer's own that
	// embeds EventJob when the job reads the whole envelope, or the args of the work the event
	// asks for when the event is all it needs (an evaluation against the Automations).
	// A projection error rolls the publication back with the rest of its transaction.
	Job func(p Published) (river.JobArgs, error)
	// Many, when set, is the one job PublishManyIn queues for all the events of one Workspace the
	// consumer wants, in place of a Job each. Such a consumer has no Replay and no QueuedBy job
	// waits for it.
	Many func(ps []Published) (river.JobArgs, error)
	// Replay opts this consumer's anonymous input into the permanent journal. Its normal
	// Job must return the declared kind; full-envelope and external-action jobs have none.
	Replay *ReplayPolicy
	// QueuedBy is the job kind of the consumer whose worker queues this consumer's job instead of
	// the producer, once it has done its own work (ADR 0235: an order Event's Rule and Trigger
	// jobs wait for the orders job). The producer queues the job itself only when no consumer
	// that wants the event has that kind; so an event the parent does not want keeps ADR 0101's
	// fan-out.
	QueuedBy string
}

// EventJob is what the args of every event consumer's job embed: the whole envelope, so the
// consumer reads the typed event, its version, its times and its chain, and runs in the events
// queue. The envelope's fields are the args' own, so every event job names its Workspace at
// jobkind.WorkspaceArg, as on every other job of a Workspace, where the erase of
// the Workspace finds it (PurgeWorkspaceJobs).
type EventJob struct {
	Envelope
}

// InsertOpts puts every event job in QueueEvents.
func (EventJob) InsertOpts() river.InsertOpts { return river.InsertOpts{Queue: QueueEvents} }

// EnvelopeJob is the Job of a consumer whose args are the whole envelope and nothing else
// (struct{ EventJob }).
func EnvelopeJob[A interface {
	~struct{ EventJob }
	river.JobArgs
}](p Published) (river.JobArgs, error) {
	return A{EventJob{Envelope: p.Envelope}}, nil
}

// UseConsumers registers the consumers every later Publish inserts jobs for. Register them at
// composition time, before the bus is shared with concurrent callers. Two replayable consumers of
// one kind are a wiring mistake, refused here rather than on every publish.
func (b *Bus) UseConsumers(cs ...Consumer) {
	for _, c := range cs {
		if c.Replay != nil && slices.ContainsFunc(b.consumers, func(o Consumer) bool {
			return o.Replay != nil && o.Replay.kind == c.Replay.kind
		}) {
			panic(fmt.Sprintf("events: duplicate replay consumer %q", c.Replay.kind))
		}
		b.consumers = append(b.consumers, c)
	}
	// A consumer queued by another (Consumer.QueuedBy) comes after those that may queue it.
	slices.SortStableFunc(b.consumers, func(x, y Consumer) int { return cmp.Compare(x.QueuedBy, y.QueuedBy) })
}

// journalAndQueueConsumers retains accepted publication metadata and explicitly replayable
// inputs, then inserts the selected consumers' jobs on the same transaction.
func (p *txPublisher) journalAndQueueConsumers(ctx context.Context, published Published) error {
	params, inputs, err := p.consumerJobs(published, nil)
	if err != nil {
		return err
	}
	if err := p.journal(ctx, published.Envelope, inputs); err != nil {
		return err
	}
	return p.insertMany(ctx, params)
}

// consumerJobs is the job of each consumer that wants the event, and the inputs the journal retains
// for the replayable ones. It writes nothing. With gather, a consumer with Many is handed to it by
// its index in place of a job.
func (p *txPublisher) consumerJobs(published Published, gather func(consumer int)) (params []river.InsertManyParams, inputs map[string]retainedInput, err error) {
	env := published.Envelope
	inputs = map[string]retainedInput{}
	// A consumer queued by another (Consumer.QueuedBy) waits for the others' jobs to be known.
	queuedKinds := map[string]bool{}
	for i, c := range p.bus.consumers {
		if !c.Wants(published) || (c.QueuedBy != "" && queuedKinds[c.QueuedBy]) {
			continue
		}
		if c.Many != nil && gather != nil {
			gather(i)
			continue
		}
		args, err := c.Job(published)
		if err != nil {
			return nil, nil, fmt.Errorf("prepare the consumer job for %s: %w", env.Name, err)
		}
		queuedKinds[args.Kind()] = true
		params = append(params, river.InsertManyParams{Args: args})
		policy := c.Replay
		if policy == nil {
			continue
		}
		if policy.kind != args.Kind() {
			return nil, nil, fmt.Errorf("replay policy of %q retains the args of %q", policy.kind, args.Kind())
		}
		if scope, ok := args.(jobkind.OfWorkspace); !ok || scope.JobWorkspace() == 0 || scope.JobWorkspace() != env.WorkspaceID {
			return nil, nil, fmt.Errorf("retained input of %q must name the publishing Workspace", policy.kind)
		}
		data, err := json.Marshal(args)
		if err != nil {
			return nil, nil, fmt.Errorf("retain %q: %w", policy.kind, err)
		}
		inputs[policy.kind] = retainedInput{Version: policy.version, Args: data}
	}
	return params, inputs, nil
}
