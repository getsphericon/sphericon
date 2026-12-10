package external

import (
	"context"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/auth"
)

// AttentionGet reads the same live report as the console.
func (h *Handlers) AttentionGet(ctx context.Context) (*externalapi.AttentionListHeaders, error) {
	items, err := h.attention.Items(ctx, auth.TokenScoped(ctx))
	if err != nil {
		return nil, err
	}
	return &externalapi.AttentionListHeaders{Response: externalapi.AttentionList{Items: mapper.AttentionItemsToResources(items)}}, nil
}
