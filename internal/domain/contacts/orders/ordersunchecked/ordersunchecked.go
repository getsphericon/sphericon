// Package ordersunchecked holds the Orders part of a Contact's Erasure: taking the person off their
// Orders, which keep their amounts (ADR 0064). It is a step of a Contact's Erasure (ADR 0021), which
// harms a live Contact when it runs alone, so only a use case may import this one (ADR 0110). The
// orders module does not import it.
package ordersunchecked

import (
	"context"

	"github.com/getsphericon/sphericon/ent/order"
	"github.com/getsphericon/sphericon/ent/scoped"
)

// Module holds the Erasure's step over Orders. It holds nothing: every call takes the scope of its
// caller's transaction.
type Module struct{}

// New builds the module.
func New() *Module { return &Module{} }

// DetachContact leaves the Orders of the Contact contactID naming none, inside the transaction s is
// bound to. The Contact's foreign key would do as much when the row goes, but writes no stamp, so a
// Warehouse feed's copy would keep the erased person's id (ADR 0417). contactID is 0 for a subject
// without a Contact, which detaches nothing.
func (m *Module) DetachContact(ctx context.Context, s *scoped.Scoped, contactID int64) error {
	if contactID == 0 {
		return nil
	}
	return s.Order().Update().Where(order.ContactID(contactID)).ClearContactID().Exec(ctx)
}
