package automations

import (
	"context"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/infra/aggregates"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
)

// The tracked messages of an Automation are the denominator of its Revenue per recipient (ADR 0191):
// the sent messages that went out tracked and whose tracking was not withdrawn since (ADR 0120), on
// every Channel. They are counted by the version and the Step id that sent them, as Step figures are
// keyed (ADR 0122), so the whole history, a Step and a window of sends all read the one count.

// trackedSends is the tracked messages of an Automation by version and Step id, and how many of them
// a person clicked, by the same key.
type trackedSends struct {
	orders.TrackedBy[automationstep.VersionStep]

	clicked map[automationstep.VersionStep]int
}

// trackedOf counts the Automation's tracked messages (outboundmessages.SentTracked) over its whole
// history (ADR 0215), those of them that match where (a window of sends) when it is given, when the
// last of them was sent and how many a person clicked: a message's clicked_at is its earliest human
// click, a machine's never stamping it (outboundmessages.ObservationOf), so each counts once.
func trackedOf(ctx context.Context, s *scoped.Scoped, id int64, where ...predicate.OutboundMessage) (trackedSends, error) {
	var rows []struct {
		VersionID int64             `json:"automation_version_id"`
		StepID    automationstep.ID `json:"automation_step_id"`
		Count     int               `json:"count"`
		SentAt    *time.Time        `json:"sent_at"`
		Clicked   int               `json:"clicked"`
	}
	err := s.OutboundMessage().Query().
		Where(outboundmessage.AutomationID(id), outboundmessages.SentTracked()).
		Where(where...).
		GroupBy(outboundmessage.FieldAutomationVersionID, outboundmessage.FieldAutomationStepID).
		Aggregate(
			ent.Count(), ent.As(ent.Max(outboundmessage.FieldSentAt), "sent_at"),
			aggregates.CountSet(outboundmessage.FieldClickedAt, "clicked"),
		).
		Scan(ctx, &rows)
	if err != nil {
		return trackedSends{}, err
	}
	ts := trackedSends{TrackedBy: orders.TrackedBy[automationstep.VersionStep]{}, clicked: map[automationstep.VersionStep]int{}}
	for _, r := range rows {
		k := automationstep.VersionStep{VersionID: r.VersionID, StepID: r.StepID}
		ts.Add(k, orders.Tracked{Messages: r.Count, LastSentAt: r.SentAt})
		ts.clicked[k] = r.Clicked
	}
	return ts, nil
}
