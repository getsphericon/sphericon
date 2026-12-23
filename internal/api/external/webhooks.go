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

func (h *Handlers) WebhooksList(ctx context.Context, params externalapi.WebhooksListParams) (*externalapi.WebhookPage, error) {
	page, err := h.Webhooks.List(ctx, auth.TokenScoped(ctx), pagination.ParamsOf(params.Page, params.PageSize), "")
	if err != nil {
		return nil, err
	}
	listed, err := page.MapErr(webhookResource)
	if err != nil {
		return nil, err
	}
	return mapper.WebhookPage(listed), nil
}

func (h *Handlers) WebhooksCreate(ctx context.Context, req *externalapi.CreateWebhookInput, _ externalapi.WebhooksCreateParams) (*externalapi.WebhookResourceHeaders, error) {
	// The signing secret is generated server-side and kept sealed; it is shown
	// only in the app, never through /api.
	in := inputs.WebhookCreate(req)
	in.Authority = webhookAuthority(ctx)
	e, err := h.WebhookEditing.Create(ctx, auth.TokenScoped(ctx), in)
	if err != nil {
		return nil, err
	}
	resource, err := webhookResource(e)
	if err != nil {
		return nil, err
	}
	return new(mapper.WebhookCreated(resource)), nil
}

func (h *Handlers) WebhooksGet(ctx context.Context, params externalapi.WebhooksGetParams) (*externalapi.WebhooksGetOKHeaders, error) {
	id := resources.EntityKey(params.WebhookID)

	e, err := h.Webhooks.Get(ctx, auth.TokenScoped(ctx), id)
	if err != nil {
		return nil, err
	}
	resource, err := webhookResource(e)
	if err != nil {
		return nil, err
	}
	return new(mapper.WebhookETagged(resource)), nil
}

func (h *Handlers) WebhooksUpdate(ctx context.Context, req *externalapi.UpdateWebhookInput, params externalapi.WebhooksUpdateParams) (*externalapi.WebhooksGetOKHeaders, error) {
	id := resources.EntityKey(params.WebhookID)

	in, err := inputs.WebhookUpdate(req, params.IfMatch)
	if err != nil {
		return nil, err
	}
	in.Authority = webhookAuthority(ctx)
	e, err := h.WebhookEditing.Update(ctx, auth.TokenScoped(ctx), id, in)
	if err != nil {
		return nil, err
	}
	resource, err := webhookResource(e)
	if err != nil {
		return nil, err
	}
	return new(mapper.WebhookETagged(resource)), nil
}

func (h *Handlers) WebhooksDelete(ctx context.Context, params externalapi.WebhooksDeleteParams) error {
	id := resources.EntityKey(params.WebhookID)

	return h.Webhooks.Delete(ctx, auth.TokenScoped(ctx), id)
}

// webhookAuthority is what the scopes of the request's token let an endpoint it saves receive.
func webhookAuthority(ctx context.Context) webhookendpoints.Authority {
	needs := func(scope apitokens.Scope) func() error {
		return func() error { return auth.RequireTokenScopes(ctx, scope) }
	}
	return webhookendpoints.Authority{Suppressions: needs(apitokens.ScopeSuppressionsWrite), Audit: needs(apitokens.ScopeAuditRead)}
}
