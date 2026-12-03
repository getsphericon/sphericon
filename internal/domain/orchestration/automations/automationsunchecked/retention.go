package automationsunchecked

import (
	"context"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automationfigure"
	"github.com/getsphericon/sphericon/ent/automationfigureskip"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/kernel/automationstep"
	"github.com/getsphericon/sphericon/internal/kernel/skipreason"
)

// AddPruned counts the Automation messages message retention deletes into their Automations'
// figures, one row per version and Step id (ADR 0143, ADR 0122), in the transaction that deletes them: the use
// case internal/usecase/messageretention runs it. It counts as the report does, sent and skipped by
// step, the skipped by their Skipped reason (ADR 0178), the sent a Sending window judged by a single
// zone (ADR 0134), the sent that are not tracked and when the last tracked one was sent (ADR 0191),
// and the delivery stamps whatever the status, so the report reads the same figures after the
// prune as before. Run alone, it would count messages twice.
func (m *Module) AddPruned(ctx context.Context, s *ent.Scoped, msgs []*ent.OutboundMessage) error {
	byStep := map[automationstep.Sender]*counts{}
	var order []automationstep.Sender
	for _, m := range msgs {
		step := outboundmessages.SentStep(m)
		if m.AutomationID == nil || step == nil {
			continue // not an Automation message: AutomationRef sets all of them on one
		}
		k := automationstep.Sender{AutomationID: *m.AutomationID, VersionStep: step.VersionStep}
		c := byStep[k]
		if c == nil {
			c = &counts{}
			byStep[k] = c
			order = append(order, k)
		}
		c.add(m)
	}
	for _, k := range order {
		c := byStep[k]
		id, err := s.AutomationFigure().Create().
			SetAutomationID(k.AutomationID).SetVersionID(k.VersionID).SetStepID(k.StepID).
			SetSent(c.sent).SetSkipped(c.skipped).SetDelivered(c.delivered).
			SetBounced(c.bounced).SetComplained(c.complained).SetCaptured(c.captured).
			SetSingleZone(c.singleZone).SetUntracked(c.untracked).SetNillableLastTrackedSentAt(c.tracked.LastSentAt).
			OnConflictColumns(automationfigure.FieldWorkspaceID, automationfigure.FieldAutomationID, automationfigure.FieldVersionID, automationfigure.FieldStepID).
			Update(func(u *ent.AutomationFigureScopedUpsert) {
				u.AddSent(c.sent).AddSkipped(c.skipped).AddDelivered(c.delivered).
					AddBounced(c.bounced).AddComplained(c.complained).AddCaptured(c.captured).
					AddSingleZone(c.singleZone).AddUntracked(c.untracked).
					UpdateUpdatedAt()
			}).
			ID(ctx)
		if err != nil {
			return err
		}
		if err := keepLastTracked(ctx, s, k, c.tracked.LastSentAt); err != nil {
			return err
		}
		for _, r := range skipreason.All() {
			n := c.skippedBy[r]
			if n == 0 {
				continue
			}
			err := s.AutomationFigureSkip().Create().
				SetFigureID(id).SetReason(r).SetCount(n).
				OnConflictColumns(automationfigureskip.FieldWorkspaceID, automationfigureskip.FieldFigureID, automationfigureskip.FieldReason).
				Update(func(u *ent.AutomationFigureSkipScopedUpsert) { u.AddCount(n).UpdateUpdatedAt() }).
				Exec(ctx)
			if err != nil {
				return err
			}
		}
	}
	return nil
}

// keepLastTracked stores at as when the Step k's last tracked message was sent unless the row keeps a
// later one: a batch is taken by when its messages were created, so it may hold none sent after
// what an earlier batch stored. It is orders.Tracked.Plus's rule as one conditional write, so a
// concurrent batch cannot store an earlier time over a later one.
func keepLastTracked(ctx context.Context, s *ent.Scoped, k automationstep.Sender, at *time.Time) error {
	if at == nil {
		return nil
	}
	return s.AutomationFigure().Update().
		Where(
			automationfigure.AutomationID(k.AutomationID), automationfigure.VersionID(k.VersionID), automationfigure.StepID(k.StepID),
			automationfigure.Or(automationfigure.LastTrackedSentAtIsNil(), automationfigure.LastTrackedSentAtLT(*at)),
		).
		SetLastTrackedSentAt(*at).
		Exec(ctx)
}

// counts is what a batch of messages adds to one step's figures.
type counts struct {
	sent, skipped, delivered, bounced, complained, captured, singleZone, untracked int
	skippedBy                                                                      map[skipreason.Reason]int
	// tracked is the batch's tracked sent messages and when the last of them was sent.
	tracked orders.Tracked
}

func (c *counts) add(m *ent.OutboundMessage) {
	switch m.Status {
	case outboundmessage.StatusSent:
		c.sent++
		if m.WindowZones == outboundmessage.WindowZonesOneZone {
			c.singleZone++
		}
		c.countTracked(m)
	case outboundmessage.StatusSkipped:
		c.skipped++
		if c.skippedBy == nil {
			c.skippedBy = map[skipreason.Reason]int{}
		}
		// The outcome check sets a reason on every skipped message.
		c.skippedBy[lo.FromPtr(m.SkippedReason)]++
	case outboundmessage.StatusFailed, outboundmessage.StatusPending:
	}
	if m.DeliveredAt != nil {
		c.delivered++
	}
	if m.BouncedAt != nil {
		c.bounced++
	}
	if m.ComplainedAt != nil {
		c.complained++
	}
	if m.Captured {
		c.captured++
	}
}

// countTracked counts a sent message as untracked (ADR 0120) or as tracked, with when it was sent.
func (c *counts) countTracked(m *ent.OutboundMessage) {
	if !outboundmessages.IsTracked(m) {
		c.untracked++
		return
	}
	c.tracked = c.tracked.Plus(orders.Tracked{Messages: 1, LastSentAt: m.SentAt})
}
