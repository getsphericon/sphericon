package site

import (
	"context"

	"github.com/getsphericon/sphericon/internal/api/site/resources"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/webhookendpoints"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

// webhookResource maps the endpoint with its decrypted signing secret.
func webhookResource(e webhookendpoints.Endpoint) (siteapi.SiteWebhookEndpointResource, error) {
	return mapper.WebhookEndpointToResource(e)
}

func (h *Handlers) SiteWebhooksList(ctx context.Context, params siteapi.SiteWebhooksListParams) (*siteapi.SiteWebhooksListOK, error) {
	scoped := workspaceScope(ctx)

	page, err := h.Webhooks.List(ctx, scoped, pagination.ParamsOf(params.Page, params.PageSize), params.Search.Or(""))
	if err != nil {
		return nil, err
	}
	listed, err := page.MapErr(webhookResource)
	if err != nil {
		return nil, err
	}
	return mapper.WebhooksListPage(listed), nil
}

func (h *Handlers) SiteWebhooksCreate(ctx context.Context, req *siteapi.CreateWebhookInput, _ siteapi.SiteWebhooksCreateParams) (*siteapi.SiteWebhookEndpointResource, error) {
	scoped := workspaceScope(ctx)

	in := inputs.WebhookCreate(req)
	in.AuthorizeSuppressions = func() error { return requireSuppressionSubscription(ctx) }
	e, err := h.WebhookEditing.Create(ctx, scoped, in)
	if err != nil {
		return nil, err
	}
	resource, err := webhookResource(e)
	if err != nil {
		return nil, err
	}
	return &resource, nil
}

func (h *Handlers) SiteWebhooksGet(ctx context.Context, params siteapi.SiteWebhooksGetParams) (*siteapi.SiteWebhookEndpointResource, error) {
	scoped := workspaceScope(ctx)

	id := resources.EntityKey(params.WebhookId)
	e, err := h.Webhooks.GetWithRecentAttempts(ctx, scoped, id)
	if err != nil {
		return nil, err
	}
	resource, err := webhookResource(e)
	if err != nil {
		return nil, err
	}
	return &resource, nil
}

func (h *Handlers) SiteWebhooksUpdate(ctx context.Context, req *siteapi.SiteUpdateWebhookInput, params siteapi.SiteWebhooksUpdateParams) (*siteapi.SiteWebhookEndpointResource, error) {
	scoped := workspaceScope(ctx)

	id := resources.EntityKey(params.WebhookId)

	in := inputs.WebhookUpdate(req)
	in.AuthorizeSuppressions = func() error { return requireSuppressionSubscription(ctx) }
	e, err := h.WebhookEditing.Update(ctx, scoped, id, in)
	if err != nil {
		return nil, err
	}
	resource, err := webhookResource(e)
	if err != nil {
		return nil, err
	}
	return &resource, nil
}

func (h *Handlers) SiteWebhooksDelete(ctx context.Context, params siteapi.SiteWebhooksDeleteParams) error {
	scoped := workspaceScope(ctx)

	id := resources.EntityKey(params.WebhookId)
	return h.Webhooks.Delete(ctx, scoped, id)
}

func requireSuppressionSubscription(ctx context.Context) error {
	return memberships.Require(callerOf(ctx).Role(), memberships.PermSuppressionsManage)
}
