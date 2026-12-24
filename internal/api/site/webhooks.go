package site

import (
	"context"

	"github.com/getsphericon/sphericon/internal/api/site/resources"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/api/problem/response"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/webhookendpoints"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

func (h *Handlers) SiteWebhooksList(ctx context.Context, params siteapi.SiteWebhooksListParams) (*siteapi.SiteWebhooksListOK, error) {
	scoped := workspaceScope(ctx)

	page, err := h.Webhooks.List(ctx, scoped, pagination.ParamsOf(params.Page, params.PageSize), params.Search.Or(""))
	if err != nil {
		return nil, err
	}
	listed, err := page.MapErr(mapper.WebhookEndpointToResource)
	if err != nil {
		return nil, err
	}
	return mapper.WebhooksListPage(listed), nil
}

func (h *Handlers) SiteWebhooksCreate(ctx context.Context, req *siteapi.CreateWebhookInput, _ siteapi.SiteWebhooksCreateParams) (*siteapi.SiteWebhookEndpointResource, error) {
	scoped := workspaceScope(ctx)

	in := inputs.WebhookCreate(req)
	in.Authority = webhookAuthority(ctx)
	e, err := h.WebhookEditing.Create(ctx, scoped, in)
	if err != nil {
		return nil, err
	}
	return response.Answered(mapper.WebhookEndpointToResource(e))
}

func (h *Handlers) SiteWebhooksGet(ctx context.Context, params siteapi.SiteWebhooksGetParams) (*siteapi.SiteWebhookEndpointResource, error) {
	scoped := workspaceScope(ctx)

	id := resources.EntityKey(params.WebhookID)
	e, err := h.Webhooks.Get(ctx, scoped, id)
	if err != nil {
		return nil, err
	}
	return response.Answered(mapper.WebhookEndpointToResource(e))
}

func (h *Handlers) SiteWebhooksUpdate(ctx context.Context, req *siteapi.SiteUpdateWebhookInput, params siteapi.SiteWebhooksUpdateParams) (*siteapi.SiteWebhookEndpointResource, error) {
	scoped := workspaceScope(ctx)

	id := resources.EntityKey(params.WebhookID)

	in := inputs.WebhookUpdate(req)
	in.Authority = webhookAuthority(ctx)
	e, err := h.WebhookEditing.Update(ctx, scoped, id, in)
	if err != nil {
		return nil, err
	}
	return response.Answered(mapper.WebhookEndpointToResource(e))
}

func (h *Handlers) SiteWebhooksDelete(ctx context.Context, params siteapi.SiteWebhooksDeleteParams) error {
	scoped := workspaceScope(ctx)

	id := resources.EntityKey(params.WebhookID)
	return h.Webhooks.Delete(ctx, scoped, id)
}

// webhookAuthority is what the caller's Role lets an endpoint they save receive.
func webhookAuthority(ctx context.Context) webhookendpoints.Authority {
	needs := func(p memberships.Permission) func() error {
		return func() error { return memberships.Require(callerOf(ctx).Role(), p) }
	}
	return webhookendpoints.Authority{Suppressions: needs(memberships.PermSuppressionsManage), Audit: needs(memberships.PermAuditRead)}
}
