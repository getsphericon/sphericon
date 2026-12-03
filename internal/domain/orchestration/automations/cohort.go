package automations

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/kernel/reportday"
)

// A period's send cohort (ADR 0191) is the live tracked messages an Automation sent in the period
// (outboundmessages.SentTracked): its Revenue per recipient is the revenue credited to clicks of
// those messages, whenever its Movements are dated, over the same messages, both sides selected by
// the one list of predicates. A period and its previous one reach 180 days back at most, which the
// retention guidance tells an Instance to keep; a message retention deleted sooner leaves the cohort
// on both sides, its credit with it.

// cohortPerRecipient is the Revenue per recipient of the messages the Automation id sent in the
// window w.
func (m *Module) cohortPerRecipient(ctx context.Context, s *ent.Scoped, id int64, w reportday.Window) (orders.PerRecipient, error) {
	window := []predicate.OutboundMessage{outboundmessage.SentAtGTE(w.Since), outboundmessage.SentAtLT(w.Until)}
	cohort := outboundmessages.CreditedToSentTracked(append([]predicate.OutboundMessage{outboundmessage.AutomationID(id)}, window...)...)
	credits, err := m.revenues.CohortCreditedToAutomation(ctx, s, id, cohort)
	if err != nil {
		return orders.PerRecipient{}, err
	}
	tracked, err := liveTracked(ctx, s, []int64{id}, window...)
	if err != nil {
		return orders.PerRecipient{}, err
	}
	return credits.PerRecipient(tracked.Where(sentBy(id)), id), nil
}
