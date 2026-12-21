package site

import (
	"context"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/api/site/resources"
)

func (h *Handlers) SiteConnectionsCreateCustomerImportPreview(ctx context.Context, req *siteapi.CustomerImportPageInput, params siteapi.SiteConnectionsCreateCustomerImportPreviewParams) (*siteapi.CustomerImportPreview, error) {
	preview, err := h.CustomerImport.Preview(ctx, workspaceScope(ctx), resources.EntityKey(params.ConnectionID), params.StreamID, req.SyncMode, req.Parameters, req.PageToken.Or(""))
	if err != nil {
		return nil, err
	}
	return new(mapper.CustomerImportPreviewToResource(preview)), nil
}

func (h *Handlers) SiteConnectionsGetCustomerImport(ctx context.Context, params siteapi.SiteConnectionsGetCustomerImportParams) (*siteapi.CustomerImportSettings, error) {
	settings, err := h.Connections.CustomerImportSettings(ctx, workspaceScope(ctx), resources.EntityKey(params.ConnectionID), params.StreamID)
	if err != nil {
		return nil, err
	}
	return new(mapper.CustomerImportSettingsToResource(settings)), nil
}

func (h *Handlers) SiteConnectionsUpdateCustomerImport(ctx context.Context, req *siteapi.SetCustomerImportInput, params siteapi.SiteConnectionsUpdateCustomerImportParams) (*siteapi.CustomerImportSettings, error) {
	settings, err := h.CustomerImport.Save(ctx, workspaceScope(ctx), resources.EntityKey(params.ConnectionID), params.StreamID, inputs.CustomerImportSettings(req))
	if err != nil {
		return nil, err
	}
	return new(mapper.CustomerImportSettingsToResource(settings)), nil
}

func (h *Handlers) SiteConnectionsRunCustomerImport(ctx context.Context, req *siteapi.RunCustomerImportInput, params siteapi.SiteConnectionsRunCustomerImportParams) (*siteapi.CustomerImportPage, error) {
	page, err := h.CustomerImport.Run(ctx, workspaceScope(ctx), resources.EntityKey(params.ConnectionID), params.StreamID, req.Restart.Or(false))
	if err != nil {
		return nil, err
	}
	return new(mapper.CustomerImportPageToResource(page)), nil
}
