package site

import (
	"context"

	siteapi "github.com/getsphericon/sphericon/gen/site"
)

func (h *Handlers) SiteDataSourcesList(ctx context.Context, _ siteapi.SiteDataSourcesListParams) ([]siteapi.SiteDataSourceSummary, error) {
	rows, err := h.DataSources.List(ctx, workspaceScope(ctx))
	if err != nil {
		return nil, err
	}
	return mapper.DataSourcesToResources(rows), nil
}
