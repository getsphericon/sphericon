// Package orderrecording records an order Event with the credit its Contact earned.
package orderrecording

import (
	"context"
	"fmt"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/infra/events"
)

type UseCase struct {
	orders   *orders.Module
	messages *outboundmessages.Module
}

var _ events.OrderRecorder = (*UseCase)(nil)

func New(o *orders.Module, m *outboundmessages.Module) *UseCase {
	return &UseCase{orders: o, messages: m}
}

func (u *UseCase) IsOrderAction(action string) bool { return orders.IsOrderAction(action) }

func (u *UseCase) Prepare(ctx context.Context, s *ent.Scoped, in events.OrderEvent) error {
	return u.orders.Prepare(ctx, s, in)
}

// Record joins the consumer's transaction so the clicked message stays locked until the Order commits.
func (u *UseCase) Record(ctx context.Context, s *ent.Scoped, in events.OrderEvent) error {
	var credit *orders.Credit
	if in.Action == orders.ActionCompleted && in.ContactID != 0 {
		since, err := u.orders.WindowStart(ctx, s, in.OccurredAt)
		if err != nil {
			return err
		}
		credit, err = u.messages.LastClick(ctx, s, outboundmessages.LastClickInput{
			ContactID: in.ContactID, Since: since, Until: in.OccurredAt,
		})
		if err != nil {
			return fmt.Errorf("find the credit of the order: %w", err)
		}
	}
	return u.orders.Record(ctx, s, in, credit)
}
