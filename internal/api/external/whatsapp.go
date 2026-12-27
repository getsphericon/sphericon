package external

import (
	"context"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/api/external/resources"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

// IntegrationWhatsappListTemplates is the approved marketing templates of a WhatsApp number, read
// from Meta on each call (ADR 0078).
func (h *Handlers) IntegrationWhatsappListTemplates(ctx context.Context, params externalapi.IntegrationWhatsappListTemplatesParams) (*externalapi.WhatsAppTemplateList, error) {
	templates, err := h.Outbound.OfferedWhatsAppTemplates(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.IntegrationID))
	if err != nil {
		return nil, err
	}
	return mapper.WhatsAppTemplatesListPage(pagination.Whole(templates)), nil
}

// IntegrationWhatsappTestSend sends a template message to the number given. An Agent connection
// without mcp:send sends none (ADR 0132).
func (h *Handlers) IntegrationWhatsappTestSend(ctx context.Context, req *externalapi.TestSendWhatsAppInput, params externalapi.IntegrationWhatsappTestSendParams) error {
	in := inputs.SendWhatsAppTest(req)
	in.EmailOnly = auth.SendLocked(auth.GetTokenAuth(ctx))
	in.IntegrationID = new(resources.EntityKey(params.IntegrationID))
	return h.Outbound.SendWhatsAppTest(ctx, auth.TokenScoped(ctx), in)
}
