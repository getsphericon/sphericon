package external

import (
	"context"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

// AttentionGet reads the same live report as the console.
func (h *Handlers) AttentionGet(ctx context.Context) (externalapi.AttentionGetRes, error) {
	items, err := h.Attention.Items(ctx, auth.TokenScoped(ctx))
	if err != nil {
		return nil, err
	}
	return mapper.AttentionListPage(pagination.Whole(items)), nil
}
