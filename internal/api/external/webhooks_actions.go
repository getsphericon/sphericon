package external

import (
	"context"
	"github.com/getsphericon/sphericon/internal/api/external/resources"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/kernel/etag"
	"github.com/getsphericon/sphericon/internal/kernel/narrow"
)

// WebhooksRegenerateSecret replaces the endpoint's signing secret. The new secret is
// not part of the response: the external API never returns it.
func (h *Handlers) WebhooksRegenerateSecret(ctx context.Context, params externalapi.WebhooksRegenerateSecretParams) (*externalapi.WebhooksGetOKHeaders, error) {
	e, err := h.webhooks.RegenerateSecret(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ID))
	if err != nil {
		return nil, err
	}
	res := webhookResource(e)
	return &externalapi.WebhooksGetOKHeaders{ETag: etag.Of(int64(res.Revision)), Response: res}, nil
}

// WebhooksTest sends a sample event to the endpoint and returns what the receiver
// answered; the endpoint's failure state is not touched.
func (h *Handlers) WebhooksTest(ctx context.Context, req *externalapi.TestWebhookInput, params externalapi.WebhooksTestParams) (*externalapi.WebhookTestResultHeaders, error) {
	res, err := h.webhooks.TestSend(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ID), req.EventType)
	if err != nil {
		return nil, err
	}
	out := externalapi.WebhookTestResult{Delivered: res.Delivered}
	if res.Status != 0 {
		out.Status = externalapi.NewOptInt32(narrow.Int32(res.Status))
	}
	if res.Kind != "" {
		out.Kind = externalapi.NewOptWebhookErrorKind(mapper.WebhookErrorKindToResource(res.Kind))
	}
	return &externalapi.WebhookTestResultHeaders{Response: out}, nil
}
