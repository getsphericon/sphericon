package events

import (
	"context"
	"fmt"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/internal/infra/postgres"
)

// WithinCollectionTx gives an intake the same Orders lock as its asynchronous projection when
// this batch contains an order Event. It precedes every item and its identity and Contact writes.
func (b *Bus) WithinCollectionTx(ctx context.Context, s *ent.Scoped, hasOrders bool, fn func(*ent.Scoped) error) error {
	return b.within(ctx, func(tx *ent.Client, pub *txPublisher) error {
		if hasOrders {
			if err := postgres.LockTx(ctx, tx, postgres.WorkspaceKey("orders", s.WorkspaceID())); err != nil {
				return fmt.Errorf("lock Orders for intake: %w", err)
			}
		}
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
