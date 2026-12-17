package site

import (
	"context"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/api/site/resources"
)

func (h *Handlers) SiteConnectionsCatalog(ctx context.Context, _ siteapi.SiteConnectionsCatalogParams) ([]siteapi.ProviderCatalogEntry, error) {
	entries, err := h.ProviderCatalog.Entries(ctx)
	if err != nil {
		return nil, err
	}
	return mapper.ProviderCatalogToResources(entries), nil
}

func (h *Handlers) SiteConnectionsList(ctx context.Context, _ siteapi.SiteConnectionsListParams) ([]siteapi.ConnectionResource, error) {
	rows, err := h.Connections.All(ctx, workspaceScope(ctx))
	if err != nil {
		return nil, err
	}
	return mapper.ConnectionsToResources(rows), nil
}

func (h *Handlers) SiteConnectionsCreate(ctx context.Context, req *siteapi.CreateConnectionInput, _ siteapi.SiteConnectionsCreateParams) (*siteapi.ConnectionResource, error) {
	row, err := h.Connections.Create(ctx, workspaceScope(ctx), inputs.ConnectionCreate(req))
	if err != nil {
		return nil, err
	}
	resource := mapper.ConnectionToResource(row)
	return &resource, nil
}

func (h *Handlers) SiteConnectionsGet(ctx context.Context, params siteapi.SiteConnectionsGetParams) (*siteapi.ConnectionResource, error) {
	row, err := h.Connections.Get(ctx, workspaceScope(ctx), resources.EntityKey(params.ID))
	if err != nil {
		return nil, err
	}
	resource := mapper.ConnectionToResource(row)
	return &resource, nil
}

func (h *Handlers) SiteConnectionsUpdate(ctx context.Context, req *siteapi.UpdateConnectionInput, params siteapi.SiteConnectionsUpdateParams) (*siteapi.ConnectionResource, error) {
	row, err := h.Connections.Update(ctx, workspaceScope(ctx), resources.EntityKey(params.ID), inputs.ConnectionUpdate(req))
	if err != nil {
		return nil, err
	}
	resource := mapper.ConnectionToResource(row)
	return &resource, nil
}

func (h *Handlers) SiteConnectionsSetPause(ctx context.Context, req *siteapi.SetConnectionPauseInput, params siteapi.SiteConnectionsSetPauseParams) (*siteapi.ConnectionResource, error) {
	row, err := h.Connections.SetPaused(ctx, workspaceScope(ctx), resources.EntityKey(params.ID), req.Paused)
	if err != nil {
		return nil, err
	}
	resource := mapper.ConnectionToResource(row)
	return &resource, nil
}

func (h *Handlers) SiteConnectionsDependencies(ctx context.Context, params siteapi.SiteConnectionsDependenciesParams) (*siteapi.ConnectionDependencies, error) {
	uses, err := h.Connections.Dependencies(ctx, workspaceScope(ctx), resources.EntityKey(params.ID))
	if err != nil {
		return nil, err
	}
	return mapper.ConnectionDependenciesToResource(uses), nil
}

func (h *Handlers) SiteConnectionsDelete(ctx context.Context, params siteapi.SiteConnectionsDeleteParams) error {
	return h.Connections.Delete(ctx, workspaceScope(ctx), resources.EntityKey(params.ID))
}

func (h *Handlers) SiteConnectionsSenderOptions(ctx context.Context, req *siteapi.ConnectionOptionsInput, params siteapi.SiteConnectionsSenderOptionsParams) (*siteapi.ConnectionOptionsPage, error) {
	in := inputs.ConnectionOptions(req)
	page, err := h.Connections.SenderOptions(ctx, workspaceScope(ctx), resources.EntityKey(params.ID), in)
	if err != nil {
		return nil, err
	}
	resource := mapper.OptionPageToResource(page)
	return &resource, nil
}

func (h *Handlers) SiteConnectionsCheck(ctx context.Context, params siteapi.SiteConnectionsCheckParams) (*siteapi.ConnectionCheck, error) {
	report, err := h.Connections.Check(ctx, workspaceScope(ctx), resources.EntityKey(params.ID))
	if err != nil {
		return nil, err
	}
	return mapper.ConnectionCheckReport(report), nil
}

func (h *Handlers) SiteConnectionsStartOAuth(ctx context.Context, req *siteapi.SiteStartConnectionOAuthInput, _ siteapi.SiteConnectionsStartOAuthParams) (*siteapi.SiteConnectionOAuthRedirect, error) {
	redirect, err := h.Connections.StartOAuth(ctx, workspaceScope(ctx), inputs.ConnectionOAuth(req))
	if err != nil {
		return nil, err
	}
	return &siteapi.SiteConnectionOAuthRedirect{AuthorizationUrl: redirect}, nil
}

func (h *Handlers) SiteConnectionsCompleteOAuth(ctx context.Context, req *siteapi.SiteCompleteConnectionOAuthInput, _ siteapi.SiteConnectionsCompleteOAuthParams) (*siteapi.ConnectionResource, error) {
	row, err := h.Connections.CompleteOAuth(ctx, workspaceScope(ctx), req.CallbackQuery)
	if err != nil {
		return nil, err
	}
	resource := mapper.ConnectionToResource(row)
	return &resource, nil
}

func (h *Handlers) SiteConnectionsRevokeOAuth(ctx context.Context, params siteapi.SiteConnectionsRevokeOAuthParams) error {
	return h.Connections.RevokeOAuth(ctx, workspaceScope(ctx), resources.EntityKey(params.ID))
}

func (h *Handlers) SiteConnectionsSetOrderSubscription(ctx context.Context, req *siteapi.SetOrderSubscriptionInput, params siteapi.SiteConnectionsSetOrderSubscriptionParams) (*siteapi.ConnectionResource, error) {
	in := inputs.OrderSubscription(req)
	in.Origin = h.AppURL
	row, err := h.Connections.SetOrderSubscription(ctx, workspaceScope(ctx), resources.EntityKey(params.ID), in)
	if err != nil {
		return nil, err
	}
	result := mapper.ConnectionToResource(row)
	return &result, nil
}
