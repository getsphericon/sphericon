package automations

import (
	"context"
	"math"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/kernel/statistics"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// The message figures of a Split (ADR 0192) compare the send Steps of its paths when the Split is a
// content variant: each path holds exactly one send Step, and all of them send on one Channel.
// Otherwise one path's messages are not the other's to compare, and both figures are absent
// (PathsUnlike). They are read for the version, by the Step id, over the tracked messages the Step
// sent in it, as the Step figures are (ADR 0122, ADR 0191): a message sent untracked, or whose
// tracking was withdrawn since, counts in neither.

// variantSteps is the one send Step of each path of the Split, in the paths' order, and whether the
// Split is a content variant.
func variantSteps(split automationstep.Split) ([]automationstep.ID, bool) {
	ids := make([]automationstep.ID, 0, len(split.Paths))
	var channel channels.Channel
	for i, p := range split.Paths {
		var sends []*automationstep.Step
		for _, st := range automationstep.All(automationstep.Path{ID: p.ID, Steps: p.Steps}) {
			if _, ok := st.Kind().Channel(); ok {
				sends = append(sends, st)
			}
		}
		if len(sends) != 1 {
			return nil, false
		}
		c, _ := sends[0].Kind().Channel()
		if i > 0 && c != channel {
			return nil, false
		}
		channel = c
		ids = append(ids, sends[0].ID)
	}
	return ids, true
}

// messageChunk bounds how many messages one read of their revenue names.
const messageChunk = 5000

// messageArmsOf is, for a content variant Split, the arm of each path on the click rate and on the
// Revenue per recipient, in the paths' order; false for any other Split.
//
// The click rate counts the tracked messages clicked by a person: a message's clicked_at is the
// earliest human click, a machine's never stamping it (outboundmessages.ObservationOf). The Revenue
// per recipient's samples are each tracked message's own credited revenue, zero for one that earned
// nothing (orders.Revenues.ByMessage); a message counts as a credited Order when it earned
// something.
func (m *Module) messageArmsOf(ctx context.Context, s *ent.Scoped, v *ent.AutomationVersion, split automationstep.Split) (map[Figure][]statistics.Arm, bool, error) {
	steps, ok := variantSteps(split)
	if !ok {
		return nil, false, nil
	}
	messages, err := s.OutboundMessage().Query().
		Where(outboundmessage.AutomationVersionID(v.ID), outboundmessage.AutomationStepIDIn(steps...), outboundmessages.SentTracked()).
		Select(outboundmessage.FieldID, outboundmessage.FieldAutomationStepID, outboundmessage.FieldClickedAt).
		All(ctx)
	if err != nil {
		return nil, false, err
	}
	var amounts = map[int64]int64{}
	for _, ids := range lo.Chunk(lo.Map(messages, func(msg *ent.OutboundMessage, _ int) int64 { return msg.ID }), messageChunk) {
		earned, err := m.revenues.ByMessage(ctx, s, ids)
		if err != nil {
			return nil, false, err
		}
		for _, e := range earned {
			amounts[e.MessageID] = e.Amount
		}
	}
	clicks, revenue := make([]statistics.Arm, len(steps)), make([]statistics.Arm, len(steps))
	for i, step := range steps {
		own := lo.Filter(messages, func(msg *ent.OutboundMessage, _ int) bool { return lo.FromPtr(msg.AutomationStepID) == step })
		clicked := lo.CountBy(own, func(msg *ent.OutboundMessage) bool { return msg.ClickedAt != nil })
		clicks[i] = statistics.Proportion(len(own), clicked)
		earned := lo.Map(own, func(msg *ent.OutboundMessage, _ int) float64 { return float64(amounts[msg.ID]) })
		credited := lo.CountBy(earned, func(a float64) bool { return a > 0 })
		revenue[i] = statistics.Sample(len(earned), credited, mean(earned), variance(earned))
	}
	return map[Figure][]statistics.Arm{ClickRate: clicks, RevenuePerRecipient: revenue}, true, nil
}

// mean is the average of xs, 0 of none.
func mean(xs []float64) float64 {
	if len(xs) == 0 {
		return 0
	}
	return lo.Sum(xs) / float64(len(xs))
}

// variance is the sample variance of xs (n-1 in the denominator), 0 of fewer than two.
func variance(xs []float64) float64 {
	if len(xs) < 2 {
		return 0
	}
	mu := mean(xs)
	return lo.SumBy(xs, func(x float64) float64 { return math.Pow(x-mu, 2) }) / float64(len(xs)-1)
}
