package broadcasts

import (
	"context"
	"time"

	"entgo.io/ent/dialect/sql"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/broadcast"
	"github.com/getsphericon/sphericon/ent/broadcastfigure"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/predicate"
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
	opens := s.Event().Query().Where(event.BroadcastID(b.ID), event.Action(systemevent.EmailOpened), event.Machine(true))
	legacy := event.And(event.PrunedMessageTrackingIsNil(), withoutMessage(nil))
	orphan, err := opens.Clone().Where(legacy).Exist(ctx)
	if err != nil {
		return out, err
	}
	if orphan {
		frozen, err := s.BroadcastFigure().Query().Where(broadcastfigure.BroadcastID(b.ID)).Only(ctx)
		if ent.IsNotFound(err) {
			return out, nil
		}
		if err != nil {
			return out, err
		}
		switch frozen.Untracked {
		case frozen.Sent:
			opens.Where(event.Not(legacy))
		case 0:
			// Every retained open came from a tracked message.
		default:
			// Frozen totals cannot identify which message generated the orphan open.
			return out, nil
		}
	}
	n, err := opens.Where(
		event.Or(event.PrunedMessageTrackingEQ(event.PrunedMessageTrackingTracked), event.PrunedMessageTrackingIsNil()),
		withoutMessage(outboundmessages.UntrackedMessages()),
	).Modify(func(sel *sql.Selector) {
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

// withoutMessage matches Events whose message is gone, or whose surviving message
// does not satisfy the given predicate.
func withoutMessage(match predicate.OutboundMessage) predicate.Event {
	return func(sel *sql.Selector) {
		msg := sql.Table(outboundmessage.Table)
		q := sql.Select(msg.C(outboundmessage.FieldID)).From(msg).
			Where(sql.ColumnsEQ(msg.C(outboundmessage.FieldWorkspaceID), sel.C(event.FieldWorkspaceID))).
			Where(sql.EQ(msg.C(outboundmessage.FieldID), events.MessageIDExpr(sel.C(event.FieldProperties))))
		if match != nil {
			match(q)
		}
		sel.Where(sql.NotExists(q))
	}
}

// SendingStart reads the first transition to sending, or the earliest surviving message of
// a Broadcast predating that stamp. Message retention saves the fallback before deleting rows.
func (m *Module) SendingStart(ctx context.Context, s *ent.Scoped, b *ent.Broadcast) (*time.Time, error) {
	if b.SendingStartedAt != nil {
		return b.SendingStartedAt, nil
	}
	var starts []struct {
		Start *time.Time `sql:"start"`
	}
	err := s.Broadcast().QueryWithArchived().Where(broadcast.ID(b.ID)).Modify(func(sel *sql.Selector) {
		msg := sql.Table(outboundmessage.Table)
		earliest := sql.Select(sql.Min(msg.C(outboundmessage.FieldCreatedAt))).From(msg).
			Where(sql.ColumnsEQ(msg.C(outboundmessage.FieldWorkspaceID), sel.C(broadcast.FieldWorkspaceID))).
			Where(sql.ColumnsEQ(msg.C(outboundmessage.FieldBroadcastID), sel.C(broadcast.FieldID)))
		// raw sql: ent has no COALESCE over a column and a correlated subquery. One
		// statement sees either the earliest surviving message or the stamp saved before pruning.
		sel.Select().AppendSelectExprAs(sql.ExprFunc(func(b *sql.Builder) {
			b.WriteString("COALESCE(").Ident(sel.C(broadcast.FieldSendingStartedAt)).Comma().
				Wrap(func(b *sql.Builder) { b.Join(earliest) }).WriteByte(')')
		}), "start")
	}).Scan(ctx, &starts)
	if err != nil || len(starts) == 0 {
		return nil, err
	}
	return starts[0].Start, nil
}
