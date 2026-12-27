package outboundmessages

import (
	"context"
	"slices"
	"strings"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// Why the template a WhatsApp marketing send names refuses to arm it (CheckWhatsAppTemplate).
var (
	ErrWhatsAppTemplateNotChosen    = validation.Refuse("outbound: no whatsapp template is chosen", i18n.ErrorsWhatsappTemplateNotChosen)
	ErrWhatsAppTemplateMissing      = validation.Refuse("outbound: the whatsapp template is not in the account", i18n.ErrorsWhatsappTemplateMissing)
	ErrWhatsAppTemplateNotApproved  = validation.Refuse("outbound: the whatsapp template is not approved", i18n.ErrorsWhatsappTemplateNotApproved)
	ErrWhatsAppTemplateNotMarketing = validation.Refuse("outbound: the whatsapp template is not a marketing one", i18n.ErrorsWhatsappTemplateNotMarketing)
	ErrWhatsAppTemplateUnsupported  = validation.Refuse("outbound: the whatsapp template takes a value a send cannot carry", i18n.ErrorsWhatsappTemplateUnsupported)
	ErrWhatsAppTemplateUnmapped     = validation.Refuse("outbound: the whatsapp template's variables are not all mapped", i18n.ErrorsWhatsappTemplateUnmapped)
)

// CheckWhatsAppTemplate reads content's template from Meta, through the number of the Integration
// integrationID, and refuses one that is not there, not approved, not marketing or not wholly
// mapped. It calls the Provider, so no caller holds the Workspace's lock over it.
func (m *Module) CheckWhatsAppTemplate(ctx context.Context, s *ent.Scoped, integrationID int64, content WhatsAppContent) error {
	return m.WhatsAppTemplateCheck()(ctx, s, integrationID, content)
}

// WhatsAppTemplateCheck is CheckWhatsAppTemplate over several messages: each number's templates are
// read once.
func (m *Module) WhatsAppTemplateCheck() func(context.Context, *ent.Scoped, int64, WhatsAppContent) error {
	read := map[int64][]messaging.WhatsAppTemplate{}
	return func(ctx context.Context, s *ent.Scoped, integrationID int64, content WhatsAppContent) error {
		if content.TemplateName == "" || content.TemplateLanguage == "" {
			return ErrWhatsAppTemplateNotChosen
		}
		templates, ok := read[integrationID]
		if !ok {
			var err error
			if templates, err = m.WhatsAppTemplates(ctx, s, integrationID); err != nil {
				return err
			}
			read[integrationID] = templates
		}
		return refuseTemplate(content, templates)
	}
}

// refuseTemplate is why the template content names, among templates, refuses it; nil for none.
func refuseTemplate(content WhatsAppContent, templates []messaging.WhatsAppTemplate) error {
	i := slices.IndexFunc(templates, func(t messaging.WhatsAppTemplate) bool {
		return t.Name == content.TemplateName && t.Language == content.TemplateLanguage
	})
	switch {
	case i < 0:
		return ErrWhatsAppTemplateMissing
	case !templates[i].Approved():
		return ErrWhatsAppTemplateNotApproved
	case !templates[i].Marketing():
		return ErrWhatsAppTemplateNotMarketing
	case !templates[i].Fillable:
		return ErrWhatsAppTemplateUnsupported
	case !mapsTemplate(content, templates[i]):
		return ErrWhatsAppTemplateUnmapped
	}
	return nil
}

// mapsTemplate reports whether content gives a value to every variable of t and to nothing else.
func mapsTemplate(content WhatsAppContent, t messaging.WhatsAppTemplate) bool {
	written := func(v string) bool { return strings.TrimSpace(v) != "" }
	variable := func(want messaging.WhatsAppTemplateVariable, got WhatsAppVariable) bool {
		return got.Placeholder == want.Placeholder && got.ParameterName == want.ParameterName && written(got.Value)
	}
	if !slices.EqualFunc(t.Body.Variables, content.Body, variable) {
		return false
	}
	var header []messaging.WhatsAppTemplateVariable
	var media *messaging.WhatsAppMediaKind
	if t.Header != nil {
		header, media = t.Header.Variables, t.Header.MediaKind
	}
	var headerText []WhatsAppVariable
	if content.HeaderText != nil {
		headerText = []WhatsAppVariable{*content.HeaderText}
	}
	if !slices.EqualFunc(header, headerText, variable) {
		return false
	}
	switch {
	case media == nil && content.HeaderMedia != nil:
		return false
	case media != nil && (content.HeaderMedia == nil || content.HeaderMedia.Kind != *media || !written(content.HeaderMedia.URL)):
		return false
	}
	var buttons []messaging.WhatsAppTemplateButton
	for _, b := range t.Buttons {
		if len(b.Variables) > 0 {
			buttons = append(buttons, b)
		}
	}
	return slices.EqualFunc(buttons, content.Buttons, func(want messaging.WhatsAppTemplateButton, got WhatsAppButton) bool {
		// The URL is the one the suffix is appended to when the message is sent: a stale one would
		// build a wrong suffix.
		return got.Index == want.Index && got.ParameterName == want.Variables[0].ParameterName && got.URL == want.URL && written(got.Suffix)
	})
}
