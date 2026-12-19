package external

import (
	"context"

	"github.com/getsphericon/sphericon/internal/api/external/resources"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/webhookendpoints"
)

// WebhooksRegenerateSecret replaces the endpoint's signing secret. The new secret is
// not part of the response: the external API never returns it.
func (h *Handlers) WebhooksRegenerateSecret(ctx context.Context, params externalapi.WebhooksRegenerateSecretParams) (*externalapi.WebhooksGetOKHeaders, error) {
	e, err := h.Webhooks.RegenerateSecret(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ID))
	if err != nil {
		return nil, err
	}
	resource, err := webhookResource(e)
	if err != nil {
		return nil, err
	}
	read := mapper.WebhookETagged(resource)
	return &read, nil
}

// WebhooksTest sends a sample event to the endpoint and returns what the receiver
// answered; the endpoint's failure state is not touched.
func (h *Handlers) WebhooksTest(ctx context.Context, req *externalapi.TestWebhookInput, params externalapi.WebhooksTestParams) (*externalapi.WebhookTestResult, error) {
	eventType := resources.WebhookEventType(req.EventType)
	if webhookendpoints.IsSuppressionAction(eventType) {
		if err := requireSuppressionSubscription(ctx); err != nil {
			return nil, err
		}
	}
	res, err := h.Webhooks.TestSend(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ID), eventType)
	if err != nil {
		return nil, err
	}
	return new(mapper.WebhookTestResultToResource(res)), nil
}
