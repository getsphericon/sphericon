package orders

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/order"
	"github.com/getsphericon/sphericon/internal/kernel/automationstep"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
)

// Credit records the human click that earned an Order its attribution (ADR 0064). VersionID and
// StepID are the clicked Automation message's version and Step (ADR 0122), so a Step's revenue
// outlives the message (ADR 0191): zero for a Broadcast message, and for a message already gone
// when the click was read.
type Credit struct {
	BroadcastID  int64
	AutomationID int64
	MessageID    int64
	VersionID    int64
	StepID       automationstep.ID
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
		if c.VersionID != 0 && c.StepID != "" {
			create.SetCreditedVersionID(c.VersionID).SetCreditedStepID(c.StepID)
		}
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
// earned (ADR 0120). The Broadcast or Automation, the click's time, its message and the message's
// version and Step are cleared together, as the credit's checks require, and the Order is not credited again: the credit is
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
		ClearCreditedVersionID().
		ClearCreditedStepID().
		Save(ctx)
	if err != nil {
		return fmt.Errorf("clear the credits of withdrawn messages: %w", err)
	}
	return nil
}

// MarkCreditsWithdrawn records, on the credit of every Order credited through a click of one of the
// Outbound messages messageIDs names, that the Workspace's default turned to `dont_track` withdrew
// the message's tracking (ADR 0120). The credit stays, and the attributed revenue keeps the Order,
// but a Revenue per recipient counts it no more, as its message counts in no rate (ADR 0191,
// countsPerRecipient). Run it in the transaction that withdraws the messages and holds their rows,
// so a credit found meanwhile either commits first, and is marked, or waits and finds the message
// withdrawn. A credit marked before keeps its first moment, and the mark is never cleared.
func (m *Module) MarkCreditsWithdrawn(ctx context.Context, s *ent.Scoped, messageIDs []int64) error {
	if len(messageIDs) == 0 {
		return nil
	}
	now := m.now()
	err := lifecycle.Latch(ctx, func(ctx context.Context) (bool, error) {
		n, err := s.Order().Update().
			Where(order.CreditedMessageIDIn(messageIDs...), order.CreditedTrackingWithdrawnAtIsNil()).
			SetCreditedTrackingWithdrawnAt(now).
			Save(ctx)
		return n > 0, err
	})
	// No credit of the messages, or every one marked before: nothing to record.
	if err != nil && !errors.Is(err, lifecycle.ErrInvalidTransition) {
		return fmt.Errorf("mark the credits of withdrawn messages: %w", err)
	}
	return nil
}
