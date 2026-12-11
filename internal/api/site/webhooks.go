package site

import (
	"context"
	"github.com/getsphericon/sphericon/internal/api/site/resources"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/webhookendpoints"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

// webhookResource maps the endpoint with its decrypted signing secret, which the
// UI displays for signature verification.
func webhookResource(e webhookendpoints.Endpoint) siteapi.SiteWebhookEndpointResource {
	res := mapper.WebhookEndpointToResource(e.WebhookEndpoint)
	res.Secret = e.Secret
	return res
}

func (h *Handlers) SiteWebhooksList(ctx context.Context, params siteapi.SiteWebhooksListParams) (*siteapi.SiteWebhooksListOK, error) {
	scoped := workspaceScope(ctx)

	page, err := h.webhooks.List(ctx, scoped, pagination.ParamsOf(params.Page, params.PageSize), params.Search.Or(""))
	if err != nil {
		return nil, err
	}
	return mapper.WebhooksListPage(page.Map(webhookResource)), nil
}

func (h *Handlers) SiteWebhooksCreate(ctx context.Context, req *siteapi.CreateWebhookInput, _ siteapi.SiteWebhooksCreateParams) (*siteapi.SiteWebhookEndpointResource, error) {
	scoped := workspaceScope(ctx)

	e, err := h.webhooks.Create(ctx, scoped, inputs.WebhookCreate(req))
	if err != nil {
		return nil, err
	}
	res := webhookResource(e)
	return &res, nil
}

func (h *Handlers) SiteWebhooksGet(ctx context.Context, params siteapi.SiteWebhooksGetParams) (*siteapi.SiteWebhookEndpointResource, error) {
	scoped := workspaceScope(ctx)

	id := resources.EntityKey(params.ID)
	e, err := h.webhooks.GetWithRecentAttempts(ctx, scoped, id)
	if err != nil {
		return nil, err
	}
	res := webhookResource(e)
	res.RecentAttempts = mapper.WebhookAttemptsToResources(e.WebhookEndpoint.Edges.Attempts)
	return &res, nil
}

func (h *Handlers) SiteWebhooksUpdate(ctx context.Context, req *siteapi.SiteUpdateWebhookInput, params siteapi.SiteWebhooksUpdateParams) (*siteapi.SiteWebhookEndpointResource, error) {
	scoped := workspaceScope(ctx)

	id := resources.EntityKey(params.ID)

	e, err := h.webhooks.Update(ctx, scoped, id, inputs.WebhookUpdate(req))
	if err != nil {
		return nil, err
	}
	res := webhookResource(e)
	return &res, nil
}

func (h *Handlers) SiteWebhooksDelete(ctx context.Context, params siteapi.SiteWebhooksDeleteParams) error {
	scoped := workspaceScope(ctx)

	id := resources.EntityKey(params.ID)
	err := h.webhooks.Delete(ctx, scoped, id)
	if err != nil {
		return err
	}
	return nil
}
