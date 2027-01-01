package orders

import (
	"context"
	"fmt"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/order"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/infra/events"
)

// AttachVisitorIn gives the Visitor's Orders of no Contact to the Contact contactID, in the
// transaction s is bound to, once the Identify that binds the Visitor has stitched its Events onto
// the Contact (events.StitchVisitor): a purchase made as a guest belongs to the person once they
// are known. An Order is the Visitor's when its Order Completed is one of the Visitor's Events,
// now the Contact's: the order_id names one Order Completed only, since the intake publishes no
// second one of an order_id it took (AcceptIn), so another Visitor cannot claim the guest's Order
// by repeating it. The tracker's Visitors have none: their order Events report no Order (Reports), so
// one that names a guest's order_id gives nothing. An Order that has a Contact keeps it, and the move changes neither its
// Movements nor its credit: an Order sent with no Contact took none (CanAttribute).
func (m *Module) AttachVisitorIn(ctx context.Context, s *scoped.Scoped, visitor events.VisitorRef, contactID int64) error {
	if visitor.EventSourceID == nil {
		return nil
	}
	completions, err := s.Event().Query().
		Where(visitor.EventMatch(), event.Action(ActionCompleted), event.ContactID(contactID)).
		Select(event.FieldProperties).
		All(ctx)
	if err != nil {
		return fmt.Errorf("read the Visitor's completed orders: %w", err)
	}
	matches := lo.FilterMap(completions, func(c *ent.Event, _ int) (predicate.Order, bool) {
		id, ok := c.Properties[OrderIDProperty].(string)
		if !ok {
			return nil, false
		}
		origin, err := originOf(c.Properties)
		if err != nil {
			return nil, false
		}
		return order.And(order.OriginKey(originKey(s.WorkspaceID(), origin)), order.OrderID(id)), true
	})
	if len(matches) == 0 {
		return nil
	}
	if err := s.Order().Update().Where(order.Or(matches...), order.ContactIDIsNil()).SetContactID(contactID).Exec(ctx); err != nil {
		return fmt.Errorf("attach the Visitor's orders to the Contact: %w", err)
	}
	return nil
}
