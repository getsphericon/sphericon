package external

import (
	"context"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/kernel/channels"
)

// An SMS Broadcast through SMS's own endpoints (ADR 0210): each handler builds SMS's domain input
// and reads the Broadcast on SMS, so one of another Channel is not found.

// smsBroadcast names the Broadcast id as SMS's endpoints read it: on SMS.
func smsBroadcast(id externalapi.EntityId) broadcasts.OnChannel {
	return broadcasts.OnChannel{Channel: channels.SMS, ID: int64(id)}
}

// BroadcastsSmsCreate makes a draft SMS Broadcast.
func (h *Handlers) BroadcastsSmsCreate(ctx context.Context, req *externalapi.CreateSmsBroadcastInput) (*externalapi.SmsBroadcastResource, error) {
	b, err := h.broadcasts.Create(ctx, auth.TokenScoped(ctx), inputs.SmsBroadcastCreate(req))
	if err != nil {
		return nil, err
	}
	res := mapper.SmsBroadcastToResource(b)
	return &res, nil
}

// BroadcastsSmsGet reads an SMS Broadcast.
func (h *Handlers) BroadcastsSmsGet(ctx context.Context, params externalapi.BroadcastsSmsGetParams) (*externalapi.SmsBroadcastResource, error) {
	b, err := h.broadcasts.GetOn(ctx, auth.TokenScoped(ctx), smsBroadcast(params.ID))
	if err != nil {
		return nil, err
	}
	res := mapper.SmsBroadcastToResource(b)
	return &res, nil
}

// BroadcastsSmsUpdate applies a merge patch to a draft SMS Broadcast (ADR 0119).
func (h *Handlers) BroadcastsSmsUpdate(ctx context.Context, req *externalapi.UpdateSmsBroadcastInput, params externalapi.BroadcastsSmsUpdateParams) (*externalapi.SmsBroadcastResource, error) {
	b, err := h.broadcasts.UpdateOn(ctx, auth.TokenScoped(ctx), smsBroadcast(params.ID), inputs.SmsBroadcastUpdate(req))
	if err != nil {
		return nil, err
	}
	res := mapper.SmsBroadcastToResource(b)
	return &res, nil
}

// BroadcastsSmsTestSend renders an SMS Broadcast with sample merge data and texts it to one number:
// no recipient rows, no tracking, never the audience. An Agent connection without mcp:send sends a Test
// send only to its User's email address, so it texts none (ADR 0132).
func (h *Handlers) BroadcastsSmsTestSend(ctx context.Context, req *externalapi.TestSendSmsBroadcastInput, params externalapi.BroadcastsSmsTestSendParams) error {
	to := inputs.SMSTestAddress(req)
	to.EmailOnly = auth.SendLocked(auth.GetTokenAuth(ctx))
	return h.broadcasts.SendSMSTest(ctx, auth.TokenScoped(ctx), int64(params.ID), to)
}
