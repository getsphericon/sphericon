package broadcasts

import (
	"context"
	"time"

	"entgo.io/ent/dialect/sql"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/broadcast"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/channels"
	"github.com/getsphericon/sphericon/internal/kernel/systemevent"
)

// MachineOpens counts messages, not hits. Its completeness follows Event retention even
// after message retention has frozen the other figures.
type MachineOpens struct {
	MachineOpenedCount  *int
	EventsRetentionDays int
}

func (m *Module) machineOpens(ctx context.Context, s *ent.Scoped, b *ent.Broadcast) (MachineOpens, error) {
	out := MachineOpens{EventsRetentionDays: events.RetentionDays(m.retention)}
	switch b.Channel {
	case channels.SMS, channels.Telegram:
		return out, nil
	case channels.Email:
		// The email report has a pixel to count.
	}
	if b.Status == broadcast.StatusDraft || b.Status == broadcast.StatusScheduled {
		out.MachineOpenedCount = new(0)
		return out, nil
	}
	if m.retention > 0 {
		start, err := m.SendingStart(ctx, s, b)
		if err != nil || start == nil || start.Before(m.out.Now().Add(-m.retention)) {
			return out, err
		}
	}
	n, err := s.Event().Query().Where(event.BroadcastID(b.ID), event.Action(systemevent.EmailOpened),
		event.Machine(true), event.BroadcastTrackingExcluded(false), func(sel *sql.Selector) {
			msg := sql.Table(outboundmessage.Table)
			excluded := sql.Select(msg.C(outboundmessage.FieldID)).From(msg)
			outboundmessages.UntrackedMessages()(excluded)
			excluded.Where(sql.ColumnsEQ(msg.C(outboundmessage.FieldWorkspaceID), sel.C(event.FieldWorkspaceID)))
			excluded.Where(sql.EQ(msg.C(outboundmessage.FieldID), events.MessageIDExpr(sel.C(event.FieldProperties))))
			sel.Where(sql.NotExists(excluded))
		}).Modify(func(sel *sql.Selector) {
		// raw sql: ent has no distinct count over a JSON expression.
		sel.SelectExpr(sql.ExprFunc(func(b *sql.Builder) {
			b.WriteString("COUNT(DISTINCT ").Join(events.MessageIDExpr(sel.C(event.FieldProperties))).WriteByte(')')
		}))
	}).Int(ctx)
	if err != nil {
		return out, err
	}
	out.MachineOpenedCount = &n
	return out, nil
}

// SendingStart reads the first transition to sending, or the earliest surviving message of
// a Broadcast predating that stamp. Message retention saves the fallback before deleting rows.
func (m *Module) SendingStart(ctx context.Context, s *ent.Scoped, b *ent.Broadcast) (*time.Time, error) {
	if b.SendingStartedAt != nil {
		return b.SendingStartedAt, nil
	}
	msg, err := s.OutboundMessage().Query().Where(outboundmessage.BroadcastID(b.ID)).
		Order(outboundmessage.ByCreatedAt()).Select(outboundmessage.FieldCreatedAt).First(ctx)
	if ent.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &msg.CreatedAt, nil
}
