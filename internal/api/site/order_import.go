package site

import (
	"context"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/api/site/resources"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

func (h *Handlers) SiteConnectionsListStoreOrderEvents(ctx context.Context, params siteapi.SiteConnectionsListStoreOrderEventsParams) (*siteapi.SiteConnectionsListStoreOrderEventsOK, error) {
	page, err := h.EventDeliveries.EventHistory(ctx, workspaceScope(ctx), resources.EntityKey(params.ConnectionID), pagination.ParamsOf(params.Page, params.PageSize))
	if err != nil {
		return nil, err
	}
	return mapper.StoreOrderEventsListPage(page), nil
}

func (h *Handlers) SiteConnectionsRetryStoreOrderEvent(ctx context.Context, params siteapi.SiteConnectionsRetryStoreOrderEventParams) error {
	_, err := h.EventDeliveries.RetryDelivery(ctx, workspaceScope(ctx), resources.EntityKey(params.OrderEventID))
	return err
}

func (h *Handlers) SiteConnectionsDiscardStoreOrderEvent(ctx context.Context, params siteapi.SiteConnectionsDiscardStoreOrderEventParams) error {
	return h.EventDeliveries.DiscardEvent(ctx, workspaceScope(ctx), resources.EntityKey(params.OrderEventID))
}

func (h *Handlers) SiteConnectionsAcknowledgeStoreOrderEvent(ctx context.Context, params siteapi.SiteConnectionsAcknowledgeStoreOrderEventParams) error {
	return h.EventDeliveries.AcknowledgeConflict(ctx, workspaceScope(ctx), resources.EntityKey(params.OrderEventID))
}
