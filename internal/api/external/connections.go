package external

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"

	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/external/resources"
)

func (h *Handlers) ConnectionsCatalog(ctx context.Context) (*externalapi.ProviderCatalogList, error) {
	entries, err := h.ProviderCatalog.Entries(ctx)
	if err != nil {
		return nil, err
	}
	return &externalapi.ProviderCatalogList{Items: mapper.ProviderCatalogToResources(entries)}, nil
}

func (h *Handlers) ConnectionsList(ctx context.Context, params externalapi.ConnectionsListParams) (*externalapi.ConnectionList, error) {
	p := pagination.NewestParamsOf(params.Cursor, params.Limit)
	page, err := h.Connections.Page(ctx, auth.TokenScoped(ctx), p)
	if err != nil {
		return nil, err
	}
	return new(mapper.ConnectionList(page)), nil
}

func (h *Handlers) ConnectionsCreate(ctx context.Context, req *externalapi.CreateConnectionInput, _ externalapi.ConnectionsCreateParams) (*externalapi.ConnectionResourceHeaders, error) {
	row, err := h.Connections.Create(ctx, auth.TokenScoped(ctx), inputs.ConnectionCreate(req))
	if err != nil {
		return nil, err
	}
	resource := mapper.ConnectionToResource(row)
	return new(mapper.ConnectionCreated(resource)), nil
}

func (h *Handlers) ConnectionsGet(ctx context.Context, params externalapi.ConnectionsGetParams) (*externalapi.ConnectionResource, error) {
	row, err := h.Connections.Get(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ConnectionId))
	if err != nil {
		return nil, err
	}
	resource := mapper.ConnectionToResource(row)
	return &resource, nil
}

func (h *Handlers) ConnectionsUpdate(ctx context.Context, req *externalapi.UpdateConnectionInput, params externalapi.ConnectionsUpdateParams) (*externalapi.ConnectionResource, error) {
	row, err := h.Integrations.UpdateConnection(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ConnectionId), inputs.ConnectionUpdate(req))
	if err != nil {
		return nil, err
	}
	resource := mapper.ConnectionToResource(row)
	return &resource, nil
}

func (h *Handlers) ConnectionsPause(ctx context.Context, params externalapi.ConnectionsPauseParams) (*externalapi.ConnectionResource, error) {
	return h.setPaused(ctx, params.ConnectionId, true)
}

func (h *Handlers) ConnectionsResume(ctx context.Context, params externalapi.ConnectionsResumeParams) (*externalapi.ConnectionResource, error) {
	return h.setPaused(ctx, params.ConnectionId, false)
}

func (h *Handlers) setPaused(ctx context.Context, connectionID externalapi.EntityId, paused bool) (*externalapi.ConnectionResource, error) {
	row, err := h.Connections.SetPaused(ctx, auth.TokenScoped(ctx), resources.EntityKey(connectionID), paused)
	if err != nil {
		return nil, err
	}
	resource := mapper.ConnectionToResource(row)
	return &resource, nil
}

func (h *Handlers) ConnectionsDependencies(ctx context.Context, params externalapi.ConnectionsDependenciesParams) (*externalapi.ConnectionDependencies, error) {
	uses, err := h.Connections.Dependencies(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ConnectionId))
	if err != nil {
		return nil, err
	}
	return mapper.ConnectionDependenciesToResource(uses), nil
}

func (h *Handlers) ConnectionsDelete(ctx context.Context, params externalapi.ConnectionsDeleteParams) error {
	return h.Connections.Delete(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ConnectionId))
}

func (h *Handlers) ConnectionsSenderOptions(ctx context.Context, req *externalapi.ConnectionOptionsInput, params externalapi.ConnectionsSenderOptionsParams) (*externalapi.ConnectionOptionsPage, error) {
	in := inputs.ConnectionOptions(req)
	page, err := h.Connections.SenderOptions(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ConnectionId), in)
	if err != nil {
		return nil, err
	}
	resource := mapper.OptionPageToResource(page)
	return &resource, nil
}

func (h *Handlers) ConnectionsCheck(ctx context.Context, params externalapi.ConnectionsCheckParams) (*externalapi.ConnectionCheck, error) {
	report, err := h.Connections.Check(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ConnectionId))
	if err != nil {
		return nil, err
	}
	return mapper.ConnectionCheckReport(report), nil
}

func (h *Handlers) ConnectionsDeleteAuthorization(ctx context.Context, params externalapi.ConnectionsDeleteAuthorizationParams) error {
	return h.Connections.RevokeOAuth(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ConnectionId))
}

func (h *Handlers) ConnectionsGetOrderSubscription(ctx context.Context, params externalapi.ConnectionsGetOrderSubscriptionParams) (*externalapi.OrderSubscription, error) {
	row, err := h.Connections.Get(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ConnectionId))
	if err != nil {
		return nil, err
	}
	return &externalapi.OrderSubscription{State: mapper.OrderSubscriptionStateToResource(row.OrderSubscriptionState)}, nil
}

func (h *Handlers) ConnectionsPutOrderSubscription(ctx context.Context, params externalapi.ConnectionsPutOrderSubscriptionParams) (*externalapi.OrderSubscription, error) {
	row, err := h.setOrderSubscription(ctx, params.ConnectionId, true)
	if err != nil {
		return nil, err
	}
	return &externalapi.OrderSubscription{State: mapper.OrderSubscriptionStateToResource(row.OrderSubscriptionState)}, nil
}

func (h *Handlers) ConnectionsDeleteOrderSubscription(ctx context.Context, params externalapi.ConnectionsDeleteOrderSubscriptionParams) error {
	_, err := h.setOrderSubscription(ctx, params.ConnectionId, false)
	return err
}

func (h *Handlers) setOrderSubscription(ctx context.Context, connectionID externalapi.EntityId, active bool) (*ent.Connection, error) {
	return h.Connections.SetOrderSubscription(ctx, auth.TokenScoped(ctx), resources.EntityKey(connectionID), connections.OrderSubscriptionInput{Active: active, Origin: h.AppURL})
}

func (h *Handlers) ConnectionsCreateCustomerImportPreview(ctx context.Context, req *externalapi.CustomerImportPageInput, params externalapi.ConnectionsCreateCustomerImportPreviewParams) (*externalapi.CustomerImportPreview, error) {
	preview, err := h.CustomerImport.Preview(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ConnectionId), req.PageToken.Or(""))
	if err != nil {
		return nil, err
	}
	return new(mapper.CustomerImportPreviewToResource(preview)), nil
}

func (h *Handlers) ConnectionsGetCustomerImport(ctx context.Context, params externalapi.ConnectionsGetCustomerImportParams) (*externalapi.CustomerImportSettings, error) {
	settings, err := h.Connections.CustomerImportSettings(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ConnectionId))
	if err != nil {
		return nil, err
	}
	return new(mapper.CustomerImportSettingsToResource(settings)), nil
}

func (h *Handlers) ConnectionsUpdateCustomerImport(ctx context.Context, req *externalapi.SetCustomerImportInput, params externalapi.ConnectionsUpdateCustomerImportParams) (*externalapi.CustomerImportSettings, error) {
	id := resources.EntityKey(params.ConnectionId)
	if err := h.CustomerImport.Save(ctx, auth.TokenScoped(ctx), id, inputs.CustomerImportSettings(req)); err != nil {
		return nil, err
	}
	settings, err := h.Connections.CustomerImportSettings(ctx, auth.TokenScoped(ctx), id)
	if err != nil {
		return nil, err
	}
	return new(mapper.CustomerImportSettingsToResource(settings)), nil
}

func (h *Handlers) ConnectionsRunCustomerImport(ctx context.Context, req *externalapi.CustomerImportPageInput, params externalapi.ConnectionsRunCustomerImportParams) (*externalapi.CustomerImportPage, error) {
	page, err := h.CustomerImport.Run(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ConnectionId), req.PageToken.Or(""))
	if err != nil {
		return nil, err
	}
	return new(mapper.CustomerImportPageToResource(page)), nil
}

func (h *Handlers) ConnectionsGetOrderImport(ctx context.Context, params externalapi.ConnectionsGetOrderImportParams) (*externalapi.OrderImportProgress, error) {
	progress, err := h.Connections.ReadOrderImportProgress(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ConnectionId))
	if err != nil {
		return nil, err
	}
	return new(mapper.OrderImportProgressToResource(progress)), nil
}

func (h *Handlers) ConnectionsRunOrderImport(ctx context.Context, params externalapi.ConnectionsRunOrderImportParams) (*externalapi.OrderImportProgress, error) {
	progress, err := h.Connections.RunOrderImport(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ConnectionId))
	if err != nil {
		return nil, err
	}
	return new(mapper.OrderImportProgressToResource(progress)), nil
}

func (h *Handlers) ConnectionsListStoreOrderEvents(ctx context.Context, params externalapi.ConnectionsListStoreOrderEventsParams) (*externalapi.StoreOrderEventHistory, error) {
	var before int64
	if id, ok := params.Before.Get(); ok {
		before = resources.EntityKey(id)
	}
	page, err := h.OrderHooks.EventHistory(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ConnectionId), before)
	if err != nil {
		return nil, err
	}
	result := &externalapi.StoreOrderEventHistory{Items: mapper.StoreOrderEventsToResources(page.Items)}
	if page.NextBefore != 0 {
		result.NextBefore.SetTo(resources.EntityID(page.NextBefore))
	}
	return result, nil
}

func (h *Handlers) ConnectionsRetryStoreOrderEvent(ctx context.Context, params externalapi.ConnectionsRetryStoreOrderEventParams) error {
	return h.OrderHooks.RetryEvent(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.OrderEventId))
}
