package automations

import (
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
)

// A send Step's Revenue per recipient (ADR 0191) is keyed as its Step figures are (ADR 0122): the
// revenue the Orders module counts of the credits that name the Step's version and id, over the
// tracked messages the Step sent in that version, live and pruned. A Step's figure by its id is that
// of every version that had it together.

// stepRevenue is the two sides of the Revenue per recipient of each send Step of one Automation.
type stepRevenue struct {
	automationID int64
	tracked      trackedSends
	amounts      orders.StepAmounts
}

// of is the Revenue per recipient of the given versions' Steps together.
func (r stepRevenue) of(keys ...versionStep) orders.PerRecipient {
	var t orders.Tracked
	steps := make([]orders.VersionStep, 0, len(keys))
	for _, k := range keys {
		t = plusTracked(t, r.tracked[automationStep{versionStep: k, automationID: r.automationID}])
		steps = append(steps, orders.VersionStep{VersionID: k.versionID, StepID: k.stepID})
	}
	return r.amounts.PerRecipient(t, steps...)
}
