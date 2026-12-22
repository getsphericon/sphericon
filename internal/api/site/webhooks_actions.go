package site

import (
	"context"

	"github.com/getsphericon/sphericon/internal/api/site/resources"

	siteapi "github.com/getsphericon/sphericon/gen/site"
)

// SiteWebhookSecretRotationsCreate gives the endpoint a new signing secret; the previous one signs
// beside it for 24 hours (ADR 0345). The answer carries the endpoint with the new secret.
func (h *Handlers) SiteWebhookSecretRotationsCreate(ctx context.Context, params siteapi.SiteWebhookSecretRotationsCreateParams) (*siteapi.SiteWebhookSecretRotationResponse, error) {
	rotation, err := h.Webhooks.RotateSecret(ctx, workspaceScope(ctx), resources.EntityKey(params.WebhookID))
	if err != nil {
		return nil, err
	}
	resource, err := webhookResource(rotation.Endpoint)
	if err != nil {
		return nil, err
	}
	return &siteapi.SiteWebhookSecretRotationResponse{
		StartedAt:               siteapi.Timestamp(rotation.StartedAt),
		PreviousSecretExpiresAt: siteapi.Timestamp(rotation.PreviousSecretExpiresAt),
		Webhook:                 resource,
	}, nil
}

// SiteWebhooksTest sends a sample event to the endpoint and returns what the receiver
// answered, at once.
func (h *Handlers) SiteWebhooksTest(ctx context.Context, req *siteapi.TestWebhookInput, params siteapi.SiteWebhooksTestParams) (*siteapi.WebhookTestResult, error) {
	scoped := workspaceScope(ctx)
	in := inputs.WebhookTest(req)
	in.AuthorizeSuppressions = func() error { return requireSuppressionSubscription(ctx) }
	res, err := h.Webhooks.TestSend(ctx, scoped, resources.EntityKey(params.WebhookID), in)
	if err != nil {
		return nil, err
	}
	return new(mapper.WebhookTestResultToResource(res)), nil
}
