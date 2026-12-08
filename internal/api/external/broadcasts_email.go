package external

import (
	"context"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/kernel/channels"
)

// An email Broadcast through email's own endpoints (ADR 0210): each handler builds email's domain
// input and reads the Broadcast on email, so one of another Channel is not found.

// emailBroadcast names the Broadcast id as email's endpoints read it: on email.
func emailBroadcast(id externalapi.EntityId) broadcasts.OnChannel {
	return broadcasts.OnChannel{Channel: channels.Email, ID: int64(id)}
}

// BroadcastsEmailCreate makes a draft email Broadcast.
func (h *Handlers) BroadcastsEmailCreate(ctx context.Context, req *externalapi.CreateEmailBroadcastInput) (*externalapi.EmailBroadcastResource, error) {
	b, err := h.broadcasts.Create(ctx, auth.TokenScoped(ctx), inputs.EmailBroadcastCreate(req))
	if err != nil {
		return nil, err
	}
	res := mapper.EmailBroadcastToResource(b)
	return &res, nil
}

// BroadcastsEmailGet reads an email Broadcast.
func (h *Handlers) BroadcastsEmailGet(ctx context.Context, params externalapi.BroadcastsEmailGetParams) (*externalapi.EmailBroadcastResource, error) {
	b, err := h.broadcasts.GetOn(ctx, auth.TokenScoped(ctx), emailBroadcast(params.ID))
	if err != nil {
		return nil, err
	}
	res := mapper.EmailBroadcastToResource(b)
	return &res, nil
}

// BroadcastsEmailUpdate applies a merge patch to a draft email Broadcast (ADR 0119).
func (h *Handlers) BroadcastsEmailUpdate(ctx context.Context, req *externalapi.UpdateEmailBroadcastInput, params externalapi.BroadcastsEmailUpdateParams) (*externalapi.EmailBroadcastResource, error) {
	b, err := h.broadcasts.UpdateOn(ctx, auth.TokenScoped(ctx), emailBroadcast(params.ID), inputs.EmailBroadcastUpdate(req))
	if err != nil {
		return nil, err
	}
	res := mapper.EmailBroadcastToResource(b)
	return &res, nil
}

// BroadcastsEmailTestSend renders an email Broadcast with sample merge data and sends it to one
// address: no recipient rows, no tracking, never the audience. A token is no User, so the Test send
// never goes from the System sender. An Agent connection without mcp:send sends it only to its User's
// address (ADR 0132): the test is for the author to see the mail, not a way past the send lock. It
// answers the address the preview went out from and whether a Test inbox captured it.
func (h *Handlers) BroadcastsEmailTestSend(ctx context.Context, req *externalapi.TestSendEmailBroadcastInput, params externalapi.BroadcastsEmailTestSendParams) (*externalapi.TestSendEmailBroadcastResult, error) {
	to := inputs.EmailTestAddress(req)
	if a := auth.GetTokenAuth(ctx); auth.SendLocked(a) {
		to.OnlyTo = a.Membership.Edges.User.Email
	}
	res, err := h.broadcasts.SendEmailTest(ctx, auth.TokenScoped(ctx), int64(params.ID), to)
	if err != nil {
		return nil, err
	}
	out := mapper.EmailTestSendResultToResource(res)
	return &out, nil
}
