package site

import (
	"context"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/api/site/resources"
)

func (h *Handlers) SiteConnectionsGetOrderImport(ctx context.Context, params siteapi.SiteConnectionsGetOrderImportParams) (*siteapi.OrderImportProgress, error) {
	progress, err := h.Connections.ReadOrderImportProgress(ctx, workspaceScope(ctx), resources.EntityKey(params.ConnectionId))
	if err != nil {
		return nil, err
	}
	return new(mapper.OrderImportProgressToResource(progress)), nil
}

func (h *Handlers) SiteConnectionsRunOrderImport(ctx context.Context, params siteapi.SiteConnectionsRunOrderImportParams) (*siteapi.OrderImportProgress, error) {
	progress, err := h.Connections.RunOrderImport(ctx, workspaceScope(ctx), resources.EntityKey(params.ConnectionId))
	if err != nil {
		return nil, err
	}
	return new(mapper.OrderImportProgressToResource(progress)), nil
}

func (h *Handlers) SiteConnectionsListStoreOrderEvents(ctx context.Context, params siteapi.SiteConnectionsListStoreOrderEventsParams) (*siteapi.StoreOrderEventHistory, error) {
	var before int64
	if id, ok := params.Before.Get(); ok {
		before = resources.EntityKey(id)
	}
	page, err := h.OrderHooks.EventHistory(ctx, workspaceScope(ctx), resources.EntityKey(params.ConnectionId), before)
	if err != nil {
		return nil, err
	}
	result := &siteapi.StoreOrderEventHistory{Items: mapper.StoreOrderEventsToResources(page.Items)}
	if page.NextBefore != 0 {
		result.NextBefore.SetTo(resources.EntityID(page.NextBefore))
	}
	return result, nil
}

func (h *Handlers) SiteConnectionsRetryStoreOrderEvent(ctx context.Context, params siteapi.SiteConnectionsRetryStoreOrderEventParams) error {
	return h.OrderHooks.RetryEvent(ctx, workspaceScope(ctx), resources.EntityKey(params.ConnectionId), resources.EntityKey(params.OrderEventId))
}
