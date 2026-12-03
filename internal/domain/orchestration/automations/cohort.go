package automations

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/kernel/reportday"
)

// A period's send cohort (ADR 0191) is the messages an Automation sent in the period: its Revenue
// per recipient is the revenue credited to clicks of the cohort's messages, whenever its Movements
// are dated, over the tracked messages among them. The Orders module selects the credits by the send
// time each copied from its message; the tracked messages are the live ones sent in the period
// (outboundmessages.SentTracked): a period and its previous one reach 180 days back at most, which
// the retention guidance tells an Instance to keep, so what retention folded into the Automation's
// figures stays out of a cohort's tracked messages, while a credit it set before the prune keeps its
// period.

// cohortPerRecipient is the Revenue per recipient of the messages the Automation id sent in the
// window w.
func (m *Module) cohortPerRecipient(ctx context.Context, s *ent.Scoped, id int64, w reportday.Window) (orders.PerRecipient, error) {
	credits, err := m.revenues.CohortCreditedToAutomation(ctx, s, id, w)
	if err != nil {
		return orders.PerRecipient{}, err
	}
	tracked, err := liveTracked(ctx, s, []int64{id}, outboundmessage.SentAtGTE(w.Since), outboundmessage.SentAtLT(w.Until))
	if err != nil {
		return orders.PerRecipient{}, err
	}
	return credits.PerRecipient(tracked.of(id), id), nil
}
