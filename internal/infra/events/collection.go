package events

import (
	"context"
	"fmt"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/internal/infra/intakemetrics"
)

// WithinCollectionTx runs an intake in one transaction: fn gets the scope bound to it, whose
// Events publish in it. A module that needs a lock takes it itself (LockIn).
func (b *Bus) WithinCollectionTx(ctx context.Context, s *ent.Scoped, fn func(*ent.Scoped) error) error {
	return b.within(ctx, func(tx *ent.Client, pub *txPublisher) error {
		return fn(s.InTx(tx, auditPublisher{pub: pub}))
	})
}

type reservableEvent interface {
	Projected
	identifiable
}

// ReserveAndPublishIn reserves the identity of an Event in the transaction s is bound
// to (its Workspace's), runs prepare, and publishes the Event if prepare says so. available is false when the
// identity is taken already, by an earlier receipt or by an Event in the log; either can still
// hold a client ID after the other has expired, and a competing claim waits for the owning
// transaction to finish. prepare does the intake's own work between the two (checks, writes,
// completing the Event) and returns whether to publish; an Event whose identity is taken is never
// published. An Event without an external ID has no identity to reserve.
func (b *Bus) ReserveAndPublishIn(ctx context.Context, s *ent.Scoped, ev reservableEvent, prepare func(ctx context.Context, available bool) (publish bool, err error)) error {
	pub, err := b.publisherOf(s)
	if err != nil {
		return err
	}
	available := true
	key := ev.EventID()
	if key != "" {
		env := Envelope{WorkspaceID: ev.Workspace(), Name: ev.EventName(), DedupKey: key}
		first, err := pub.claimExternal(ctx, env)
		if err != nil {
			return err
		}
		available = first
		if first {
			taken, err := s.Event().Query().Where(event.SourceID(env.SourceID())).Exist(ctx)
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
	if err := pub.publish(ctx, ev, key != ""); err != nil {
		return err
	}
	// Counted as stored once the transaction committed, under the entry ctx carries (none for the
	// Instance's own Events) (ADR 0260).
	intakemetrics.WrittenIn(ctx, s)
	return nil
}
