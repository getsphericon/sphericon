package site

import (
	"context"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/api/site/resources"
)

func (h *Handlers) SiteConnectionsGetEventImport(ctx context.Context, params siteapi.SiteConnectionsGetEventImportParams) (*siteapi.EventImportSettings, error) {
	settings, err := h.Connections.EventImportSettings(ctx, workspaceScope(ctx), resources.EntityKey(params.ConnectionID), params.StreamID)
	if err != nil {
		return nil, err
	}
	return new(mapper.EventImportSettingsToResource(settings)), nil
}

func (h *Handlers) SiteConnectionsUpdateEventImport(ctx context.Context, req *siteapi.SetEventImportInput, params siteapi.SiteConnectionsUpdateEventImportParams) (*siteapi.EventImportSettings, error) {
	settings, err := h.Connections.SaveEventImportSettings(ctx, workspaceScope(ctx), resources.EntityKey(params.ConnectionID), params.StreamID, req.SyncMode, req.Parameters)
	if err != nil {
		return nil, err
	}
	return new(mapper.EventImportSettingsToResource(settings)), nil
}

func (h *Handlers) SiteConnectionsRunEventImport(ctx context.Context, req *siteapi.RunEventImportInput, params siteapi.SiteConnectionsRunEventImportParams) (*siteapi.EventImportProgress, error) {
	progress, err := h.EventImport.Run(ctx, workspaceScope(ctx), resources.EntityKey(params.ConnectionID), params.StreamID, req.Restart.Or(false))
	if err != nil {
		return nil, err
	}
	return new(mapper.EventImportProgressToResource(progress)), nil
}
