package broadcasts

import (
	"context"
	"fmt"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/dailylimit"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/volumejump"
	"github.com/getsphericon/sphericon/internal/kernel/emailrender"
	"github.com/getsphericon/sphericon/internal/kernel/reportday"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// WarningCode is what a review warns of (ADR 0272).
type WarningCode string

const (
	// WarningContent is a finding of the email lint over the message as it would go out.
	WarningContent WarningCode = "content"
	// WarningSendCap: the Recipients are more than the Send cap lets Broadcasts send in a day.
	WarningSendCap WarningCode = "send_cap"
	// WarningVolumeJump: the Recipients are far more than the Sending domain has sent in a day lately.
	WarningVolumeJump WarningCode = "volume_jump"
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
}

// warningsOf gathers what the review warns of, in this order: the Content checks of an email, the
// Send cap, a jump in the Sending domain's volume. recipients is nil while the audience is not
// chosen or cannot be counted, which leaves out the two that are about their count.
func (m *Module) warningsOf(ctx context.Context, s *ent.Scoped, b *ent.Broadcast, recipients *int) ([]Warning, error) {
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
	capped, err := m.sendCapWarning(ctx, s, b, *recipients)
	if err != nil {
		return nil, err
	}
	out = append(out, capped...)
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

// lintEmail is the lint of the email Broadcast b's stored content, as it goes out (Outbound send's
// LintEmail).
func (m *Module) lintEmail(ctx context.Context, s *ent.Scoped, b *ent.Broadcast) (emailrender.Report, error) {
	content, err := emailContentOf(b)
	if err != nil {
		return emailrender.Report{}, err
	}
	return m.out.LintEmail(ctx, s, content, b.IntegrationID)
}

// contentWarnings are the findings of the email lint over the Broadcast (lintEmail).
func (m *Module) contentWarnings(ctx context.Context, s *ent.Scoped, b *ent.Broadcast) ([]Warning, error) {
	report, err := m.lintEmail(ctx, s, b)
	if err != nil {
		return nil, err
	}
	return lo.Map(report.Warnings, func(f emailrender.Finding, _ int) Warning {
		return Warning{Code: WarningContent, Message: f.Message, Finding: &f}
	}), nil
}

// sendCapWarning warns when the Recipients are more than the Send cap lets Broadcasts send in a day
// (ADR 0272, ADR 0406): a Broadcast within it is not warned of, whatever counts against it just now.
// When it warns, it says when the Broadcast would finish: when the limits it goes out under have let
// out its Recipients and those the Workspace's sending Broadcasts have left, as ScheduledOverSendCap
// counts them.
func (m *Module) sendCapWarning(ctx context.Context, s *ent.Scoped, b *ent.Broadcast, recipients int) ([]Warning, error) {
	ws, err := s.Workspace(ctx)
	if err != nil {
		return nil, err
	}
	sendCap := m.out.SendCapOf(ws)
	if sendCap == nil {
		return nil, nil
	}
	perDay := dailylimit.BroadcastPart(*sendCap)
	if recipients <= perDay {
		return nil, nil
	}
	left, err := m.leftToSend(ctx, s, sendCap)
	if err != nil {
		return nil, err
	}
	now := m.now()
	if err := left.add(ctx, s, b, dailylimit.Batch{From: now, Messages: recipients}); err != nil {
		return nil, err
	}
	queue, batches, err := left.queueOf(ctx, s, b)
	if err != nil {
		return nil, err
	}
	end := queue.Last(now, now, batches...)
	finish := end.At
	return []Warning{{
		Code: WarningSendCap,
		Message: fmt.Sprintf("The Send cap lets Broadcasts send %d messages per 24 hours, fewer than the %d recipients, so the broadcast would finish at about %s.",
			perDay, recipients, finish.UTC().Format(time.RFC3339)),
		Figures: WarningFigures{Recipients: &recipients, PerDay: &perDay, FinishesAt: &finish},
	}}, nil
}

// volumeJumpWarning warns when an email Broadcast's Recipients are a jump (volumejump.Jumped) over
// the most its Sending domain sent in one day over the last volumejump.BusiestDayDays Report days of
// the Workspace (ADR 0272).
func (m *Module) volumeJumpWarning(ctx context.Context, s *ent.Scoped, b *ent.Broadcast, recipients int) ([]Warning, error) {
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
