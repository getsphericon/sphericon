package site

import (
	"context"

	"github.com/getsphericon/sphericon/internal/domain/sending/connections"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/api/site/resources"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

func (h *Handlers) SiteConnectionsGetOrderImport(ctx context.Context, params siteapi.SiteConnectionsGetOrderImportParams) (*siteapi.OrderImportProgress, error) {
	progress, err := h.Connections.ReadOrderImportProgress(ctx, workspaceScope(ctx), resources.EntityKey(params.ConnectionID), params.StreamID)
	if err != nil {
		return nil, err
	}
	return new(mapper.OrderImportProgressToResource(progress)), nil
}

func (h *Handlers) SiteConnectionsRunOrderImport(ctx context.Context, req *siteapi.RunOrderImportInput, params siteapi.SiteConnectionsRunOrderImportParams) (*siteapi.OrderImportProgress, error) {
	progress, err := h.StoreOrderSync.RunOrderImport(ctx, workspaceScope(ctx), connections.ImportRun{
		Target:  connections.ImportTarget{ConnectionID: resources.EntityKey(params.ConnectionID), StreamID: params.StreamID},
		Restart: req.Restart.Or(false),
	}, connections.ImportOptions{SyncMode: req.SyncMode, Parameters: req.Parameters})
	if err != nil {
		return nil, err
	}
	return new(mapper.OrderImportProgressToResource(progress)), nil
}

func (h *Handlers) SiteConnectionsListStoreOrderEvents(ctx context.Context, params siteapi.SiteConnectionsListStoreOrderEventsParams) (*siteapi.SiteConnectionsListStoreOrderEventsOK, error) {
	page, err := h.OrderHooks.EventHistory(ctx, workspaceScope(ctx), resources.EntityKey(params.ConnectionID), pagination.ParamsOf(params.Page, params.PageSize))
	if err != nil {
		return nil, err
	}
	return mapper.StoreOrderEventsListPage(page), nil
}

func (h *Handlers) SiteConnectionsRetryStoreOrderEvent(ctx context.Context, params siteapi.SiteConnectionsRetryStoreOrderEventParams) error {
	_, err := h.OrderHooks.RetryDelivery(ctx, workspaceScope(ctx), resources.EntityKey(params.OrderEventID))
	return err
}

func (h *Handlers) SiteConnectionsDiscardStoreOrderEvent(ctx context.Context, params siteapi.SiteConnectionsDiscardStoreOrderEventParams) error {
	return h.OrderHooks.DiscardEvent(ctx, workspaceScope(ctx), resources.EntityKey(params.OrderEventID))
}

func (h *Handlers) SiteConnectionsAcknowledgeStoreOrderEvent(ctx context.Context, params siteapi.SiteConnectionsAcknowledgeStoreOrderEventParams) error {
	return h.OrderHooks.AcknowledgeConflict(ctx, workspaceScope(ctx), resources.EntityKey(params.OrderEventID))
}
