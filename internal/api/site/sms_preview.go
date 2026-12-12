package site

import (
	"context"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
)

// SiteSmsPreviewRender renders an SMS's unsaved text for a sample Contact, for its editor's Preview
// (ADR 0210): the text a send of it would go out as, and its part count. It writes nothing.
func (h *Handlers) SiteSmsPreviewRender(ctx context.Context, req *siteapi.SitePreviewSmsInput, _ siteapi.SiteSmsPreviewRenderParams) (*siteapi.SitePreviewSmsResult, error) {
	preview, err := h.Outbound.PreviewSMS(ctx, workspaceScope(ctx), outboundmessages.SMSContent{Text: req.Text, NoLinkTracking: !req.LinkTracking})
	if err != nil {
		return nil, err
	}
	return new(mapper.SmsPreviewToResult(preview)), nil
}
