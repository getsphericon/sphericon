package site

import (
	"context"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/infra/trackingattempts"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

func (h *Handlers) SiteLiveEventsList(ctx context.Context, p siteapi.SiteLiveEventsListParams) (*siteapi.SiteLiveEventsListOK, error) {
	page, err := trackingattempts.List(ctx, workspaceScope(ctx), h.Clock(), inputs.LiveEventsFilter(p), pagination.ParamsOf(p.Page, p.PageSize))
	if err != nil {
		return nil, err
	}
	return mapper.LiveEventsListPage(page), nil
}
