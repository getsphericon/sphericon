package outboundmessages

import (
	"context"
	"fmt"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/withdrawaltombstone"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/automationstep"
	"github.com/getsphericon/sphericon/internal/kernel/systemevent"
)

// LastClickInput selects one Contact and the inclusive Attribution window.
type LastClickInput struct {
	ContactID    int64
	Since, Until time.Time
}

// LastClick is the latest human click Event (`email.clicked`, `telegram.clicked`, `sms.clicked`) of
// the Contact within [since, until] that carries a Broadcast or an Automation and names its
// Outbound message, among the clicks of tracked messages (ADR 0120, trackedClick); nil for none. A
// click flagged `machine` (ADR 0053), a click of neither (a Transactional send) and a click of no
// message are passed over; equal times go to the click Event stored last.
//
// The credit carries what sent the clicked message as the click Event names it: the Broadcast, or
// the Automation with the version and the Step id that sent it, which the events check requires of
// every Automation click (ADR 0191), so a click whose message is gone credits its Step too. It
// carries when the message was sent while the message is kept, so a send cohort selects the credit
// by it. The clicked message is read FOR SHARE in the Order's transaction, so a withdrawal of its
// tracking (which takes the message's row for its update) either commits first, and the click is
// passed over for the one before it, or waits for the Order and then clears or marks its credit. A
// message that is gone (message retention, ADR 0143) still credits through its kept click, unless
// its tracking was withdrawn before it went: message retention kept its tombstone.
func (m *Module) LastClick(ctx context.Context, s *ent.Scoped, in LastClickInput) (*orders.Credit, error) {
	var withdrawn []int64
	for {
		which := []predicate.Event{
			event.ContactID(in.ContactID), event.ActionIn(systemevent.ClickActions...), events.HumanOnly(),
			event.Or(event.BroadcastIDNotNil(), event.AutomationIDNotNil()), events.NamesMessage(),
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
		clicked, err := trackedClick(ctx, s, messageID)
		if err != nil {
			return nil, err
		}
		if !clicked.tracked {
			withdrawn = append(withdrawn, messageID)
			continue
		}
		source, err := sourceOf(e)
		if err != nil {
			return nil, err
		}
		return &orders.Credit{Source: source, MessageID: messageID, At: e.OccurredAt, SentAt: clicked.sentAt}, nil
	}
}

// sourceOf is what sent the message of the click Event e: its Broadcast, or its Automation with the
// version and the Step, which the events check requires of an Automation's click. LastClick reads
// only the clicks of one or the other.
func sourceOf(e *ent.Event) (orders.Source, error) {
	switch {
	case e.BroadcastID != nil:
		return orders.BroadcastSource{BroadcastID: *e.BroadcastID}, nil
	case e.AutomationID != nil && e.AutomationVersionID != nil && e.AutomationStepID != nil:
		return orders.AutomationSource{Sender: automationstep.Sender{
			AutomationID: *e.AutomationID,
			VersionStep:  automationstep.VersionStep{VersionID: *e.AutomationVersionID, StepID: *e.AutomationStepID},
		}}, nil
	}
	return nil, fmt.Errorf("the click Event %d names an Automation without its version and Step, which the events check refuses", e.ID)
}

// clickedMessage is what LastClick reads of a clicked message: whether a click of it credits
// (trackedClick), and when it was sent, nil once message retention deleted it.
type clickedMessage struct {
	tracked bool
	sentAt  *time.Time
}

// trackedClick reads whether a click recorded of the Outbound message id is a click of a tracked
// message (ADR 0120), the one definition LastClick reads, and when the message was sent. A click was
// recorded only while its message was tracked, so a message that is no longer tracked (IsTracked)
// was withdrawn since; its row is held FOR SHARE until the Order's transaction ends. A message that
// is gone (message retention, ADR 0143) is tracked unless its tracking was withdrawn before it went,
// which its WithdrawalTombstone says: the tombstone is kept in the transaction that deletes the
// message, so a retention that commits while this waits for the row leaves it to read.
func trackedClick(ctx context.Context, s *ent.Scoped, id int64) (clickedMessage, error) {
	msgs, err := s.OutboundMessage().Query().
		Where(outboundmessage.ID(id)).
		Select(outboundmessage.FieldID, outboundmessage.FieldTracked, outboundmessage.FieldTrackingWithdrawnAt, outboundmessage.FieldSentAt).
		ForShare().
		All(ctx)
	if err != nil {
		return clickedMessage{}, fmt.Errorf("read the clicked message: %w", err)
	}
	if len(msgs) > 0 {
		return clickedMessage{tracked: IsTracked(msgs[0]), sentAt: msgs[0].SentAt}, nil
	}
	withdrawn, err := s.WithdrawalTombstone().Query().Where(withdrawaltombstone.OutboundMessageID(id)).Exist(ctx)
	if err != nil {
		return clickedMessage{}, fmt.Errorf("read the tombstone of the clicked message: %w", err)
	}
	return clickedMessage{tracked: !withdrawn}, nil
}
