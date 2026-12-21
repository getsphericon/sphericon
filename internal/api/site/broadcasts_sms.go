package site

import (
	"context"

	"github.com/getsphericon/sphericon/internal/api/site/resources"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// An SMS Broadcast through SMS's own endpoints (ADR 0210): each handler builds SMS's domain input
// and reads the Broadcast on SMS, so one of another Channel is not found.

// smsBroadcastResource maps an SMS Broadcast's view.
func smsBroadcastResource(v broadcasts.View) *siteapi.SiteSMSBroadcastResource {
	res := mapper.SmsBroadcastToResource(v)
	return &res
}

// SiteSMSBroadcastsCreate makes a draft SMS Broadcast.
func (h *Handlers) SiteSMSBroadcastsCreate(ctx context.Context, req *siteapi.SiteCreateSMSBroadcastInput, _ siteapi.SiteSMSBroadcastsCreateParams) (*siteapi.SiteSMSBroadcastResource, error) {
	v, err := h.BroadcastViews.CreateRead(ctx, workspaceScope(ctx), inputs.SmsBroadcastCreate(req))
	if err != nil {
		return nil, err
	}
	return smsBroadcastResource(v), nil
}

// SiteSMSBroadcastsGet reads an SMS Broadcast.
func (h *Handlers) SiteSMSBroadcastsGet(ctx context.Context, params siteapi.SiteSMSBroadcastsGetParams) (*siteapi.SiteSMSBroadcastResource, error) {
	v, err := h.BroadcastViews.GetOn(ctx, workspaceScope(ctx), onChannel(channels.SMS, params.BroadcastID))
	if err != nil {
		return nil, err
	}
	return smsBroadcastResource(v), nil
}

// SiteSMSBroadcastsUpdate saves a draft SMS Broadcast whole (ADR 0203).
func (h *Handlers) SiteSMSBroadcastsUpdate(ctx context.Context, req *siteapi.SiteUpdateSMSBroadcastInput, params siteapi.SiteSMSBroadcastsUpdateParams) (*siteapi.SiteSMSBroadcastResource, error) {
	v, err := h.BroadcastViews.UpdateOn(ctx, workspaceScope(ctx), onChannel(channels.SMS, params.BroadcastID), inputs.SmsBroadcastUpdate(req))
	if err != nil {
		return nil, err
	}
	return smsBroadcastResource(v), nil
}

// SiteSMSBroadcastsTestSend sends an SMS Broadcast's rendered text to the number the author types:
// no recipient rows, no tracking, never the audience.
func (h *Handlers) SiteSMSBroadcastsTestSend(ctx context.Context, req *siteapi.SiteTestSendSMSBroadcastInput, params siteapi.SiteSMSBroadcastsTestSendParams) error {
	return h.Broadcasts.SendSMSTest(ctx, workspaceScope(ctx), resources.EntityKey(params.BroadcastID), inputs.SMSTestAddress(req))
}
