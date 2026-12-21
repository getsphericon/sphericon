package site

import (
	"context"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/api/site/resources"
)

func (h *Handlers) SiteEventSourcesCreateKeyRotation(ctx context.Context, params siteapi.SiteEventSourcesCreateKeyRotationParams) (*siteapi.SiteEventSourceKeyResponse, error) {
	issued, err := h.EventSources.RotateKey(ctx, workspaceScope(ctx), resources.EntityKey(params.InputID))
	if err != nil {
		return nil, err
	}
	return new(mapper.EventSourceIssuedToResource(issued)), nil
}
