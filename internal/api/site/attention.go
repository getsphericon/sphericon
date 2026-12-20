package site

import (
	"context"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

// SiteAttentionGet maps what needs attention in the Workspace of the path onto the DTO.
func (h *Handlers) SiteAttentionGet(ctx context.Context, _ siteapi.SiteAttentionGetParams) (*siteapi.SiteAttentionList, error) {
	items, err := h.Attention.Items(ctx, workspaceScope(ctx))
	if err != nil {
		return nil, err
	}
	return mapper.AttentionListPage(pagination.Whole(items)), nil
}
