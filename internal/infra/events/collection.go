package events

import (
	"context"
	"fmt"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
)

// WithinCollectionTx runs an intake in one transaction: fn gets the scope bound to it, whose
// Events publish in it. A module that needs a lock takes it itself (LockIn).
func (b *Bus) WithinCollectionTx(ctx context.Context, s *ent.Scoped, fn func(*ent.Scoped) error) error {
	return b.within(ctx, func(tx *ent.Client, pub *txPublisher) error {
		return fn(s.InTx(tx, auditPublisher{pub: pub}))
	})
}

// ReserveAndPublishIn reserves the identity of a collected Event in the transaction in is bound
// to, runs prepare, and publishes the Event if prepare says so. available is false when the
// identity is taken already, by an earlier receipt or by an Event in the log; either can still
// hold a client ID after the other has expired, and a competing claim waits for the owning
// transaction to finish. prepare does the intake's own work between the two (checks, writes,
// completing the Event) and returns whether to publish; an Event whose identity is taken is never
// published. An Event without a DedupID has no identity to reserve.
func (b *Bus) ReserveAndPublishIn(ctx context.Context, in InTx, ev *CollectedEvent, prepare func(ctx context.Context, available bool) (publish bool, err error)) error {
	pub, err := b.publisherOf(in)
	if err != nil {
		return err
	}
	available := true
	if ev.DedupID != "" {
		env := Envelope{WorkspaceID: ev.WorkspaceID, Name: ev.EventName(), DedupKey: ev.DedupID}
		first, err := pub.claimExternal(ctx, env)
		if err != nil {
			return err
		}
		available = first
		if first {
			taken, err := pub.client.Scoped(ev.WorkspaceID).Event().Query().Where(event.SourceID(env.SourceID())).Exist(ctx)
			if err != nil {
				return fmt.Errorf("check the Event receipt: %w", err)
			}
			available = !taken
		}
	}
	publish, err := prepare(ctx, available)
	if err != nil || !publish || !available {
		return err
	}
	return pub.publish(ctx, ev, ev.DedupID != "")
}
