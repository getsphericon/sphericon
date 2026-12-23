package site

import (
	"context"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/api/site/resources"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/vocabulary/importstream"
)

func streamTarget(connectionID siteapi.EntityID, streamID string) connections.ImportTarget {
	return connections.ImportTarget{ConnectionID: resources.EntityKey(connectionID), StreamID: streamID}
}

func streamImportResource(run connections.StreamImport, err error) (*siteapi.StreamImport, error) {
	if err != nil {
		return nil, err
	}
	return new(mapper.StreamImportToResource(run)), nil
}

// importCommand refuses a change of an import of customers without Contact import: the contract's
// Permission covers every kind of stream, this one only customers.
func importCommand(ctx context.Context, connectionID siteapi.EntityID, streamID string) connections.StreamImportCommand {
	return connections.StreamImportCommand{Target: streamTarget(connectionID, streamID), Allow: func(reader v1.ImportReader) error {
		if reader != v1.ImportReader_IMPORT_READER_CUSTOMERS {
			return nil
		}
		return memberships.Require(callerOf(ctx).Role(), memberships.PermContactsImport)
	}}
}

func (h *Handlers) SiteStreamImportsGet(ctx context.Context, params siteapi.SiteStreamImportsGetParams) (*siteapi.StreamImport, error) {
	return streamImportResource(h.Connections.ReadStreamImport(ctx, workspaceScope(ctx), connections.StreamImportCommand{Target: streamTarget(params.ConnectionID, params.StreamID)}))
}

func (h *Handlers) SiteStreamImportsUpdate(ctx context.Context, req *siteapi.SetStreamImportInput, params siteapi.SiteStreamImportsUpdateParams) (*siteapi.StreamImport, error) {
	settings := importstream.Settings{SyncMode: req.SyncMode, Parameters: req.Parameters, Fields: req.Fields}
	if mode, ok := req.Mode.Get(); ok {
		settings.Mode = inputs.CustomerImportMode(mode)
	}
	return streamImportResource(h.Connections.SaveStreamImport(ctx, workspaceScope(ctx), importCommand(ctx, params.ConnectionID, params.StreamID), settings))
}

func (h *Handlers) SiteStreamImportsStart(ctx context.Context, params siteapi.SiteStreamImportsStartParams) (*siteapi.StreamImport, error) {
	return streamImportResource(h.Connections.StartStreamImport(ctx, workspaceScope(ctx), importCommand(ctx, params.ConnectionID, params.StreamID)))
}

func (h *Handlers) SiteStreamImportsPause(ctx context.Context, params siteapi.SiteStreamImportsPauseParams) (*siteapi.StreamImport, error) {
	return streamImportResource(h.Connections.PauseStreamImport(ctx, workspaceScope(ctx), importCommand(ctx, params.ConnectionID, params.StreamID)))
}

func (h *Handlers) SiteStreamImportsResume(ctx context.Context, params siteapi.SiteStreamImportsResumeParams) (*siteapi.StreamImport, error) {
	return streamImportResource(h.Connections.ResumeStreamImport(ctx, workspaceScope(ctx), importCommand(ctx, params.ConnectionID, params.StreamID)))
}

func (h *Handlers) SiteStreamImportsListSyncRuns(ctx context.Context, params siteapi.SiteStreamImportsListSyncRunsParams) (*siteapi.SiteStreamImportsListSyncRunsOK, error) {
	runs, err := h.Connections.ListSyncRuns(ctx, workspaceScope(ctx), connections.StreamImportCommand{Target: streamTarget(params.ConnectionID, params.StreamID)}, pagination.ParamsOf(params.Page, params.PageSize))
	if err != nil {
		return nil, err
	}
	return mapper.SyncRunsListPage(runs), nil
}

func (h *Handlers) SiteStreamImportsCreatePreview(ctx context.Context, req *siteapi.CustomerImportPageInput, params siteapi.SiteStreamImportsCreatePreviewParams) (*siteapi.CustomerImportPreview, error) {
	preview, err := h.Connections.PreviewCustomerImport(ctx, workspaceScope(ctx), streamTarget(params.ConnectionID, params.StreamID), inputs.CustomerPreview(req))
	if err != nil {
		return nil, err
	}
	return new(mapper.CustomerImportPreviewToResource(preview)), nil
}
