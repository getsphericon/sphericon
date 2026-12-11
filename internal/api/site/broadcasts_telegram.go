package site

import (
	"context"
	"github.com/getsphericon/sphericon/internal/api/site/resources"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/kernel/channels"
	"github.com/getsphericon/sphericon/internal/kernel/convert"
)

// A Telegram Broadcast through Telegram's own endpoints (ADR 0210): each handler builds Telegram's
// domain input and reads the Broadcast on Telegram, so one of another Channel is not found.
// Telegram has no Test send (ADR 0080).

// telegramBroadcastResource maps a Telegram Broadcast's view and attaches what the converter
// cannot see: its figures and its progress while it is sending (ADR 0023).
func telegramBroadcastResource(v broadcasts.View) *siteapi.SiteTelegramBroadcastResource {
	res := mapper.TelegramBroadcastToResource(v.Broadcast)
	res.Stats = mapper.TelegramBroadcastFiguresToResource(v.DetailFigures())
	res.Progress = convert.NilVia[siteapi.NilSiteBroadcastProgress](v.Progress, mapper.BroadcastProgressToResource)
	return &res
}

// telegramBroadcast names the Broadcast id as Telegram's endpoints read it: on Telegram.
func telegramBroadcast(id siteapi.EntityId) broadcasts.OnChannel {
	return broadcasts.OnChannel{Channel: channels.Telegram, ID: resources.EntityKey(id)}
}

// SiteTelegramBroadcastsCreate makes a draft Telegram Broadcast.
func (h *Handlers) SiteTelegramBroadcastsCreate(ctx context.Context, req *siteapi.SiteCreateTelegramBroadcastInput, _ siteapi.SiteTelegramBroadcastsCreateParams) (*siteapi.SiteTelegramBroadcastResource, error) {
	v, err := h.broadcastViews.CreateRead(ctx, workspaceScope(ctx), inputs.TelegramBroadcastCreate(req))
	if err != nil {
		return nil, err
	}
	return telegramBroadcastResource(v), nil
}

// SiteTelegramBroadcastsGet reads a Telegram Broadcast.
func (h *Handlers) SiteTelegramBroadcastsGet(ctx context.Context, params siteapi.SiteTelegramBroadcastsGetParams) (*siteapi.SiteTelegramBroadcastResource, error) {
	v, err := h.broadcastViews.GetOn(ctx, workspaceScope(ctx), telegramBroadcast(params.ID))
	if err != nil {
		return nil, err
	}
	return telegramBroadcastResource(v), nil
}

// SiteTelegramBroadcastsUpdate saves a draft Telegram Broadcast whole (ADR 0203).
func (h *Handlers) SiteTelegramBroadcastsUpdate(ctx context.Context, req *siteapi.SiteUpdateTelegramBroadcastInput, params siteapi.SiteTelegramBroadcastsUpdateParams) (*siteapi.SiteTelegramBroadcastResource, error) {
	v, err := h.broadcastViews.UpdateOn(ctx, workspaceScope(ctx), telegramBroadcast(params.ID), inputs.TelegramBroadcastUpdate(req))
	if err != nil {
		return nil, err
	}
	return telegramBroadcastResource(v), nil
}
