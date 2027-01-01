package outboundmessages

import (
	"context"
	"fmt"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/whatsapptemplate"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/whatsappmessage"
)

// Why the template a WhatsApp marketing send names refuses to arm it (CheckWhatsAppTemplate).
var (
	ErrWhatsAppTemplateNotChosen    = validation.Refuse("outbound: no whatsapp template is chosen", i18n.ErrorsWhatsappTemplateNotChosen)
	ErrWhatsAppTemplateMissing      = validation.Refuse("outbound: the whatsapp template is not in the account", i18n.ErrorsWhatsappTemplateMissing)
	ErrWhatsAppTemplateNotApproved  = validation.Refuse("outbound: the whatsapp template is not approved", i18n.ErrorsWhatsappTemplateNotApproved)
	ErrWhatsAppTemplateNotMarketing = validation.Refuse("outbound: the whatsapp template is not a marketing one", i18n.ErrorsWhatsappTemplateNotMarketing)
	ErrWhatsAppTemplateUnsupported  = validation.Refuse("outbound: the whatsapp template takes a value a send cannot carry", i18n.ErrorsWhatsappTemplateUnsupported)
	ErrWhatsAppTemplateUnmapped     = validation.Refuse("outbound: the whatsapp template's variables are not all mapped", i18n.ErrorsWhatsappTemplateUnmapped)
	ErrWhatsAppUnsubscribeButton    = validation.Refuse("outbound: a button cannot carry the unsubscribe link", i18n.ErrorsWhatsappTemplateUnsubscribeButton)
)

// CheckWhatsAppTemplate reads content's template from Meta, through the number the route of
// integrationID sends through (nil for the WhatsApp default), and refuses one that is not there, not
// approved, not marketing, not wholly mapped or unable to carry the unsubscribe link written into a
// button. It reports false, with nothing checked, when the route has no number to read through, which
// the route's own check refuses. It calls the Provider, so no caller holds the Workspace's lock over
// it.
func (m *Module) CheckWhatsAppTemplate(ctx context.Context, s *scoped.Scoped, integrationID *int64, content WhatsAppContent) (bool, error) {
	return m.WhatsAppTemplateCheck()(ctx, s, integrationID, content)
}

// WhatsAppTemplateCheck is CheckWhatsAppTemplate over several messages: each number's templates are
// read once.
func (m *Module) WhatsAppTemplateCheck() func(context.Context, *scoped.Scoped, *int64, WhatsAppContent) (bool, error) {
	read := map[int64][]messaging.WhatsAppTemplate{}
	return func(ctx context.Context, s *scoped.Scoped, integrationID *int64, content WhatsAppContent) (bool, error) {
		route, err := m.Route(ctx, s, channels.WhatsApp, integrationID)
		if err != nil || route.Integration == nil {
			return false, err
		}
		if content.TemplateName == "" || content.TemplateLanguage == "" {
			return true, ErrWhatsAppTemplateNotChosen
		}
		templates, ok := read[route.Integration.ID]
		if !ok {
			if templates, err = m.WhatsAppTemplates(ctx, s, route.Integration.ID); err != nil {
				return true, err
			}
			read[route.Integration.ID] = templates
		}
		link, err := m.sampleUnsubscribeLink(ctx, s)
		if err != nil {
			return true, err
		}
		return true, templateRefusal(whatsapptemplate.Judge(whatsappmessage.Content(content), judged(templates), link))
	}
}

// sampleUnsubscribeLink is a link that begins as every unsubscribe link of the Workspace does, "" when
// the Instance makes none.
func (m *Module) sampleUnsubscribeLink(ctx context.Context, s *scoped.Scoped) (string, error) {
	if m.tracker == nil {
		return "", nil
	}
	tr, err := m.trackerFor(ctx, s)
	if err != nil {
		return "", err
	}
	link, err := tr.InertUnsubscribeURL(s.WorkspaceID())
	if err != nil {
		return "", fmt.Errorf("unsubscribe url: %w", err)
	}
	return link, nil
}

// judged maps the templates to what the rule reads of them.
func judged(templates []messaging.WhatsAppTemplate) []whatsapptemplate.Template {
	variables := func(of []messaging.WhatsAppTemplateVariable) []whatsapptemplate.Variable {
		return lo.Map(of, func(v messaging.WhatsAppTemplateVariable, _ int) whatsapptemplate.Variable {
			return whatsapptemplate.Variable(v)
		})
	}
	return lo.Map(templates, func(t messaging.WhatsAppTemplate, _ int) whatsapptemplate.Template {
		out := whatsapptemplate.Template{
			Name: t.Name, Language: t.Language, Approved: t.Approved(), Marketing: t.Marketing(), Fillable: t.Fillable,
			Body: variables(t.Body.Variables),
			Buttons: lo.Map(t.Buttons, func(b messaging.WhatsAppTemplateButton, _ int) whatsapptemplate.Button {
				return whatsapptemplate.Button{Index: b.Index, URL: b.URL, Variables: variables(b.Variables)}
			}),
		}
		if t.Header != nil {
			out.Header, out.Media = variables(t.Header.Variables), t.Header.MediaKind
		}
		return out
	})
}

// templateRefusal is the refusal of a verdict, nil for a content that may be sent.
func templateRefusal(verdict whatsapptemplate.Verdict) error {
	switch verdict {
	case whatsapptemplate.Sendable:
		return nil
	case whatsapptemplate.Missing:
		return ErrWhatsAppTemplateMissing
	case whatsapptemplate.NotApproved:
		return ErrWhatsAppTemplateNotApproved
	case whatsapptemplate.NotMarketing:
		return ErrWhatsAppTemplateNotMarketing
	case whatsapptemplate.Unsupported:
		return ErrWhatsAppTemplateUnsupported
	case whatsapptemplate.Unmapped:
		return ErrWhatsAppTemplateUnmapped
	case whatsapptemplate.UnsubscribeBroken:
		return ErrWhatsAppUnsubscribeButton
	}
	return fmt.Errorf("outbound: unknown verdict %q of a whatsapp template", verdict)
}
