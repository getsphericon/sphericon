package site

import (
	"context"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/api/site/resources"
)

func (h *Handlers) SiteWorkspaceResultsList(ctx context.Context, _ siteapi.SiteWorkspaceResultsListParams) (*siteapi.SiteWorkspaceResultList, error) {
	rows, err := h.WorkspaceResults.List(ctx, workspaceScope(ctx))
	if err != nil {
		return nil, err
	}
	items, err := mapper.WorkspaceResultsToResources(rows)
	if err != nil {
		return nil, err
	}
	return &siteapi.SiteWorkspaceResultList{Items: items}, nil
}

func (h *Handlers) SiteWorkspaceResultsCreate(ctx context.Context, req *siteapi.SiteWorkspaceResultInput, _ siteapi.SiteWorkspaceResultsCreateParams) (*siteapi.SiteCreatedWorkspaceResult, error) {
	in, err := resources.WorkspaceResultInput(req)
	if err != nil {
		return nil, err
	}
	row, err := h.WorkspaceResults.Create(ctx, workspaceScope(ctx), in)
	if err != nil {
		return nil, err
	}
	return new(mapper.WorkspaceResultCreated(row)), nil
}

// SiteWorkspaceResultsUpdate replaces a Result.
func (h *Handlers) SiteWorkspaceResultsUpdate(ctx context.Context, req *siteapi.SiteWorkspaceResultInput, params siteapi.SiteWorkspaceResultsUpdateParams) error {
	in, err := inputs.WorkspaceResultUpdate(req)
	if err != nil {
		return err
	}
	_, err = h.WorkspaceResults.Update(ctx, workspaceScope(ctx), resources.EntityKey(params.ResultID), in)
	return err
}

func (h *Handlers) SiteWorkspaceResultsDelete(ctx context.Context, params siteapi.SiteWorkspaceResultsDeleteParams) error {
	return h.WorkspaceResults.Delete(ctx, workspaceScope(ctx), resources.EntityKey(params.ResultID))
}

func (h *Handlers) SiteWorkspaceResultsReorder(ctx context.Context, req *siteapi.SiteWorkspaceResultOrderInput, _ siteapi.SiteWorkspaceResultsReorderParams) error {
	ids := make([]int64, len(req.Ids))
	for i, id := range req.Ids {
		ids[i] = resources.EntityKey(id)
	}
	return h.WorkspaceResults.Reorder(ctx, workspaceScope(ctx), ids)
}

func (h *Handlers) SiteWorkspaceResultsSuggestions(ctx context.Context, _ siteapi.SiteWorkspaceResultsSuggestionsParams) (*siteapi.SiteWorkspaceResultSuggestions, error) {
	matchers, err := h.WorkspaceResults.Suggestions(ctx, workspaceScope(ctx))
	if err != nil {
		return nil, err
	}
	items, err := resources.ResultMatchers(matchers)
	if err != nil {
		return nil, err
	}
	return &siteapi.SiteWorkspaceResultSuggestions{Items: items}, nil
}
