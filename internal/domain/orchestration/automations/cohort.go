package automations

import (
	"context"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/kernel/reportday"
)

// A period's send cohort (ADR 0191) is the messages an Automation sent in the period: its Revenue
// per recipient is the revenue credited to clicks of the cohort's messages, whenever its Movements
// are dated, over the tracked messages among them. Both sides read live messages only, the
// tracked ones (liveTrackedOf): a period and its previous one reach 180 days back at most, which
// the retention guidance tells an Instance to keep, so what retention folded into the Automation's
// figures stays out of a cohort.

// cohortChunk bounds how many message ids go into one IN (...) list, well below the driver's
// bind-parameter limit.
const cohortChunk = 10_000

// sentIn is the messages sent in the window w, [w.Since, w.Until).
func sentIn(w reportday.Window) []predicate.OutboundMessage {
	return []predicate.OutboundMessage{outboundmessage.SentAtGTE(w.Since), outboundmessage.SentAtLT(w.Until)}
}

// cohortPerRecipient is the Revenue per recipient of the messages the Automation id sent in the
// window w, from what credits counts of its credits by message.
func cohortPerRecipient(ctx context.Context, s *ent.Scoped, id int64, w reportday.Window, credits orders.CohortCredits) (orders.PerRecipient, error) {
	tracked, err := liveTracked(ctx, s, []int64{id}, sentIn(w)...)
	if err != nil {
		return orders.PerRecipient{}, err
	}
	var sent []int64
	for _, chunk := range lo.Chunk(credits.Messages(), cohortChunk) {
		ids, err := s.OutboundMessage().Query().
			Where(liveTrackedOf(id)...).
			Where(sentIn(w)...).
			Where(outboundmessage.IDIn(chunk...)).
			IDs(ctx)
		if err != nil {
			return orders.PerRecipient{}, err
		}
		sent = append(sent, ids...)
	}
	return credits.PerRecipient(sent, tracked.of(id)), nil
}
