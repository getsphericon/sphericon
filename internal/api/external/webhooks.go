package external

import (
	"context"

	"github.com/getsphericon/sphericon/internal/api/external/resources"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/webhookendpoints"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

// webhookResource maps the endpoint; the signing secret is deliberately never part of an
// /api response.
func webhookResource(e webhookendpoints.Endpoint) (externalapi.WebhookResource, error) {
	return mapper.WebhookToResource(e.WebhookEndpoint)
}

func (h *Handlers) WebhooksList(ctx context.Context, params externalapi.WebhooksListParams) (externalapi.WebhooksListRes, error) {
	page, err := h.Webhooks.Page(ctx, auth.TokenScoped(ctx), pagination.NewestParamsOf(params.Cursor, params.Limit), "")
	if err != nil {
		return nil, err
	}
	listed, err := page.MapErr(webhookResource)
	if err != nil {
		return nil, err
	}
	return mapper.WebhookList(listed), nil
}

func (h *Handlers) WebhooksCreate(ctx context.Context, req *externalapi.CreateWebhookInput, _ externalapi.WebhooksCreateParams) (externalapi.WebhooksCreateRes, error) {
	// The signing secret is generated server-side and kept sealed; it is shown
	// only in the app, never through /api.
	in := inputs.WebhookCreate(req)
	in.AuthorizeSuppressions = func() error { return requireSuppressionSubscription(ctx) }
	e, err := h.WebhookEditing.Create(ctx, auth.TokenScoped(ctx), in)
	if err != nil {
		return nil, err
	}
	resource, err := webhookResource(e)
	if err != nil {
		return nil, err
	}
	created := mapper.WebhookCreated(resource)
	return &created, nil
}

func (h *Handlers) WebhooksGet(ctx context.Context, params externalapi.WebhooksGetParams) (externalapi.WebhooksGetRes, error) {
	id := resources.EntityKey(params.WebhookID)

	e, err := h.Webhooks.Get(ctx, auth.TokenScoped(ctx), id)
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

func (h *Handlers) WebhooksUpdate(ctx context.Context, req *externalapi.UpdateWebhookInput, params externalapi.WebhooksUpdateParams) (externalapi.WebhooksUpdateRes, error) {
	id := resources.EntityKey(params.WebhookID)

	in, err := inputs.WebhookUpdate(req, params.IfMatch)
	if err != nil {
		return nil, err
	}
	in.AuthorizeSuppressions = func() error { return requireSuppressionSubscription(ctx) }
	e, err := h.WebhookEditing.Update(ctx, auth.TokenScoped(ctx), id, in)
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

func (h *Handlers) WebhooksDelete(ctx context.Context, params externalapi.WebhooksDeleteParams) (externalapi.WebhooksDeleteRes, error) {
	id := resources.EntityKey(params.WebhookID)

	err := h.Webhooks.Delete(ctx, auth.TokenScoped(ctx), id)
	if err != nil {
		return nil, err
	}
	return &externalapi.WebhooksDeleteNoContent{}, nil
}

func requireSuppressionSubscription(ctx context.Context) error {
	return auth.RequireTokenScopes(ctx, apitokens.ScopeSuppressionsWrite)
}
