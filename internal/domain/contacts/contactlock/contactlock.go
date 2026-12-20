// Package contactlock is the one row lock that orders the writes about one Contact: an Enrollment
// made or ended (#751), a change of its Tags or of its Custom fields recorded as a System event
// (#897), its Erasure. Each takes it first and holds it to the end of its transaction, so two of
// them run one after the other and each reads what the other committed.
//
// First means before any other row about the Contact, an Enrollment's above all (#811): a
// transaction that writes an Enrollment and then the Contact (a tag step, an Erasure) and one that
// locks the Contact and then ends the Enrollment (an exit Event) would otherwise wait for each
// other, and Postgres would abort one of them.
package contactlock

import (
	"context"

	entsql "entgo.io/ent/dialect/sql"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/internal/infra/events"
)

// Locked stands for the Contact's row locked by Lock to the end of the transaction (ADR 0108): a
// write the lock orders (the making of an Enrollment) takes it, so it cannot be made before the lock
// is taken. Only Lock makes one.
type Locked struct {
	contact *ent.Contact
}

// Contact is the Contact as read under the lock.
func (l Locked) Contact() *ent.Contact { return l.contact }

// Module takes the Contact's row lock. It holds nothing: every call takes the scope whose
// transaction the lock is held to the end of.
type Module struct{}

// New builds the module.
func New() *Module { return &Module{} }

// Lock reads the Contact under FOR NO KEY UPDATE, to the end of the transaction s is bound to. Not
// FOR UPDATE: a row that references the Contact (an Event stored for it, the Outbound message of a
// step's send) takes the key-share lock, which this one leaves free, so neither an Events consumer
// nor a send in flight ever waits for it. The update of the Contact that follows takes the same
// lock anyway. An ent not-found error when the Contact is not in the Workspace.
func (m *Module) Lock(ctx context.Context, s *ent.Scoped, contactID int64) (Locked, error) {
	return lock(ctx, s, contactID, entsql.LockNoKeyUpdate)
}

// LockForErasure also waits for a Contact's referencing facts to commit, so a subsequent
// eligibility check can see them before an Erasure deletes them.
func (m *Module) LockForErasure(ctx context.Context, s *ent.Scoped, contactID int64) (Locked, error) {
	return lock(ctx, s, contactID, entsql.LockUpdate)
}

// LockForObservation waits for the Events referencing the Contact before evaluating
// a Segment. The foreign key makes a racing Event writer and the observation run in order.
func (m *Module) LockForObservation(ctx context.Context, s *ent.Scoped, contactID int64) (Locked, error) {
	return lock(ctx, s, contactID, entsql.LockUpdate)
}

func lock(ctx context.Context, s *ent.Scoped, contactID int64, strength entsql.LockStrength) (Locked, error) {
	q := s.Contact().Query().Where(contact.ID(contactID))
	q.Modify(func(sel *entsql.Selector) { sel.For(strength) })
	c, err := q.Only(ctx)
	if err != nil {
		return Locked{}, err
	}
	return Locked{contact: c}, nil
}

// Referenced is contactID while the Contact is in the Workspace, read under FOR KEY SHARE, the lock
// the foreign key of a row that references it takes, so the Contact cannot go before that row
// commits (ADR 0106); 0 when it is gone already (erased between a send and the click on its link).
// A row keyed by its Destination is then written unlinked, rather than violating the foreign key.
// contactID 0 is 0.
func (m *Module) Referenced(ctx context.Context, s *ent.Scoped, contactID int64) (int64, error) {
	if contactID == 0 {
		return 0, nil
	}
	ids, err := referenced(s, contact.ID(contactID)).IDs(ctx)
	if err != nil || len(ids) == 0 {
		return 0, err
	}
	return contactID, nil
}

// Queueing queues the jobs about a Contact in a transaction that holds the Contact's row, so no job
// about an erased Contact is left behind by a consumer that was already running when the Erasure
// purged the queue.
type Queueing struct{ bus *events.Bus }

// NewQueueing builds the module over the bus whose transactions it queues in.
func NewQueueing(bus *events.Bus) *Queueing { return &Queueing{bus: bus} }

// WhilePresent runs queue in a transaction of the bus on s's scope, after reading the Contact under
// FOR SHARE, and queues nothing when the Contact is gone. contactID 0 names no Contact: queue runs
// with no lock.
//
// FOR SHARE conflicts with the lock Lock takes, which an Erasure holds from its first step to its
// commit, and the Erasure purges the queued jobs (QueuePurger) between the two. So a consumer whose
// job the purge left running (river never deletes one) either waits for the Erasure and finds the
// Contact gone, or commits its jobs first, and the Erasure, waiting for it, purges them as it does
// any queued job. A read of the Contact outside the transaction that queues, or one under FOR KEY
// SHARE (which Lock leaves free), would leave a window.
//
// What this does not close: from the consumer's commit to the Erasure's purge the jobs are queued
// and river may fetch one, a running job is not purged, and one that fails is retried with the
// Contact's data (QueuePurger).
func (q *Queueing) WhilePresent(ctx context.Context, s *ent.Scoped, contactID int64, queue func(ts *ent.Scoped, q events.Enqueuer) error) error {
	return q.bus.WithinScopedEnqueueTx(ctx, s, func(ts *ent.Scoped, _ events.Publisher, enq events.Enqueuer) error {
		if contactID != 0 {
			present, err := shared(ctx, ts, contactID)
			if err != nil || !present {
				return err
			}
		}
		return queue(ts, enq)
	})
}

// shared reports whether the Contact is in the Workspace, reading it under FOR SHARE to the end of
// the transaction s is bound to.
func shared(ctx context.Context, s *ent.Scoped, contactID int64) (bool, error) {
	_, err := lock(ctx, s, contactID, entsql.LockShare)
	if ent.IsNotFound(err) {
		return false, nil
	}
	return err == nil, err
}

// Reference reads the Contact matching by under FOR KEY SHARE for a fact about to reference it.
// An ent not-found means the Contact was erased or the destination has no owner.
func (m *Module) Reference(ctx context.Context, s *ent.Scoped, by predicate.Contact) (*ent.Contact, error) {
	return referenced(s, by).Only(ctx)
}

// ReferenceAll is Reference of every Contact matching by.
func (m *Module) ReferenceAll(ctx context.Context, s *ent.Scoped, by predicate.Contact) ([]*ent.Contact, error) {
	return referenced(s, by).All(ctx)
}

func referenced(s *ent.Scoped, by predicate.Contact) *ent.ContactQuery {
	q := s.Contact().Query().Where(by)
	q.Modify(func(sel *entsql.Selector) { sel.For(entsql.LockKeyShare) })
	return q
}
