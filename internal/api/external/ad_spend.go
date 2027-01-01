package external

import (
	"context"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/api/external/resources"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

// AdSpendList lists what the Workspace's advertising campaigns spent (ADR 0427).
func (h *Handlers) AdSpendList(ctx context.Context, params externalapi.AdSpendListParams) (*externalapi.AdSpendPage, error) {
	page, err := h.AdSpend.List(ctx, auth.TokenScoped(ctx), pagination.ParamsOf(params.Page, params.PageSize), inputs.AdSpendListFilter(params))
	if err != nil {
		return nil, err
	}
	return mapper.AdSpendPage(page), nil
}

// AdSpendDelete deletes one row; a day of an entry by hand is refused with 409.
func (h *Handlers) AdSpendDelete(ctx context.Context, params externalapi.AdSpendDeleteParams) error {
	return h.AdSpend.Delete(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.AdSpendID))
}

// AdSpendBatchUpsert keeps each row that is right and reports a per-row result.
func (h *Handlers) AdSpendBatchUpsert(ctx context.Context, req *externalapi.UpsertAdSpendInput, _ externalapi.AdSpendBatchUpsertParams) (*externalapi.UpsertAdSpendResult, error) {
	kept, err := h.AdSpend.UpsertBatch(ctx, auth.TokenScoped(ctx), inputs.AdSpendRows(req.Rows))
	if err != nil {
		return nil, err
	}
	return new(mapper.AdSpendUpserted(kept, ctx)), nil
}

// AdSpendLoadsList lists the files of ad spend that members loaded.
func (h *Handlers) AdSpendLoadsList(ctx context.Context, params externalapi.AdSpendLoadsListParams) (*externalapi.AdSpendLoadPage, error) {
	page, err := h.AdSpend.ListLoads(ctx, auth.TokenScoped(ctx), pagination.ParamsOf(params.Page, params.PageSize))
	if err != nil {
		return nil, err
	}
	return mapper.AdSpendLoadPage(page), nil
}

// AdSpendLoadsUndo deletes the rows that are still of a load.
func (h *Handlers) AdSpendLoadsUndo(ctx context.Context, req *externalapi.UndoAdSpendLoadInput, params externalapi.AdSpendLoadsUndoParams) error {
	return h.AdSpend.UndoLoad(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.AdSpendLoadID), int(req.ConfirmedRows))
}
