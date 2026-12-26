package external

import (
	"context"

	"github.com/samber/lo"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/api/external/resources"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
)

// IntegrationWhatsAppListTemplates is the approved marketing templates of a WhatsApp number, read
// from Meta on each call (ADR 0078).
func (h *Handlers) IntegrationWhatsAppListTemplates(ctx context.Context, params externalapi.IntegrationWhatsAppListTemplatesParams) (*externalapi.WhatsAppTemplateList, error) {
	templates, err := h.Outbound.WhatsAppTemplates(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.IntegrationID))
	if err != nil {
		return nil, err
	}
	return &externalapi.WhatsAppTemplateList{Items: lo.FilterMap(templates, func(t messaging.WhatsAppTemplate, _ int) (externalapi.WhatsAppTemplate, bool) {
		return mapper.WhatsAppTemplateToResource(t), t.Offered()
	})}, nil
}

// IntegrationWhatsAppTestSend sends a template message to the number given. An Agent connection
// without mcp:send sends none (ADR 0132).
func (h *Handlers) IntegrationWhatsAppTestSend(ctx context.Context, req *externalapi.TestSendWhatsAppInput, params externalapi.IntegrationWhatsAppTestSendParams) error {
	to := inputs.WhatsAppTestAddress(req)
	to.EmailOnly = auth.SendLocked(auth.GetTokenAuth(ctx))
	id := resources.EntityKey(params.IntegrationID)
	return h.Outbound.SendWhatsAppTest(ctx, auth.TokenScoped(ctx), inputs.WhatsAppContent(req.Content), to, &id)
}
