package outboundmessages

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/infra/events"
)

// ClickHistoryInput selects the clicks of some Contacts over an inclusive span of time.
type ClickHistoryInput struct {
	ContactIDs   []int64
	Since, Until time.Time
}

// ClickHistory is LastClick read once for many moments: the clicks of some Contacts that may earn a
// credit, and the messages they were made in. It is what a run over the past credits from, so that it
// gives what the lookup made when an Event was recorded.
type ClickHistory struct {
	// clicks are each Contact's, oldest first, ties in the order they were stored.
	clicks map[int64][]*ent.Event
	// messages are the clicked messages, held until the caller's transaction ends.
	messages map[int64]*ent.OutboundMessage
}

// PastClick is the click that would have earned an Event recorded in the past.
type PastClick struct {
	EarnedClick

	// EventID is the click Event's row.
	EventID int64
	// RunID is the Enrollment that sent an Automation's clicked message, nil for a Broadcast's.
	RunID *int64
}

// ClickHistory reads the history. The clicked messages are read FOR SHARE in the caller's
// transaction, as LastClick reads one, and the clicks again once they are held: a refusal of
// tracking, which deletes the clicks in the transaction that takes the messages, has either
// committed, and its clicks are not read, or waits and then removes what the caller credits.
func (m *Messages) ClickHistory(ctx context.Context, s *scoped.Scoped, in ClickHistoryInput) (*ClickHistory, error) {
	read := func() ([]*ent.Event, error) {
		return s.Event().Query().
			Where(event.ContactIDIn(in.ContactIDs...), CreditableClicks(), event.OccurredAtGTE(in.Since), event.OccurredAtLTE(in.Until)).
			Order(ent.Asc(event.FieldOccurredAt), ent.Asc(event.FieldID)).
			All(ctx)
	}
	first, err := read()
	if err != nil {
		return nil, fmt.Errorf("read the clicks: %w", err)
	}
	ids := lo.Uniq(lo.FilterMap(first, func(e *ent.Event, _ int) (int64, bool) { return events.ClickedMessageID(e) }))
	msgs, err := s.OutboundMessage().Query().
		Where(outboundmessage.IDIn(ids...)).
		Order(ent.Asc(outboundmessage.FieldID)).
		Select(outboundmessage.FieldID, outboundmessage.FieldTracked, outboundmessage.FieldTrackingWithdrawnAt, outboundmessage.FieldAutomationRunID).
		ForShare().
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("read the clicked messages: %w", err)
	}
	held, err := read()
	if err != nil {
		return nil, fmt.Errorf("read the clicks of the held messages: %w", err)
	}
	return &ClickHistory{
		clicks:   lo.GroupBy(held, func(e *ent.Event) int64 { return lo.FromPtr(e.ContactID) }),
		messages: lo.KeyBy(msgs, func(msg *ent.OutboundMessage) int64 { return msg.ID }),
	}, nil
}

// PastClickInput is one Event of a Contact: when it happened, the earliest click that may earn it and
// when it was recorded.
type PastClickInput struct {
	ContactID             int64
	Since, At, RecordedAt time.Time
}

// LastClick is what Module.LastClick answers for the Event: the latest click within [in.Since, in.At]
// that earns a credit of what was recorded at in.RecordedAt (earnedBy), nil for none.
func (h *ClickHistory) LastClick(in PastClickInput) (*PastClick, error) {
	for _, e := range slices.Backward(h.clicks[in.ContactID]) {
		if e.OccurredAt.After(in.At) {
			continue
		}
		if e.OccurredAt.Before(in.Since) {
			break
		}
		messageID, ok := events.ClickedMessageID(e)
		if !ok {
			return nil, nil // as Module.LastClick
		}
		msg := h.messages[messageID]
		found, err := earnedBy(e, msg, in.RecordedAt)
		if err != nil {
			return nil, err
		}
		if found != nil {
			return &PastClick{EarnedClick: *found, EventID: e.ID, RunID: msg.AutomationRunID}, nil
		}
	}
	return nil, nil
}
