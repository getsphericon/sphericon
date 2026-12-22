package external

import (
	"context"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/api/external/resources"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

func (h *Handlers) StoreOrderDeliveriesList(ctx context.Context, params externalapi.StoreOrderDeliveriesListParams) (*externalapi.StoreOrderDeliveryPage, error) {
	page, err := h.OrderHooks.EventHistory(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ConnectionID), pagination.ParamsOf(params.Page, params.PageSize))
	if err != nil {
		return nil, err
	}
	return mapper.StoreOrderDeliveryPage(page), nil
}

func (h *Handlers) StoreOrderDeliveriesGet(ctx context.Context, params externalapi.StoreOrderDeliveriesGetParams) (*externalapi.StoreOrderDeliveryResource, error) {
	event, err := h.OrderHooks.ReadEvent(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.StoreOrderDeliveryID))
	if err != nil {
		return nil, err
	}
	return new(mapper.StoreOrderDeliveryToResource(event)), nil
}

func (h *Handlers) StoreOrderDeliveriesRetry(ctx context.Context, params externalapi.StoreOrderDeliveriesRetryParams) (*externalapi.StoreOrderDeliveryResource, error) {
	s := auth.TokenScoped(ctx)
	id := resources.EntityKey(params.StoreOrderDeliveryID)
	if err := h.OrderHooks.RetryFailedEvent(ctx, s, id); err != nil {
		return nil, err
	}
	event, err := h.OrderHooks.ReadEvent(ctx, s, id)
	if err != nil {
		return nil, err
	}
	return new(mapper.StoreOrderDeliveryToResource(event)), nil
}
