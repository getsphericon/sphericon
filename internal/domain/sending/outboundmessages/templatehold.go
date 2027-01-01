package outboundmessages

import (
	"context"
	"errors"
	"log/slog"
	"slices"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/sendpolicy"
	"github.com/getsphericon/sphericon/internal/domain/sending/templateholds"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/holdreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/templatestanding"
)

// The template Hold (ADR 0079). It ranks under every Hold of the Workspace and of the Send route,
// which the gate decides first, and above what paces a send: a held source asks no Sending window,
// cap or limit. The one message it retries passes the Sending window first, so a recipient who waits
// for it costs no read of the templates.

// templateSourceOf is the source a template hold holds for a message of ref, and whether it has one:
// a Broadcast, or an Automation's Step. A Transactional message and a Test send hold nothing.
func templateSourceOf(ref Ref) (templateholds.Source, bool) {
	switch r := ref.(type) {
	case BroadcastRef:
		return templateholds.Source{BroadcastID: r.BroadcastID}, r.BroadcastID != 0
	case AutomationRef:
		return templateholds.Source{AutomationID: r.AutomationID, StepID: r.Step.StepID}, r.AutomationID != 0
	}
	return templateholds.Source{}, false
}

// templateOf is the template content names on the number of route, and whether content names one.
func templateOf(content Content, route Route) (templateholds.Template, bool) {
	c, ok := content.(WhatsAppContent)
	if !ok || route.Integration == nil {
		return templateholds.Template{}, false
	}
	return templateholds.Template{IntegrationID: route.Integration.ID, Name: c.TemplateName, Language: c.TemplateLanguage}, true
}

// templateRetry is a send of a source held for its template: the hold it found, and whether it has
// claimed the retry, which it may once that is due (gateResult.dueRetry).
type templateRetry struct {
	source  templateholds.Source
	hold    *ent.TemplateHold
	claimed bool
}

// sourceGate is the gate of the request, and under it the template hold of its source: held for
// template_unavailable while the hold stands. With its retry due (gateResult.dueRetry) the request goes
// on to its recipients and the Sending window before the hold is settled. Send and the Path preview
// both ask it, so neither can miss a hold the other meets. A hold of another template than the request
// names holds nothing.
func (m *Module) sourceGate(ctx context.Context, s *scoped.Scoped, ws *ent.Workspace, req Request) (gateResult, error) {
	g, err := m.gate(ctx, s, ws, req.Content, req.IntegrationID)
	if err != nil || g.hold != "" {
		return g, err
	}
	source, sends := templateSourceOf(req.Ref)
	template, named := templateOf(req.Content, g.route)
	if !sends || !named {
		return g, nil
	}
	hold, err := m.templateHolds.Of(ctx, s, source)
	if err != nil {
		return gateResult{}, err
	}
	if hold != nil && templateholds.Holds(hold, template) {
		g.hold, g.template = holdreason.TemplateUnavailable, &templateRetry{source: source, hold: hold}
	}
	return g, nil
}

// dueRetry is the retry a send held for its template may make at now, nil when the source is not held
// for it, the retry is not due or the retries stopped.
func (g gateResult) dueRetry(now time.Time) *templateRetry {
	if g.template == nil || g.template.hold.StoppedAt != nil || g.template.hold.RetryAt.After(now) {
		return nil
	}
	return g.template
}

// claimTemplateRetry takes the retry of a held source and reads its template from Meta, and reports
// whether the send goes on. It calls the Provider, so no caller holds a transaction over it. Approved,
// the message is retried; withdrawn or no longer marketing, the retries stop; anything else, a read
// that fails among them, waits for the next retry.
func (m *Module) claimTemplateRetry(ctx context.Context, s *scoped.Scoped, retry *templateRetry) (bool, error) {
	claimed, err := m.templateHolds.Claim(ctx, s, retry.hold, m.now().Add(sendpolicy.TemplateRetry))
	if err != nil || !claimed {
		return false, err
	}
	retry.claimed = true
	templates, err := m.WhatsAppTemplates(ctx, s, retry.hold.IntegrationID)
	if ctx.Err() != nil {
		return false, errors.Join(err, ctx.Err())
	}
	if err != nil {
		slog.WarnContext(ctx, "outbound: the templates of a held source were not read", "integration_id", retry.hold.IntegrationID, "error", err)
		return false, nil
	}
	i := slices.IndexFunc(templates, func(t messaging.WhatsAppTemplate) bool {
		return t.Name == retry.hold.TemplateName && t.Language == retry.hold.TemplateLanguage
	})
	if i < 0 || templates[i].Withdrawn() || !templates[i].Marketing() {
		return false, m.templateHolds.Stop(ctx, s, retry.hold, m.now())
	}
	return templates[i].Approved(), nil
}

// finishTemplateRetry settles the retry a send claimed by what the send came to: accepted, the source
// is held no longer; refused for its template or not let through by the read, it stays as recorded;
// anything else told nothing of the template, so the retry is due again for the next message.
func (m *Module) finishTemplateRetry(ctx context.Context, s *scoped.Scoped, retry *templateRetry, res Result) error {
	if retry == nil || !retry.claimed {
		return nil
	}
	ctx, cancel := outliving(ctx)
	defer cancel()
	switch {
	case res.Outcome == Sent:
		return m.templateHolds.Lift(ctx, s, retry.source)
	case res.Outcome == Held && res.Hold == holdreason.TemplateUnavailable:
		return nil
	}
	return m.templateHolds.GiveBack(ctx, s, retry.hold)
}

// holdTemplate records that Meta refused the template of the request's source, to be retried after
// sendpolicy.TemplateRetry.
func (call *send) holdTemplate(ctx context.Context, s *scoped.Scoped, route Route) error {
	source, sends := templateSourceOf(call.req.Ref)
	template, named := templateOf(call.req.Content, route)
	if !sends || !named {
		return nil
	}
	return call.m.templateHolds.Record(ctx, s, source, templateholds.RecordInput{Template: template, RetryAt: call.m.now().Add(sendpolicy.TemplateRetry)})
}

// SourceTemplate is a source that sends through a number and the content it names.
type SourceTemplate struct {
	Source  templateholds.Source
	Content Content
	// IntegrationID is the Integration it sends through, nil for the Channel's default.
	IntegrationID *int64
}

// TemplateHoldOf is where the source stands when it is held for the template its content names, and
// "" when it is not: the answer of a source that has been edited or re-routed since it was held.
func (m *Module) TemplateHoldOf(ctx context.Context, s *scoped.Scoped, of SourceTemplate, holds []*ent.TemplateHold) (templatestanding.Standing, error) {
	i := slices.IndexFunc(holds, func(h *ent.TemplateHold) bool {
		return h.AutomationID != nil && *h.AutomationID == of.Source.AutomationID && h.StepID != nil && *h.StepID == of.Source.StepID
	})
	if i < 0 {
		return "", nil
	}
	route, err := m.Route(ctx, s, channels.WhatsApp, of.IntegrationID)
	if err != nil {
		return "", err
	}
	template, named := templateOf(of.Content, route)
	if !named || !templateholds.Holds(holds[i], template) {
		return "", nil
	}
	return templateholds.StandingOf(holds[i]), nil
}

// AutomationTemplateHolds is the template holds of the Steps of the Automations ids.
func (m *Module) AutomationTemplateHolds(ctx context.Context, s *scoped.Scoped, ids []int64) ([]*ent.TemplateHold, error) {
	return m.templateHolds.OfAutomations(ctx, s, ids)
}

// BroadcastTemplateHolds is where each Broadcast of ids held for its template stands, by Broadcast.
func (m *Module) BroadcastTemplateHolds(ctx context.Context, s *scoped.Scoped, ids []int64) (map[int64]templatestanding.Standing, error) {
	holds, err := m.templateHolds.OfBroadcasts(ctx, s, ids)
	if err != nil {
		return nil, err
	}
	out := make(map[int64]templatestanding.Standing, len(holds))
	for id, h := range holds {
		out[id] = templateholds.StandingOf(h)
	}
	return out, nil
}

// LiftBroadcastTemplateHold removes the template hold of Broadcast id, whose author picked another
// template.
func (m *Module) LiftBroadcastTemplateHold(ctx context.Context, s *scoped.Scoped, id int64) error {
	return m.templateHolds.Lift(ctx, s, templateholds.Source{BroadcastID: id})
}

// LiftTemplateHold removes the hold of the source when it is of the template the source names now,
// which a check has just read from Meta as one that can be sent: an author who goes back to a
// template Meta withdrew and then approved again is not held by the old record.
func (m *Module) LiftTemplateHold(ctx context.Context, s *scoped.Scoped, of SourceTemplate) error {
	route, err := m.Route(ctx, s, channels.WhatsApp, of.IntegrationID)
	if err != nil {
		return err
	}
	template, named := templateOf(of.Content, route)
	if !named {
		return nil
	}
	hold, err := m.templateHolds.Of(ctx, s, of.Source)
	if err != nil || hold == nil || !templateholds.Holds(hold, template) {
		return err
	}
	return m.templateHolds.Lift(ctx, s, of.Source)
}

// RefusedTemplate is what a failed status of msg says of its source's template, and false when it
// says nothing of it: another refusal, or a message of neither a Broadcast nor an Automation.
func RefusedTemplate(msg *ent.OutboundMessage, refusal messaging.WhatsAppRefusal) (*sendingevents.WhatsAppTemplateRefused, bool) {
	err := whatsAppAdapter{}.classify(&messaging.WhatsAppError{Refusal: refusal})
	sourced := msg.BroadcastID != nil || (msg.AutomationID != nil && msg.AutomationStepID != nil)
	if heldBy(err) != holdreason.TemplateUnavailable || !sourced ||
		msg.IntegrationID == nil || msg.WhatsappTemplateName == nil || msg.WhatsappTemplateLanguage == nil {
		return nil, false
	}
	return &sendingevents.WhatsAppTemplateRefused{
		WorkspaceID: msg.WorkspaceID, BroadcastID: lo.FromPtr(msg.BroadcastID),
		AutomationID: lo.FromPtr(msg.AutomationID), StepID: lo.FromPtr(msg.AutomationStepID),
		IntegrationID: *msg.IntegrationID, Name: *msg.WhatsappTemplateName, Language: *msg.WhatsappTemplateLanguage,
	}, true
}

// ReportedHold is the hold a refusal reported later puts on its source, and false when of, what the
// source sends now, no longer names that template through that Integration.
func ReportedHold(of SourceTemplate, refused *sendingevents.WhatsAppTemplateRefused) (templateholds.RecordInput, bool) {
	content, ok := of.Content.(WhatsAppContent)
	if !ok || content.TemplateName != refused.Name || content.TemplateLanguage != refused.Language ||
		(of.IntegrationID != nil && *of.IntegrationID != refused.IntegrationID) {
		return templateholds.RecordInput{}, false
	}
	return templateholds.RecordInput{
		Template: templateholds.Template{IntegrationID: refused.IntegrationID, Name: refused.Name, Language: refused.Language},
		RetryAt:  refused.RefusedAt.Add(sendpolicy.TemplateRetry),
	}, true
}
