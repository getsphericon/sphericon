package site

import (
	"context"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/api/site/resources"
)

func (h *Handlers) SiteConnectionsPreviewCustomerImport(ctx context.Context, req *siteapi.CustomerImportPageInput, params siteapi.SiteConnectionsPreviewCustomerImportParams) (*siteapi.CustomerImportPreview, error) {
	preview, err := h.CustomerImport.Preview(ctx, workspaceScope(ctx), resources.EntityKey(params.ConnectionId), req.PageToken.Or(""))
	if err != nil {
		return nil, err
	}
	return new(mapper.CustomerImportPreviewToResource(preview)), nil
}

func (h *Handlers) SiteConnectionsSetCustomerImport(ctx context.Context, req *siteapi.SetCustomerImportInput, params siteapi.SiteConnectionsSetCustomerImportParams) error {
	return h.CustomerImport.Save(ctx, workspaceScope(ctx), resources.EntityKey(params.ConnectionId), inputs.CustomerImportSettings(req))
}

func (h *Handlers) SiteConnectionsRunCustomerImport(ctx context.Context, req *siteapi.CustomerImportPageInput, params siteapi.SiteConnectionsRunCustomerImportParams) (*siteapi.CustomerImportPage, error) {
	page, err := h.CustomerImport.Run(ctx, workspaceScope(ctx), resources.EntityKey(params.ConnectionId), req.PageToken.Or(""))
	if err != nil {
		return nil, err
	}
	return new(mapper.CustomerImportPageToResource(page)), nil
}
