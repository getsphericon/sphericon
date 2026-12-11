package external

import (
	"context"
	"encoding/json"
	"github.com/getsphericon/sphericon/internal/api/external/resources"

	"github.com/go-faster/jx"
	"github.com/samber/lo"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
)

// EmailsSend is the transactional send surface (ADR 0005). The whole operation is the Outbound send
// module's (SendTransactional); this handler only unpacks the request, calls it and renders its
// result as the HTTP contract; a request the module refuses is its error. The optional
// Idempotency-Key is kept before the handler runs (Idempotency, ADR 0222): a repeat never reaches it.
func (h *Handlers) EmailsSend(ctx context.Context, req *externalapi.SendTransactionalEmailInput, _ externalapi.EmailsSendParams) (*externalapi.MessageResourceHeaders, error) {
	res, err := h.outbound.SendTransactional(ctx, auth.TokenScoped(ctx), outboundmessages.TransactionalRequest{
		TemplateID:  resources.EntityKey(req.TemplateId),
		Destination: string(req.Destination),
		Variables:   lo.MapValues(req.Variables.Or(nil), func(v jx.Raw, _ string) json.RawMessage { return json.RawMessage(v) }),
		Track:       req.Track.Or(false),
	})
	if err != nil {
		return nil, err
	}
	resource := mapper.MessageToResource(res.Message)
	return &externalapi.MessageResourceHeaders{Response: resource}, nil
}

// MessagesGet reads a Message with the status its delivery has reached; a Message of another
// Workspace is not found.
func (h *Handlers) MessagesGet(ctx context.Context, params externalapi.MessagesGetParams) (*externalapi.MessageResourceHeaders, error) {
	msg, err := h.outbound.Message(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ID))
	if err != nil {
		return nil, err
	}
	resource := mapper.MessageToResource(msg)
	return &externalapi.MessageResourceHeaders{Response: resource}, nil
}
