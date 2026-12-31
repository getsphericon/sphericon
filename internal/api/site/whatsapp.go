package site

import (
	"context"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/api/site/resources"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

// SiteIntegrationsListWhatsAppTemplates is the approved marketing templates of a WhatsApp number,
// read from Meta each time the frontend asks (ADR 0078).
func (h *Handlers) SiteIntegrationsListWhatsAppTemplates(ctx context.Context, params siteapi.SiteIntegrationsListWhatsAppTemplatesParams) (*siteapi.WhatsAppTemplateList, error) {
	templates, err := h.Outbound.OfferedWhatsAppTemplates(ctx, workspaceScope(ctx), resources.EntityKey(params.IntegrationID))
	if err != nil {
		return nil, err
	}
	return mapper.WhatsAppTemplatesListPage(pagination.Whole(templates)), nil
}

// SiteIntegrationsTestSendWhatsApp sends a template message to the number the author types.
func (h *Handlers) SiteIntegrationsTestSendWhatsApp(ctx context.Context, req *siteapi.TestSendWhatsAppInput, params siteapi.SiteIntegrationsTestSendWhatsAppParams) error {
	in := inputs.SendWhatsAppTest(req)
	in.IntegrationID = new(resources.EntityKey(params.IntegrationID))
	return h.Outbound.SendWhatsAppTest(ctx, workspaceScope(ctx), in)
}

// SiteWhatsAppPreviewCreate renders the values of an unsaved WhatsApp message for a sample Contact,
// for its editor's Preview (ADR 0210). It writes nothing.
func (h *Handlers) SiteWhatsAppPreviewCreate(_ context.Context, req *siteapi.SitePreviewWhatsAppInput, _ siteapi.SiteWhatsAppPreviewCreateParams) (*siteapi.SitePreviewWhatsAppResult, error) {
	preview, err := h.Outbound.PreviewWhatsApp(inputs.WhatsAppContent(req.Content))
	if err != nil {
		return nil, err
	}
	return new(mapper.WhatsAppPreviewToResult(preview)), nil
}
