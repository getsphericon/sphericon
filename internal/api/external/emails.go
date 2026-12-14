package external

import (
	"context"
	"errors"
	"github.com/getsphericon/sphericon/internal/api/external/resources"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/domain/identity/idempotencykeys"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
)

// EmailsSend is the transactional send surface (ADR 0005). The whole operation is the Outbound send
// module's (SendTransactional); this handler only unpacks the request, calls it and renders its
// result as the HTTP contract; a request the module refuses is its error. The optional
// Idempotency-Key is kept before the handler runs (Idempotency, ADR 0222): a repeat never reaches it.
func (h *Handlers) EmailsSend(ctx context.Context, req *externalapi.SendTransactionalEmailInput, _ externalapi.EmailsSendParams) (*externalapi.MessageResource, error) {
	in := inputs.TransactionalRequest(req)
	// A request under an Idempotency-Key is that key row's one send (ADR 0245): a retry finds its message.
	in.OperationID, _ = idempotencykeys.OperationOf(ctx)
	res, err := h.Outbound.SendTransactional(ctx, auth.TokenScoped(ctx), in)
	if err != nil {
		if errors.Is(err, outboundmessages.ErrHeld) {
			// A Hold is reversible: its answer frees the key, so a retry sends once it lifts (ADR 0245).
			freeKey(ctx)
		}
		return nil, err
	}
	resource := mapper.MessageToResource(res.Message)
	return &resource, nil
}

// MessagesGet reads a Message with the status its delivery has reached; a Message of another
// Workspace is not found.
func (h *Handlers) MessagesGet(ctx context.Context, params externalapi.MessagesGetParams) (*externalapi.MessageResource, error) {
	msg, err := h.Outbound.Message(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ID))
	if err != nil {
		return nil, err
	}
	resource := mapper.MessageToResource(msg)
	return &resource, nil
}
