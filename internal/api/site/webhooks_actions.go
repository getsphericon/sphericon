package site

import (
	"context"
	"github.com/getsphericon/sphericon/internal/api/site/resources"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/kernel/narrow"
)

// SiteWebhooksRegenerateSecret replaces the endpoint's signing secret and returns the
// endpoint with the new one.
func (h *Handlers) SiteWebhooksRegenerateSecret(ctx context.Context, params siteapi.SiteWebhooksRegenerateSecretParams) (*siteapi.SiteWebhookEndpointResource, error) {
	scoped := workspaceScope(ctx)
	e, err := h.Webhooks.RegenerateSecret(ctx, scoped, resources.EntityKey(params.ID))
	if err != nil {
		return nil, err
	}
	res := webhookResource(e)
	return &res, nil
}

// SiteWebhooksTest sends a sample event to the endpoint and returns what the receiver
// answered, at once.
func (h *Handlers) SiteWebhooksTest(ctx context.Context, req *siteapi.TestWebhookInput, params siteapi.SiteWebhooksTestParams) (*siteapi.WebhookTestResult, error) {
	scoped := workspaceScope(ctx)
	res, err := h.Webhooks.TestSend(ctx, scoped, resources.EntityKey(params.ID), req.EventType)
	if err != nil {
		return nil, err
	}
	out := siteapi.WebhookTestResult{Delivered: res.Delivered}
	if res.Status != 0 {
		out.Status = siteapi.NewOptInt32(narrow.Int32(res.Status))
	}
	if res.Kind != "" {
		out.Kind = siteapi.NewOptWebhookErrorKind(mapper.WebhookErrorKindToResource(res.Kind))
	}
	return &out, nil
}
