package site

import (
	"context"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/api/site/resources"
)

// SiteEmailPreviewCreate renders a message's unsaved content on email for its editor's Preview: the
// body a save of the same content would store (ADR 0218), shown as a send renders it (ADR 0256): the
// footer, the wrapped links and the pixel, every token inert. It writes nothing.
func (h *Handlers) SiteEmailPreviewCreate(ctx context.Context, req *siteapi.SitePreviewEmailInput, _ siteapi.SiteEmailPreviewCreateParams) (*siteapi.SitePreviewEmailResult, error) {
	body, err := h.Outbound.PreviewEmail(ctx, workspaceScope(ctx), inputs.EmailPreview(req))
	if err != nil {
		return nil, err
	}
	return new(mapper.EmailPreviewToResult(resources.EmailPreview{Body: body})), nil
}
