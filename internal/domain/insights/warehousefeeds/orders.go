package warehousefeeds

import (
	"context"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/order"
	"github.com/getsphericon/sphericon/ent/ordermovement"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/internal/domain/insights/analyticsstore"
	"github.com/getsphericon/sphericon/internal/infra/db"
)

// orderRows reads the Orders, those of nobody too: an Order outlives the Erasure of its buyer, which
// stamps it, so it is sent again without them.
func orderRows(ctx context.Context, s *ent.Scoped, span analyticsstore.Span) ([]record, error) {
	orders, err := s.Order().Query().
		Where(analyticsstore.Within[predicate.Order](span)).
		Order(ent.Asc(order.FieldWrittenXid, order.FieldID)).
		Limit(span.Limit).
		All(ctx)
	if err != nil {
		return nil, err
	}
	var documents []db.Document
	err = s.Order().Query().Where(order.IDIn(lo.Map(orders, func(o *ent.Order, _ int) int64 { return o.ID })...)).
		Modify(db.SelectDocument(order.FieldLines)).Scan(ctx, &documents)
	if err != nil {
		return nil, err
	}
	// The amounts of a line go as they are stored, every digit of them.
	lines, err := db.ExactDocuments[[]map[string]any](documents)
	if err != nil {
		return nil, err
	}
	out := make([]record, len(orders))
	for i, o := range orders {
		o.Lines = lines[o.ID]
		row, err := rowsOf.Order(o)
		if err != nil {
			return nil, err
		}
		out[i] = record{
			at:  analyticsstore.Mark{XID: o.WrittenXid, Last: o.ID},
			row: &v1.WarehouseRow{Row: &v1.WarehouseRow_Order{Order: row}},
		}
	}
	return out, nil
}

func movementRows(ctx context.Context, s *ent.Scoped, span analyticsstore.Span) ([]record, error) {
	movements, err := s.OrderMovement().Query().
		Where(analyticsstore.Within[predicate.OrderMovement](span)).
		Order(ent.Asc(ordermovement.FieldWrittenXid, ordermovement.FieldID)).
		Limit(span.Limit).
		All(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]record, len(movements))
	for i, m := range movements {
		out[i] = record{
			at:  analyticsstore.Mark{XID: m.WrittenXid, Last: m.ID},
			row: &v1.WarehouseRow{Row: &v1.WarehouseRow_OrderMovement{OrderMovement: rowsOf.OrderMovement(m)}},
		}
	}
	return out, nil
}
