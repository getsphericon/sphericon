package automations

import (
	"context"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
)

// The tracked messages of Automations are the denominator of their Revenue per recipient (ADR 0191):
// the sent messages that went out tracked and whose tracking was not withdrawn since (ADR 0120), on
// every Channel. They are counted by the version and the Step id that sent them, as Step figures are
// keyed (ADR 0122), so the whole history, a Step and a window of sends all read the one count.

// trackedSends is the tracked messages of Automations by Automation, version and Step id.
type trackedSends = orders.TrackedBy[automationstep.Sender]

// sentBy selects the send Steps of every version of the Automation.
func sentBy(automationID int64) func(automationstep.Sender) bool {
	return func(k automationstep.Sender) bool { return k.AutomationID == automationID }
}

// sendersOf is the given versions' Steps of the Automation.
func sendersOf(automationID int64, steps ...automationstep.VersionStep) []automationstep.Sender {
	return lo.Map(steps, func(k automationstep.VersionStep, _ int) automationstep.Sender {
		return automationstep.Sender{AutomationID: automationID, VersionStep: k}
	})
}

// trackedOf counts the given Automations' tracked messages (outboundmessages.SentTracked) over
// their whole history (ADR 0215), those of them that match where (a window of sends) when it is
// given, and when the last of them was sent.
func trackedOf(ctx context.Context, s *ent.Scoped, ids []int64, where ...predicate.OutboundMessage) (trackedSends, error) {
	var rows []struct {
		AutomationID int64             `json:"automation_id"`
		VersionID    int64             `json:"automation_version_id"`
		StepID       automationstep.ID `json:"automation_step_id"`
		Count        int               `json:"count"`
		SentAt       *time.Time        `json:"sent_at"`
	}
	err := s.OutboundMessage().Query().
		Where(outboundmessage.AutomationIDIn(ids...), outboundmessages.SentTracked()).
		Where(where...).
		GroupBy(outboundmessage.FieldAutomationID, outboundmessage.FieldAutomationVersionID, outboundmessage.FieldAutomationStepID).
		Aggregate(ent.Count(), ent.As(ent.Max(outboundmessage.FieldSentAt), "sent_at")).
		Scan(ctx, &rows)
	if err != nil {
		return nil, err
	}
	ts := trackedSends{}
	for _, r := range rows {
		ts.Add(automationstep.Sender{AutomationID: r.AutomationID, VersionID: r.VersionID, StepID: r.StepID}, orders.Tracked{Messages: r.Count, LastSentAt: r.SentAt})
	}
	return ts, nil
}

// messageSamples is what the report reads of the tracked messages of each send Step beside their
// count and revenue: the ones a person clicked, and the spread of their revenue, by version and
// Step id.
type messageSamples struct {
	clicked map[automationstep.VersionStep]int
	spreads map[automationstep.VersionStep]orders.Spread
}

// clickedOf counts the Automation's tracked messages (outboundmessages.SentTracked) that a person
// clicked, by the version and the Step id that sent them: a message's clicked_at is its earliest
// human click, a machine's never stamping it (outboundmessages.ObservationOf), so each counts once.
func clickedOf(ctx context.Context, s *ent.Scoped, id int64) (map[automationstep.VersionStep]int, error) {
	var rows []struct {
		VersionID int64             `json:"automation_version_id"`
		StepID    automationstep.ID `json:"automation_step_id"`
		Count     int               `json:"count"`
	}
	err := s.OutboundMessage().Query().
		Where(outboundmessage.AutomationID(id), outboundmessages.SentTracked(), outboundmessage.ClickedAtNotNil()).
		GroupBy(outboundmessage.FieldAutomationVersionID, outboundmessage.FieldAutomationStepID).
		Aggregate(ent.Count()).
		Scan(ctx, &rows)
	if err != nil {
		return nil, err
	}
	clicked := map[automationstep.VersionStep]int{}
	for _, r := range rows {
		clicked[automationstep.VersionStep{VersionID: r.VersionID, StepID: r.StepID}] = r.Count
	}
	return clicked, nil
}
