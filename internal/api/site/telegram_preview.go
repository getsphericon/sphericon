package site

import (
	"context"

	siteapi "github.com/getsphericon/sphericon/gen/site"
)

// SiteTelegramPreviewCreate renders a Telegram message's unsaved text for a sample Contact, for its
// editor's Preview (ADR 0210): the text a send of it would go out as. It writes nothing.
func (h *Handlers) SiteTelegramPreviewCreate(_ context.Context, req *siteapi.SitePreviewTelegramInput, _ siteapi.SiteTelegramPreviewCreateParams) (*siteapi.SitePreviewTelegramResult, error) {
	preview, err := h.Outbound.PreviewTelegram(req.Text)
	if err != nil {
		return nil, err
	}
	return new(mapper.TelegramPreviewToResult(preview)), nil
}
