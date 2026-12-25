package external

import (
	"context"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/api/external/resources"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

// EmailsSend is the transactional send surface (ADR 0005). The whole operation is the Outbound send
// module's (SendTransactional); this handler only unpacks the request, calls it and renders its
// result as the HTTP contract; a request the module refuses is its error. The optional
// Idempotency-Key is kept before the handler runs (Idempotency, ADR 0222): a repeat never reaches it.
func (h *Handlers) EmailsSend(ctx context.Context, req *externalapi.SendTransactionalEmailInput, _ externalapi.EmailsSendParams) (*externalapi.MessageResource, error) {
	in := inputs.TransactionalRequest(req)
	msg, err := h.Outbound.SendTransactional(ctx, auth.TokenScoped(ctx), in)
	if err != nil {
		return nil, err
	}
	return new(mapper.MessageToResource(msg)), nil
}

// MessagesList lists the Workspace's messages of every kind and Channel, newest first, narrowed by the
// request's filters.
func (h *Handlers) MessagesList(ctx context.Context, params externalapi.MessagesListParams) (*externalapi.MessagePage, error) {
	page, err := h.Outbound.List(ctx, auth.TokenScoped(ctx), pagination.ParamsOf(params.Page, params.PageSize), inputs.MessagesListFilter(params))
	if err != nil {
		return nil, err
	}
	return mapper.MessagePage(page), nil
}

// MessagesListForContact lists what the Workspace sent, or decided not to send, to one Contact.
func (h *Handlers) MessagesListForContact(ctx context.Context, params externalapi.MessagesListForContactParams) (*externalapi.MessagePage, error) {
	page, err := h.Outbound.ForContact(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ContactID), pagination.ParamsOf(params.Page, params.PageSize))
	if err != nil {
		return nil, err
	}
	return mapper.MessagePage(page), nil
}

// MessagesGet reads a Message with the status its delivery has reached; a Message of another
// Workspace is not found.
func (h *Handlers) MessagesGet(ctx context.Context, params externalapi.MessagesGetParams) (*externalapi.MessageResource, error) {
	msg, err := h.Outbound.Message(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.MessageID))
	if err != nil {
		return nil, err
	}
	return new(mapper.MessageToResource(msg)), nil
}
