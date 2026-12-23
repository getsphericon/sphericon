package site

import (
	"context"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/api/site/resources"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

func (h *Handlers) SiteConnectionsListBusinessEventDeliveries(ctx context.Context, params siteapi.SiteConnectionsListBusinessEventDeliveriesParams) (*siteapi.SiteConnectionsListBusinessEventDeliveriesOK, error) {
	page, err := h.EventDeliveries.EventHistory(ctx, workspaceScope(ctx), resources.EntityKey(params.ConnectionID), pagination.ParamsOf(params.Page, params.PageSize))
	if err != nil {
		return nil, err
	}
	return mapper.BusinessEventDeliveriesListPage(page), nil
}

func (h *Handlers) SiteConnectionsRetryBusinessEventDelivery(ctx context.Context, params siteapi.SiteConnectionsRetryBusinessEventDeliveryParams) error {
	_, err := h.EventDeliveries.RetryDelivery(ctx, workspaceScope(ctx), resources.EntityKey(params.BusinessEventDeliveryID))
	return err
}

func (h *Handlers) SiteConnectionsDiscardBusinessEventDelivery(ctx context.Context, params siteapi.SiteConnectionsDiscardBusinessEventDeliveryParams) error {
	return h.EventDeliveries.DiscardEvent(ctx, workspaceScope(ctx), resources.EntityKey(params.BusinessEventDeliveryID))
}

func (h *Handlers) SiteConnectionsAcknowledgeBusinessEventDelivery(ctx context.Context, params siteapi.SiteConnectionsAcknowledgeBusinessEventDeliveryParams) error {
	return h.EventDeliveries.AcknowledgeConflict(ctx, workspaceScope(ctx), resources.EntityKey(params.BusinessEventDeliveryID))
}
