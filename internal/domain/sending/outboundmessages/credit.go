package outboundmessages

import (
	"context"
	"fmt"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/infra/events"
)

// LastClickInput selects one Contact and the inclusive Attribution window.
type LastClickInput struct {
	ContactID    int64
	Since, Until time.Time
}

// LastClick is the latest human click Event (`email.clicked`, `telegram.clicked`, `sms.clicked`) of
// the Contact within [since, until] that carries a Broadcast or an Automation and names its
// Outbound message, among the messages whose tracking was not withdrawn (ADR 0120,
// events.OfTrackedMessage); nil for none. A
// click flagged `machine` (ADR 0053), a click of neither (a Transactional send) and a click of no
// message are passed over; equal times go to the click Event stored last.
//
// The credit carries the clicked message's version and Step id (an Automation message's, ADR 0191),
// copied from the message as it is read. The clicked message is read FOR SHARE in the Order's
// transaction, so a withdrawal of its tracking
// (which takes the message's row for its update) either commits first, and the click is passed over
// for the one before it, or waits for the Order and then clears or marks its credit. A message that
// is gone (message retention, ADR 0143) credits through its kept click, with no version or Step to
// copy, unless a default withdrew its tracking before it went: the withdrawal marked the click.
func (m *Module) LastClick(ctx context.Context, s *ent.Scoped, in LastClickInput) (*orders.Credit, error) {
	var withdrawn []int64
	for {
		which := []predicate.Event{
			event.ContactID(in.ContactID), event.ActionIn(events.ClickActions...), events.HumanOnly(),
			event.Or(event.BroadcastIDNotNil(), event.AutomationIDNotNil()), events.NamesMessage(), events.OfTrackedMessage(),
			event.OccurredAtGTE(in.Since), event.OccurredAtLTE(in.Until),
		}
		if len(withdrawn) > 0 {
			which = append(which, event.Not(events.NamesMessageIn(withdrawn)))
		}
		e, err := s.Event().Query().
			Where(which...).
			// Latest first, ties to the Event stored last.
			Order(ent.Desc(event.FieldOccurredAt), ent.Desc(event.FieldID)).
			First(ctx)
		if ent.IsNotFound(err) {
			return nil, nil
		}
		if err != nil {
			return nil, err
		}
		messageID, ok := events.ClickedMessageID(e)
		if !ok {
			return nil, nil // a key with no id of a message, which the recorder never writes: nothing to credit
		}
		msg, err := clickedMessage(ctx, s, messageID)
		if err != nil {
			return nil, err
		}
		if msg != nil && !IsTracked(msg) {
			withdrawn = append(withdrawn, messageID)
			continue
		}
		credit := &orders.Credit{BroadcastID: lo.FromPtr(e.BroadcastID), AutomationID: lo.FromPtr(e.AutomationID), MessageID: messageID, At: e.OccurredAt}
		if msg != nil {
			credit.VersionID, credit.StepID = lo.FromPtr(msg.AutomationVersionID), lo.FromPtr(msg.AutomationStepID)
		}
		return credit, nil
	}
}

// clickedMessage reads the clicked Outbound message id: whether it is still tracked (IsTracked, the
// one definition; a click recorded of it was of a tracked message, so one no longer tracked was
// withdrawn since) and its version and Step. Its row is held FOR SHARE until the Order's transaction
// ends; nil for a message that is gone, whose click no withdrawal marked.
func clickedMessage(ctx context.Context, s *ent.Scoped, id int64) (*ent.OutboundMessage, error) {
	msgs, err := s.OutboundMessage().Query().
		Where(outboundmessage.ID(id)).
		Select(outboundmessage.FieldID, outboundmessage.FieldTracked, outboundmessage.FieldTrackingWithdrawnAt,
			outboundmessage.FieldAutomationVersionID, outboundmessage.FieldAutomationStepID).
		ForShare().
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("read the clicked message: %w", err)
	}
	if len(msgs) == 0 {
		return nil, nil
	}
	return msgs[0], nil
}
