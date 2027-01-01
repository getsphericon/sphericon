package analyticsreport

import (
	"context"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/kernel/money"
	"github.com/getsphericon/sphericon/internal/kernel/reportday"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// ResultsInput is what the Results are read for: their period, the interval of their series, nil
// for no series, and the Workspace Result they answer for, nil for the first of the list.
type ResultsInput struct {
	Period   reportday.Period
	Interval *reportday.Interval
	ResultID *int64
}

// Results is the Overview an agent reads (ADR 0370): what the Workspace did over a period of any
// dates and over the one before it, with every figure its Channels have. The frontend's Overview has
// the figures every Channel shares; a figure both have is the same.
type Results struct {
	// AsOf is the moment the figures are of.
	AsOf              time.Time
	Current, Previous Period
	Contacts          Contacts
	Revenue           RevenueResults
	// Channels is a row per Channel the Workspace has a live Integration of or sent through in
	// either period, in the order channels.All lists them.
	Channels []*ChannelResults
	// Result is the Workspace Result asked for (ADR 0404), nil while the list is empty.
	Result *ResultSummary
}

// Compared is figures of the period, of the one before it, and of each run of the interval asked
// for, nil without one. All three are the same sum over different Report days.
type Compared[F any] struct {
	Current, Previous F
	Series            []F
}

// RevenueResults is the Workspace's revenue in its Reporting currency, nil until it is set.
type RevenueResults struct {
	Compared[RevenueFigures]

	Currency *string
}

// RevenueFigures is the revenue of some Report days, as orders.RevenuePeriod counts it.
type RevenueFigures struct {
	From, To               string
	Total, Credited        money.Amount
	Orders, CreditedOrders int
}

// ChannelResults is one Channel's row. Of Email, SMS, Telegram and WhatsApp only the one of its Channel is
// filled, with the figures that Channel has (ADR 0211).
type ChannelResults struct {
	Channel channels.Channel
	// Reachable is the Contacts a marketing Broadcast on the Channel would reach now, the Current of
	// Subscribed people.
	Reachable int
	// RevenuePerRecipient is of the messages sent in the period (ADR 0191), and
	// PreviousRevenuePerRecipient of those sent in the one before it.
	RevenuePerRecipient, PreviousRevenuePerRecipient orders.PerRecipient
	Email                                            Compared[EmailFigures]
	SMS                                              Compared[SMSFigures]
	Telegram                                         Compared[TelegramFigures]
	WhatsApp                                         Compared[WhatsAppFigures]
}

// Flow is who came to a Channel and who left it, by the day of the Event (subscriptionActions).
type Flow struct{ Subscribed, Unsubscribed int }

// EmailFigures is email over some Report days.
type EmailFigures struct {
	EmailPeriod

	Flow Flow
}

// SMSFigures is SMS over some Report days.
type SMSFigures struct {
	SMSPeriod

	Flow Flow
}

// TelegramFigures is Telegram over some Report days.
type TelegramFigures struct {
	TelegramPeriod

	Flow Flow
}

// WhatsAppFigures is WhatsApp over some Report days.
type WhatsAppFigures struct {
	WhatsAppPeriod

	Flow Flow
}

// Results computes the Results for the Workspace behind s, every figure from one snapshot.
func (m *UseCase) Results(ctx context.Context, s *scoped.Scoped, in ResultsInput) (*Results, error) {
	var out *Results
	err := m.bus.WithinSnapshotTx(ctx, s, func(ts *scoped.Scoped) error {
		var err error
		out, err = m.results(ctx, ts, in)
		return err
	})
	return out, err
}

func (m *UseCase) results(ctx context.Context, s *scoped.Scoped, in ResultsInput) (*Results, error) {
	ws, err := s.Workspace(ctx)
	if err != nil {
		return nil, err
	}
	now := m.now()
	days, err := in.Period.WindowIn(now, ws.Timezone)
	if err != nil {
		return nil, err
	}
	span := compared{days: days}
	if in.Interval != nil {
		if span.runs, err = days.By(*in.Interval); err != nil {
			return nil, err
		}
	}
	out := &Results{AsOf: now}
	if out.Contacts.Total, err = s.Contact().Query().Count(ctx); err != nil {
		return nil, err
	}
	if out.Current, err = periodOf(ctx, s, days); err != nil {
		return nil, err
	}
	if out.Previous, err = periodOf(ctx, s, days.Previous()); err != nil {
		return nil, err
	}
	if out.Revenue, err = m.revenueResults(ctx, s, span); err != nil {
		return nil, err
	}
	if out.Channels, err = m.channelResults(ctx, s, span); err != nil {
		return nil, err
	}
	out.Result, err = m.askedResult(ctx, s, in.ResultID, span)
	return out, err
}

// compared is the Report days figures are summed over: the period, and the runs of its series.
type compared struct {
	days reportday.Window
	runs []reportday.Window
}

// comparedOf sums figures over the period, over the one before it and over each run.
func comparedOf[F any](span compared, figures func(reportday.Window) F) Compared[F] {
	out := Compared[F]{Current: figures(span.days), Previous: figures(span.days.Previous())}
	if span.runs != nil {
		out.Series = lo.Map(span.runs, func(w reportday.Window, _ int) F { return figures(w) })
	}
	return out
}

func (m *UseCase) revenueResults(ctx context.Context, s *scoped.Scoped, span compared) (RevenueResults, error) {
	report, err := m.revenues.WorkspaceRevenueOver(ctx, s, span.days, span.runs)
	if err != nil {
		return RevenueResults{}, err
	}
	out := RevenueResults{Currency: report.Currency}
	out.Current, out.Previous = revenueFigures(report.Current), revenueFigures(report.Previous)
	if span.runs != nil {
		out.Series = lo.Map(report.Series, func(p orders.RevenuePoint, _ int) RevenueFigures {
			return RevenueFigures{
				From: p.From, To: p.To, Total: p.Amount, Credited: p.Credited, Orders: p.Orders, CreditedOrders: p.CreditedOrders,
			}
		})
	}
	return out, nil
}

func revenueFigures(p orders.RevenuePeriod) RevenueFigures {
	return RevenueFigures{
		From: p.From, To: p.To, Total: p.Total, Credited: p.Credited, Orders: p.Orders, CreditedOrders: p.CreditedOrders,
	}
}

// channelResults is the row of each Channel that has one. What the rows are summed from is read once
// by Report day, over both periods.
func (m *UseCase) channelResults(ctx context.Context, s *scoped.Scoped, span compared) ([]*ChannelResults, error) {
	live, err := liveChannels(ctx, s)
	if err != nil {
		return nil, err
	}
	rows := make([]*ChannelResults, 0, len(channels.All()))
	for _, ch := range channels.All() {
		row := &ChannelResults{Channel: ch}
		sent, err := figuresOn(ctx, s, span, row)
		if err != nil {
			return nil, err
		}
		if sent == 0 && !lo.Contains(live, ch) {
			continue
		}
		dest, err := subscribersDestination(ctx, s, ch)
		if err != nil {
			return nil, err
		}
		if row.Reachable, err = subscribedNow(ctx, s, dest); err != nil {
			return nil, err
		}
		if row.RevenuePerRecipient, err = m.cohortPerRecipient(ctx, s, ch, span.days); err != nil {
			return nil, err
		}
		if row.PreviousRevenuePerRecipient, err = m.cohortPerRecipient(ctx, s, ch, span.days.Previous()); err != nil {
			return nil, err
		}
		rows = append(rows, row)
	}
	return rows, nil
}

// figuresOn sets the figures of row's Channel, and returns how many messages it sent in both periods.
func figuresOn(ctx context.Context, s *scoped.Scoped, span compared, row *ChannelResults) (sent int, err error) {
	both := span.days.WithPrevious()
	subscriptions, err := subscriptionsByDay(ctx, s, both, row.Channel)
	if err != nil {
		return 0, err
	}
	flow := func(w reportday.Window) Flow {
		p := reportday.Sum(w, subscriptions, SubscribedPoint.plus)
		return Flow{Subscribed: p.Subscribed, Unsubscribed: p.Unsubscribed}
	}
	switch row.Channel {
	case channels.Email:
		email, err := emailOver(ctx, s, both)
		if err != nil {
			return 0, err
		}
		row.Email = comparedOf(span, func(w reportday.Window) EmailFigures { return EmailFigures{EmailPeriod: email(w), Flow: flow(w)} })
		return row.Email.Current.Sent + row.Email.Previous.Sent, nil
	case channels.SMS:
		sms, err := smsOver(ctx, s, both)
		if err != nil {
			return 0, err
		}
		row.SMS = comparedOf(span, func(w reportday.Window) SMSFigures { return SMSFigures{SMSPeriod: sms(w), Flow: flow(w)} })
		return row.SMS.Current.Sent + row.SMS.Previous.Sent, nil
	case channels.Telegram:
		telegram, err := telegramOver(ctx, s, both)
		if err != nil {
			return 0, err
		}
		row.Telegram = comparedOf(span, func(w reportday.Window) TelegramFigures {
			return TelegramFigures{TelegramPeriod: telegram(w), Flow: flow(w)}
		})
		return row.Telegram.Current.Sent + row.Telegram.Previous.Sent, nil
	case channels.WhatsApp:
		whatsApp, err := whatsAppOver(ctx, s, both)
		if err != nil {
			return 0, err
		}
		row.WhatsApp = comparedOf(span, func(w reportday.Window) WhatsAppFigures {
			return WhatsAppFigures{WhatsAppPeriod: whatsApp(w), Flow: flow(w)}
		})
		return row.WhatsApp.Current.Sent + row.WhatsApp.Previous.Sent, nil
	}
	return 0, nil
}

// emailOver reads the emails of w by Report day, and returns the figures of any days of it.
func emailOver(ctx context.Context, s *scoped.Scoped, w reportday.Window) (func(reportday.Window) EmailPeriod, error) {
	rows, err := emailCounts(ctx, s, w)
	if err != nil {
		return nil, err
	}
	hygiene, err := listHygieneByDay(ctx, s, w)
	if err != nil {
		return nil, err
	}
	machine, err := machineOpenedByDay(ctx, s, w)
	if err != nil {
		return nil, err
	}
	on := rowsOn(rows)
	return func(w reportday.Window) EmailPeriod {
		return emailPeriod(w, on(w), reportday.Sum(w, hygiene, listHygiene.plus), reportday.Sum(w, machine, sum))
	}, nil
}

// smsOver is emailOver for the texts, without the codes of the undelivered ones.
func smsOver(ctx context.Context, s *scoped.Scoped, w reportday.Window) (func(reportday.Window) SMSPeriod, error) {
	rows, err := smsCounts(ctx, s, w)
	if err != nil {
		return nil, err
	}
	events, err := eventsOver(ctx, s, w, systemevent.SmsUnsubscribed, systemevent.SmsReceived)
	if err != nil {
		return nil, err
	}
	on := rowsOn(rows)
	return func(w reportday.Window) SMSPeriod {
		return smsPeriod(w, on(w), nil, events(w))
	}, nil
}

// telegramOver is emailOver for the Telegram messages.
func telegramOver(ctx context.Context, s *scoped.Scoped, w reportday.Window) (func(reportday.Window) TelegramPeriod, error) {
	rows, err := channelCounts[ChannelRow](ctx, s, []channels.Channel{channels.Telegram}, w)
	if err != nil {
		return nil, err
	}
	events, err := eventsOver(ctx, s, w, systemevent.TelegramUnsubscribed, systemevent.TelegramReceived)
	if err != nil {
		return nil, err
	}
	on := rowsOn(rows)
	return func(w reportday.Window) TelegramPeriod {
		return telegramPeriod(w, on(w), events(w))
	}, nil
}

// whatsAppOver is emailOver for the WhatsApp messages, without the codes of the undelivered ones.
func whatsAppOver(ctx context.Context, s *scoped.Scoped, w reportday.Window) (func(reportday.Window) WhatsAppPeriod, error) {
	rows, err := whatsAppCounts(ctx, s, w)
	if err != nil {
		return nil, err
	}
	unsent, err := neverSentByDay(ctx, s, channels.WhatsApp, w)
	if err != nil {
		return nil, err
	}
	events, err := eventsOver(ctx, s, w, systemevent.WhatsappUnsubscribed, systemevent.WhatsappReceived)
	if err != nil {
		return nil, err
	}
	on := rowsOn(rows)
	return func(w reportday.Window) WhatsAppPeriod {
		return whatsAppPeriod(w, on(w), reportday.Sum(w, unsent, neverSent.plus), events(w))
	}, nil
}

// eventsOver reads the Events of actions in w by Report day, and returns the count of each over any
// days of it.
func eventsOver(ctx context.Context, s *scoped.Scoped, w reportday.Window, actions ...string) (func(reportday.Window) map[string]int, error) {
	rows, err := actionsByDay(ctx, s, w, actions...)
	byDay := lo.GroupBy(rows, func(r actionDayRow) string { return r.Day })
	return func(w reportday.Window) map[string]int {
		counts := map[string]int{}
		for _, day := range w.Dates {
			for _, r := range byDay[day] {
				counts[r.Action] += r.Count
			}
		}
		return counts
	}, err
}

// rowsOn selects a Channel's rows by the Report days of a window.
func rowsOn[R sharedRow](rows []R) func(reportday.Window) []R {
	byDay := lo.GroupBy(rows, func(r R) string { return r.shared().Day })
	return func(w reportday.Window) []R {
		return lo.FlatMap(w.Dates, func(day string, _ int) []R { return byDay[day] })
	}
}
