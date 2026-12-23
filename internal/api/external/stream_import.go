package external

import (
	"context"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/api/external/resources"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

func streamTarget(connectionID externalapi.EntityID, streamID string) connections.ImportTarget {
	return connections.ImportTarget{ConnectionID: resources.EntityKey(connectionID), StreamID: streamID}
}

// importScopes are what a kind of import takes beyond the integrations:write the contract declares
// for every operation of one: only the Provider says which kind a stream is. A stream it no longer
// offers reads UNSPECIFIED and takes them all.
var importScopes = map[v1.ImportReader][]apitokens.Scope{
	v1.ImportReader_IMPORT_READER_CUSTOMERS:   {apitokens.ScopeContactsImport},
	v1.ImportReader_IMPORT_READER_EVENTS:      {apitokens.ScopeEventsWrite},
	v1.ImportReader_IMPORT_READER_ORDERS:      nil,
	v1.ImportReader_IMPORT_READER_UNSPECIFIED: {apitokens.ScopeContactsImport, apitokens.ScopeEventsWrite},
}

func importCommand(ctx context.Context, connectionID externalapi.EntityID, streamID string) connections.StreamImportCommand {
	return connections.StreamImportCommand{Target: streamTarget(connectionID, streamID), Allow: func(reader v1.ImportReader) error {
		return auth.RequireTokenScopes(ctx, importScopes[reader]...)
	}}
}

func streamImportResource(run connections.StreamImport, err error) (*externalapi.StreamImport, error) {
	if err != nil {
		return nil, err
	}
	return new(mapper.StreamImportToResource(run)), nil
}

func (h *Handlers) StreamImportsGet(ctx context.Context, params externalapi.StreamImportsGetParams) (*externalapi.StreamImport, error) {
	return streamImportResource(h.Connections.ReadStreamImport(ctx, auth.TokenScoped(ctx), importCommand(ctx, params.ConnectionID, params.StreamID)))
}

// StreamImportsUpdate saves a merge patch.
func (h *Handlers) StreamImportsUpdate(ctx context.Context, req *externalapi.SetStreamImportInput, params externalapi.StreamImportsUpdateParams) (*externalapi.StreamImport, error) {
	patch := connections.StreamImportPatch{SyncMode: req.SyncMode, Parameters: req.Parameters, Fields: req.Fields}
	if mode, ok := req.Mode.Get(); ok {
		patch.Mode = new(inputs.CustomerImportMode(mode))
	}
	return streamImportResource(h.Connections.PatchStreamImport(ctx, auth.TokenScoped(ctx), importCommand(ctx, params.ConnectionID, params.StreamID), patch))
}

func (h *Handlers) StreamImportsStart(ctx context.Context, params externalapi.StreamImportsStartParams) (*externalapi.StreamImport, error) {
	return streamImportResource(h.Connections.StartStreamImport(ctx, auth.TokenScoped(ctx), importCommand(ctx, params.ConnectionID, params.StreamID)))
}

func (h *Handlers) StreamImportsPause(ctx context.Context, params externalapi.StreamImportsPauseParams) (*externalapi.StreamImport, error) {
	return streamImportResource(h.Connections.PauseStreamImport(ctx, auth.TokenScoped(ctx), importCommand(ctx, params.ConnectionID, params.StreamID)))
}

func (h *Handlers) StreamImportsResume(ctx context.Context, params externalapi.StreamImportsResumeParams) (*externalapi.StreamImport, error) {
	return streamImportResource(h.Connections.ResumeStreamImport(ctx, auth.TokenScoped(ctx), importCommand(ctx, params.ConnectionID, params.StreamID)))
}

// StreamImportsListSyncRuns takes the scopes that read the import.
func (h *Handlers) StreamImportsListSyncRuns(ctx context.Context, params externalapi.StreamImportsListSyncRunsParams) (*externalapi.SyncRunPage, error) {
	runs, err := h.Connections.ListSyncRuns(ctx, auth.TokenScoped(ctx), importCommand(ctx, params.ConnectionID, params.StreamID), pagination.ParamsOf(params.Page, params.PageSize))
	if err != nil {
		return nil, err
	}
	return mapper.SyncRunPage(runs), nil
}

func (h *Handlers) StreamImportsCreatePreview(ctx context.Context, req *externalapi.CustomerImportPageInput, params externalapi.StreamImportsCreatePreviewParams) (*externalapi.CustomerImportPreview, error) {
	preview, err := h.Connections.PreviewCustomerImport(ctx, auth.TokenScoped(ctx), streamTarget(params.ConnectionID, params.StreamID), inputs.CustomerPreview(req))
	if err != nil {
		return nil, err
	}
	return new(mapper.CustomerImportPreviewToResource(preview)), nil
}
