package orders

import (
	"context"
	"fmt"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/order"
	"github.com/getsphericon/sphericon/internal/infra/events"
)

// AttachVisitorIn gives the Visitor's Orders of no Contact to the Contact contactID, in the
// transaction s is bound to, once the Identify that binds the Visitor has stitched its Events onto
// the Contact (events.StitchVisitor): a purchase made as a guest belongs to the person once they
// are known. An Order is the Visitor's when its Order Completed is one of the Visitor's Events,
// now the Contact's. An Order that has a Contact keeps it, and the move changes neither its
// Movements nor its credit: an Order sent with no Contact took none (CanAttribute).
func (m *Module) AttachVisitorIn(ctx context.Context, s *ent.Scoped, visitor events.VisitorRef, contactID int64) error {
	completions, err := s.Event().Query().
		Where(visitor.EventMatch(), event.Action(ActionCompleted), event.ContactID(contactID)).
		Select(event.FieldProperties).
		All(ctx)
	if err != nil {
		return fmt.Errorf("read the Visitor's completed orders: %w", err)
	}
	ids := make([]string, 0, len(completions))
	for _, c := range completions {
		if id, ok := c.Properties[propOrderID].(string); ok {
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	if err := s.Order().Update().Where(order.OrderIDIn(ids...), order.ContactIDIsNil()).SetContactID(contactID).Exec(ctx); err != nil {
		return fmt.Errorf("attach the Visitor's orders to the Contact: %w", err)
	}
	return nil
}
