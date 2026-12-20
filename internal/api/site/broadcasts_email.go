package site

import (
	"context"

	"github.com/getsphericon/sphericon/internal/api/site/resources"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// An email Broadcast through email's own endpoints (ADR 0210): each handler builds email's domain
// input and reads the Broadcast on email, so one of another Channel is not found.

// emailBroadcastResource maps an email Broadcast's view.
func emailBroadcastResource(v broadcasts.View) *siteapi.SiteEmailBroadcastResource {
	res := mapper.EmailBroadcastToResource(v)
	return &res
}

// SiteEmailBroadcastsCreate makes a draft email Broadcast.
func (h *Handlers) SiteEmailBroadcastsCreate(ctx context.Context, req *siteapi.SiteCreateEmailBroadcastInput, _ siteapi.SiteEmailBroadcastsCreateParams) (*siteapi.SiteEmailBroadcastResource, error) {
	v, err := h.BroadcastViews.CreateRead(ctx, workspaceScope(ctx), inputs.EmailBroadcastCreate(req))
	if err != nil {
		return nil, err
	}
	return emailBroadcastResource(v), nil
}

// SiteEmailBroadcastsGet reads an email Broadcast.
func (h *Handlers) SiteEmailBroadcastsGet(ctx context.Context, params siteapi.SiteEmailBroadcastsGetParams) (*siteapi.SiteEmailBroadcastResource, error) {
	v, err := h.BroadcastViews.GetOn(ctx, workspaceScope(ctx), onChannel(channels.Email, params.BroadcastId))
	if err != nil {
		return nil, err
	}
	return emailBroadcastResource(v), nil
}

// SiteEmailBroadcastsUpdate saves a draft email Broadcast whole (ADR 0203).
func (h *Handlers) SiteEmailBroadcastsUpdate(ctx context.Context, req *siteapi.SiteUpdateEmailBroadcastInput, params siteapi.SiteEmailBroadcastsUpdateParams) (*siteapi.SiteEmailBroadcastResource, error) {
	v, err := h.BroadcastViews.UpdateOn(ctx, workspaceScope(ctx), onChannel(channels.Email, params.BroadcastId), inputs.EmailBroadcastUpdate(req))
	if err != nil {
		return nil, err
	}
	return emailBroadcastResource(v), nil
}

// SiteEmailBroadcastsTestSend sends an email Broadcast's rendered preview to the address the author
// types, as the marketing send renders it with inert tokens (ADR 0256): no Outbound message, never
// the audience.
func (h *Handlers) SiteEmailBroadcastsTestSend(ctx context.Context, req *siteapi.SiteTestSendEmailBroadcastInput, params siteapi.SiteEmailBroadcastsTestSendParams) (*siteapi.TestSendEmailBroadcastResult, error) {
	res, err := h.Broadcasts.SendEmailTest(ctx, workspaceScope(ctx), resources.EntityKey(params.BroadcastId), inputs.EmailTestAddress(req))
	if err != nil {
		return nil, err
	}
	return new(mapper.EmailTestSendResultToResource(res)), nil
}
