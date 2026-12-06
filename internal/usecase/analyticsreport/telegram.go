package analyticsreport

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/kernel/channels"
	"github.com/getsphericon/sphericon/internal/kernel/reportday"
	"github.com/getsphericon/sphericon/internal/kernel/systemevent"
)

// TelegramReport is the Telegram report (ADR 0211): what Telegram can tell of the range and of the
// period just before it, and the range by Report day. Telegram reports no delivery and no open, so
// the report has no delivered, failed or opened figure.
type TelegramReport struct {
	Current, Previous TelegramPeriod
	Series            []TelegramPoint
}

// TelegramPeriod is the Telegram messages of one period of Report days. Sent is every message sent
// through a surface, split by it in Surfaces. Unsubscribed and Received are the
// telegram.unsubscribed and telegram.received Events of the period.
type TelegramPeriod struct {
	// From and To are its first and last Report day, YYYY-MM-DD.
	From, To               string
	Sent                   int
	Surfaces               Surfaces
	Cohort                 ClickCohort
	Unsubscribed, Received int
}

// TelegramPoint is one Report day of the Telegram messages sent on it: every one (Sent) and the
// cohort's clicked, so each figure of the series sums to its card.
type TelegramPoint struct {
	Date          string
	Sent, Clicked int
}

// Telegram computes the Telegram report for the Workspace behind s over the window. Its rows are
// the shared ones alone: Telegram has no figure of its own over its messages.
func (m *UseCase) Telegram(ctx context.Context, s *ent.Scoped, w Window) (*TelegramReport, error) {
	days, err := m.days(ctx, s, w)
	if err != nil {
		return nil, err
	}
	byDay, err := channelCounts[ChannelRow](ctx, s, channels.Telegram, days, true)
	if err != nil {
		return nil, err
	}
	current, err := telegramPeriod(ctx, s, days, byDay)
	if err != nil {
		return nil, err
	}
	prev := days.Previous()
	before, err := channelCounts[ChannelRow](ctx, s, channels.Telegram, prev, false)
	if err != nil {
		return nil, err
	}
	previous, err := telegramPeriod(ctx, s, prev, before)
	if err != nil {
		return nil, err
	}
	return &TelegramReport{Current: current, Previous: previous, Series: dailySeries(days, byDay, telegramPoint)}, nil
}

// telegramPeriod is the period w from its rows, with the Events read beside them.
func telegramPeriod(ctx context.Context, s *ent.Scoped, w reportday.Window, rows []ChannelRow) (TelegramPeriod, error) {
	counts, err := actionCounts(ctx, s, w, systemevent.TelegramUnsubscribed, systemevent.TelegramReceived)
	if err != nil {
		return TelegramPeriod{}, err
	}
	shared := sendsOf(rows)
	return TelegramPeriod{
		From: w.First(), To: w.Last(),
		Sent: shared.sent, Surfaces: shared.surfaces, Cohort: shared.cohort,
		Unsubscribed: counts[systemevent.TelegramUnsubscribed], Received: counts[systemevent.TelegramReceived],
	}, nil
}

func telegramPoint(day string, rows []ChannelRow) TelegramPoint {
	shared := sendsOf(rows)
	return TelegramPoint{Date: day, Sent: shared.sent, Clicked: shared.cohort.Clicked}
}
