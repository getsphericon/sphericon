package businesseventdeliveriesunchecked

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/businesseventdelivery"
)

// MergeIn moves the merged Contact's history to the survivor under both Contact locks (ADR 0128).
func (m *Module) MergeIn(ctx context.Context, s *ent.Scoped, from, to int64) error {
	return s.BusinessEventDelivery().Update().Where(businesseventdelivery.IdentifiedContact(from)).SetIdentifiedContact(to).Exec(ctx)
}
