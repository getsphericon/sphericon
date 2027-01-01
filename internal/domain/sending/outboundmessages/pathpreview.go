package outboundmessages

import (
	"context"
	"slices"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/frequencycap"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/deferralcause"
	"github.com/getsphericon/sphericon/internal/vocabulary/holdreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/ruleaction"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/skipreason"
)

// PreviewSend is the rendered message and the result of the checks before the claim.
type PreviewSend struct {
	places        []string
	Verdict       PreviewVerdict
	StopsPath     bool
	Tracked       bool
	ImageURL      *string
	Buttons       []messaging.TelegramButton
	SkippedReason *skipreason.Reason
	HoldReason    *holdreason.Reason
	DeferralCause *deferralcause.Cause
	// RenderError is why the message cannot be rendered for the Contact: the app's own words or the
	// renderer's, which each surface words for its reader (ADR 0381).
	RenderError   i18n.Text
	DeferredUntil *time.Time
	Subject       *string
	Text          *string
	HTML          *string
	WhatsApp      *PreviewWhatsAppMessage
}

// PreviewWhatsAppMessage is a WhatsApp message as a send Step would send it: the template it names and
// the values rendered for the Contact. The template's text is Meta's, which a preview never asks.
type PreviewWhatsAppMessage struct {
	WhatsAppPreview

	// IntegrationID is the Integration of the Send route, nil when the Workspace is held or has none.
	IntegrationID    *int64
	TemplateName     string
	TemplateLanguage string
}

// PreviewVerdict is the result of a send Step's preview.
type PreviewVerdict string

const (
	PreviewSent     PreviewVerdict = "sent"
	PreviewSkipped  PreviewVerdict = "skipped"
	PreviewDeferred PreviewVerdict = "deferred"
)

// PreviewCounts holds the places taken by earlier sends in one path preview.
type PreviewCounts map[channels.Channel]map[string][]time.Time

// PreviewAutomationStepInput describes the send and the conditions projected at that Step.
type PreviewAutomationStepInput struct {
	Counts  PreviewCounts
	Request Request
	At      time.Time
	OptOuts []ruleaction.OptOutMember
}

// PreviewAutomationStep renders the message with inert links and reads the sending checks at the supplied time.
// It never claims a message, issues a live token, shortens a link or hands off to a provider.
func (m *Module) PreviewAutomationStep(ctx context.Context, s *scoped.Scoped, in PreviewAutomationStepInput) (PreviewSend, error) {
	req := in.Request
	ws, err := workspace(ctx, s)
	if err != nil {
		return PreviewSend{}, err
	}
	ch, err := m.channel(req.Channel())
	if err != nil {
		return PreviewSend{}, err
	}
	dest := destination(req.Destination)
	g, err := m.sourceGate(ctx, s, ws, req)
	if err != nil {
		return PreviewSend{}, err
	}
	out, err := m.previewVerdict(ctx, s, ch, g, dest, in)
	if err != nil {
		return out, err
	}
	req.inert = true
	rendered, err := ch.render(ctx, s, rendering{req: req, dest: dest, ws: ws}, false)
	switch {
	case isContentError(err):
		if out.Verdict != PreviewSkipped {
			out = PreviewSend{Verdict: PreviewSkipped, RenderError: validation.TextOf(err), StopsPath: true}
		}
	case err != nil:
		return PreviewSend{}, err
	}
	switch message := rendered.(type) {
	case messaging.EmailMessage:
		out.Subject, out.Text, out.HTML = &message.Subject, &message.Text, &message.HTML
	case smsMessage:
		out.Text = &message.body
	case telegramMessage:
		out.Text, out.Buttons = &message.text, message.buttons
		if message.imageURL != "" {
			out.ImageURL = &message.imageURL
		}
	case messaging.WhatsAppMessage:
		out.WhatsApp = &PreviewWhatsAppMessage{WhatsAppPreview: whatsAppPreviewOf(message), TemplateName: message.Template, TemplateLanguage: message.Language}
		if g.route.Integration != nil {
			out.WhatsApp.IntegrationID = &g.route.Integration.ID
		}
	}
	if in.Counts != nil && len(out.places) > 0 {
		at := in.At
		if out.DeferredUntil != nil {
			at = *out.DeferredUntil
		}
		channel := req.Channel()
		if in.Counts[channel] == nil {
			in.Counts[channel] = map[string][]time.Time{}
		}
		for _, target := range out.places {
			in.Counts[channel][target] = append(in.Counts[channel][target], at)
		}
	}
	return out, nil
}

func (m *Module) previewVerdict(ctx context.Context, s *scoped.Scoped, ch channel, g gateResult, dest string, in PreviewAutomationStepInput) (PreviewSend, error) {
	req, at := in.Request, in.At
	held := PreviewSend{Verdict: PreviewSkipped, HoldReason: &g.hold, StopsPath: true}
	if g.hold != "" && g.dueRetry(m.now()) == nil {
		return held, nil
	}
	targets, skip, err := m.recipients(ctx, s, req, ch, g.route, dest)
	switch {
	case err != nil:
		return PreviewSend{}, err
	case len(targets) == 0:
		return PreviewSend{Verdict: PreviewSkipped, SkippedReason: &skip}, nil
	}
	skip = projectedOptOut(req, in.OptOuts)
	if skip != "" {
		return PreviewSend{Verdict: PreviewSkipped, SkippedReason: &skip}, nil
	}
	_, stop, err := m.checkSendingWindow(ctx, s, req, targets, at)
	switch {
	case err != nil:
		return PreviewSend{}, err
	case stop != nil && stop.Outcome == Skipped:
		return PreviewSend{Verdict: PreviewSkipped, SkippedReason: &stop.SkippedReason}, nil
	case stop != nil:
		tracked, err := m.trackingAllowed(ctx, s, trackingCheck{req: req, route: g.route, tracked: ch.tracks(req)}, targets)
		return PreviewSend{places: destinationsOf(targets), Verdict: PreviewDeferred, DeferralCause: &stop.Cause, DeferredUntil: &stop.Until, Tracked: tracked}, err
	case g.hold != "":
		// The retry is due: a send reads the template from Meta here, which a preview never asks, so the
		// hold stands.
		return held, nil
	}

	stands, err := m.caps.Probe(ctx, s, frequencycap.ProbeInput{Channel: req.Channel(), Destinations: destinationsOf(targets), At: at, Projected: in.Counts[req.Channel()]})
	if err != nil {
		return PreviewSend{}, err
	}
	room := lo.Filter(targets, func(t target, _ int) bool { return !stands.Over(t.dest) })
	if len(room) != 0 {
		tracked, err := m.trackingAllowed(ctx, s, trackingCheck{req: req, route: g.route, tracked: ch.tracks(req)}, room)
		return PreviewSend{places: destinationsOf(room), Verdict: PreviewSent, Tracked: tracked}, err
	}
	over, err := overCap(req, stands, targets, at)
	if err != nil {
		return PreviewSend{}, err
	}
	if !over.Until.IsZero() {
		tracked, err := m.trackingAllowed(ctx, s, trackingCheck{req: req, route: g.route, tracked: ch.tracks(req)}, targets)
		var places []string
		for _, candidate := range targets {
			release := stands[candidate.dest].Release
			if !release.IsZero() && !release.After(over.Until) {
				places = append(places, candidate.dest)
			}
		}
		return PreviewSend{places: places, Verdict: PreviewDeferred, DeferralCause: new(deferralcause.FrequencyCap), DeferredUntil: &over.Until, Tracked: tracked}, err
	}
	return PreviewSend{Verdict: PreviewSkipped, SkippedReason: &over.Skip}, nil
}

// projectedOptOut is a read-only overlay of the opt-outs the preview walked.
func projectedOptOut(req Request, optOuts []ruleaction.OptOutMember) skipreason.Reason {
	for _, optOut := range optOuts {
		if optOut.Channel == req.Channel() && optOut.SendingSource == sendingsource.Everything() {
			return skipreason.UnsubscribedEverything
		}
	}
	for _, optOut := range optOuts {
		if optOut.Channel == req.Channel() && slices.Contains(req.Mode().Covering(), optOut.SendingSource) {
			return skipreason.UnsubscribedSource
		}
	}
	return ""
}
