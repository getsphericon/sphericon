package site

import (
	"context"
	"github.com/getsphericon/sphericon/internal/api/site/resources"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/kernel/channels"
	"github.com/getsphericon/sphericon/internal/kernel/convert"
)

// An email Broadcast through email's own endpoints (ADR 0210): each handler builds email's domain
// input and reads the Broadcast on email, so one of another Channel is not found.

// emailBroadcastResource maps an email Broadcast's view and attaches what the converter cannot see:
// its figures, its progress while it is sending (ADR 0023) and the lint warnings of a draft
// (ADR 0040).
func emailBroadcastResource(v broadcasts.View) *siteapi.SiteEmailBroadcastResource {
	res := mapper.EmailBroadcastToResource(v.Broadcast)
	res.Stats = mapper.EmailBroadcastFiguresToResource(v.DetailFigures())
	res.Progress = convert.NilVia[siteapi.NilSiteBroadcastProgress](v.Progress, mapper.BroadcastProgressToResource)
	res.Warnings = mapper.LintFindingsToResource(v.Warnings)
	return &res
}

// emailBroadcast names the Broadcast id as email's endpoints read it: on email.
func emailBroadcast(id siteapi.EntityId) broadcasts.OnChannel {
	return broadcasts.OnChannel{Channel: channels.Email, ID: resources.EntityKey(id)}
}

// SiteEmailBroadcastsCreate makes a draft email Broadcast.
func (h *Handlers) SiteEmailBroadcastsCreate(ctx context.Context, req *siteapi.SiteCreateEmailBroadcastInput, _ siteapi.SiteEmailBroadcastsCreateParams) (*siteapi.SiteEmailBroadcastResource, error) {
	v, err := h.broadcastViews.CreateRead(ctx, workspaceScope(ctx), inputs.EmailBroadcastCreate(req))
	if err != nil {
		return nil, err
	}
	return emailBroadcastResource(v), nil
}

// SiteEmailBroadcastsGet reads an email Broadcast.
func (h *Handlers) SiteEmailBroadcastsGet(ctx context.Context, params siteapi.SiteEmailBroadcastsGetParams) (*siteapi.SiteEmailBroadcastResource, error) {
	v, err := h.broadcastViews.GetOn(ctx, workspaceScope(ctx), emailBroadcast(params.ID))
	if err != nil {
		return nil, err
	}
	return emailBroadcastResource(v), nil
}

// SiteEmailBroadcastsUpdate saves a draft email Broadcast whole (ADR 0203).
func (h *Handlers) SiteEmailBroadcastsUpdate(ctx context.Context, req *siteapi.SiteUpdateEmailBroadcastInput, params siteapi.SiteEmailBroadcastsUpdateParams) (*siteapi.SiteEmailBroadcastResource, error) {
	v, err := h.broadcastViews.UpdateOn(ctx, workspaceScope(ctx), emailBroadcast(params.ID), inputs.EmailBroadcastUpdate(req))
	if err != nil {
		return nil, err
	}
	return emailBroadcastResource(v), nil
}

// SiteEmailBroadcastsTestSend sends an email Broadcast's rendered preview to the address the author
// types: no recipient rows, no tracking, never the audience.
func (h *Handlers) SiteEmailBroadcastsTestSend(ctx context.Context, req *siteapi.SiteTestSendEmailBroadcastInput, params siteapi.SiteEmailBroadcastsTestSendParams) (*siteapi.TestSendEmailBroadcastResult, error) {
	res, err := h.broadcasts.SendEmailTest(ctx, workspaceScope(ctx), resources.EntityKey(params.ID), inputs.EmailTestAddress(req))
	if err != nil {
		return nil, err
	}
	out := mapper.EmailTestSendResultToResource(res)
	return &out, nil
}
