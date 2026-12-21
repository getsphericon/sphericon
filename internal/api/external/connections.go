package external

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/external/resources"
)

func (h *Handlers) ConnectionsCatalog(ctx context.Context) (*externalapi.ProviderCatalogList, error) {
	entries, err := h.ProviderCatalog.Entries(ctx)
	if err != nil {
		return nil, err
	}
	return mapper.ProviderCatalogListPage(pagination.Whole(entries)), nil
}

func (h *Handlers) ConnectionsList(ctx context.Context, params externalapi.ConnectionsListParams) (*externalapi.ConnectionList, error) {
	p := pagination.NewestParamsOf(params.Cursor, params.Limit)
	page, err := h.Connections.Page(ctx, auth.TokenScoped(ctx), p)
	if err != nil {
		return nil, err
	}
	usage, err := h.Limits.Usage(ctx, auth.TokenScoped(ctx))
	if err != nil {
		return nil, err
	}
	return new(mapper.ConnectionList(page, usage)), nil
}

func (h *Handlers) ConnectionsCreate(ctx context.Context, req *externalapi.CreateConnectionInput, _ externalapi.ConnectionsCreateParams) (*externalapi.ConnectionResourceHeaders, error) {
	var sender *integrations.CreateInput
	if first, ok := req.Sender.Get(); ok {
		in, err := inputs.FirstSenderCreate(first)
		if err != nil {
			return nil, err
		}
		sender = &in
	}
	row, err := h.Integrations.CreateAccount(ctx, auth.TokenScoped(ctx), inputs.ConnectionCreate(req), sender)
	if err != nil {
		return nil, err
	}
	resource, err := h.connectionResource(ctx, row)
	if err != nil {
		return nil, err
	}
	return new(mapper.ConnectionCreated(resource)), nil
}

func (h *Handlers) ConnectionsGet(ctx context.Context, params externalapi.ConnectionsGetParams) (*externalapi.ConnectionResource, error) {
	row, err := h.Connections.Get(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ConnectionID))
	if err != nil {
		return nil, err
	}
	resource, err := h.connectionResource(ctx, row)
	if err != nil {
		return nil, err
	}
	return &resource, nil
}

func (h *Handlers) ConnectionsUpdate(ctx context.Context, req *externalapi.UpdateConnectionInput, params externalapi.ConnectionsUpdateParams) (*externalapi.ConnectionResource, error) {
	row, err := h.Integrations.UpdateConnection(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ConnectionID), inputs.ConnectionUpdate(req))
	if err != nil {
		return nil, err
	}
	resource, err := h.connectionResource(ctx, row)
	if err != nil {
		return nil, err
	}
	return &resource, nil
}

func (h *Handlers) ConnectionsPause(ctx context.Context, params externalapi.ConnectionsPauseParams) (*externalapi.ConnectionResource, error) {
	return h.setPaused(ctx, params.ConnectionID, true)
}

func (h *Handlers) ConnectionsResume(ctx context.Context, params externalapi.ConnectionsResumeParams) (*externalapi.ConnectionResource, error) {
	return h.setPaused(ctx, params.ConnectionID, false)
}

func (h *Handlers) setPaused(ctx context.Context, connectionID externalapi.EntityID, paused bool) (*externalapi.ConnectionResource, error) {
	row, err := h.Connections.SetPaused(ctx, auth.TokenScoped(ctx), resources.EntityKey(connectionID), paused)
	if err != nil {
		return nil, err
	}
	resource, err := h.connectionResource(ctx, row)
	if err != nil {
		return nil, err
	}
	return &resource, nil
}

func (h *Handlers) ConnectionsDependencies(ctx context.Context, params externalapi.ConnectionsDependenciesParams) (*externalapi.ConnectionDependencies, error) {
	uses, err := h.Connections.Dependencies(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ConnectionID))
	if err != nil {
		return nil, err
	}
	return mapper.ConnectionDependenciesToResource(uses), nil
}

func (h *Handlers) ConnectionsDelete(ctx context.Context, params externalapi.ConnectionsDeleteParams) error {
	return h.Connections.Delete(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ConnectionID))
}

func (h *Handlers) ConnectionsSenderOptions(ctx context.Context, req *externalapi.ConnectionOptionsInput, params externalapi.ConnectionsSenderOptionsParams) (*externalapi.ConnectionOptionsPage, error) {
	in := inputs.ConnectionOptions(req)
	page, err := h.Connections.SenderOptions(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ConnectionID), in)
	if err != nil {
		return nil, err
	}
	resource := mapper.OptionPageToResource(page)
	return &resource, nil
}

func (h *Handlers) ConnectionsCheck(ctx context.Context, params externalapi.ConnectionsCheckParams) (*externalapi.ConnectionCheck, error) {
	report, err := h.Connections.Check(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ConnectionID))
	if err != nil {
		return nil, err
	}
	return mapper.ConnectionCheckReport(report), nil
}

func (h *Handlers) ConnectionsDeleteAuthorization(ctx context.Context, params externalapi.ConnectionsDeleteAuthorizationParams) error {
	return h.Connections.RevokeOAuth(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ConnectionID))
}

func (h *Handlers) ConnectionsGetOrderSubscription(ctx context.Context, params externalapi.ConnectionsGetOrderSubscriptionParams) (*externalapi.OrderSubscription, error) {
	row, err := h.Connections.Get(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ConnectionID))
	if err != nil {
		return nil, err
	}
	return &externalapi.OrderSubscription{State: mapper.OrderSubscriptionStateToResource(row.OrderSubscriptionState)}, nil
}

func (h *Handlers) ConnectionsPutOrderSubscription(ctx context.Context, params externalapi.ConnectionsPutOrderSubscriptionParams) (*externalapi.OrderSubscription, error) {
	row, err := h.Connections.SubscribeOrders(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ConnectionID), h.AppURL)
	if err != nil {
		return nil, err
	}
	return &externalapi.OrderSubscription{State: mapper.OrderSubscriptionStateToResource(row.OrderSubscriptionState)}, nil
}

func (h *Handlers) ConnectionsDeleteOrderSubscription(ctx context.Context, params externalapi.ConnectionsDeleteOrderSubscriptionParams) error {
	_, err := h.Connections.UnsubscribeOrders(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ConnectionID), h.AppURL)
	return err
}

func (h *Handlers) ConnectionsCreateCustomerImportPreview(ctx context.Context, req *externalapi.CustomerImportPageInput, params externalapi.ConnectionsCreateCustomerImportPreviewParams) (*externalapi.CustomerImportPreview, error) {
	preview, err := h.CustomerImport.Preview(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ConnectionID), req.PageToken.Or(""))
	if err != nil {
		return nil, err
	}
	return new(mapper.CustomerImportPreviewToResource(preview)), nil
}

func (h *Handlers) ConnectionsGetCustomerImport(ctx context.Context, params externalapi.ConnectionsGetCustomerImportParams) (*externalapi.CustomerImportSettings, error) {
	settings, err := h.Connections.CustomerImportSettings(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ConnectionID))
	if err != nil {
		return nil, err
	}
	return new(mapper.CustomerImportSettingsToResource(settings)), nil
}

func (h *Handlers) ConnectionsUpdateCustomerImport(ctx context.Context, req *externalapi.SetCustomerImportInput, params externalapi.ConnectionsUpdateCustomerImportParams) (*externalapi.CustomerImportSettings, error) {
	settings, err := h.CustomerImport.Save(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ConnectionID), inputs.CustomerImportSettings(req))
	if err != nil {
		return nil, err
	}
	return new(mapper.CustomerImportSettingsToResource(settings)), nil
}

func (h *Handlers) ConnectionsRunCustomerImport(ctx context.Context, req *externalapi.CustomerImportPageInput, params externalapi.ConnectionsRunCustomerImportParams) (*externalapi.CustomerImportPage, error) {
	page, err := h.CustomerImport.Run(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ConnectionID), req.PageToken.Or(""))
	if err != nil {
		return nil, err
	}
	return new(mapper.CustomerImportPageToResource(page)), nil
}

func (h *Handlers) ConnectionsGetOrderImport(ctx context.Context, params externalapi.ConnectionsGetOrderImportParams) (*externalapi.OrderImportProgress, error) {
	progress, err := h.Connections.ReadOrderImportProgress(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ConnectionID))
	if err != nil {
		return nil, err
	}
	return new(mapper.OrderImportProgressToResource(progress)), nil
}

func (h *Handlers) ConnectionsRunOrderImport(ctx context.Context, params externalapi.ConnectionsRunOrderImportParams) (*externalapi.OrderImportProgress, error) {
	progress, err := h.Connections.RunOrderImport(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ConnectionID))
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
	page, err := h.OrderHooks.EventHistory(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ConnectionID), before)
	if err != nil {
		return nil, err
	}
	return new(mapper.StoreOrderEventHistoryToResource(page)), nil
}

func (h *Handlers) ConnectionsRetryStoreOrderEvent(ctx context.Context, params externalapi.ConnectionsRetryStoreOrderEventParams) error {
	return h.OrderHooks.RetryEvent(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.OrderEventID))
}

// connectionResource shows a Connection with the sends through it over the last 24 hours, which sit beside its Provider limit (ADR 0327).
func (h *Handlers) connectionResource(ctx context.Context, row *ent.Connection) (externalapi.ConnectionResource, error) {
	usage, err := h.Limits.Usage(ctx, auth.TokenScoped(ctx))
	if err != nil {
		return externalapi.ConnectionResource{}, err
	}
	return mapper.ConnectionToResource(row, usage), nil
}
