package automations

import (
	"context"
	"time"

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
type trackedSends map[automationstep.Sender]orders.Tracked

// add adds t to the tracked messages of the Step k.
func (ts trackedSends) add(k automationstep.Sender, t orders.Tracked) {
	ts[k] = ts[k].Plus(t)
}

// of is the tracked messages of every version and Step of the Automation.
func (ts trackedSends) of(automationID int64) orders.Tracked {
	var out orders.Tracked
	for k, t := range ts {
		if k.AutomationID == automationID {
			out = out.Plus(t)
		}
	}
	return out
}

// ofSteps is the tracked messages of the given versions' Steps of the Automation together.
func (ts trackedSends) ofSteps(automationID int64, steps ...automationstep.VersionStep) orders.Tracked {
	var out orders.Tracked
	for _, k := range steps {
		out = out.Plus(ts[automationstep.Sender{AutomationID: automationID, VersionStep: k}])
	}
	return out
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

// senderOf is the send Step of the Automation's version that sent a message.
func senderOf(automationID, versionID int64, stepID automationstep.ID) automationstep.Sender {
	return automationstep.Sender{AutomationID: automationID, VersionStep: automationstep.VersionStep{VersionID: versionID, StepID: stepID}}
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
		ts.add(senderOf(r.AutomationID, r.VersionID, r.StepID), orders.Tracked{Messages: r.Count, LastSentAt: r.SentAt})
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
		ts.add(senderOf(f.AutomationID, f.VersionID, f.StepID), orders.Tracked{Messages: f.Sent - f.Untracked, LastSentAt: f.LastTrackedSentAt})
	}
	return nil
}
