package site

import (
	"context"

	"github.com/getsphericon/sphericon/internal/api/site/resources"
	"github.com/getsphericon/sphericon/internal/kernel/convert"

	siteapi "github.com/getsphericon/sphericon/gen/site"
)

// SiteWhatsAppCreateStartLink issues the Contact's WhatsApp start link to the named number or the default one.
func (h *Handlers) SiteWhatsAppCreateStartLink(ctx context.Context, req *siteapi.IssueWhatsAppStartLinkInput, params siteapi.SiteWhatsAppCreateStartLinkParams) (*siteapi.WhatsAppStartLinkResource, error) {
	link, err := h.StartLinks.IssueWhatsAppStartLink(ctx, workspaceScope(ctx), resources.EntityKey(params.ContactID), convert.KeyPtr[siteapi.EntityID](req.IntegrationID))
	if err != nil {
		return nil, err
	}
	return new(mapper.WhatsAppStartLinkToResource(link)), nil
}
