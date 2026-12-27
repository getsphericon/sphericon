package automations

import (
	"context"
	"errors"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/versioneddefinition"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// checkWhatsAppTemplates reads from Meta the template of each WhatsApp step of the version a Publish
// of the Automation id would make live, and refuses the steps whose template Meta does not offer as
// written (outboundmessages.Module.CheckWhatsAppTemplate), each on its content. It calls the
// Provider, so it runs before the Publish takes the Workspace's lock. A Publish the lifecycle
// refuses for where the Automation stands, one made on another revision than revision included (nil
// names none), is left to it: the lifecycle's revision check is also what keeps the version read
// here the one that goes live.
func (m *Module) checkWhatsAppTemplates(ctx context.Context, s *ent.Scoped, id int64, revision *int64) ([]outboundmessages.SourceTemplate, error) {
	a, err := m.Get(ctx, s, id)
	if errors.Is(err, ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if revision != nil && a.Revision != *revision {
		return nil, nil
	}
	var version *ent.AutomationVersion
	switch PublicationDecision(a) {
	case versioneddefinition.PublishDraft:
		version = a.DraftVersion()
	case versioneddefinition.ResumeLive:
		version = a.LiveVersion()
	case versioneddefinition.DiscardedPublication, versioneddefinition.ArchivedPublication, versioneddefinition.NothingToPublish:
		return nil, nil
	}

	var checked []outboundmessages.SourceTemplate

	var refusals validation.FieldsError
	var reasons []i18n.Text
	var locations map[automationstep.ID]string
	check := m.out.WhatsAppTemplateCheck()
	for _, send := range sendSteps(version) {
		p, ok := send.Step.Payload.(automationstep.WhatsApp)
		if !ok {
			continue
		}
		content, err := send.Content()
		if err != nil {
			return nil, err
		}
		written, ok := content.(outboundmessages.WhatsAppContent)
		if !ok {
			continue
		}
		err = checkIntegration(ctx, s, p.IntegrationID)
		if errors.Is(err, ErrIntegrationNotFound) {
			continue // the Publish refuses it
		}
		if err != nil {
			return nil, err
		}
		route, err := m.out.Route(ctx, s, channels.WhatsApp, p.IntegrationID)
		if err != nil {
			return nil, err
		}
		// With no number to read through, the route's own check refuses the step.
		if route.Integration == nil {
			continue
		}
		err = check(ctx, s, route.Integration.ID, written)
		if err == nil {
			of, _, err := sourceTemplate(id, send)
			if err != nil {
				return nil, err
			}
			checked = append(checked, of)
			continue
		}
		if _, ok := errors.AsType[*validation.RefusalError](err); !ok {
			return nil, err
		}
		if locations == nil {
			locations = automationstep.Locations(version.Steps)
		}
		reason := validation.TextOf(err)
		refusals.Add(validation.Nested(validation.Nested(stepsField, locations[send.Step.ID]), fieldname.Content), i18n.ID{}, reason)
		reasons = append(reasons, validation.TextOf(refuse(&send.Step, reason)))
	}
	if len(reasons) == 0 {
		return checked, nil
	}
	refusals.Summary = i18n.Joined("\n", reasons...)
	return nil, &refusals
}
