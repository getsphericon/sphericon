package orders

import (
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
)

// A Movement is always recorded in the currency established by its Order.
func newMovement(s *scoped.Scoped, ord *ent.Order) *scoped.OrderMovementScopedCreate {
	return s.OrderMovement().Create().SetOrderID(ord.ID).SetCurrency(ord.Currency)
}
