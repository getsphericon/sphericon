package automations

import (
	"context"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automationfigure"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/kernel/automationstep"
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

// trackedOf is the tracked messages of the given Automations over their whole history: their live
// messages and what message retention kept of the pruned ones (ADR 0143).
func trackedOf(ctx context.Context, s *ent.Scoped, ids []int64) (trackedSends, error) {
	ts, err := liveTracked(ctx, s, ids)
	if err != nil {
		return nil, err
	}
	if err := addPrunedTracked(ctx, s, ids, ts); err != nil {
		return nil, err
	}
	return ts, nil
}

// liveTracked counts the given Automations' live tracked messages (outboundmessages.SentTracked), those of them that match where
// (a window of sends) when it is given, and when the last of them was sent.
func liveTracked(ctx context.Context, s *ent.Scoped, ids []int64, where ...predicate.OutboundMessage) (trackedSends, error) {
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

// addPrunedTracked adds to ts the tracked messages the given Automations' pruned messages counted:
// what each Step sent less its untracked, and when the last tracked one was sent.
func addPrunedTracked(ctx context.Context, s *ent.Scoped, ids []int64, ts trackedSends) error {
	pruned, err := s.AutomationFigure().Query().Where(automationfigure.AutomationIDIn(ids...)).All(ctx)
	if err != nil {
		return err
	}
	for _, f := range pruned {
		ts.Add(automationstep.Sender{AutomationID: f.AutomationID, VersionID: f.VersionID, StepID: f.StepID}, orders.Tracked{Messages: f.Sent - f.Untracked, LastSentAt: f.LastTrackedSentAt})
	}
	return nil
}
