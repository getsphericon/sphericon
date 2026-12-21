// Package callbackinterpretationunchecked holds the store order delivery part of a Contact's Erasure.
// It is a step of a Contact's Erasure (ADR 0021, ADR 0337), which harms a live customer's order when
// it runs alone: the use case internal/usecase/contacterasure runs each owner's step in its order, in
// the one transaction of the Erasure; only a use case may import this one (ADR 0110). The
// callbackinterpretation module does not import it.
package callbackinterpretationunchecked

import (
	"context"

	"google.golang.org/protobuf/proto"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/storeorderevent"
	"github.com/getsphericon/sphericon/internal/domain/sending/callbackinterpretation"
)

// Module holds the store order delivery part of a Contact's Erasure; the use case that runs it builds
// its own in its constructor (docs/architecture/modules.md, the unchecked operations).
type Module struct{}

// New builds the unchecked operations; they need nothing but the scope each call is given.
func New() *Module { return &Module{} }

// EraseCustomer is the store order delivery part of a Contact's Erasure (ADR 0337): every delivery of
// the Workspace that waits or has failed for the address loses what names its customer, and keeps its
// lines, amounts and order id, and its state. It settles as any other, its Order then one of no known
// Contact (ADR 0064). Its digest goes with the customer, so the address finds it no more. A settled
// delivery keeps no order and no digest, so it is never found. Run it inside the Erasure's transaction.
func (m *Module) EraseCustomer(ctx context.Context, s *ent.Scoped, address string) error {
	customer := callbackinterpretation.CustomerHash(s.WorkspaceID(), address)
	if customer == "" {
		return nil
	}
	held, err := s.StoreOrderEvent().Query().Where(storeorderevent.CustomerEmailHash(customer)).
		Select(storeorderevent.FieldID, storeorderevent.FieldNormalizedOrder).All(ctx)
	if err != nil {
		return err
	}
	for _, delivery := range held {
		update := s.StoreOrderEvent().Update().
			Where(storeorderevent.ID(delivery.ID), storeorderevent.CustomerEmailHash(customer)).
			ClearCustomerEmailHash()
		if body, ok := withoutCustomer(delivery.NormalizedOrder); ok {
			update.SetNormalizedOrder(body)
		} else {
			// An order that does not read keeps nothing that could be cleared field by field; its
			// delivery, processed, is refused as invalid.
			update.ClearNormalizedOrder()
		}
		if _, err := update.Save(ctx); err != nil {
			return err
		}
	}
	return nil
}

// withoutCustomer is the normalized order with every field that names its customer cleared: the email,
// and any field this build does not know, which may name them too.
func withoutCustomer(body []byte) ([]byte, bool) {
	var order v1.Order
	if err := (proto.UnmarshalOptions{DiscardUnknown: true}).Unmarshal(body, &order); err != nil {
		return nil, false
	}
	order.Email = ""
	out, err := proto.MarshalOptions{Deterministic: true}.Marshal(&order)
	return out, err == nil
}
