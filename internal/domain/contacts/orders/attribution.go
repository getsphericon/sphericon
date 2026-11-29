package orders

import (
	"context"
	"fmt"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/order"
)

// Credit records the human click that earned an Order its attribution (ADR 0064).
type Credit struct {
	BroadcastID  int64
	AutomationID int64
	MessageID    int64
	At           time.Time
}

func (c *Credit) apply(create *ent.OrderScopedCreate) {
	if c == nil {
		return
	}
	switch {
	case c.BroadcastID != 0:
		create.SetBroadcastID(c.BroadcastID)
	case c.AutomationID != 0:
		create.SetAutomationID(c.AutomationID)
	default:
		return
	}
	create.SetCreditedClickAt(c.At).SetCreditedMessageID(c.MessageID)
}

// WindowStart is the earliest click eligible to earn an Order placed at orderedAt.
func (m *Module) WindowStart(ctx context.Context, s *ent.Scoped, orderedAt time.Time) (time.Time, error) {
	w, err := s.Workspace(ctx)
	if err != nil {
		return time.Time{}, fmt.Errorf("read the Workspace: %w", err)
	}
	return orderedAt.AddDate(0, 0, -w.AttributionWindowDays), nil
}

// ClearCredits takes the credit from every Order credited through a click of one of the Outbound
// messages messageIDs names: a refusal of tracking by their Destination leaves no credit its clicks
// earned (ADR 0120). The Broadcast or Automation, the click's time and its message are cleared
// together, as the credit's check requires, and the Order is not credited again: the credit is
// looked for once. Run it in the transaction that holds the messages' rows, so a credit found
// meanwhile waits for it and finds the message withdrawn.
func (m *Module) ClearCredits(ctx context.Context, s *ent.Scoped, messageIDs []int64) error {
	if len(messageIDs) == 0 {
		return nil
	}
	_, err := s.Order().Update().
		Where(order.CreditedMessageIDIn(messageIDs...)).
		ClearBroadcastID().
		ClearAutomationID().
		ClearCreditedClickAt().
		ClearCreditedMessageID().
		Save(ctx)
	if err != nil {
		return fmt.Errorf("clear the credits of withdrawn messages: %w", err)
	}
	return nil
}
