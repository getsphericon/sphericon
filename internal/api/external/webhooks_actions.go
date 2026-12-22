package external

import (
	"context"

	"github.com/getsphericon/sphericon/internal/api/external/resources"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/auth"
)

// WebhookSecretRotationsCreate gives the endpoint a new signing secret (ADR 0345): it signs at once
// and is shown here once, and the previous one signs beside it for 24 hours. Hidden from MCP,
// because an agent never handles a signing secret.
func (h *Handlers) WebhookSecretRotationsCreate(ctx context.Context, params externalapi.WebhookSecretRotationsCreateParams) (*externalapi.WebhookSecretRotation, error) {
	rotation, err := h.Webhooks.RotateSecret(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.WebhookID))
	if err != nil {
		return nil, err
	}
	return &externalapi.WebhookSecretRotation{
		StartedAt:               externalapi.Timestamp(rotation.StartedAt),
		PreviousSecretExpiresAt: externalapi.Timestamp(rotation.PreviousSecretExpiresAt),
		Secret:                  rotation.Endpoint.Secret,
	}, nil
}

// WebhooksCreateTestDelivery sends a sample event to the endpoint and returns what the receiver
// answered; the endpoint's failure state is not touched.
func (h *Handlers) WebhooksCreateTestDelivery(ctx context.Context, req *externalapi.TestWebhookInput, params externalapi.WebhooksCreateTestDeliveryParams) (*externalapi.WebhookTestResult, error) {
	in := inputs.WebhookTest(req)
	in.AuthorizeSuppressions = func() error { return requireSuppressionSubscription(ctx) }
	res, err := h.Webhooks.TestSend(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.WebhookID), in)
	if err != nil {
		return nil, err
	}
	return new(mapper.WebhookTestResultToResource(res)), nil
}

// WebhookRedeliveriesCreate queues a kept delivery to be sent again (ADR 0345): `202`, and the
// attempt shows in the endpoint's attempt list once it is made.
func (h *Handlers) WebhookRedeliveriesCreate(ctx context.Context, req *externalapi.RedeliverWebhookInput, params externalapi.WebhookRedeliveriesCreateParams) (*externalapi.WebhookRedelivery, error) {
	if err := h.Webhooks.RequestRedelivery(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.WebhookID), req.DeliveryID); err != nil {
		return nil, err
	}
	return &externalapi.WebhookRedelivery{DeliveryID: req.DeliveryID}, nil
}
