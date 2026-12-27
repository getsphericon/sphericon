package site

import (
	"context"
	"github.com/getsphericon/sphericon/internal/api/site/resources"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// A WhatsApp Broadcast through WhatsApp's own endpoints (ADR 0210), as SMS's. Its Test send is the
// Integration's (SiteIntegrationsTestSendWhatsApp).

// SiteWhatsAppBroadcastsCreate makes a draft WhatsApp Broadcast.
func (h *Handlers) SiteWhatsAppBroadcastsCreate(ctx context.Context, req *siteapi.SiteCreateWhatsAppBroadcastInput, _ siteapi.SiteWhatsAppBroadcastsCreateParams) (*siteapi.SiteWhatsAppBroadcastResource, error) {
	v, err := h.BroadcastViews.CreateRead(ctx, workspaceScope(ctx), inputs.WhatsAppBroadcastCreate(req))
	if err != nil {
		return nil, err
	}
	return new(mapper.WhatsAppBroadcastToResource(v)), nil
}

// SiteWhatsAppBroadcastsGet reads a WhatsApp Broadcast.
func (h *Handlers) SiteWhatsAppBroadcastsGet(ctx context.Context, params siteapi.SiteWhatsAppBroadcastsGetParams) (*siteapi.SiteWhatsAppBroadcastResource, error) {
	v, err := h.BroadcastViews.GetOn(ctx, workspaceScope(ctx), onChannel(channels.WhatsApp, params.BroadcastID))
	if err != nil {
		return nil, err
	}
	return new(mapper.WhatsAppBroadcastToResource(v)), nil
}

// SiteWhatsAppBroadcastsUpdate saves a draft WhatsApp Broadcast whole (ADR 0203).
func (h *Handlers) SiteWhatsAppBroadcastsUpdate(ctx context.Context, req *siteapi.SiteUpdateWhatsAppBroadcastInput, params siteapi.SiteWhatsAppBroadcastsUpdateParams) (*siteapi.SiteWhatsAppBroadcastResource, error) {
	v, err := h.BroadcastViews.UpdateOn(ctx, workspaceScope(ctx), onChannel(channels.WhatsApp, params.BroadcastID), inputs.WhatsAppBroadcastUpdate(req))
	if err != nil {
		return nil, err
	}
	return new(mapper.WhatsAppBroadcastToResource(v)), nil
}

// SiteWhatsAppBroadcastsReplaceTemplate picks another template for a Broadcast held for its template.
func (h *Handlers) SiteWhatsAppBroadcastsReplaceTemplate(ctx context.Context, req *siteapi.SiteReplaceWhatsAppTemplateInput, params siteapi.SiteWhatsAppBroadcastsReplaceTemplateParams) (*siteapi.SiteWhatsAppBroadcastResource, error) {
	v, err := h.BroadcastViews.ReplaceTemplate(ctx, workspaceScope(ctx), resources.EntityKey(params.BroadcastID), broadcasts.ReplaceTemplateInput{
		Revision: int64(req.Revision), Content: inputs.WhatsAppContent(req.Content),
	})
	if err != nil {
		return nil, err
	}
	return new(mapper.WhatsAppBroadcastToResource(v)), nil
}
