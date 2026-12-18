package outboundmessages

import (
	"context"
	"fmt"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// LastClickInput selects one Contact and the inclusive Attribution window.
type LastClickInput struct {
	ContactID    int64
	Since, Until time.Time
}

// LastClick is the latest human click Event (message.clicked) of
// the Contact within [since, until] that carries a Broadcast or an Automation and names its
// Outbound message, among the clicks of tracked messages (ADR 0120, trackedClick); nil for none. A
// click flagged `machine` (ADR 0053), a click of neither (a Transactional send) and a click of no
// message are passed over; equal times go to the click Event stored last.
//
// The credit carries what sent the clicked message as the click Event names it: the Broadcast, or
// the Automation with the version and the Step id that sent it, which every Automation click
// records (ADR 0191); and the Channel recorded on the click (ADR 0211). The clicked message is
// read FOR SHARE in the Order's transaction, so a withdrawal of its tracking (which takes the
// message's row for its update) either commits first, and the click is passed over for the one
// before it, or waits for the Order and then clears or marks its credit. The withdrawal stays on
// the message, which is kept at any age (ADR 0215).
func (m *Module) LastClick(ctx context.Context, s *ent.Scoped, in LastClickInput) (*orders.Credit, error) {
	var withdrawn []int64
	for {
		which := []predicate.Event{
			event.ContactID(in.ContactID), event.Action(systemevent.MessageClicked), events.HumanOnly(),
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
		tracked, err := trackedClick(ctx, s, messageID)
		if err != nil {
			return nil, err
		}
		if !tracked {
			withdrawn = append(withdrawn, messageID)
			continue
		}
		source, err := sourceOf(e)
		if err != nil {
			return nil, err
		}
		channel := systemevent.ChannelOf(e.Action, e.Properties["channel"])
		if channel == "" {
			return nil, fmt.Errorf("the click Event %d names no Channel", e.ID)
		}
		return &orders.Credit{Source: source, MessageID: messageID, Channel: channels.Channel(channel), At: e.OccurredAt}, nil
	}
}

// sourceOf is what sent the message of the click Event e: its Broadcast, or its Automation with the
// version and the Step, which every Automation click records. LastClick reads
// only the clicks of one or the other.
func sourceOf(e *ent.Event) (orders.Source, error) {
	switch {
	case e.BroadcastID != nil:
		return orders.BroadcastSource{BroadcastID: *e.BroadcastID}, nil
	case e.AutomationID != nil && e.AutomationVersionID != nil && e.AutomationStepID != nil:
		return orders.AutomationSource{
			AutomationID: *e.AutomationID, VersionID: *e.AutomationVersionID, StepID: *e.AutomationStepID,
		}, nil
	}
	return nil, fmt.Errorf("the click Event %d names an Automation without its version and Step, which every Automation click records", e.ID)
}

// trackedClick reads whether a click recorded of the Outbound message id is a click of a tracked
// message (ADR 0120), the one definition LastClick reads. A click was recorded only while its message
// was tracked, so a message that is no longer tracked (IsTracked) was withdrawn since; its row is
// held FOR SHARE until the Order's transaction ends. A message that is not there is no tracked
// message: its click is passed over, as a click of no message is.
func trackedClick(ctx context.Context, s *ent.Scoped, id int64) (bool, error) {
	msgs, err := s.OutboundMessage().Query().
		Where(outboundmessage.ID(id)).
		Select(outboundmessage.FieldID, outboundmessage.FieldTracked, outboundmessage.FieldTrackingWithdrawnAt).
		ForShare().
		All(ctx)
	if err != nil {
		return false, fmt.Errorf("read the clicked message: %w", err)
	}
	return len(msgs) > 0 && IsTracked(msgs[0]), nil
}
