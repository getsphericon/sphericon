package site

import (
	"context"

	"github.com/getsphericon/sphericon/internal/api/site/resources"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/webhookendpoints"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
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

// SiteWebhookAttemptsList pages an endpoint's attempts, newest first, of the outcome when one is
// given (ADR 0345).
func (h *Handlers) SiteWebhookAttemptsList(ctx context.Context, params siteapi.SiteWebhookAttemptsListParams) (*siteapi.SiteWebhookAttemptsListOK, error) {
	var outcome *webhookendpoints.AttemptOutcome
	if filter, ok := params.Outcome.Get(); ok {
		outcome = new(webhookendpoints.AttemptOutcome(filter))
	}
	page, err := h.Webhooks.Attempts(ctx, workspaceScope(ctx), resources.EntityKey(params.WebhookID), outcome, pagination.ParamsOf(params.Page, params.PageSize))
	if err != nil {
		return nil, err
	}
	return mapper.WebhookAttemptsListPage(page), nil
}

// SiteWebhookRedeliveriesCreate queues a kept delivery to be sent again (ADR 0345): `202`, and the
// attempt shows in the endpoint's attempt list once it is made.
func (h *Handlers) SiteWebhookRedeliveriesCreate(ctx context.Context, req *siteapi.SiteRedeliverWebhookInput, params siteapi.SiteWebhookRedeliveriesCreateParams) (*siteapi.SiteWebhookRedeliveryResponse, error) {
	if err := h.Webhooks.RequestRedelivery(ctx, workspaceScope(ctx), resources.EntityKey(params.WebhookID), req.DeliveryID); err != nil {
		return nil, err
	}
	return &siteapi.SiteWebhookRedeliveryResponse{DeliveryID: req.DeliveryID}, nil
}
