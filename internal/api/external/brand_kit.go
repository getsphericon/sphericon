package external

import (
	"context"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/kernel/etag"
)

// BrandKitGet returns the Workspace's Brand kit for an agent to write a message in (ADR 0040). It
// needs only the right to read Templates; the Brand kit is never written over /api.
func (h *Handlers) BrandKitGet(ctx context.Context) (*externalapi.BrandKitResourceHeaders, error) {
	kit, err := h.brandKit.Get(ctx, auth.TokenScoped(ctx))
	if err != nil {
		return nil, err
	}
	res := mapper.BrandKitToResource(kit)
	return &externalapi.BrandKitResourceHeaders{ETag: etag.Of(int64(res.Revision)), Response: res}, nil
}
