package site

import (
	"context"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/api/site/resources"
	"github.com/getsphericon/sphericon/internal/kernel/convert"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

// SiteAdSpendList lists what the Workspace's advertising campaigns spent (ADR 0427).
func (h *Handlers) SiteAdSpendList(ctx context.Context, params siteapi.SiteAdSpendListParams) (*siteapi.SiteAdSpendListOK, error) {
	page, err := h.AdSpend.List(ctx, workspaceScope(ctx), pagination.ParamsOf(params.Page, params.PageSize), inputs.AdSpendListFilter(params))
	if err != nil {
		return nil, err
	}
	return mapper.AdSpendListPage(page), nil
}

// SiteAdSpendDeleteMany deletes the rows selected in the list.
func (h *Handlers) SiteAdSpendDeleteMany(ctx context.Context, req *siteapi.SiteDeleteAdSpendInput, _ siteapi.SiteAdSpendDeleteManyParams) error {
	return h.AdSpend.DeleteMany(ctx, workspaceScope(ctx), convert.Keys(req.Ids))
}

// SiteAdSpendPreviewFile says what a file of ad spend holds. The body's own cap
// (SPHERICON_CSV_IMPORT_MAX_BYTES) is the server's.
func (h *Handlers) SiteAdSpendPreviewFile(ctx context.Context, req siteapi.SiteAdSpendPreviewFileReq, params siteapi.SiteAdSpendPreviewFileParams) (*siteapi.SiteAdSpendFile, error) {
	in := inputs.AdSpendFilePreview(params)
	in.File = req
	file, err := h.AdSpend.PreviewFile(ctx, workspaceScope(ctx), in)
	if err != nil {
		return nil, err
	}
	return new(mapper.AdSpendFileToResource(file)), nil
}

// SiteAdSpendLoadFile keeps the right rows of a file of ad spend.
func (h *Handlers) SiteAdSpendLoadFile(ctx context.Context, req siteapi.SiteAdSpendLoadFileReq, params siteapi.SiteAdSpendLoadFileParams) (*siteapi.SiteAdSpendFile, error) {
	in := inputs.AdSpendFileLoad(params)
	in.File = req
	file, err := h.AdSpend.LoadFile(ctx, workspaceScope(ctx), in, callerMembership(ctx))
	if err != nil {
		return nil, err
	}
	return new(mapper.AdSpendFileToResource(file)), nil
}

// SiteAdSpendLoadsList lists the files of ad spend that were loaded.
func (h *Handlers) SiteAdSpendLoadsList(ctx context.Context, params siteapi.SiteAdSpendLoadsListParams) (*siteapi.SiteAdSpendLoadsListOK, error) {
	page, err := h.AdSpend.ListLoads(ctx, workspaceScope(ctx), pagination.ParamsOf(params.Page, params.PageSize))
	if err != nil {
		return nil, err
	}
	return mapper.AdSpendLoadsListPage(page), nil
}

// SiteAdSpendLoadsUndo deletes the rows that are still of a load.
func (h *Handlers) SiteAdSpendLoadsUndo(ctx context.Context, req *siteapi.SiteUndoAdSpendLoadInput, params siteapi.SiteAdSpendLoadsUndoParams) error {
	return h.AdSpend.UndoLoad(ctx, workspaceScope(ctx), resources.EntityKey(params.AdSpendLoadID), int(req.ConfirmedRows))
}

// SiteAdSpendEntriesCreate keeps what a Member enters by hand for a campaign and a period.
func (h *Handlers) SiteAdSpendEntriesCreate(ctx context.Context, req *siteapi.SiteAdSpendEntryInput, _ siteapi.SiteAdSpendEntriesCreateParams) (*siteapi.SiteCreatedAdSpendEntry, error) {
	entry, err := h.AdSpend.CreateEntry(ctx, workspaceScope(ctx), inputs.AdSpendEntry(req))
	if err != nil {
		return nil, err
	}
	return new(mapper.AdSpendEntryCreated(entry)), nil
}

// SiteAdSpendEntriesPreview says where else spend of the campaign of an entry is held on its days.
func (h *Handlers) SiteAdSpendEntriesPreview(ctx context.Context, req *siteapi.SiteAdSpendEntryInput, _ siteapi.SiteAdSpendEntriesPreviewParams) (*siteapi.SiteAdSpendEntryPreview, error) {
	elsewhere, err := h.AdSpend.PreviewEntry(ctx, workspaceScope(ctx), inputs.AdSpendEntry(req))
	if err != nil {
		return nil, err
	}
	return &siteapi.SiteAdSpendEntryPreview{Elsewhere: mapper.AdSpendElsewhere(elsewhere)}, nil
}

// SiteAdSpendEntriesGet reads an entry by hand.
func (h *Handlers) SiteAdSpendEntriesGet(ctx context.Context, params siteapi.SiteAdSpendEntriesGetParams) (*siteapi.SiteAdSpendEntryResource, error) {
	entry, err := h.AdSpend.GetEntry(ctx, workspaceScope(ctx), resources.EntityKey(params.EntryID))
	if err != nil {
		return nil, err
	}
	return new(mapper.AdSpendEntryToResource(entry)), nil
}

// SiteAdSpendEntriesUpdate corrects an entry by hand.
func (h *Handlers) SiteAdSpendEntriesUpdate(ctx context.Context, req *siteapi.SiteAdSpendEntryInput, params siteapi.SiteAdSpendEntriesUpdateParams) error {
	return h.AdSpend.UpdateEntry(ctx, workspaceScope(ctx), resources.EntityKey(params.EntryID), inputs.AdSpendEntry(req))
}

// SiteAdSpendEntriesDelete removes an entry by hand with every day of it.
func (h *Handlers) SiteAdSpendEntriesDelete(ctx context.Context, params siteapi.SiteAdSpendEntriesDeleteParams) error {
	return h.AdSpend.DeleteEntry(ctx, workspaceScope(ctx), resources.EntityKey(params.EntryID))
}
