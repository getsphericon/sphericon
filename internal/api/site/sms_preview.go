package site

import (
	"context"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
)

// SiteSMSPreviewRender renders an SMS's unsaved text for a sample Contact, for its editor's Preview
// (ADR 0210): the text a send of it would go out as, and its part count. It writes nothing.
func (h *Handlers) SiteSMSPreviewRender(ctx context.Context, req *siteapi.SitePreviewSMSInput, _ siteapi.SiteSMSPreviewRenderParams) (*siteapi.SitePreviewSMSResult, error) {
	preview, err := h.Outbound.PreviewSMS(ctx, workspaceScope(ctx), outboundmessages.SMSContent{Text: req.Text, NoLinkTracking: !req.LinkTracking})
	if err != nil {
		return nil, err
	}
	return new(mapper.SmsPreviewToResult(preview)), nil
}
