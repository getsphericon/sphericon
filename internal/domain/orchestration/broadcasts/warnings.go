package broadcasts

import (
	"context"
	"fmt"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/broadcast"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/sendingplaces"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/stateless/manyvariants"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/stateless/warnedlimit"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/dailylimit"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/volumejump"
	"github.com/getsphericon/sphericon/internal/kernel/emailrender"
	"github.com/getsphericon/sphericon/internal/kernel/reportday"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"
)

// WarningCode is what a review warns of (ADR 0272).
type WarningCode string

const (
	// WarningContent is a finding of the email lint over the message as it would go out.
	WarningContent WarningCode = "content"
	// WarningSendCap: the Send cap will not let the Broadcast out in full.
	WarningSendCap WarningCode = "send_cap"
	// WarningProviderLimit: the maximum per 24 hours of the Connection the Broadcast goes through will
	// not let it out in full when it starts.
	WarningProviderLimit WarningCode = "provider_limit"
	// WarningVolumeJump: the Recipients are far more than the Sending domain has sent in a day lately.
	WarningVolumeJump WarningCode = "volume_jump"
	// WarningSplitTestVariants: a Split test of more than two Variants on a small audience (ADR 0152).
	WarningSplitTestVariants WarningCode = "split_test_variants"
)

// Warning is one thing a review warns of: it never blocks a Schedule or a Send (ADR 0272).
type Warning struct {
	Code    WarningCode
	Message string
	// Finding is the lint finding behind a WarningContent.
	Finding *emailrender.Finding
	Figures WarningFigures
}

// WarningFigures are the figures behind a warning, each set for the warnings it is about.
type WarningFigures struct {
	Recipients    *int
	PerDay        *int
	FinishesAt    *time.Time
	SendingDomain string
	BusiestDay    *int
	// Variants is how many Variants a Split test has.
	Variants *int
	// SmallAudience is the number of Recipients under which a Split test of so many Variants is warned of.
	SmallAudience *int
	Connection    *WarningConnection
}

// WarningConnection is the Connection whose Provider limit a warning is about.
type WarningConnection struct {
	ID   int64
	Name string
}

// warningsOf gathers what the review warns of, in this order: the Content checks of an email, the
// Send cap or the Provider limit, a jump in the Sending domain's volume. recipients is nil while the audience is not
// chosen or cannot be counted, which leaves out those that are about their count.
func (m *Module) warningsOf(ctx context.Context, s *scoped.Scoped, b *ent.Broadcast, recipients *int, planned Schedule) ([]Warning, error) {
	var out []Warning
	switch b.Channel {
	case channels.Email:
		content, err := m.contentWarnings(ctx, s, b)
		if err != nil {
			return nil, err
		}
		out = append(out, content...)
	case channels.SMS, channels.WhatsApp, channels.Telegram: // Only email content has lint warnings.
	}
	if recipients == nil {
		return out, nil
	}
	capped, err := m.limitWarning(ctx, s, b, *recipients, planned)
	if err != nil {
		return nil, err
	}
	out = append(out, capped...)
	out = append(out, splitTestWarning(b, *recipients)...)
	switch b.Channel {
	case channels.Email:
		jump, err := m.volumeJumpWarning(ctx, s, b, *recipients)
		if err != nil {
			return nil, err
		}
		out = append(out, jump...)
	case channels.SMS, channels.WhatsApp, channels.Telegram: // Only email has a Sending domain whose volume is judged.
	}
	return out, nil
}

// splitTestWarning warns of a Split test of more than two Variants on a small audience. b is loaded
// with its Variants.
func splitTestWarning(b *ent.Broadcast, recipients int) []Warning {
	variants := len(b.Edges.Variants)
	if !manyvariants.Warned(variants, recipients) {
		return nil
	}
	return []Warning{{
		Code: WarningSplitTestVariants,
		Message: fmt.Sprintf("This split test has %d variants and %d recipients. Under %d recipients, test two variants: each gets a larger group.",
			variants, recipients, manyvariants.SmallAudience),
		Figures: WarningFigures{Recipients: &recipients, Variants: &variants, SmallAudience: new(manyvariants.SmallAudience)},
	}}
}

// lintEmail is the lint of the email Broadcast b's stored content, each Variant as it goes out
// (Outbound send's LintEmail): a finding several Variants share is listed once, and the report's
// Error is the first one.
func (m *Module) lintEmail(ctx context.Context, s *scoped.Scoped, b *ent.Broadcast) (emailrender.Report, error) {
	variants, err := variantsOf(b)
	if err != nil {
		return emailrender.Report{}, err
	}
	var out emailrender.Report
	for _, v := range variants {
		report, err := m.out.LintEmail(ctx, s, emailContent(b, v), b.IntegrationID)
		if err != nil {
			return emailrender.Report{}, err
		}
		if out.Error == nil {
			out.Error = report.Error
		}
		out.Warnings = append(out.Warnings, report.Warnings...)
	}
	out.Warnings = lo.UniqBy(out.Warnings, func(f emailrender.Finding) string { return fmt.Sprintf("%+v", f) })
	return out, nil
}

// contentWarnings are the findings of the email lint over the Broadcast (lintEmail).
func (m *Module) contentWarnings(ctx context.Context, s *scoped.Scoped, b *ent.Broadcast) ([]Warning, error) {
	report, err := m.lintEmail(ctx, s, b)
	if err != nil {
		return nil, err
	}
	return lo.Map(report.Warnings, func(f emailrender.Finding, _ int) Warning {
		return Warning{Code: WarningContent, Message: f.Message, Finding: &f}
	}), nil
}

// limitWarning warns of the maximum per 24 hours that will not let the Broadcast out in full (ADR
// 0272, ADR 0406), one warning at most (Overrun). The Send cap is warned of when the Recipients are
// more than it lets Broadcasts send in a day. A Broadcast within it is warned of when it starts later
// than now and what goes before it holds it back then; one judged as starting now is not, whatever
// counts against it just now, unless the Provider limit holds it back too and the Send cap longer. The
// Provider limit is warned of when what counts against it and what goes before the Broadcast through
// the same Connection, sent from now until it starts, leave too little for it then. A draft and a scheduled one are judged at the start of
// planned; without it a draft as if it started now and a scheduled one at its own time, and a time
// in the past counts as now. A held one is not judged against it. The end it names is what every
// limit it goes out under lets out, as ScheduledOverLimits says it.
func (m *Module) limitWarning(ctx context.Context, s *scoped.Scoped, b *ent.Broadcast, recipients int, planned Schedule) ([]Warning, error) {
	ws, err := s.Workspace(ctx)
	if err != nil {
		return nil, err
	}
	sendCap := m.out.SendCapOf(ws)
	overCap := sendCap != nil && recipients > dailylimit.BroadcastPart(*sendCap)
	toStart := b.HoldReason == nil && (b.SendState == sendstate.Draft || b.SendState == sendstate.Scheduled)
	routes := sendingplaces.NewAccounts()
	account, err := routes.Of(ctx, s, routeOf(b))
	if err != nil {
		return nil, err
	}
	if !overCap && (!toStart || sendCap == nil && account.PerDay == nil) {
		return nil, nil
	}
	left, err := m.leftToSend(ctx, s, sendCap)
	if err != nil {
		return nil, err
	}
	now := m.now()
	start := now
	if toStart {
		at, err := startOf(b, planned, now)
		if err != nil {
			return nil, err
		}
		start = lo.Latest(at, now)
		if err := m.addScheduledBefore(ctx, s, left, b, now, start); err != nil {
			return nil, err
		}
	}
	found, err := left.overrunsOf(ctx, s, b, recipients, now, start)
	if err != nil {
		return nil, err
	}
	overrun := found.of(warnedlimit.InReview(found.ends(), warnedlimit.Review{OverSendCap: overCap, ToStart: toStart, StartsLater: start.After(now)}))
	if overrun == nil {
		return nil, nil
	}
	figures := WarningFigures{Recipients: &recipients, PerDay: &overrun.PerDay, FinishesAt: &overrun.FinishAt}
	code, limit := WarningSendCap, "The Send cap"
	if overrun.Connection != nil {
		code, limit = WarningProviderLimit, fmt.Sprintf("The Provider limit of the Connection %q", overrun.Connection.Name)
		figures.Connection = overrun.Connection
	}
	return []Warning{{
		Code: code,
		Message: fmt.Sprintf("%s lets Broadcasts send %d messages per 24 hours, and too few of them are left for the %d recipients when the broadcast starts, so it would finish at about %s.",
			limit, overrun.PerDay, recipients, overrun.FinishAt.UTC().Format(time.RFC3339)),
		Figures: figures,
	}}, nil
}

// startOf is when b would start: by the planned schedule, else at its own time, else now.
func startOf(b *ent.Broadcast, planned Schedule, now time.Time) (time.Time, error) {
	if planned != nil {
		return planned.start()
	}
	return lo.FromPtrOr(b.ScheduledAt, now), nil
}

// addScheduledBefore counts in left the estimated audience of every scheduled Broadcast that starts
// before b does at start (drawnBy), each from its own start: one long before may still be going then.
func (m *Module) addScheduledBefore(ctx context.Context, s *scoped.Scoped, left *leftToSend, b *ent.Broadcast, now, start time.Time) error {
	query := scheduledToStart(s).Where(broadcast.IDNEQ(b.ID), broadcast.Or(
		broadcast.ScheduledAtLT(start),
		broadcast.And(broadcast.ScheduledAtEQ(start), broadcast.IDLT(b.ID)),
	))
	before, err := query.All(ctx)
	if err != nil {
		return err
	}
	for _, other := range before {
		audience, draws, err := m.drawnBy(ctx, s, left, other)
		if err != nil {
			return err
		}
		if !draws {
			continue
		}
		if err := left.add(ctx, s, other, dailylimit.Batch{From: lo.Latest(*other.ScheduledAt, now), Messages: audience}); err != nil {
			return err
		}
	}
	return nil
}

// volumeJumpWarning warns when an email Broadcast's Recipients are a jump (volumejump.Jumped) over
// the most its Sending domain sent in one day over the last volumejump.BusiestDayDays Report days of
// the Workspace (ADR 0272).
func (m *Module) volumeJumpWarning(ctx context.Context, s *scoped.Scoped, b *ent.Broadcast, recipients int) ([]Warning, error) {
	if recipients <= volumejump.Floor {
		return nil, nil
	}
	from, err := m.out.EmailFrom(ctx, s, b.IntegrationID, lo.FromPtr(b.FromEmail))
	if err != nil || from == "" {
		return nil, err
	}
	ws, err := s.Workspace(ctx)
	if err != nil {
		return nil, err
	}
	days, err := reportday.TrailingIn(m.now(), ws.Timezone, volumejump.BusiestDayDays)
	if err != nil {
		return nil, err
	}
	domain := from.Domain()
	busiest, err := m.rates.BusiestDay(ctx, s, domain, days)
	if err != nil || !volumejump.Jumped(recipients, busiest) {
		return nil, err
	}
	return []Warning{{
		Code: WarningVolumeJump,
		Message: fmt.Sprintf("This broadcast goes to %d recipients, more than %d times the most %s sent in one day over the last %d days (%d). Start with a smaller segment.",
			recipients, volumejump.Factor, domain, volumejump.BusiestDayDays, busiest),
		Figures: WarningFigures{Recipients: &recipients, SendingDomain: domain, BusiestDay: &busiest},
	}}, nil
}
