package external

import (
	"context"

	"github.com/getsphericon/sphericon/internal/api/external/resources"
	"github.com/getsphericon/sphericon/internal/kernel/convert"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/auth"
)

// WhatsAppStartLinksIssue issues the Contact's WhatsApp start link to the named number or the default one.
func (h *Handlers) WhatsAppStartLinksIssue(ctx context.Context, req *externalapi.IssueWhatsAppStartLinkInput, params externalapi.WhatsAppStartLinksIssueParams) (*externalapi.WhatsAppStartLinkResource, error) {
	link, err := h.StartLinks.IssueWhatsAppStartLink(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ContactID), convert.KeyPtr[externalapi.EntityID](req.IntegrationID))
	if err != nil {
		return nil, err
	}
	return new(mapper.WhatsAppStartLinkToResource(link)), nil
}
