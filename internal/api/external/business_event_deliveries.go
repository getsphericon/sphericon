package external

import (
	"context"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/api/external/resources"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

func (h *Handlers) BusinessEventDeliveriesList(ctx context.Context, params externalapi.BusinessEventDeliveriesListParams) (*externalapi.BusinessEventDeliveryPage, error) {
	page, err := h.EventDeliveries.EventHistory(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ConnectionID), pagination.ParamsOf(params.Page, params.PageSize))
	if err != nil {
		return nil, err
	}
	return mapper.BusinessEventDeliveryPage(page), nil
}

func (h *Handlers) BusinessEventDeliveriesGet(ctx context.Context, params externalapi.BusinessEventDeliveriesGetParams) (*externalapi.BusinessEventDeliveryResource, error) {
	delivery, err := h.EventDeliveries.ReadDelivery(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.BusinessEventDeliveryID))
	if err != nil {
		return nil, err
	}
	return new(mapper.BusinessEventDeliveryToResource(delivery)), nil
}

func (h *Handlers) BusinessEventDeliveriesRetry(ctx context.Context, params externalapi.BusinessEventDeliveriesRetryParams) (*externalapi.BusinessEventDeliveryResource, error) {
	delivery, err := h.EventDeliveries.RetryDelivery(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.BusinessEventDeliveryID))
	if err != nil {
		return nil, err
	}
	return new(mapper.BusinessEventDeliveryToResource(delivery)), nil
}
