package site

import (
	"context"

	"github.com/getsphericon/sphericon/internal/api/site/resources"

	siteapi "github.com/getsphericon/sphericon/gen/site"
)

// SiteWebhooksRegenerateSecret replaces the endpoint's signing secret and returns the
// endpoint with the new one.
func (h *Handlers) SiteWebhooksRegenerateSecret(ctx context.Context, params siteapi.SiteWebhooksRegenerateSecretParams) (*siteapi.SiteWebhookEndpointResource, error) {
	scoped := workspaceScope(ctx)
	e, err := h.Webhooks.RegenerateSecret(ctx, scoped, resources.EntityKey(params.WebhookId))
	if err != nil {
		return nil, err
	}
	resource, err := webhookResource(e)
	if err != nil {
		return nil, err
	}
	return &resource, nil
}

// SiteWebhooksTest sends a sample event to the endpoint and returns what the receiver
// answered, at once.
func (h *Handlers) SiteWebhooksTest(ctx context.Context, req *siteapi.TestWebhookInput, params siteapi.SiteWebhooksTestParams) (*siteapi.WebhookTestResult, error) {
	scoped := workspaceScope(ctx)
	in := inputs.WebhookTest(req)
	in.AuthorizeSuppressions = func() error { return requireSuppressionSubscription(ctx) }
	res, err := h.Webhooks.TestSend(ctx, scoped, resources.EntityKey(params.WebhookId), in)
	if err != nil {
		return nil, err
	}
	return new(mapper.WebhookTestResultToResource(res)), nil
}
