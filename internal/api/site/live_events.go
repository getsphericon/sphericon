package site

import (
	"context"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

func (h *Handlers) SiteLiveEventsList(ctx context.Context, p siteapi.SiteLiveEventsListParams) (*siteapi.SiteLiveEventsListOK, error) {
	filter := events.AttemptFilter{Source: string(p.Source.Or("")), Action: p.Action.Or(""), Outcome: string(p.Outcome.Or("")), Identifier: p.Identifier.Or("")}
	page, err := events.ListAttempts(ctx, workspaceScope(ctx), h.Clock(), filter, pagination.ParamsOf(p.Page, p.PageSize))
	if err != nil {
		return nil, err
	}
	return mapper.LiveEventsListPage(page), nil
}
