package analyticsreport

import (
	"context"

	"entgo.io/ent/dialect/sql"

	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/infra/aggregates"
	"github.com/getsphericon/sphericon/internal/kernel/ratio"
	"github.com/getsphericon/sphericon/internal/kernel/reportday"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/deliverystate"
	"github.com/getsphericon/sphericon/internal/vocabulary/messagekind"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// WhatsAppReport is the WhatsApp report (ADR 0211): what WhatsApp can tell of the range and of the
// period just before it, and the range by step. A read is WhatsApp's own figure: it is no open, and
// no rate is counted over it, since a person may switch read receipts off.
type WhatsAppReport struct {
	Current, Previous WhatsAppPeriod
	Series            []WhatsAppPoint
}

// WhatsAppPeriod is the WhatsApp messages of one period of Report days. Delivered, Read and
// Undelivered are of the messages sent in it; a message read with no delivery report counts as
// delivered. UndeliveredRate is undelivered over sent, its reasons in UndeliveredCodes. Failed and
// Skipped are the messages that never went out, of the day their send was claimed. Unsubscribed and
// Received are the whatsapp.unsubscribed and whatsapp.received Events of the period.
type WhatsAppPeriod struct {
	ChannelPeriod

	Delivered, Read, Undelivered int
	UndeliveredRate              float32
	UndeliveredCodes             []UndeliveredCode
	Failed, Skipped              int
	Unsubscribed, Received       int
}

// WhatsAppPoint is one step (reportday.Series) of the WhatsApp messages sent on it: every one (Sent),
// the cohort's clicked and the undelivered, so each figure of the series sums to its card.
type WhatsAppPoint struct {
	From, To                   string
	Sent, Clicked, Undelivered int
}

// whatsAppRow is a row of WhatsApp's messages: the shared columns and the delivery and read stamps.
type whatsAppRow struct {
	ChannelRow

	Delivered   int `sql:"delivered"`
	Read        int `sql:"read"`
	Undelivered int `sql:"undelivered"`
}

// neverSent is the messages of a Channel that ended without going out.
type neverSent struct{ failed, skipped int }

func (n neverSent) plus(o neverSent) neverSent {
	return neverSent{failed: n.failed + o.failed, skipped: n.skipped + o.skipped}
}

// WhatsApp computes the WhatsApp report for the Workspace behind s over the window.
func (m *UseCase) WhatsApp(ctx context.Context, s *scoped.Scoped, p reportday.Period) (*WhatsAppReport, error) {
	return readOver(ctx, m, s, p, whatsAppIn)
}

func whatsAppIn(ctx context.Context, s *scoped.Scoped, days reportday.Window) (*WhatsAppReport, error) {
	codes, err := undeliveredCodes(ctx, s, channels.WhatsApp, days)
	if err != nil {
		return nil, err
	}
	counts, err := actionCounts(ctx, s, days, systemevent.WhatsappUnsubscribed, systemevent.WhatsappReceived)
	if err != nil {
		return nil, err
	}
	unsentByDay, err := neverSentByDay(ctx, s, channels.WhatsApp, days.WithPrevious())
	if err != nil {
		return nil, err
	}
	unsent := pairOf(days, unsentByDay, neverSent.plus)
	rows, err := whatsAppCounts(ctx, s, days.WithPrevious())
	if err != nil {
		return nil, err
	}
	current, previous, series := channelReport(days, rows,
		func(w reportday.Window, rows []whatsAppRow, at side) WhatsAppPeriod {
			period := whatsAppPeriod(w, rows, unsent.at(at), counts.at(at))
			period.UndeliveredCodes = codes.at(at)
			return period
		}, whatsAppPoint)
	return &WhatsAppReport{Current: current, Previous: previous, Series: series}, nil
}

// whatsAppCounts is WhatsApp's rows of w: the shared counts and the delivery and read stamps.
func whatsAppCounts(ctx context.Context, s *scoped.Scoped, w reportday.Window) ([]whatsAppRow, error) {
	return channelCounts[whatsAppRow](ctx, s, []channels.Channel{channels.WhatsApp}, w,
		ownCount{alias: "delivered", matching: outboundmessages.DeliveredMessages()},
		ownCount{alias: "read", matching: outboundmessage.ReadAtNotNil()},
		ownCount{alias: "undelivered", matching: outboundmessage.UndeliveredAtNotNil()},
	)
}

// whatsAppPeriod is the period w from its rows, with what never went out and the Events read beside
// them.
func whatsAppPeriod(w reportday.Window, rows []whatsAppRow, unsent neverSent, counts map[string]int) WhatsAppPeriod {
	shared := sendsOf(rows)
	var delivered, read, undelivered int
	for _, r := range rows {
		delivered += r.Delivered
		read += r.Read
		undelivered += r.Undelivered
	}
	return WhatsAppPeriod{
		ChannelPeriod: periodOfSends(w, shared),
		Delivered:     delivered, Read: read, Undelivered: undelivered, UndeliveredRate: ratio.Of(undelivered, shared.sent),
		Failed: unsent.failed, Skipped: unsent.skipped,
		Unsubscribed: counts[systemevent.WhatsappUnsubscribed], Received: counts[systemevent.WhatsappReceived],
	}
}

func whatsAppPoint(step reportday.Window, rows []whatsAppRow) WhatsAppPoint {
	shared := sendsOf(rows)
	p := WhatsAppPoint{From: step.First(), To: step.Last(), Sent: shared.sent, Clicked: shared.cohort.Clicked}
	for _, r := range rows {
		p.Undelivered += r.Undelivered
	}
	return p
}

// neverSentByDay counts the messages of ch that failed or were skipped by the Report day their send
// was claimed on: they have no send time. It reads the index of the messages by kind and claim.
func neverSentByDay(ctx context.Context, s *scoped.Scoped, ch channels.Channel, w reportday.Window) (map[string]neverSent, error) {
	var rows []struct {
		Day     string `sql:"day"`
		Failed  int    `sql:"failed"`
		Skipped int    `sql:"skipped"`
	}
	err := s.OutboundMessage().Query().
		Where(
			outboundmessage.ChannelEQ(ch),
			outboundmessage.KindIn(messagekind.Broadcast, messagekind.Automation, messagekind.Transactional),
			outboundmessage.DeliveryStateIn(deliverystate.Failed, deliverystate.Skipped),
			outboundmessage.ClaimedAtGTE(w.Since), outboundmessage.ClaimedAtLT(w.Until),
		).
		Modify(func(sel *sql.Selector) {
			sel.Select()
			sel.AppendSelectExprAs(aggregates.CountMatching(sel, outboundmessage.DeliveryStateEQ(deliverystate.Failed)), "failed").
				AppendSelectExprAs(aggregates.CountMatching(sel, outboundmessage.DeliveryStateEQ(deliverystate.Skipped)), "skipped").
				AppendSelectExprAs(reportday.Label(sel.C(outboundmessage.FieldClaimedAt), w.Loc), "day").
				GroupBy("day")
		}).
		Scan(ctx, &rows)
	if err != nil {
		return nil, err
	}
	byDay := make(map[string]neverSent, len(rows))
	for _, r := range rows {
		byDay[r.Day] = neverSent{failed: r.Failed, skipped: r.Skipped}
	}
	return byDay, nil
}
