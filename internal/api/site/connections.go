package site

import (
	"bytes"
	"context"
	"slices"
	"strings"

	"github.com/getsphericon/sphericon/ent"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/api/site/resources"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
)

func (h *Handlers) SiteConnectionsCatalog(ctx context.Context, _ siteapi.SiteConnectionsCatalogParams) ([]siteapi.SiteProviderCatalogEntry, error) {
	entries, err := h.ProviderCatalog.SetupEntries(ctx, callerOf(ctx).Role())
	if err != nil {
		return nil, err
	}
	return mapper.ProviderCatalogToResources(entries), nil
}

func (h *Handlers) SiteConnectionsLogo(ctx context.Context, params siteapi.SiteConnectionsLogoParams) (siteapi.SiteConnectionsLogoRes, error) {
	data, err := h.ProviderCatalog.Logo(ctx, params.Hash)
	if err != nil {
		return nil, err
	}
	const cache = "private, max-age=86400, immutable"
	etag := `"` + params.Hash + `"`
	for token := range strings.SplitSeq(params.IfNoneMatch.Or(""), ",") {
		value := strings.TrimSpace(token)
		if value == "*" || strings.TrimPrefix(value, "W/") == etag {
			return &siteapi.SiteConnectionsLogoNotModified{CacheControl: cache, ETag: etag}, nil
		}
	}
	return &siteapi.SiteConnectionsLogoOKHeaders{CacheControl: cache, ETag: etag, Response: siteapi.SiteConnectionsLogoOK{Data: bytes.NewReader(data)}}, nil
}

func (h *Handlers) SiteConnectionsList(ctx context.Context, _ siteapi.SiteConnectionsListParams) ([]siteapi.ConnectionResource, error) {
	rows, err := h.Connections.All(ctx, workspaceScope(ctx))
	if err != nil {
		return nil, err
	}
	return mapper.ConnectionsToResources(rows), nil
}

func (h *Handlers) SiteConnectionsCreate(ctx context.Context, req *siteapi.SiteCreateConnectionInput, _ siteapi.SiteConnectionsCreateParams) (*siteapi.ConnectionResource, error) {
	account := inputs.ConnectionCreate(req)
	first, withSender := req.Sender.Get()
	if !withSender {
		if err := h.Integrations.RequireFirstSender(ctx, account.ProviderID); err != nil {
			return nil, err
		}
		row, err := h.Connections.Create(ctx, workspaceScope(ctx), account)
		if err != nil {
			return nil, err
		}
		resource := mapper.ConnectionToResource(row)
		return &resource, nil
	}
	sender, err := inputs.FirstSenderCreate(first)
	if err != nil {
		return nil, err
	}
	row, err := h.Integrations.CreateAccount(ctx, workspaceScope(ctx), account, sender)
	if err != nil {
		return nil, err
	}
	resource := mapper.ConnectionToResource(row)
	return &resource, nil
}

func (h *Handlers) SiteConnectionsGet(ctx context.Context, params siteapi.SiteConnectionsGetParams) (*siteapi.ConnectionDetails, error) {
	details, err := h.Connections.GetWithOAuthMetadata(ctx, workspaceScope(ctx), resources.EntityKey(params.ConnectionId))
	if err != nil {
		return nil, err
	}
	resource := mapper.ConnectionDetailsToResource(details)
	views, err := h.Integrations.OfConnection(ctx, workspaceScope(ctx), details.Connection.ID)
	if err != nil {
		return nil, err
	}
	if err := h.Outbound.MarkSetupAttention(ctx, workspaceScope(ctx), views); err != nil {
		return nil, err
	}
	resource.NeedsAttention = slices.ContainsFunc(views, func(v integrations.View) bool { return v.NeedsAttention })
	return &resource, nil
}

func (h *Handlers) SiteConnectionsUpdate(ctx context.Context, req *siteapi.UpdateConnectionInput, params siteapi.SiteConnectionsUpdateParams) (*siteapi.ConnectionResource, error) {
	row, err := h.Integrations.UpdateConnection(ctx, workspaceScope(ctx), resources.EntityKey(params.ConnectionId), inputs.ConnectionUpdate(req))
	if err != nil {
		return nil, err
	}
	resource := mapper.ConnectionToResource(row)
	return &resource, nil
}

func (h *Handlers) SiteConnectionsPause(ctx context.Context, params siteapi.SiteConnectionsPauseParams) (*siteapi.ConnectionResource, error) {
	return h.setPaused(ctx, params.ConnectionId, true)
}

func (h *Handlers) SiteConnectionsResume(ctx context.Context, params siteapi.SiteConnectionsResumeParams) (*siteapi.ConnectionResource, error) {
	return h.setPaused(ctx, params.ConnectionId, false)
}

func (h *Handlers) setPaused(ctx context.Context, connectionID siteapi.EntityId, paused bool) (*siteapi.ConnectionResource, error) {
	row, err := h.Connections.SetPaused(ctx, workspaceScope(ctx), resources.EntityKey(connectionID), paused)
	if err != nil {
		return nil, err
	}
	resource := mapper.ConnectionToResource(row)
	return &resource, nil
}

func (h *Handlers) SiteConnectionsDependencies(ctx context.Context, params siteapi.SiteConnectionsDependenciesParams) (*siteapi.SiteConnectionDependencies, error) {
	uses, err := h.Connections.Dependencies(ctx, workspaceScope(ctx), resources.EntityKey(params.ConnectionId))
	if err != nil {
		return nil, err
	}
	return mapper.ConnectionDependenciesToResource(uses), nil
}

func (h *Handlers) SiteConnectionsDelete(ctx context.Context, params siteapi.SiteConnectionsDeleteParams) error {
	return h.Connections.Delete(ctx, workspaceScope(ctx), resources.EntityKey(params.ConnectionId))
}

func (h *Handlers) SiteConnectionsSenderOptions(ctx context.Context, req *siteapi.ConnectionOptionsInput, params siteapi.SiteConnectionsSenderOptionsParams) (*siteapi.ConnectionOptionsPage, error) {
	in := inputs.ConnectionOptions(req)
	page, err := h.Connections.SenderOptions(ctx, workspaceScope(ctx), resources.EntityKey(params.ConnectionId), in)
	if err != nil {
		return nil, err
	}
	resource := mapper.OptionPageToResource(page)
	return &resource, nil
}

func (h *Handlers) SiteConnectionsPreviewSenderOptions(ctx context.Context, req *siteapi.PreviewSenderOptionsInput, _ siteapi.SiteConnectionsPreviewSenderOptionsParams) (*siteapi.ConnectionOptionsPage, error) {
	page, err := h.Connections.PreviewSenderOptions(ctx, inputs.PreviewSenderOptions(req))
	if err != nil {
		return nil, err
	}
	resource := mapper.OptionPageToResource(page)
	return &resource, nil
}

func (h *Handlers) SiteConnectionsCheck(ctx context.Context, params siteapi.SiteConnectionsCheckParams) (*siteapi.ConnectionCheck, error) {
	report, err := h.Connections.Check(ctx, workspaceScope(ctx), resources.EntityKey(params.ConnectionId))
	if err != nil {
		return nil, err
	}
	return mapper.ConnectionCheckReport(report), nil
}

func (h *Handlers) SiteConnectionsCreateOAuthAttempt(ctx context.Context, req *siteapi.SiteStartConnectionOAuthInput, _ siteapi.SiteConnectionsCreateOAuthAttemptParams) (*siteapi.SiteConnectionOAuthRedirect, error) {
	redirect, err := h.Connections.StartOAuth(ctx, workspaceScope(ctx), inputs.ConnectionOAuth(req))
	if err != nil {
		return nil, err
	}
	return &siteapi.SiteConnectionOAuthRedirect{AuthorizationUrl: redirect}, nil
}

func (h *Handlers) SiteConnectionsCreateOAuthAttemptCompletion(ctx context.Context, req *siteapi.SiteCompleteConnectionOAuthInput, _ siteapi.SiteConnectionsCreateOAuthAttemptCompletionParams) (*siteapi.ConnectionResource, error) {
	row, err := h.Connections.CompleteOAuth(ctx, workspaceScope(ctx), req.CallbackQuery)
	if err != nil {
		return nil, err
	}
	resource := mapper.ConnectionToResource(row)
	return &resource, nil
}

func (h *Handlers) SiteConnectionsDeleteAuthorization(ctx context.Context, params siteapi.SiteConnectionsDeleteAuthorizationParams) error {
	return h.Connections.RevokeOAuth(ctx, workspaceScope(ctx), resources.EntityKey(params.ConnectionId))
}

func (h *Handlers) SiteConnectionsGetOrderSubscription(ctx context.Context, params siteapi.SiteConnectionsGetOrderSubscriptionParams) (*siteapi.OrderSubscription, error) {
	row, err := h.Connections.Get(ctx, workspaceScope(ctx), resources.EntityKey(params.ConnectionId))
	if err != nil {
		return nil, err
	}
	return &siteapi.OrderSubscription{State: mapper.OrderSubscriptionStateToResource(row.OrderSubscriptionState)}, nil
}

func (h *Handlers) SiteConnectionsPutOrderSubscription(ctx context.Context, params siteapi.SiteConnectionsPutOrderSubscriptionParams) (*siteapi.OrderSubscription, error) {
	row, err := h.setOrderSubscription(ctx, params.ConnectionId, true)
	if err != nil {
		return nil, err
	}
	return &siteapi.OrderSubscription{State: mapper.OrderSubscriptionStateToResource(row.OrderSubscriptionState)}, nil
}

func (h *Handlers) SiteConnectionsDeleteOrderSubscription(ctx context.Context, params siteapi.SiteConnectionsDeleteOrderSubscriptionParams) error {
	_, err := h.setOrderSubscription(ctx, params.ConnectionId, false)
	return err
}

func (h *Handlers) setOrderSubscription(ctx context.Context, connectionID siteapi.EntityId, active bool) (*ent.Connection, error) {
	return h.Connections.SetOrderSubscription(ctx, workspaceScope(ctx), resources.EntityKey(connectionID), connections.OrderSubscriptionInput{Active: active, Origin: h.AppURL})
}
