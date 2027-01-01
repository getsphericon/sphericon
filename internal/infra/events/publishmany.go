package events

import (
	"context"
	"fmt"

	"github.com/riverqueue/river"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
)

// Publication is one event of PublishManyIn: the event, and the Automations its chain passes through
// besides those of the context it is published in (PassingThrough), as an event published for an
// Enrollment carries its own.
type Publication struct {
	Event   DomainEvent
	Passing []int64
}

// PublishManyIn publishes the events in the transaction in is bound to, as PublishIn does each of
// them (the same Event row, reactions, journal entry and consumer jobs, each stamped with its own
// chain), but in a few statements instead of several for each: the Event rows are inserted
// together, so are the journal entries, and so are the consumers' jobs. It is for a change that
// ends or moves many rows at once (Deactivate ending the Enrollments of an Automation), which
// publishes one event for each. The caller publishes in batches of a bounded size, as it
// bounds its own statements. An event with an identity of its own (Envelope.DedupKey), which may be
// a repeat, is published alone.
func (b *Bus) PublishManyIn(ctx context.Context, in InTx, publications []Publication) error {
	pub, err := b.publisherOf(in)
	if err != nil {
		return err
	}
	return pub.publishMany(ctx, publications)
}

// sealed is an event of publishMany with what it is published with.
type sealed struct {
	Published

	passing []int64
}

// in is ctx for publishing the event: the Automations its chain passes through besides ctx's.
func (it *sealed) in(ctx context.Context) context.Context {
	return PassingThrough(ctx, it.passing...)
}

func (p *txPublisher) publishMany(ctx context.Context, publications []Publication) (err error) {
	defer func() {
		if err != nil {
			p.failed = err
		}
	}()
	var batch []*sealed
	for _, publication := range publications {
		ictx := PassingThrough(ctx, publication.Passing...)
		published, err := p.seal(ictx, publication.Event)
		if err != nil {
			return err
		}
		if published.Envelope.DedupKey != "" {
			if err := p.publish(ictx, publication.Event, false); err != nil {
				return err
			}
			continue
		}
		batch = append(batch, &sealed{Published: published, passing: publication.Passing})
	}
	if err := p.storeEvents(ctx, batch); err != nil {
		return err
	}
	for _, it := range batch {
		if err := p.react(it.in(ctx), it.Envelope, it.Event); err != nil {
			return err
		}
	}
	if err := p.journalAndQueueMany(ctx, batch); err != nil {
		return fmt.Errorf("journal and queue the consumers of %d events: %w", len(batch), err)
	}
	return nil
}

// storeEvents inserts the Event rows of the batch together. None of its events has an identity of
// its own, so none is a repeat: a row is stored for each projected one.
func (p *txPublisher) storeEvents(ctx context.Context, batch []*sealed) error {
	var rows []*ent.EventCreate
	var stored []*sealed
	for _, it := range batch {
		if it.Projected {
			rows = append(rows, eventCreate(scoped.NewUnscoped(p.client), it.Envelope, it.Projection))
			stored = append(stored, it)
		}
	}
	if len(rows) == 0 {
		return nil
	}
	saved, err := scoped.NewUnscoped(p.client).Event.CreateBulk(rows...).Save(ctx)
	if err != nil {
		return fmt.Errorf("store %d events: %w", len(rows), err)
	}
	if len(saved) != len(rows) {
		return fmt.Errorf("store %d events: %d rows written", len(rows), len(saved))
	}
	for i, row := range saved {
		it := stored[i]
		it.EventRowID = row.ID
		for _, f := range p.bus.stored {
			p.committed = append(p.committed, func() { f(context.WithoutCancel(it.in(ctx)), it.Event) })
		}
	}
	return nil
}

// journalAndQueueMany is journalAndQueueConsumers of every event of the batch at once: each
// Workspace is held once, the journal entries are inserted together, and so are the jobs, each of
// which names the chain of the event it handles (ChainMetadata) as a job queued by itself would. A
// consumer with Many gets one job per Workspace after them.
func (p *txPublisher) journalAndQueueMany(ctx context.Context, batch []*sealed) error {
	var params []river.InsertManyParams
	var journal []*ent.EventJournalEntryCreate
	held := map[int64]bool{}
	type gathering struct {
		consumer    int
		workspaceID int64
	}
	var gathered []gathering
	wanted := map[gathering][]Published{}
	for _, it := range batch {
		jobs, inputs, err := p.consumerJobs(it.Published, func(consumer int) {
			key := gathering{consumer: consumer, workspaceID: it.Envelope.WorkspaceID}
			if wanted[key] == nil {
				gathered = append(gathered, key)
			}
			wanted[key] = append(wanted[key], it.Published)
		})
		if err != nil {
			return err
		}
		if !held[it.Envelope.WorkspaceID] {
			if err := p.holdJournal(ctx, it.Envelope.WorkspaceID); err != nil {
				return err
			}
			held[it.Envelope.WorkspaceID] = true
		}
		row, err := p.journalRow(it.Envelope, inputs)
		if err != nil {
			return err
		}
		journal = append(journal, row)
		metadata, err := ChainMetadata(Handling(it.in(ctx), it.Envelope))
		if err != nil {
			return err
		}
		for _, job := range jobs {
			job.InsertOpts = &river.InsertOpts{Metadata: metadata}
			params = append(params, job)
		}
	}
	for _, key := range gathered {
		args, err := p.bus.consumers[key.consumer].Many(wanted[key])
		if err != nil {
			return fmt.Errorf("prepare the consumer job for %d events: %w", len(wanted[key]), err)
		}
		params = append(params, river.InsertManyParams{Args: args})
	}
	if len(journal) > 0 {
		if err := p.client.EventJournalEntry.CreateBulk(journal...).Exec(ctx); err != nil {
			return fmt.Errorf("journal %d events: %w", len(journal), err)
		}
	}
	return p.insertMany(ctx, params)
}
