package automations

import (
	"context"

	"entgo.io/ent/dialect/sql"
	"entgo.io/ent/dialect/sql/sqljson"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/handedover"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/infra/aggregates"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// ChannelFigures are delivery and engagement counts. Each report surface exposes only the
// figures that the Channel supports.
type ChannelFigures struct {
	Channel                                               channels.Channel
	Delivered, Bounced, Complained, Captured, Undelivered int
	// Read counts the messages the person read (WhatsApp, ADR 0079); it is no open.
	Read                                      int
	Opens, MachineOpens, Clicks, Unsubscribed int
}

func (f *ChannelFigures) add(counts ChannelFigures) {
	f.Delivered += counts.Delivered
	f.Bounced += counts.Bounced
	f.Complained += counts.Complained
	f.Captured += counts.Captured
	f.Undelivered += counts.Undelivered
	f.Read += counts.Read
	f.Opens += counts.Opens
	f.MachineOpens += counts.MachineOpens
	f.Clicks += counts.Clicks
	f.Unsubscribed += counts.Unsubscribed
}

// messageOrigin identifies a set of sends from one Step and version on a Channel. Older facts can
// omit the Step or version and still contribute to totals for their Channel.
type messageOrigin struct {
	channel     channels.Channel
	versionStep automationstep.VersionStep
}

func channelFiguresOf(ctx context.Context, s *scoped.Scoped, id int64) ([]ChannelFigures, map[messageOrigin]ChannelFigures, error) {
	sent, err := deliveryByOrigin(ctx, s, id)
	if err != nil {
		return nil, nil, err
	}
	engaged, err := engagementByOrigin(ctx, s, id)
	if err != nil {
		return nil, nil, err
	}
	totals := map[channels.Channel]ChannelFigures{}
	for origin, figures := range sent {
		addFigures(totals, origin.channel, figures)
	}
	for origin, figures := range engaged {
		addFigures(sent, origin, figures)
		// Engagement alone lists no Channel: only one with a send has totals.
		if _, ok := totals[origin.channel]; ok {
			addFigures(totals, origin.channel, figures)
		}
	}
	out := make([]ChannelFigures, 0, len(totals))
	for _, channel := range channels.All() {
		if figures, ok := totals[channel]; ok {
			out = append(out, figures)
		}
	}
	return out, sent, nil
}

// deliveryByOrigin uses the retained result and opt-out stamps on sent messages, including those
// anonymised by an Erasure. Captures do not count as deliveries, even if a result was stamped.
func deliveryByOrigin(ctx context.Context, s *scoped.Scoped, id int64) (map[messageOrigin]ChannelFigures, error) {
	var rows []struct {
		Channel      channels.Channel   `json:"channel"`
		VersionID    *int64             `json:"automation_version_id"`
		StepID       *automationstep.ID `json:"automation_step_id"`
		Captured     bool               `json:"captured"`
		Sent         int                `json:"sent"`
		Delivered    int                `json:"delivered"`
		Bounced      int                `json:"bounced"`
		Complained   int                `json:"complained"`
		Undelivered  int                `json:"undelivered"`
		Read         int                `json:"read"`
		Unsubscribed int                `json:"unsubscribed"`
	}
	err := s.OutboundMessage().Query().
		Where(outboundmessage.AutomationID(id), outboundmessage.DeliveryStateIn(handedover.States()...)).
		GroupBy(outboundmessage.FieldChannel, outboundmessage.FieldAutomationVersionID, outboundmessage.FieldAutomationStepID, outboundmessage.FieldCaptured).
		Aggregate(
			ent.As(ent.Count(), "sent"),
			aggregates.CountSet(outboundmessage.FieldDeliveredAt, "delivered"),
			aggregates.CountSet(outboundmessage.FieldBouncedAt, "bounced"),
			aggregates.CountSet(outboundmessage.FieldComplainedAt, "complained"),
			aggregates.CountSet(outboundmessage.FieldUndeliveredAt, "undelivered"),
			aggregates.CountSet(outboundmessage.FieldReadAt, "read"),
			aggregates.CountSet(outboundmessage.FieldUnsubscribedAt, "unsubscribed"),
		).Scan(ctx, &rows)
	if err != nil {
		return nil, err
	}
	out := make(map[messageOrigin]ChannelFigures, len(rows))
	for _, row := range rows {
		origin := messageOriginOf(row.Channel, row.VersionID, row.StepID)
		figures := ChannelFigures{
			Channel: row.Channel, Delivered: row.Delivered, Bounced: row.Bounced, Complained: row.Complained,
			Undelivered: row.Undelivered, Read: row.Read, Unsubscribed: row.Unsubscribed,
		}
		if row.Captured {
			figures.Captured = row.Sent
			figures.Delivered = 0
		}
		addFigures(out, origin, figures)
	}
	if err := addReadAsDelivered(ctx, s, id, out); err != nil {
		return nil, err
	}
	return out, nil
}

// addReadAsDelivered adds to the delivered figures of out the messages of the Automation id read with
// no delivery report before the read.
func addReadAsDelivered(ctx context.Context, s *scoped.Scoped, id int64, out map[messageOrigin]ChannelFigures) error {
	var rows []struct {
		Channel   channels.Channel   `json:"channel"`
		VersionID *int64             `json:"automation_version_id"`
		StepID    *automationstep.ID `json:"automation_step_id"`
		Count     int                `json:"count"`
	}
	err := s.OutboundMessage().Query().
		Where(outboundmessage.AutomationID(id), outboundmessages.ReadWithoutDeliveryReport()).
		GroupBy(outboundmessage.FieldChannel, outboundmessage.FieldAutomationVersionID, outboundmessage.FieldAutomationStepID).
		Aggregate(ent.As(ent.Count(), "count")).
		Scan(ctx, &rows)
	if err != nil {
		return err
	}
	for _, row := range rows {
		addFigures(out, messageOriginOf(row.Channel, row.VersionID, row.StepID), ChannelFigures{Channel: row.Channel, Delivered: row.Count})
	}
	return nil
}

// engagementByOrigin counts repeated human clicks and separates human and machine opens using
// Events. The stamped unique clicked-message figure is computed separately for Split comparisons.
func engagementByOrigin(ctx context.Context, s *scoped.Scoped, id int64) (map[messageOrigin]ChannelFigures, error) {
	var rows []struct {
		Action    string             `json:"action"`
		Channel   *string            `json:"occurrence_channel"`
		Machine   bool               `json:"machine"`
		VersionID *int64             `json:"sending_version"`
		StepID    *automationstep.ID `json:"sending_step"`
		Count     int                `json:"count"`
	}
	err := s.Event().Query().
		Where(event.AutomationID(id), event.Or(
			event.ActionEQ(systemevent.EmailOpened),
			event.And(event.Action(systemevent.MessageClicked), events.HumanOnly()),
		)).
		Modify(func(sel *sql.Selector) {
			msg := sql.Table(outboundmessage.Table)
			sel.LeftJoin(msg).OnP(sql.And(
				sql.Or(sql.IsNull(sel.C(event.FieldAutomationVersionID)), sql.IsNull(sel.C(event.FieldAutomationStepID))),
				sql.ColumnsEQ(sel.C(event.FieldWorkspaceID), msg.C(outboundmessage.FieldWorkspaceID)),
				sql.ColumnsEQ(sel.C(event.FieldAutomationID), msg.C(outboundmessage.FieldAutomationID)),
				sql.EQ(msg.C(outboundmessage.FieldID), events.MessageIDExpr(sel.C(event.FieldProperties))),
			))
			sel.Select(sel.C(event.FieldAction), sel.C(event.FieldMachine)).
				AppendSelectExprAs(coalesceColumns(sel.C(event.FieldAutomationVersionID), msg.C(outboundmessage.FieldAutomationVersionID)), "sending_version").
				AppendSelectExprAs(coalesceColumns(sel.C(event.FieldAutomationStepID), msg.C(outboundmessage.FieldAutomationStepID)), "sending_step").
				AppendSelectExprAs(sqljson.ValuePath(sel.C(event.FieldProperties), sqljson.Path("channel"), sqljson.Unquote(true)), "occurrence_channel").
				AppendSelectAs(sql.Count("*"), "count").
				GroupBy(sel.C(event.FieldAction), sel.C(event.FieldMachine), "sending_version", "sending_step", "occurrence_channel")
		}).Scan(ctx, &rows)
	if err != nil {
		return nil, err
	}
	out := make(map[messageOrigin]ChannelFigures, len(rows))
	for _, row := range rows {
		channel := systemevent.ChannelOf(row.Action, lo.FromPtr(row.Channel))
		if channel == "" {
			continue
		}
		figures := ChannelFigures{Channel: channel}
		switch {
		case row.Action != systemevent.EmailOpened:
			figures.Clicks = row.Count
		case row.Machine:
			figures.MachineOpens = row.Count
		default:
			figures.Opens = row.Count
		}
		origin := messageOriginOf(figures.Channel, row.VersionID, row.StepID)
		addFigures(out, origin, figures)
	}
	return out, nil
}

func messageOriginOf(channel channels.Channel, versionID *int64, stepID *automationstep.ID) messageOrigin {
	return messageOrigin{channel: channel, versionStep: automationstep.VersionStep{VersionID: lo.FromPtr(versionID), StepID: lo.FromPtr(stepID)}}
}

// addFigures adds counts to the figures held under key, which are of the Channel of counts.
func addFigures[K comparable](held map[K]ChannelFigures, key K, counts ChannelFigures) {
	figures := held[key]
	figures.Channel = counts.Channel
	figures.add(counts)
	held[key] = figures
}

func coalesceColumns(first, fallback string) sql.Querier {
	// raw sql: ent has no COALESCE expression for grouping by an Event column with a message fallback.
	return sql.ExprFunc(func(b *sql.Builder) {
		b.WriteString("COALESCE(").Ident(first).Comma().Ident(fallback).WriteByte(')')
	})
}
