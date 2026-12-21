package external

import (
	"context"

	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/external/resources"
)

func (h *Handlers) ProvidersList(ctx context.Context) (*externalapi.ProviderCatalogList, error) {
	entries, err := h.ProviderCatalog.Entries(ctx)
	if err != nil {
		return nil, err
	}
	return mapper.ProviderCatalogListPage(pagination.Whole(entries)), nil
}

func (h *Handlers) ConnectionsList(ctx context.Context, params externalapi.ConnectionsListParams) (*externalapi.ConnectionPage, error) {
	page, err := h.SenderAttention.AccountList(ctx, auth.TokenScoped(ctx), pagination.ParamsOf(params.Page, params.PageSize))
	if err != nil {
		return nil, err
	}
	return new(mapper.ConnectionPage(page.Value, page.Usage)), nil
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
	row, err := h.SenderAttention.CreateAccount(ctx, auth.TokenScoped(ctx), inputs.ConnectionCreate(req), sender)
	if err != nil {
		return nil, err
	}
	resource := mapper.ConnectionToResource(row.Value, row.Usage)
	return new(mapper.ConnectionCreated(resource)), nil
}

func (h *Handlers) ConnectionsGet(ctx context.Context, params externalapi.ConnectionsGetParams) (*externalapi.ConnectionResource, error) {
	row, err := h.SenderAttention.Connection(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ConnectionID))
	if err != nil {
		return nil, err
	}
	resource := mapper.ConnectionToResource(row.Value, row.Usage)
	return &resource, nil
}

func (h *Handlers) ConnectionsUpdate(ctx context.Context, req *externalapi.UpdateConnectionInput, params externalapi.ConnectionsUpdateParams) (*externalapi.ConnectionResource, error) {
	row, err := h.SenderAttention.UpdateConnection(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ConnectionID), inputs.ConnectionUpdate(req))
	if err != nil {
		return nil, err
	}
	resource := mapper.ConnectionToResource(row.Value, row.Usage)
	return &resource, nil
}

func (h *Handlers) ConnectionsPause(ctx context.Context, params externalapi.ConnectionsPauseParams) (*externalapi.ConnectionResource, error) {
	return h.setPaused(ctx, params.ConnectionID, true)
}

func (h *Handlers) ConnectionsResume(ctx context.Context, params externalapi.ConnectionsResumeParams) (*externalapi.ConnectionResource, error) {
	return h.setPaused(ctx, params.ConnectionID, false)
}

func (h *Handlers) setPaused(ctx context.Context, connectionID externalapi.EntityID, paused bool) (*externalapi.ConnectionResource, error) {
	row, err := h.SenderAttention.SetPaused(ctx, auth.TokenScoped(ctx), resources.EntityKey(connectionID), paused)
	if err != nil {
		return nil, err
	}
	resource := mapper.ConnectionToResource(row.Value, row.Usage)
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

func (h *Handlers) ConnectionsCreateCheck(ctx context.Context, params externalapi.ConnectionsCreateCheckParams) (*externalapi.ConnectionCheck, error) {
	report, err := h.Connections.Check(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ConnectionID))
	if err != nil {
		return nil, err
	}
	return mapper.ConnectionCheckReport(report), nil
}

func (h *Handlers) ConnectionsDeleteAuthorization(ctx context.Context, params externalapi.ConnectionsDeleteAuthorizationParams) error {
	return h.Connections.RevokeOAuth(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ConnectionID))
}

func (h *Handlers) ConnectionsCreateCustomerImportPreview(ctx context.Context, req *externalapi.CustomerImportPageInput, params externalapi.ConnectionsCreateCustomerImportPreviewParams) (*externalapi.CustomerImportPreview, error) {
	target := connections.ImportTarget{ConnectionID: resources.EntityKey(params.ConnectionID), StreamID: params.StreamID}
	preview, err := h.CustomerImport.Preview(ctx, auth.TokenScoped(ctx), target, inputs.CustomerPreview(req))
	if err != nil {
		return nil, err
	}
	return new(mapper.CustomerImportPreviewToResource(preview)), nil
}

func (h *Handlers) ConnectionsGetCustomerImport(ctx context.Context, params externalapi.ConnectionsGetCustomerImportParams) (*externalapi.CustomerImportSettings, error) {
	settings, err := h.Connections.CustomerImportSettings(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ConnectionID), params.StreamID)
	if err != nil {
		return nil, err
	}
	return new(mapper.CustomerImportSettingsToResource(settings)), nil
}

func (h *Handlers) ConnectionsUpdateCustomerImport(ctx context.Context, req *externalapi.SetCustomerImportInput, params externalapi.ConnectionsUpdateCustomerImportParams) (*externalapi.CustomerImportSettings, error) {
	target := connections.ImportTarget{ConnectionID: resources.EntityKey(params.ConnectionID), StreamID: params.StreamID}
	settings, err := h.Connections.SaveCustomerImportSettings(ctx, auth.TokenScoped(ctx), target, inputs.CustomerImportSettings(req))
	if err != nil {
		return nil, err
	}
	return new(mapper.CustomerImportSettingsToResource(settings)), nil
}

func (h *Handlers) ConnectionsRunCustomerImport(ctx context.Context, req *externalapi.RunCustomerImportInput, params externalapi.ConnectionsRunCustomerImportParams) (*externalapi.CustomerImportPage, error) {
	page, err := h.CustomerImport.Run(ctx, auth.TokenScoped(ctx), connections.ImportRun{
		Target:  connections.ImportTarget{ConnectionID: resources.EntityKey(params.ConnectionID), StreamID: params.StreamID},
		Restart: req.Restart.Or(false),
	})
	if err != nil {
		return nil, err
	}
	return new(mapper.CustomerImportPageToResource(page)), nil
}

func (h *Handlers) ConnectionsListTopicSubscriptions(ctx context.Context, params externalapi.ConnectionsListTopicSubscriptionsParams) (*externalapi.TopicSubscriptionList, error) {
	items, err := h.Connections.TopicSubscriptions(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ConnectionID))
	if err != nil {
		return nil, err
	}
	return mapper.TopicSubscriptionListPage(pagination.Whole(items)), nil
}

func (h *Handlers) ConnectionsUpdateTopicSubscription(ctx context.Context, change *externalapi.TopicSubscriptionChange, params externalapi.ConnectionsUpdateTopicSubscriptionParams) (*externalapi.TopicSubscription, error) {
	item, err := h.Connections.SetTopicSubscription(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ConnectionID),
		connections.TopicSubscriptionChange{TopicID: params.TopicID, Active: change.Active, Parameters: change.Parameters, Origin: h.AppURL})
	if err != nil {
		return nil, err
	}
	return new(mapper.TopicSubscriptionToResource(item)), nil
}

func (h *Handlers) ConnectionsGetOrderImport(ctx context.Context, params externalapi.ConnectionsGetOrderImportParams) (*externalapi.OrderImportProgress, error) {
	progress, err := h.Connections.ReadOrderImportProgress(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ConnectionID), params.StreamID)
	if err != nil {
		return nil, err
	}
	return new(mapper.OrderImportProgressToResource(progress)), nil
}

func (h *Handlers) ConnectionsRunOrderImport(ctx context.Context, req *externalapi.RunOrderImportInput, params externalapi.ConnectionsRunOrderImportParams) (*externalapi.OrderImportProgress, error) {
	progress, err := h.StoreOrderSync.RunOrderImport(ctx, auth.TokenScoped(ctx), connections.ImportRun{
		Target:  connections.ImportTarget{ConnectionID: resources.EntityKey(params.ConnectionID), StreamID: params.StreamID},
		Restart: req.Restart.Or(false),
	}, connections.ImportOptions{SyncMode: req.SyncMode, Parameters: req.Parameters})
	if err != nil {
		return nil, err
	}
	return new(mapper.OrderImportProgressToResource(progress)), nil
}

func (h *Handlers) ConnectionsListStoreOrderEvents(ctx context.Context, params externalapi.ConnectionsListStoreOrderEventsParams) (*externalapi.StoreOrderEventHistory, error) {
	page, err := h.OrderHooks.EventHistory(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ConnectionID), pagination.ParamsOf(params.Page, params.PageSize))
	if err != nil {
		return nil, err
	}
	return mapper.StoreOrderEventHistory(page), nil
}

func (h *Handlers) ConnectionsRetryStoreOrderEvent(ctx context.Context, params externalapi.ConnectionsRetryStoreOrderEventParams) error {
	return h.OrderHooks.RetryEvent(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.OrderEventID))
}
