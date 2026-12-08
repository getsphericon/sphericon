package orders

import "github.com/getsphericon/sphericon/ent"

// A Movement is always recorded in the currency established by its Order.
func newMovement(s *ent.Scoped, ord *ent.Order) *ent.OrderMovementScopedCreate {
	return s.OrderMovement().Create().SetOrderID(ord.ID).SetCurrency(ord.Currency)
}
