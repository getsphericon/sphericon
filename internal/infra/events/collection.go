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

// ClaimCollectedIDIn reserves the receipt and checks the Event log. Either can still hold a client ID
// after the other has expired. A competing claim waits for the owning transaction to finish.
func (b *Bus) ClaimCollectedIDIn(ctx context.Context, s *ent.Scoped, ev *CollectedEvent) (bool, error) {
	pub, err := b.publisherOf(s)
	if err != nil {
		return false, err
	}
	env := Envelope{WorkspaceID: s.WorkspaceID(), Name: ev.EventName(), DedupKey: ev.DedupID}
	first, err := pub.claimExternal(ctx, env)
	if err != nil || !first {
		return false, err
	}
	exists, err := s.Event().Query().Where(event.SourceID(env.SourceID())).Exist(ctx)
	if err != nil {
		return false, fmt.Errorf("check the Event receipt: %w", err)
	}
	if exists {
		return false, nil
	}
	pub.reserved = ev
	return true, nil
}
