package external

import (
	"context"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/api/external/resources"
	"github.com/getsphericon/sphericon/internal/api/problem/response"
)

func (h *Handlers) WorkspaceResultsList(ctx context.Context) (*externalapi.WorkspaceResultList, error) {
	rows, err := h.WorkspaceResults.List(ctx, auth.TokenScoped(ctx))
	if err != nil {
		return nil, err
	}
	items, err := mapper.WorkspaceResultsToResources(rows)
	if err != nil {
		return nil, err
	}
	return &externalapi.WorkspaceResultList{Items: items}, nil
}

func (h *Handlers) WorkspaceResultsCreate(ctx context.Context, req *externalapi.CreateWorkspaceResultInput, _ externalapi.WorkspaceResultsCreateParams) (*externalapi.WorkspaceResultResourceHeaders, error) {
	in, err := inputs.WorkspaceResultCreate(req)
	if err != nil {
		return nil, err
	}
	row, err := h.WorkspaceResults.Create(ctx, auth.TokenScoped(ctx), in)
	if err != nil {
		return nil, err
	}
	return response.Answered(mapper.WorkspaceResultCreated(row))
}

func (h *Handlers) WorkspaceResultsGet(ctx context.Context, params externalapi.WorkspaceResultsGetParams) (*externalapi.WorkspaceResultsGetOKHeaders, error) {
	row, err := h.WorkspaceResults.Get(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ResultID))
	if err != nil {
		return nil, err
	}
	return response.Answered(mapper.WorkspaceResultETagged(row))
}

func (h *Handlers) WorkspaceResultsUpdate(ctx context.Context, req *externalapi.UpdateWorkspaceResultInput, params externalapi.WorkspaceResultsUpdateParams) (*externalapi.WorkspaceResultsGetOKHeaders, error) {
	in, err := inputs.WorkspaceResultUpdate(req, params.IfMatch)
	if err != nil {
		return nil, err
	}
	row, err := h.WorkspaceResults.Update(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ResultID), in)
	if err != nil {
		return nil, err
	}
	return response.Answered(mapper.WorkspaceResultETagged(row))
}

func (h *Handlers) WorkspaceResultsDelete(ctx context.Context, params externalapi.WorkspaceResultsDeleteParams) error {
	return h.WorkspaceResults.Delete(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ResultID))
}

func (h *Handlers) WorkspaceResultsReorder(ctx context.Context, req *externalapi.ReorderWorkspaceResultsInput, _ externalapi.WorkspaceResultsReorderParams) error {
	ids := make([]int64, len(req.Ids))
	for i, id := range req.Ids {
		ids[i] = resources.EntityKey(id)
	}
	return h.WorkspaceResults.Reorder(ctx, auth.TokenScoped(ctx), ids)
}

func (h *Handlers) WorkspaceResultsSuggestions(ctx context.Context) (*externalapi.WorkspaceResultSuggestions, error) {
	matchers, err := h.WorkspaceResults.Suggestions(ctx, auth.TokenScoped(ctx))
	if err != nil {
		return nil, err
	}
	items, err := resources.ResultMatchers(matchers)
	if err != nil {
		return nil, err
	}
	return &externalapi.WorkspaceResultSuggestions{Items: items}, nil
}
