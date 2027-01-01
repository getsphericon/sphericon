package businesseventdeliveries

import (
	"context"

	"github.com/qmuntal/stateless"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/businesseventdelivery"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/vocabulary/businesseventprocessing"
)

// SettleIn ends a waiting delivery with the outcome of its processing: applied, ignored, a Conflict, or invalid for
// one that cannot be processed. What settles drops its body and the digests of whom it names (ADR 0337).
func (m *Module) SettleIn(ctx context.Context, ts *scoped.Scoped, delivery *ent.BusinessEventDelivery, outcome businesseventprocessing.State) error {
	return m.move(ctx, ts, delivery, outcome)
}

// move takes the delivery from the state it was read in to next.
func (m *Module) move(ctx context.Context, s *scoped.Scoped, delivery *ent.BusinessEventDelivery, next businesseventprocessing.State) error {
	return processingMachine(delivery.ProcessingState, lifecycle.Storage[businesseventprocessing.State]{
		Write: func(ctx context.Context, from, to businesseventprocessing.State) (bool, error) {
			update := s.BusinessEventDelivery().Update().Where(businesseventdelivery.ID(delivery.ID), businesseventdelivery.ProcessingStateEQ(from)).
				SetProcessingState(to)
			switch to {
			case businesseventprocessing.Applied, businesseventprocessing.Invalid, businesseventprocessing.Ignored, businesseventprocessing.Discarded:
				update.ClearNormalizedDelivery().ClearIdentifiedContact().ClearPersonDigests().ClearNotificationFactsEncrypted().SetSettledAt(m.now())
			case businesseventprocessing.Conflict:
				update.ClearNormalizedDelivery().ClearIdentifiedContact().ClearPersonDigests().ClearNotificationFactsEncrypted()
			case businesseventprocessing.Pending, businesseventprocessing.Failed:
			}
			count, err := update.Save(ctx)
			return count == 1, err
		},
	}).FireCtx(ctx, next)
}

// processingMachine is the table of legal moves of the processing_state of a delivery that stands in
// before, over the write of storage (its Read is not called). A move is fired by the state it
// goes to. A failed delivery ends applied, ignored, invalid or in Conflict only by an Erasure, and a
// waiting one is discarded only by the deletion of its Connection (ADR 0324). Only a failed delivery goes back to pending, a retry: every other state refuses it with
// ErrDeliveryNotFailed (ADR 0208). Fire it once.
func processingMachine(before businesseventprocessing.State, storage lifecycle.Storage[businesseventprocessing.State]) *stateless.StateMachine {
	machine, _ := lifecycle.Loaded(before, storage.Write)
	refuse := lifecycle.Refusing(machine)
	machine.Configure(businesseventprocessing.Pending).
		Permit(businesseventprocessing.Applied, businesseventprocessing.Applied).
		Permit(businesseventprocessing.Conflict, businesseventprocessing.Conflict).
		Permit(businesseventprocessing.Invalid, businesseventprocessing.Invalid).
		Permit(businesseventprocessing.Ignored, businesseventprocessing.Ignored).
		Permit(businesseventprocessing.Failed, businesseventprocessing.Failed).
		Permit(businesseventprocessing.Discarded, businesseventprocessing.Discarded).
		Ignore(businesseventprocessing.Pending, refuse.Refuse(ErrDeliveryNotFailed))
	machine.Configure(businesseventprocessing.Failed).
		Permit(businesseventprocessing.Pending, businesseventprocessing.Pending).
		Permit(businesseventprocessing.Discarded, businesseventprocessing.Discarded).
		// An Erasure that takes what failed of a Notification reference about the person ends the delivery
		// with the outcome of what is left (ADR 0337).
		Permit(businesseventprocessing.Applied, businesseventprocessing.Applied).
		Permit(businesseventprocessing.Conflict, businesseventprocessing.Conflict).
		Permit(businesseventprocessing.Invalid, businesseventprocessing.Invalid).
		Permit(businesseventprocessing.Ignored, businesseventprocessing.Ignored)
	for _, settled := range []businesseventprocessing.State{
		businesseventprocessing.Applied, businesseventprocessing.Conflict, businesseventprocessing.Invalid,
		businesseventprocessing.Ignored, businesseventprocessing.Discarded,
	} {
		machine.Configure(settled).Ignore(businesseventprocessing.Pending, refuse.Refuse(ErrDeliveryNotFailed))
	}
	return machine
}
