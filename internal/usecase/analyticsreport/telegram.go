package analyticsreport

import (
	"context"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/kernel/reportday"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// TelegramReport is the Telegram report (ADR 0211): what Telegram can tell of the range and of the
// period just before it, and the range by step. Telegram reports no delivery and no open, so
// the report has no delivered, failed or opened figure.
type TelegramReport struct {
	Current, Previous TelegramPeriod
	Series            []TelegramPoint
}

// TelegramPeriod is the Telegram messages of one period of Report days. Unsubscribed and Received
// are the telegram.unsubscribed and telegram.received Events of the period.
type TelegramPeriod struct {
	ChannelPeriod

	Unsubscribed, Received int
}

// TelegramPoint is one step (reportday.Series) of the Telegram messages sent on it: every one (Sent) and the
// cohort's clicked, so each figure of the series sums to its card.
type TelegramPoint struct {
	From, To      string
	Sent, Clicked int
}

// Telegram computes the Telegram report for the Workspace behind s over the window. Its rows are
// the shared ones alone: Telegram has no figure of its own over its messages.
func (m *UseCase) Telegram(ctx context.Context, s *scoped.Scoped, p reportday.Period) (*TelegramReport, error) {
	return readOver(ctx, m, s, p, telegramIn)
}

func telegramIn(ctx context.Context, s *scoped.Scoped, days reportday.Window) (*TelegramReport, error) {
	counts, err := actionCounts(ctx, s, days, systemevent.TelegramUnsubscribed, systemevent.TelegramReceived)
	if err != nil {
		return nil, err
	}
	rows, err := channelCounts[ChannelRow](ctx, s, []channels.Channel{channels.Telegram}, days.WithPrevious())
	if err != nil {
		return nil, err
	}
	current, previous, series := channelReport(days, rows,
		func(w reportday.Window, rows []ChannelRow, at side) TelegramPeriod {
			return telegramPeriod(w, rows, counts.at(at))
		}, telegramPoint)
	return &TelegramReport{Current: current, Previous: previous, Series: series}, nil
}

// telegramPeriod is the period w from its rows, with the Events of it read beside them.
func telegramPeriod(w reportday.Window, rows []ChannelRow, counts map[string]int) TelegramPeriod {
	return TelegramPeriod{
		ChannelPeriod: periodOfSends(w, sendsOf(rows)),
		Unsubscribed:  counts[systemevent.TelegramUnsubscribed], Received: counts[systemevent.TelegramReceived],
	}
}

func telegramPoint(step reportday.Window, rows []ChannelRow) TelegramPoint {
	shared := sendsOf(rows)
	return TelegramPoint{From: step.First(), To: step.Last(), Sent: shared.sent, Clicked: shared.cohort.Clicked}
}
