package events

import (
	"context"
	"errors"

	"github.com/getsphericon/sphericon/ent"
)

// ContactShare reads the Contact under FOR SHARE to the end of the transaction s is bound to and
// reports whether it is in the Workspace (contactlock.Module.Shared). The Contact's table is its
// module's, so the wiring hands the bus the read (UseContactShare).
type ContactShare func(ctx context.Context, s *ent.Scoped, contactID int64) (bool, error)

// UseContactShare gives the Bus the read WithinPresentContactEnqueueTx takes the Contact with.
// Register it at composition time, before the bus is shared with concurrent callers.
func (b *Bus) UseContactShare(share ContactShare) { b.share = share }

// ErrNoContactShare is WithinPresentContactEnqueueTx on a bus no UseContactShare wired.
var ErrNoContactShare = errors.New("events: the bus has no read of the Contact (UseContactShare)")

// WithinPresentContactEnqueueTx is WithinScopedEnqueueTx for a consumer that sends an event's data
// outward from its envelope alone, without loading the Contact the event names: it reads the
// Contact under FOR SHARE first and runs fn only when the Contact is still in the Workspace, so
// fn queues nothing for an erased Contact. contactID 0 names no Contact: fn runs with no lock.
//
// This is the one place the ordering against Erasure is written down. An Erasure locks the Contact
// (contactlock.Module.Lock, FOR NO KEY UPDATE) in its first step, holds it to its commit, and purges
// the queued jobs in between (QueuePurger). FOR SHARE conflicts with that lock, so a consumer whose
// job the purge left running (river never deletes one) either waits for the Erasure and finds the
// Contact gone, or commits its jobs first, and the Erasure, waiting for it, purges them as it
// does any queued job. A read of the Contact outside the transaction that queues, or one under FOR
// KEY SHARE (which Lock leaves free), would leave a window.
//
// What this does not close: from the consumer's commit to the Erasure's purge its jobs are queued
// and river may fetch one, a running job is not purged, and one that fails is retried with the
// Contact's data (QueuePurger lists these gaps).
func (b *Bus) WithinPresentContactEnqueueTx(ctx context.Context, s *ent.Scoped, contactID int64, fn func(ts *ent.Scoped, q Enqueuer) error) error {
	if contactID != 0 && b.share == nil {
		return ErrNoContactShare
	}
	return b.WithinScopedEnqueueTx(ctx, s, func(ts *ent.Scoped, _ Publisher, q Enqueuer) error {
		if contactID != 0 {
			present, err := b.share(ctx, ts, contactID)
			if err != nil || !present {
				return err
			}
		}
		return fn(ts, q)
	})
}
