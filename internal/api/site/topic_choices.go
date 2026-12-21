package site

import (
	"context"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/contacts/topics"
	"github.com/getsphericon/sphericon/internal/kernel/convert"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

func (h *Handlers) SiteTopicChoicesList(ctx context.Context, params siteapi.SiteTopicChoicesListParams) (*siteapi.SiteTopicChoicesListOK, error) {
	p := pagination.ParamsOf(params.Page, params.PageSize)
	page, err := h.Topics.ListChoices(ctx, workspaceScope(ctx), p, topics.ChoiceFilter{
		Search: params.Search.Or(""), IncludeArchived: params.IncludeArchived.Or(false),
		ExcludedIDs: convert.Keys(params.ExcludeTopic),
	})
	if err != nil {
		return nil, err
	}
	return mapper.TopicChoicesListPage(page), nil
}
