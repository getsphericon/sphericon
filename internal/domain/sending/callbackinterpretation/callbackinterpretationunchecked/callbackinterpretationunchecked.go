// Package callbackinterpretationunchecked holds the store order delivery part of a Contact's Erasure.
// It is a step of a Contact's Erasure (ADR 0021, ADR 0337), which harms a live customer's order when
// it runs alone: the use case internal/usecase/contacterasure runs each owner's step in its order, in
// the one transaction of the Erasure; only a use case may import this one (ADR 0110). The
// callbackinterpretation module does not import it.
package callbackinterpretationunchecked

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/storeorderevent"
	"github.com/getsphericon/sphericon/internal/domain/sending/callbackinterpretation"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/ordercustomer"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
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
//
// It takes no Workspace lock: a delivery being processed meanwhile may still apply the order it read
// with the email. Its Order then holds the Contact only until the Erasure deletes it, whose key to the
// Orders sets null, so it ends one of no known Contact either way; the conditional write leaves a
// delivery that settled meanwhile as it is.
func (m *Module) EraseCustomer(ctx context.Context, s *ent.Scoped, address emailaddress.Address) error {
	unsettled := callbackinterpretation.UnsettledDeliveriesOf(s.WorkspaceID(), address)
	held, err := s.StoreOrderEvent().Query().Where(unsettled).
		Select(storeorderevent.FieldID, storeorderevent.FieldNormalizedDelivery).All(ctx)
	if err != nil {
		return err
	}
	for _, delivery := range held {
		update := s.StoreOrderEvent().Update().
			Where(storeorderevent.ID(delivery.ID), unsettled).
			ClearCustomerEmailHashes()
		if body, remaining, ok := callbackinterpretation.ForgetOrderCustomer(s.WorkspaceID(), ordercustomer.Digest(s.WorkspaceID(), address), delivery.NormalizedDelivery); ok {
			if len(remaining) != 0 {
				update.SetCustomerEmailHashes(remaining)
			}
			update.SetNormalizedDelivery(body)
		} else {
			// An unreadable delivery must not retain any personal data.
			update.ClearNormalizedDelivery()
		}
		if _, err := update.Save(ctx); err != nil {
			return err
		}
	}
	return nil
}
