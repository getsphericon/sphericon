package automations

import (
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/internal/kernel/statistics"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// The message figures of a Split (ADR 0192) compare the send Steps of its paths when the Split is a
// content variant: each path holds exactly one send Step, and all of them send on one Channel.
// Otherwise one path's messages are not the other's to compare, and both figures are absent
// (PathsUnlike). They are read from the Step figures of the version (VersionStepFigures, ADR 0122,
// ADR 0191), over the tracked messages the Step sent in it: a message sent untracked, or whose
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

// messageArmsOf is, for a content variant Split, the arm of each path on the click rate and on the
// Revenue per recipient, in the paths' order; false for any other Split. They are read from the
// Step figures of the version v: the tracked messages and the clicks of the path's Step are the
// samples of its click rate, and the tracked messages, the amount, the credited Orders and the spread
// of the revenue of its Revenue per recipient. A Step that sent nothing in the version has no
// figures, and its path no samples.
func messageArmsOf(steps []VersionStepFigures, v int, split automationstep.Split) (map[Figure][]statistics.Arm, bool) {
	ids, ok := variantSteps(split)
	if !ok {
		return nil, false
	}
	clicks, revenue := make([]statistics.Arm, len(ids)), make([]statistics.Arm, len(ids))
	for i, id := range ids {
		step := lo.FindOrElse(steps, VersionStepFigures{}, func(f VersionStepFigures) bool { return f.Version == v && f.StepID == id })
		tracked := step.RevenuePerRecipient
		clicks[i] = statistics.Proportion(tracked.TrackedMessages, step.Clicked)
		revenue[i] = statistics.Moments(tracked.TrackedMessages, step.Spread.Orders, tracked.Amount.Decimal().InexactFloat64(), step.Spread.SumSquares)
	}
	return map[Figure][]statistics.Arm{ClickRate: clicks, RevenuePerRecipient: revenue}, true
}
