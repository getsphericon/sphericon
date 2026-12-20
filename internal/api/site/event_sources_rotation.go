package site

import (
	"context"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/api/site/resources"
)

func (h *Handlers) SiteEventSourcesRotateKey(ctx context.Context, params siteapi.SiteEventSourcesRotateKeyParams) (*siteapi.SiteEventSourceKeyResponse, error) {
	issued, err := h.EventSources.RotateKey(ctx, workspaceScope(ctx), resources.EntityKey(params.InputId))
	if err != nil {
		return nil, err
	}
	return new(mapper.EventSourceIssuedToResource(issued)), nil
}
