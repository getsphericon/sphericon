package site

import (
	"context"

	"github.com/getsphericon/sphericon/internal/api/auth"

	siteapi "github.com/getsphericon/sphericon/gen/site"
)

// SiteInstanceGetRelease is the newer release the Release check found, for the banner of a User
// who holds release:read in a live Workspace (ADR 0032); the module refuses everyone else. The
// Instance's settings are the Staff console's (ADR 0063).
func (h *Handlers) SiteInstanceGetRelease(ctx context.Context) (*siteapi.SiteInstanceRelease, error) {
	release, err := h.Releases.ReleaseFor(ctx, auth.GetSiteAuth(ctx).User.ID)
	if err != nil {
		return nil, err
	}
	return new(mapper.InstanceReleaseToResource(release)), nil
}
