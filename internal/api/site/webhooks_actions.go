package site

import (
	"context"

	"github.com/getsphericon/sphericon/internal/api/site/resources"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/webhookendpoints"
)

// SiteWebhooksRegenerateSecret replaces the endpoint's signing secret and returns the
// endpoint with the new one.
func (h *Handlers) SiteWebhooksRegenerateSecret(ctx context.Context, params siteapi.SiteWebhooksRegenerateSecretParams) (*siteapi.SiteWebhookEndpointResource, error) {
	scoped := workspaceScope(ctx)
	e, err := h.Webhooks.RegenerateSecret(ctx, scoped, resources.EntityKey(params.ID))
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
	eventType := resources.WebhookEventType(req.EventType)
	if webhookendpoints.IsSuppressionAction(eventType) {
		if err := requireSuppressionSubscription(ctx); err != nil {
			return nil, err
		}
	}
	res, err := h.Webhooks.TestSend(ctx, scoped, resources.EntityKey(params.ID), eventType)
	if err != nil {
		return nil, err
	}
	return new(mapper.WebhookTestResultToResource(res)), nil
}
