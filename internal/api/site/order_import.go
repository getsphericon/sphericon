package site

import (
	"context"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/api/site/resources"
)

func (h *Handlers) SiteConnectionsGetOrderImport(ctx context.Context, params siteapi.SiteConnectionsGetOrderImportParams) (*siteapi.OrderImportProgress, error) {
	progress, err := h.Connections.ReadOrderImportProgress(ctx, workspaceScope(ctx), resources.EntityKey(params.ConnectionID))
	if err != nil {
		return nil, err
	}
	return new(mapper.OrderImportProgressToResource(progress)), nil
}

func (h *Handlers) SiteConnectionsRunOrderImport(ctx context.Context, params siteapi.SiteConnectionsRunOrderImportParams) (*siteapi.OrderImportProgress, error) {
	progress, err := h.Connections.RunOrderImport(ctx, workspaceScope(ctx), resources.EntityKey(params.ConnectionID))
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
	page, err := h.OrderHooks.EventHistory(ctx, workspaceScope(ctx), resources.EntityKey(params.ConnectionID), before)
	if err != nil {
		return nil, err
	}
	return new(mapper.StoreOrderEventHistoryToResource(page)), nil
}

func (h *Handlers) SiteConnectionsRetryStoreOrderEvent(ctx context.Context, params siteapi.SiteConnectionsRetryStoreOrderEventParams) error {
	return h.OrderHooks.RetryEvent(ctx, workspaceScope(ctx), resources.EntityKey(params.OrderEventID))
}

func (h *Handlers) SiteConnectionsDiscardStoreOrderEvent(ctx context.Context, params siteapi.SiteConnectionsDiscardStoreOrderEventParams) error {
	return h.OrderHooks.DiscardEvent(ctx, workspaceScope(ctx), resources.EntityKey(params.OrderEventID))
}

func (h *Handlers) SiteConnectionsAcknowledgeStoreOrderEvent(ctx context.Context, params siteapi.SiteConnectionsAcknowledgeStoreOrderEventParams) error {
	return h.OrderHooks.AcknowledgeConflict(ctx, workspaceScope(ctx), resources.EntityKey(params.OrderEventID))
}
