package external

import (
	"context"

	"github.com/getsphericon/sphericon/internal/domain/sending/connections"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/api/external/resources"
)

func (h *Handlers) ConnectionsGetEventImport(ctx context.Context, params externalapi.ConnectionsGetEventImportParams) (externalapi.ConnectionsGetEventImportRes, error) {
	settings, err := h.Connections.EventImportSettings(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ConnectionID), params.StreamID)
	if err != nil {
		return nil, err
	}
	return new(mapper.EventImportSettingsToResource(settings)), nil
}

func (h *Handlers) ConnectionsUpdateEventImport(ctx context.Context, req *externalapi.SetEventImportInput, params externalapi.ConnectionsUpdateEventImportParams) (externalapi.ConnectionsUpdateEventImportRes, error) {
	target := connections.ImportTarget{ConnectionID: resources.EntityKey(params.ConnectionID), StreamID: params.StreamID}
	settings, err := h.Connections.SaveEventImportSettings(ctx, auth.TokenScoped(ctx), target, connections.ImportOptions{SyncMode: req.SyncMode, Parameters: req.Parameters})
	if err != nil {
		return nil, err
	}
	return new(mapper.EventImportSettingsToResource(settings)), nil
}

func (h *Handlers) ConnectionsRunEventImport(ctx context.Context, req *externalapi.RunEventImportInput, params externalapi.ConnectionsRunEventImportParams) (externalapi.ConnectionsRunEventImportRes, error) {
	progress, err := h.EventImport.Run(ctx, auth.TokenScoped(ctx), connections.ImportRun{
		Target:  connections.ImportTarget{ConnectionID: resources.EntityKey(params.ConnectionID), StreamID: params.StreamID},
		Restart: req.Restart.Or(false),
	})
	if err != nil {
		return nil, err
	}
	return new(mapper.EventImportProgressToResource(progress)), nil
}
