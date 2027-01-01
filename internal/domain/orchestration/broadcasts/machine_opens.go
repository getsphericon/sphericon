package broadcasts

import (
	"context"

	"entgo.io/ent/dialect/sql"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// MachineOpens is a Broadcast's machine count (ADR 0189): the messages of its tracked cohort with
// at least one machine open, nil only where the Channel has no pixel. Every Event is kept (ADR
// 0215), so the count is known at any age.
type MachineOpens struct {
	MachineOpenedCount *int
}

func (m *Module) machineOpens(ctx context.Context, s *scoped.Scoped, b *ent.Broadcast) (MachineOpens, error) {
	var out MachineOpens
	switch b.Channel {
	case channels.SMS, channels.WhatsApp, channels.Telegram:
		return out, nil
	case channels.Email:
		// The email report has a pixel to count.
	}
	// A Broadcast that has not begun sending has no open yet.
	if b.SendingStartedAt == nil {
		out.MachineOpenedCount = new(0)
		return out, nil
	}
	n, err := s.Event().Query().
		Where(
			event.BroadcastID(b.ID),
			event.Action(systemevent.EmailOpened),
			event.Machine(true),
			ofMessage(outboundmessages.TrackedMessages()),
		).
		Modify(func(sel *sql.Selector) {
			// raw sql: ent has no distinct count over a JSON expression.
			sel.SelectExpr(sql.ExprFunc(func(b *sql.Builder) {
				b.WriteString("COUNT(DISTINCT ").Join(events.MessageIDExpr(sel.C(event.FieldProperties))).WriteByte(')')
			}))
		}).
		Int(ctx)
	if err != nil {
		return out, err
	}
	out.MachineOpenedCount = &n
	return out, nil
}

// ofMessage matches the Events whose Outbound message matches match.
func ofMessage(match predicate.OutboundMessage) predicate.Event {
	return func(sel *sql.Selector) {
		msg := sql.Table(outboundmessage.Table)
		q := sql.Select(msg.C(outboundmessage.FieldID)).From(msg).
			Where(sql.ColumnsEQ(msg.C(outboundmessage.FieldWorkspaceID), sel.C(event.FieldWorkspaceID))).
			Where(sql.EQ(msg.C(outboundmessage.FieldID), events.MessageIDExpr(sel.C(event.FieldProperties))))
		match(q)
		sel.Where(sql.Exists(q))
	}
}
