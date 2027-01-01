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
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/vocabulary/lastclick"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// LastClickInput selects one Contact and the inclusive Attribution window.
type LastClickInput struct {
	ContactID    int64
	Since, Until time.Time
	// RecordedAt is when what the credit is of was recorded, zero for now: a message whose tracking
	// the Workspace's default withdrew later was tracked then, and its click still earns.
	RecordedAt time.Time
}

// EarnedClick is the click that earns a credit.
type EarnedClick struct {
	lastclick.Click

	// WithdrawnAt is when the Workspace's default withdrew the message's tracking, after
	// RecordedAt; nil while it has not.
	WithdrawnAt *time.Time
}

// LastClick is the latest human click Event (message.clicked) of
// the Contact within [since, until] that carries a Broadcast or an Automation and names its
// Outbound message, among the clicks of messages tracked at in.RecordedAt (ADR 0120, earnedBy); nil for none. A
// click flagged `machine` (ADR 0053), a click of neither (a Transactional send) and a click of no
// message are passed over; equal times go to the click Event stored last.
//
// The answer carries what sent the clicked message as the click Event names it: the Broadcast, or
// the Automation with the version and the Step id that sent it, which every Automation click
// records (ADR 0191); and the Channel recorded on the click (ADR 0211). The clicked message is
// read FOR SHARE in the caller's transaction, so a withdrawal of its tracking (which takes the
// message's row for its update) either commits first, and the click is passed over for the one
// before it, or waits for what the caller credits and then clears or marks that credit. The withdrawal stays on
// the message, which is kept at any age (ADR 0215).
func (m *Messages) LastClick(ctx context.Context, s *scoped.Scoped, in LastClickInput) (*EarnedClick, error) {
	var withdrawn []int64
	for {
		which := []predicate.Event{
			event.ContactID(in.ContactID), CreditableClicks(), event.OccurredAtGTE(in.Since), event.OccurredAtLTE(in.Until),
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
		msg, err := heldMessage(ctx, s, messageID)
		if err != nil {
			return nil, err
		}
		found, err := earnedBy(e, msg, in.RecordedAt)
		if err != nil {
			return nil, err
		}
		if found == nil {
			withdrawn = append(withdrawn, messageID)
			continue
		}
		if found.WithdrawnAt != nil {
			// A refusal deletes the clicks of its messages, withdrawn by the default before or not, and
			// may have committed between the two reads above. The message is held now, so this read
			// is the last word.
			left, err := s.Event().Query().Where(event.ID(e.ID)).Exist(ctx)
			if err != nil {
				return nil, err
			}
			if !left {
				continue
			}
		}
		return found, nil
	}
}

// earnedBy is the one choice of whether the click Event e, of the message msg, earns a credit of
// what was recorded at recordedAt (zero for now): the message is tracked, or the default withdrew
// its tracking after that moment (ADR 0120). nil is a click passed over, as that of a message that
// is not there (nil) is.
func earnedBy(e *ent.Event, msg *ent.OutboundMessage, recordedAt time.Time) (*EarnedClick, error) {
	if msg == nil {
		return nil, nil
	}
	var withdrawnAt *time.Time
	if !IsTracked(msg) {
		if recordedAt.IsZero() || !msg.Tracked || msg.TrackingWithdrawnAt == nil || !recordedAt.Before(*msg.TrackingWithdrawnAt) {
			return nil, nil
		}
		withdrawnAt = msg.TrackingWithdrawnAt
	}
	click, err := clickOf(e, msg.ID)
	if err != nil {
		return nil, err
	}
	return &EarnedClick{Click: *click, WithdrawnAt: withdrawnAt}, nil
}

// CreditableClicks is the click Events that may earn a credit, what LastClick chooses from: a
// person's click (ADR 0053) in a message of a Broadcast or an Automation that names the message. Whether
// the message is still tracked is read from its row.
func CreditableClicks() predicate.Event {
	return event.And(
		event.Action(systemevent.MessageClicked), events.HumanOnly(),
		event.Or(event.BroadcastIDNotNil(), event.AutomationIDNotNil()), events.NamesMessage(),
	)
}

// clickOf is the credit the click Event e of the message messageID would earn.
func clickOf(e *ent.Event, messageID int64) (*lastclick.Click, error) {
	source, err := sourceOf(e)
	if err != nil {
		return nil, err
	}
	channel := systemevent.ChannelOf(e.Action, e.Properties["channel"])
	if channel == "" {
		return nil, fmt.Errorf("the click Event %d names no Channel", e.ID)
	}
	return &lastclick.Click{Source: source, MessageID: messageID, Channel: channel, At: e.OccurredAt, URL: lo.FromPtr(e.URL)}, nil
}

// ClickedLinkInput names one click that was credited: whose, of which message and when.
type ClickedLinkInput struct {
	ContactID, MessageID int64
	At                   time.Time
}

// ClickedLink is the link the click followed, "" when its Event names none or is gone. It is for a
// credit found before (an Order's) and copied beside it: the clicked message is read FOR SHARE in the
// caller's transaction, as LastClick reads it, so a withdrawal of its tracking either commits first,
// and the caller reads the credit it left, or waits for the copy and then clears or marks it.
func (m *Messages) ClickedLink(ctx context.Context, s *scoped.Scoped, in ClickedLinkInput) (string, error) {
	if _, err := heldMessage(ctx, s, in.MessageID); err != nil {
		return "", err
	}
	e, err := s.Event().Query().
		Where(
			event.ContactID(in.ContactID), event.Action(systemevent.MessageClicked), events.HumanOnly(),
			events.NamesMessageIn([]int64{in.MessageID}), event.OccurredAt(in.At),
		).
		// The click LastClick takes of several at one time.
		Order(ent.Desc(event.FieldID)).
		First(ctx)
	if ent.IsNotFound(err) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return lo.FromPtr(e.URL), nil
}

// sourceOf is what sent the message of the click Event e: its Broadcast, or its Automation with the
// version and the Step, which every Automation click records. LastClick reads
// only the clicks of one or the other.
func sourceOf(e *ent.Event) (lastclick.Source, error) {
	switch {
	case e.BroadcastID != nil:
		return lastclick.BroadcastSource{BroadcastID: *e.BroadcastID}, nil
	case e.AutomationID != nil && e.AutomationVersionID != nil && e.AutomationStepID != nil:
		return lastclick.AutomationSource{
			AutomationID: *e.AutomationID, VersionID: *e.AutomationVersionID, StepID: *e.AutomationStepID,
		}, nil
	}
	return nil, fmt.Errorf("the click Event %d names an Automation without its version and Step, which every Automation click records", e.ID)
}

// heldMessage reads the clicked Outbound message id, nil when it is not there, and holds its row FOR
// SHARE until the caller's transaction ends. A click was recorded only while its message was tracked,
// so a message that is no longer tracked (IsTracked) was withdrawn since.
func heldMessage(ctx context.Context, s *scoped.Scoped, id int64) (*ent.OutboundMessage, error) {
	msgs, err := s.OutboundMessage().Query().
		Where(outboundmessage.ID(id)).
		Select(outboundmessage.FieldID, outboundmessage.FieldTracked, outboundmessage.FieldTrackingWithdrawnAt).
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
