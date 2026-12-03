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

// Credit records the human click that earned an Order its attribution (ADR 0064): what sent the
// clicked message (Source), the message, the time of the click and when the message was sent.
type Credit struct {
	Source    Source
	MessageID int64
	At        time.Time
	// SentAt is when the clicked message was sent, copied while the message is kept, so a send
	// cohort selects its credits by it (ADR 0191); nil when message retention had deleted it already
	// (ADR 0143).
	SentAt *time.Time
}

// Source is what sent the clicked message of a credit: a Broadcast (BroadcastSource) or the send
// Step of an Automation's version (AutomationSource), never both and never neither, as the
// credit's checks require. Only this package implements it.
type Source interface {
	stamp(create *ent.OrderScopedCreate)
}

// BroadcastSource is a Broadcast's message.
type BroadcastSource struct {
	BroadcastID int64
}

func (b BroadcastSource) stamp(create *ent.OrderScopedCreate) {
	create.SetBroadcastID(b.BroadcastID)
}

// AutomationSource is an Automation's message, with the version and the Step that sent it (ADR
// 0122), as the click Event names them, so a Step's revenue outlives the message (ADR 0191).
type AutomationSource struct {
	automationstep.Sender
}

func (a AutomationSource) stamp(create *ent.OrderScopedCreate) {
	create.SetAutomationID(a.AutomationID).SetCreditedVersionID(a.VersionID).SetCreditedStepID(a.StepID)
}

func (c *Credit) apply(create *ent.OrderScopedCreate) {
	if c == nil {
		return
	}
	c.Source.stamp(create)
	create.SetCreditedClickAt(c.At).SetCreditedMessageID(c.MessageID).SetNillableCreditedSentAt(c.SentAt)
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
// earned (ADR 0120). The Broadcast or Automation, the click's time, its message, the message's
// version and Step and when it was sent are cleared together, as the credit's checks require, and
// the Order is not credited again: the credit is looked for once. Run it in the transaction that
// holds the messages' rows, so a credit found meanwhile waits for it and finds the message
// withdrawn.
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
		ClearCreditedSentAt().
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
