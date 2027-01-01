package orders

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/order"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/vocabulary/lastclick"
)

// applyCredit writes the Order's credit, the Contact's last click as it was when the Order was
// recorded (ADR 0064): none for a nil one.
func applyCredit(c *lastclick.Click, create *scoped.OrderScopedCreate) {
	if c == nil {
		return
	}
	switch source := c.Source.(type) {
	case lastclick.BroadcastSource:
		create.SetBroadcastID(source.BroadcastID)
	case lastclick.AutomationSource:
		create.SetAutomationID(source.AutomationID).SetCreditedVersionID(source.VersionID).SetCreditedStepID(source.StepID)
	}
	create.SetCreditedClickAt(c.At).SetCreditedMessageID(c.MessageID).SetCreditedChannel(c.Channel)
}

// RecordedCredit is the credit an Order holds.
type RecordedCredit struct {
	// Click is the click that earned it, without its link, which the Order does not keep.
	Click lastclick.Click
	// ContactID is whose Order it is.
	ContactID int64
	// TrackingWithdrawnAt is when the Workspace's default withdrew the clicked message's tracking
	// (MarkCreditsWithdrawn), nil while it has not.
	TrackingWithdrawnAt *time.Time
}

// CreditOf is the credit of the Order the Order Completed with the properties names, nil when there
// is no such Order (it is not recorded yet, or was not taken) or it has none. It is never looked for
// again: whatever is credited beside an Order takes this one (ADR 0404).
func (m *Module) CreditOf(ctx context.Context, s *scoped.Scoped, completion map[string]any) (*RecordedCredit, error) {
	id, ok := completion[OrderIDProperty].(string)
	origin, err := originOf(completion)
	if !ok || err != nil {
		return nil, nil //nolint:nilerr // no Order was ever read from such properties
	}
	o, err := s.Order().Query().
		Where(order.OriginKey(originKey(s.WorkspaceID(), origin)), order.OrderID(id), order.CreditedMessageIDNotNil(), order.ContactIDNotNil()).
		Only(ctx)
	if ent.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read the credit of order %q: %w", id, err)
	}
	click := lastclick.Click{MessageID: *o.CreditedMessageID, Channel: *o.CreditedChannel, At: *o.CreditedClickAt}
	if o.BroadcastID != nil {
		click.Source = lastclick.BroadcastSource{BroadcastID: *o.BroadcastID}
	} else {
		click.Source = lastclick.AutomationSource{
			AutomationID: *o.AutomationID, VersionID: *o.CreditedVersionID, StepID: *o.CreditedStepID,
		}
	}
	return &RecordedCredit{Click: click, ContactID: *o.ContactID, TrackingWithdrawnAt: o.CreditedTrackingWithdrawnAt}, nil
}

// HasCredit reports whether the Order of the origin and the order_id, as a FinancialInput names
// them, has a credit.
func (m *Module) HasCredit(ctx context.Context, s *scoped.Scoped, originKey, orderID string) (bool, error) {
	return s.Order().Query().
		Where(order.OriginKey(originKey), order.OrderID(orderID), order.CreditedMessageIDNotNil()).
		Exist(ctx)
}

// WindowStart is the earliest click eligible to earn an Order placed at orderedAt.
func (m *Module) WindowStart(ctx context.Context, s *scoped.Scoped, orderedAt time.Time) (time.Time, error) {
	w, err := s.Workspace(ctx)
	if err != nil {
		return time.Time{}, fmt.Errorf("read the Workspace: %w", err)
	}
	return orderedAt.AddDate(0, 0, -w.AttributionWindowDays), nil
}

// ClearCredits takes the credit from every Order credited through a click of one of the Outbound
// messages messageIDs names: a refusal of tracking by their Destination leaves no credit its clicks
// earned (ADR 0120). The Broadcast or Automation, the click's time, its message, the message's
// Channel and its version and Step are cleared together, as the credit's checks require, and
// the Order is not credited again: the credit is looked for once. Run it in the transaction that
// holds the messages' rows, so a credit found meanwhile waits for it and finds the message
// withdrawn.
func (m *Module) ClearCredits(ctx context.Context, s *scoped.Scoped, messageIDs []int64) error {
	if len(messageIDs) == 0 {
		return nil
	}
	_, err := s.Order().Update().
		Where(order.CreditedMessageIDIn(messageIDs...)).
		ClearBroadcastID().
		ClearAutomationID().
		ClearCreditedClickAt().
		ClearCreditedMessageID().
		ClearCreditedChannel().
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
func (m *Module) MarkCreditsWithdrawn(ctx context.Context, s *scoped.Scoped, messageIDs []int64) error {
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
