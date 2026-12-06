package external

import (
	"context"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/kernel/channels"
)

// A Telegram Broadcast through Telegram's own endpoints (ADR 0210): each handler builds Telegram's
// domain input and reads the Broadcast on Telegram, so one of another Channel is not found. Telegram
// has no Test send (ADR 0080).

// telegramBroadcast names the Broadcast id as Telegram's endpoints read it: on Telegram.
func telegramBroadcast(id externalapi.EntityId) broadcasts.OnChannel {
	return broadcasts.OnChannel{Channel: channels.Telegram, ID: int64(id)}
}

// BroadcastsTelegramCreate makes a draft Telegram Broadcast.
func (h *Handlers) BroadcastsTelegramCreate(ctx context.Context, req *externalapi.CreateTelegramBroadcastInput) (*externalapi.TelegramBroadcastResource, error) {
	b, err := h.broadcasts.Create(ctx, auth.TokenScoped(ctx), inputs.TelegramBroadcastCreate(req))
	if err != nil {
		return nil, err
	}
	res := mapper.TelegramBroadcastToResource(b)
	return &res, nil
}

// BroadcastsTelegramGet reads a Telegram Broadcast.
func (h *Handlers) BroadcastsTelegramGet(ctx context.Context, params externalapi.BroadcastsTelegramGetParams) (*externalapi.TelegramBroadcastResource, error) {
	b, err := h.broadcasts.GetOn(ctx, auth.TokenScoped(ctx), telegramBroadcast(params.ID))
	if err != nil {
		return nil, err
	}
	res := mapper.TelegramBroadcastToResource(b)
	return &res, nil
}

// BroadcastsTelegramUpdate applies a merge patch to a draft Telegram Broadcast (ADR 0119).
func (h *Handlers) BroadcastsTelegramUpdate(ctx context.Context, req *externalapi.UpdateTelegramBroadcastInput, params externalapi.BroadcastsTelegramUpdateParams) (*externalapi.TelegramBroadcastResource, error) {
	b, err := h.broadcasts.UpdateOn(ctx, auth.TokenScoped(ctx), telegramBroadcast(params.ID), inputs.TelegramBroadcastUpdate(req))
	if err != nil {
		return nil, err
	}
	res := mapper.TelegramBroadcastToResource(b)
	return &res, nil
}
