package broadcasts

import (
	"context"
	"fmt"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/domain/sending/reputation"
	"github.com/getsphericon/sphericon/internal/kernel/emailrender"
	"github.com/getsphericon/sphericon/internal/kernel/reportday"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// WarningCode is what a review warns of (ADR 0272).
type WarningCode string

const (
	// WarningContent is a finding of the email lint over the message as it would go out.
	WarningContent WarningCode = "content"
	// WarningSendCap: the Recipients are more than the Send cap lets out in a day.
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
	case channels.SMS, channels.Telegram: // Only email content has lint warnings.
	}
	if recipients == nil {
		return out, nil
	}
	capped, err := m.sendCapWarning(ctx, s, *recipients)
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
	case channels.SMS, channels.Telegram: // Only email has a Sending domain whose volume is judged.
	}
	return out, nil
}

// contentWarnings are the findings of the email lint over the Broadcast's stored content, as it
// goes out (Outbound send's LintEmail).
func (m *Module) contentWarnings(ctx context.Context, s *ent.Scoped, b *ent.Broadcast) ([]Warning, error) {
	content := outboundmessages.EmailContent{Subject: lo.FromPtr(b.Subject), Body: lo.FromPtr(b.Body), FromEmail: lo.FromPtr(b.FromEmail)}
	report, err := m.out.LintEmail(ctx, s, content, b.IntegrationID)
	if err != nil {
		return nil, err
	}
	return lo.Map(report.Warnings, func(f emailrender.Finding, _ int) Warning {
		return Warning{Code: WarningContent, Message: f.Message, Finding: &f}
	}), nil
}

// sendCapWarning warns when the Recipients are more than the Send cap lets out in a day (ADR 0272):
// a Broadcast within a day's cap is not warned of, whatever its bucket holds just now. When it warns,
// it says when the Broadcast would finish: the wait the bucket gives the Recipients after those the
// Workspace's sending Broadcasts have left to send, which draw from the same bucket first, as
// ScheduledOverSendCap counts them.
func (m *Module) sendCapWarning(ctx context.Context, s *ent.Scoped, recipients int) ([]Warning, error) {
	limit, err := m.out.SendCapDrain(ctx, s, 0)
	if err != nil || !limit.Capped || recipients <= limit.PerDay {
		return nil, err
	}
	queued, err := m.pendingOfSending(ctx, s)
	if err != nil {
		return nil, err
	}
	drain, err := m.out.SendCapDrain(ctx, s, queued+recipients)
	if err != nil {
		return nil, err
	}
	finish := m.out.Now().Add(drain.Wait)
	return []Warning{{
		Code: WarningSendCap,
		Message: fmt.Sprintf("The Send cap lets out %d messages per 24 hours, fewer than the %d recipients, so the broadcast would finish at %s.",
			drain.PerDay, recipients, finish.UTC().Format(time.RFC3339)),
		Figures: WarningFigures{Recipients: &recipients, PerDay: &drain.PerDay, FinishesAt: &finish},
	}}, nil
}

// volumeJumpWarning warns when an email Broadcast has more than reputation.JumpFloor Recipients and more
// than reputation.JumpFactor times the most its Sending domain sent in one day over the last 90 Report
// days of the Workspace; a domain with no history counts as zero (ADR 0272).
func (m *Module) volumeJumpWarning(ctx context.Context, s *ent.Scoped, b *ent.Broadcast, recipients int) ([]Warning, error) {
	if recipients <= reputation.JumpFloor {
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
	days, err := reportday.TrailingIn(m.out.Now(), ws.Timezone, reputation.BusiestDayDays)
	if err != nil {
		return nil, err
	}
	domain := from.Domain()
	busiest, err := m.rates.BusiestDay(ctx, s, domain, days)
	if err != nil || recipients <= reputation.JumpFactor*busiest {
		return nil, err
	}
	return []Warning{{
		Code: WarningVolumeJump,
		Message: fmt.Sprintf("This broadcast goes to %d recipients, more than %d times the most %s sent in one day over the last %d days (%d). Start with a smaller segment.",
			recipients, reputation.JumpFactor, domain, reputation.BusiestDayDays, busiest),
		Figures: WarningFigures{Recipients: &recipients, SendingDomain: domain, BusiestDay: &busiest},
	}}, nil
}
