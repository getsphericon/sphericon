package site

import (
	"context"

	siteapi "github.com/getsphericon/sphericon/gen/site"
)

// SiteEmailPreviewRender renders a message's unsaved content on email for its editor's Preview: the
// body a save of the same content would store (ADR 0218). It writes nothing.
func (h *Handlers) SiteEmailPreviewRender(ctx context.Context, req *siteapi.SitePreviewEmailInput, _ siteapi.SiteEmailPreviewRenderParams) (*siteapi.SitePreviewEmailResult, error) {
	body, err := h.templates.Preview(ctx, workspaceScope(ctx), inputs.EmailPreview(req))
	if err != nil {
		return nil, err
	}
	return &siteapi.SitePreviewEmailResult{Body: body}, nil
}
