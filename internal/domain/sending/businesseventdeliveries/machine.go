package businesseventdeliveries

import (
	"context"

	"github.com/qmuntal/stateless"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/storeorderevent"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/vocabulary/storeorderprocessing"
)

// SettleIn ends a waiting delivery with the outcome of its processing: applied, ignored, a Conflict, or invalid for
// one that cannot be processed. What settles drops its body and the digests of whom it names (ADR 0337).
func (m *Module) SettleIn(ctx context.Context, ts *ent.Scoped, delivery *ent.StoreOrderEvent, outcome storeorderprocessing.State) error {
	return m.move(ctx, ts, delivery, outcome)
}

// move takes the delivery from the state it was read in to next.
func (m *Module) move(ctx context.Context, s *ent.Scoped, delivery *ent.StoreOrderEvent, next storeorderprocessing.State) error {
	return orderEventMachine(delivery.ProcessingState, lifecycle.Storage[storeorderprocessing.State]{
		Write: func(ctx context.Context, from, to storeorderprocessing.State) (bool, error) {
			update := s.StoreOrderEvent().Update().Where(storeorderevent.ID(delivery.ID), storeorderevent.ProcessingStateEQ(from)).
				SetProcessingState(to)
			switch to {
			case storeorderprocessing.Applied, storeorderprocessing.Invalid, storeorderprocessing.Ignored, storeorderprocessing.Discarded:
				update.ClearNormalizedDelivery().ClearIdentifiedContact().ClearCustomerEmailHashes().SetSettledAt(m.now())
			case storeorderprocessing.Conflict:
				update.ClearNormalizedDelivery().ClearIdentifiedContact().ClearCustomerEmailHashes()
			case storeorderprocessing.Pending, storeorderprocessing.Failed:
			}
			count, err := update.Save(ctx)
			return count == 1, err
		},
	}).FireCtx(ctx, next)
}

// orderEventMachine is the table of legal moves of the processing_state of a delivery that stands in
// before, over the write of storage (its Read is not called). A move is fired by the state it
// goes to. Only a failed delivery goes back to pending, a retry: every other state refuses it with
// ErrDeliveryNotFailed (ADR 0208). Fire it once.
func orderEventMachine(before storeorderprocessing.State, storage lifecycle.Storage[storeorderprocessing.State]) *stateless.StateMachine {
	machine, _ := lifecycle.Loaded(before, storage.Write)
	refuse := lifecycle.Refusing(machine)
	machine.Configure(storeorderprocessing.Pending).
		Permit(storeorderprocessing.Applied, storeorderprocessing.Applied).
		Permit(storeorderprocessing.Conflict, storeorderprocessing.Conflict).
		Permit(storeorderprocessing.Invalid, storeorderprocessing.Invalid).
		Permit(storeorderprocessing.Ignored, storeorderprocessing.Ignored).
		Permit(storeorderprocessing.Failed, storeorderprocessing.Failed).
		Ignore(storeorderprocessing.Pending, refuse.Refuse(ErrDeliveryNotFailed))
	machine.Configure(storeorderprocessing.Failed).
		Permit(storeorderprocessing.Pending, storeorderprocessing.Pending).
		Permit(storeorderprocessing.Discarded, storeorderprocessing.Discarded)
	for _, settled := range []storeorderprocessing.State{
		storeorderprocessing.Applied, storeorderprocessing.Conflict, storeorderprocessing.Invalid,
		storeorderprocessing.Ignored, storeorderprocessing.Discarded,
	} {
		machine.Configure(settled).Ignore(storeorderprocessing.Pending, refuse.Refuse(ErrDeliveryNotFailed))
	}
	return machine
}
