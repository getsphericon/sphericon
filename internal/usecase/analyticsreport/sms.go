package analyticsreport

import (
	"cmp"
	"context"
	"slices"

	"entgo.io/ent/dialect/sql"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/kernel/ratio"
	"github.com/getsphericon/sphericon/internal/kernel/reportday"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// SMSReport is the SMS report (ADR 0211): what SMS can tell of the range and of the period just
// before it, and the range by step. It has no opens, bounces or complaints, which SMS has not.
type SMSReport struct {
	Current, Previous SMSPeriod
	Series            []SMSPoint
}

// SMSPeriod is the texts of one period of Report days. Delivered and Undelivered are the final
// delivery stamps among the texts sent, and
// UndeliveredRate undelivered over sent, its reasons in UndeliveredCodes. Unsubscribed and Received
// are the sms.unsubscribed and sms.received Events of the period.
type SMSPeriod struct {
	ChannelPeriod

	Delivered, Undelivered int
	UndeliveredRate        float32
	UndeliveredCodes       []UndeliveredCode
	Unsubscribed, Received int
}

// UndeliveredCode is the undelivered messages of one code the provider reported,
// Code nil for those it reported none for. They are ordered by the most messages, then by code, the
// messages without one last, and sum to the period's Undelivered.
type UndeliveredCode struct {
	Code     *string
	Messages int
}

// SMSPoint is one step (reportday.Series) of the texts sent on it: every one (Sent), the cohort's clicked and
// the undelivered, so each figure of the series sums to its card.
type SMSPoint struct {
	From, To                   string
	Sent, Clicked, Undelivered int
}

// smsRow is a row of SMS's texts: the shared columns and the delivery stamps.
type smsRow struct {
	ChannelRow

	Delivered   int `sql:"delivered"`
	Undelivered int `sql:"undelivered"`
}

// SMS computes the SMS report for the Workspace behind s over the window.
func (m *UseCase) SMS(ctx context.Context, s *scoped.Scoped, p reportday.Period) (*SMSReport, error) {
	return readOver(ctx, m, s, p, smsIn)
}

func smsIn(ctx context.Context, s *scoped.Scoped, days reportday.Window) (*SMSReport, error) {
	codes, err := undeliveredCodes(ctx, s, channels.SMS, days)
	if err != nil {
		return nil, err
	}
	counts, err := actionCounts(ctx, s, days, systemevent.SmsUnsubscribed, systemevent.SmsReceived)
	if err != nil {
		return nil, err
	}
	rows, err := smsCounts(ctx, s, days.WithPrevious())
	if err != nil {
		return nil, err
	}
	current, previous, series := channelReport(days, rows,
		func(w reportday.Window, rows []smsRow, at side) SMSPeriod {
			return smsPeriod(w, rows, codes.at(at), counts.at(at))
		}, smsPoint)
	return &SMSReport{Current: current, Previous: previous, Series: series}, nil
}

// smsCounts is SMS's rows of w: the shared counts and the delivery stamps.
func smsCounts(ctx context.Context, s *scoped.Scoped, w reportday.Window) ([]smsRow, error) {
	return channelCounts[smsRow](ctx, s, []channels.Channel{channels.SMS}, w,
		ownCount{alias: "delivered", matching: outboundmessage.DeliveredAtNotNil()},
		ownCount{alias: "undelivered", matching: outboundmessage.UndeliveredAtNotNil()},
	)
}

// smsPeriod is the period w from its rows, with the reasons and the Events read beside them.
func smsPeriod(w reportday.Window, rows []smsRow, codes []UndeliveredCode, counts map[string]int) SMSPeriod {
	shared := sendsOf(rows)
	var delivered, undelivered int
	for _, r := range rows {
		delivered += r.Delivered
		undelivered += r.Undelivered
	}
	return SMSPeriod{
		ChannelPeriod: periodOfSends(w, shared),
		Delivered:     delivered, Undelivered: undelivered, UndeliveredRate: ratio.Of(undelivered, shared.sent),
		UndeliveredCodes: codes,
		Unsubscribed:     counts[systemevent.SmsUnsubscribed], Received: counts[systemevent.SmsReceived],
	}
}

func smsPoint(step reportday.Window, rows []smsRow) SMSPoint {
	shared := sendsOf(rows)
	p := SMSPoint{From: step.First(), To: step.Last(), Sent: shared.sent, Clicked: shared.cohort.Clicked}
	for _, r := range rows {
		p.Undelivered += r.Undelivered
	}
	return p
}

// undeliveredCodes splits the undelivered messages of ch sent in each period of days by the code
// stored with their stamp, in one read over both.
func undeliveredCodes(ctx context.Context, s *scoped.Scoped, ch channels.Channel, days reportday.Window) (pair[[]UndeliveredCode], error) {
	w := days.WithPrevious()
	type codeRow struct {
		Day      string  `sql:"day"`
		Code     *string `sql:"code"`
		Messages int     `sql:"messages"`
	}
	var rows []codeRow
	err := s.OutboundMessage().Query().
		Where(channelSentIn([]channels.Channel{ch}, w), outboundmessage.UndeliveredAtNotNil()).
		Modify(func(sel *sql.Selector) {
			code := sel.C(outboundmessage.FieldUndeliveredCode)
			sel.Select(sql.As(code, "code"), sql.As(sql.Count("*"), "messages")).
				AppendSelectExprAs(reportday.Label(sel.C(outboundmessage.FieldSentAt), w.Loc), "day").
				GroupBy(code, "day")
		}).
		Scan(ctx, &rows)
	if err != nil {
		return pair[[]UndeliveredCode]{}, err
	}
	split := splitByDay(days, rows, func(r codeRow) string { return r.Day })
	type codeKey struct {
		code     string
		reported bool
	}
	codesOf := func(rows []codeRow) []UndeliveredCode {
		byCode := map[codeKey]*UndeliveredCode{}
		codes := make([]UndeliveredCode, 0, len(rows))
		for _, r := range rows {
			key := codeKey{code: lo.FromPtr(r.Code), reported: r.Code != nil}
			if c, ok := byCode[key]; ok {
				c.Messages += r.Messages
				continue
			}
			codes = append(codes, UndeliveredCode{Code: r.Code, Messages: r.Messages})
			byCode[key] = &codes[len(codes)-1]
		}
		slices.SortFunc(codes, mostTextsFirst)
		return codes
	}
	return pair[[]UndeliveredCode]{Current: codesOf(split.Current), Previous: codesOf(split.Previous)}, nil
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
