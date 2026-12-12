package site

import (
	"context"
	"github.com/getsphericon/sphericon/internal/api/site/resources"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/kernel/channels"
	"github.com/getsphericon/sphericon/internal/kernel/convert"
)

// An SMS Broadcast through SMS's own endpoints (ADR 0210): each handler builds SMS's domain input
// and reads the Broadcast on SMS, so one of another Channel is not found.

// smsBroadcastResource maps an SMS Broadcast's view and attaches what the converter cannot see:
// its figures and its progress while it is sending (ADR 0023).
func smsBroadcastResource(v broadcasts.View) *siteapi.SiteSmsBroadcastResource {
	res := mapper.SmsBroadcastToResource(v.Broadcast)
	res.Stats = mapper.SmsBroadcastFiguresToResource(v.DetailFigures())
	res.Progress = convert.NilVia[siteapi.NilSiteBroadcastProgress](v.Progress, mapper.BroadcastProgressToResource)
	return &res
}

// smsBroadcast names the Broadcast id as SMS's endpoints read it: on SMS.
func smsBroadcast(id siteapi.EntityId) broadcasts.OnChannel {
	return broadcasts.OnChannel{Channel: channels.SMS, ID: resources.EntityKey(id)}
}

// SiteSmsBroadcastsCreate makes a draft SMS Broadcast.
func (h *Handlers) SiteSmsBroadcastsCreate(ctx context.Context, req *siteapi.SiteCreateSmsBroadcastInput, _ siteapi.SiteSmsBroadcastsCreateParams) (*siteapi.SiteSmsBroadcastResource, error) {
	v, err := h.BroadcastViews.CreateRead(ctx, workspaceScope(ctx), inputs.SmsBroadcastCreate(req))
	if err != nil {
		return nil, err
	}
	return smsBroadcastResource(v), nil
}

// SiteSmsBroadcastsGet reads an SMS Broadcast.
func (h *Handlers) SiteSmsBroadcastsGet(ctx context.Context, params siteapi.SiteSmsBroadcastsGetParams) (*siteapi.SiteSmsBroadcastResource, error) {
	v, err := h.BroadcastViews.GetOn(ctx, workspaceScope(ctx), smsBroadcast(params.ID))
	if err != nil {
		return nil, err
	}
	return smsBroadcastResource(v), nil
}

// SiteSmsBroadcastsUpdate saves a draft SMS Broadcast whole (ADR 0203).
func (h *Handlers) SiteSmsBroadcastsUpdate(ctx context.Context, req *siteapi.SiteUpdateSmsBroadcastInput, params siteapi.SiteSmsBroadcastsUpdateParams) (*siteapi.SiteSmsBroadcastResource, error) {
	v, err := h.BroadcastViews.UpdateOn(ctx, workspaceScope(ctx), smsBroadcast(params.ID), inputs.SmsBroadcastUpdate(req))
	if err != nil {
		return nil, err
	}
	return smsBroadcastResource(v), nil
}

// SiteSmsBroadcastsTestSend sends an SMS Broadcast's rendered text to the number the author types:
// no recipient rows, no tracking, never the audience.
func (h *Handlers) SiteSmsBroadcastsTestSend(ctx context.Context, req *siteapi.SiteTestSendSmsBroadcastInput, params siteapi.SiteSmsBroadcastsTestSendParams) error {
	return h.Broadcasts.SendSMSTest(ctx, workspaceScope(ctx), resources.EntityKey(params.ID), inputs.SMSTestAddress(req))
}
