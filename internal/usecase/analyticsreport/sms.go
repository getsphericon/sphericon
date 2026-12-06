package analyticsreport

import (
	"cmp"
	"context"
	"slices"

	"entgo.io/ent/dialect/sql"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/internal/kernel/channels"
	"github.com/getsphericon/sphericon/internal/kernel/ratio"
	"github.com/getsphericon/sphericon/internal/kernel/reportday"
	"github.com/getsphericon/sphericon/internal/kernel/systemevent"
)

// SMSReport is the SMS report (ADR 0211): what SMS can tell of the range and of the period just
// before it, and the range by Report day. It has no opens, bounces or complaints, which SMS has not.
type SMSReport struct {
	Current, Previous SMSPeriod
	Series            []SMSPoint
}

// SMSPeriod is the texts of one period of Report days. Sent is every text sent through a surface,
// split by it in Surfaces; Delivered and Undelivered are the final delivery stamps among them, and
// UndeliveredRate undelivered over sent, its reasons in UndeliveredCodes. Unsubscribed and Received
// are the sms.unsubscribed and sms.received Events of the period.
type SMSPeriod struct {
	// From and To are its first and last Report day, YYYY-MM-DD.
	From, To               string
	Sent                   int
	Surfaces               Surfaces
	Cohort                 ClickCohort
	Delivered, Undelivered int
	UndeliveredRate        float32
	UndeliveredCodes       []UndeliveredCode
	Unsubscribed, Received int
}

// UndeliveredCode is the undelivered texts of one code the provider reported (Twilio's ErrorCode),
// Code nil for those it reported none for. They are ordered by the most texts, then by code, the
// texts without one last, and sum to the period's Undelivered.
type UndeliveredCode struct {
	Code     *string
	Messages int
}

// SMSPoint is one Report day of the texts sent on it: every one (Sent), the cohort's clicked and
// the undelivered, so each figure of the series sums to its card.
type SMSPoint struct {
	Date                       string
	Sent, Clicked, Undelivered int
}

// smsRow is a row of SMS's texts: the shared columns and the delivery stamps.
type smsRow struct {
	ChannelRow

	Delivered   int `sql:"delivered"`
	Undelivered int `sql:"undelivered"`
}

// SMS computes the SMS report for the Workspace behind s over the window.
func (m *UseCase) SMS(ctx context.Context, s *ent.Scoped, w Window) (*SMSReport, error) {
	days, err := m.days(ctx, s, w)
	if err != nil {
		return nil, err
	}
	byDay, err := smsCounts(ctx, s, days, true)
	if err != nil {
		return nil, err
	}
	current, err := smsPeriod(ctx, s, days, byDay)
	if err != nil {
		return nil, err
	}
	prev := days.Previous()
	before, err := smsCounts(ctx, s, prev, false)
	if err != nil {
		return nil, err
	}
	previous, err := smsPeriod(ctx, s, prev, before)
	if err != nil {
		return nil, err
	}
	return &SMSReport{Current: current, Previous: previous, Series: dailySeries(days, byDay, smsPoint)}, nil
}

func smsCounts(ctx context.Context, s *ent.Scoped, w reportday.Window, byDay bool) ([]smsRow, error) {
	return channelCounts[smsRow](ctx, s, channels.SMS, w, byDay,
		ownCount{alias: "delivered", matching: outboundmessage.DeliveredAtNotNil()},
		ownCount{alias: "undelivered", matching: outboundmessage.UndeliveredAtNotNil()},
	)
}

// smsPeriod is the period w from its rows, with the reasons and the Events read beside them.
func smsPeriod(ctx context.Context, s *ent.Scoped, w reportday.Window, rows []smsRow) (SMSPeriod, error) {
	codes, err := undeliveredCodes(ctx, s, w)
	if err != nil {
		return SMSPeriod{}, err
	}
	counts, err := actionCounts(ctx, s, w, systemevent.SmsUnsubscribed, systemevent.SmsReceived)
	if err != nil {
		return SMSPeriod{}, err
	}
	shared := sendsOf(rows)
	var delivered, undelivered int
	for _, r := range rows {
		delivered += r.Delivered
		undelivered += r.Undelivered
	}
	return SMSPeriod{
		From: w.First(), To: w.Last(),
		Sent: shared.sent, Surfaces: shared.surfaces, Cohort: shared.cohort,
		Delivered: delivered, Undelivered: undelivered, UndeliveredRate: ratio.Of(undelivered, shared.sent),
		UndeliveredCodes: codes,
		Unsubscribed:     counts[systemevent.SmsUnsubscribed], Received: counts[systemevent.SmsReceived],
	}, nil
}

func smsPoint(day string, rows []smsRow) SMSPoint {
	p := SMSPoint{Date: day, Clicked: sendsOf(rows).cohort.Clicked}
	for _, r := range rows {
		p.Sent += r.Sent
		p.Undelivered += r.Undelivered
	}
	return p
}

// undeliveredCodes splits the undelivered texts sent in w by the code stored with their stamp.
func undeliveredCodes(ctx context.Context, s *ent.Scoped, w reportday.Window) ([]UndeliveredCode, error) {
	var rows []struct {
		Code     *string `sql:"code"`
		Messages int     `sql:"messages"`
	}
	err := s.OutboundMessage().Query().
		Where(channelSentIn(channels.SMS, w), outboundmessage.UndeliveredAtNotNil()).
		Modify(func(sel *sql.Selector) {
			code := sel.C(outboundmessage.FieldUndeliveredCode)
			sel.Select(sql.As(code, "code"), sql.As(sql.Count("*"), "messages")).GroupBy(code)
		}).
		Scan(ctx, &rows)
	if err != nil {
		return nil, err
	}
	codes := make([]UndeliveredCode, 0, len(rows))
	for _, r := range rows {
		codes = append(codes, UndeliveredCode{Code: r.Code, Messages: r.Messages})
	}
	slices.SortFunc(codes, mostTextsFirst)
	return codes, nil
}

// mostTextsFirst orders the codes by their texts, most first, then by code, no code last.
func mostTextsFirst(a, b UndeliveredCode) int {
	if n := cmp.Compare(b.Messages, a.Messages); n != 0 {
		return n
	}
	if (a.Code == nil) != (b.Code == nil) {
		if a.Code == nil {
			return 1
		}
		return -1
	}
	return cmp.Compare(lo.FromPtr(a.Code), lo.FromPtr(b.Code))
}
