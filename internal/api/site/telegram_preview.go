package site

import (
	"context"

	siteapi "github.com/getsphericon/sphericon/gen/site"
)

// SiteTelegramPreviewRender renders a Telegram message's unsaved text for a sample Contact, for its
// editor's Preview (ADR 0210): the text a send of it would go out as. It writes nothing.
func (h *Handlers) SiteTelegramPreviewRender(_ context.Context, req *siteapi.SitePreviewTelegramInput, _ siteapi.SiteTelegramPreviewRenderParams) (*siteapi.SitePreviewTelegramResult, error) {
	preview, err := h.outbound.PreviewTelegram(req.Text)
	if err != nil {
		return nil, err
	}
	return &siteapi.SitePreviewTelegramResult{Text: preview.Text}, nil
}
