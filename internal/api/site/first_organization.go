package site

import (
	"context"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/api/auth"
)

// SiteFirstOrganizationGet answers what the signed-in User is asked about their Organization
// (signup.Naming.Offer).
func (h *Handlers) SiteFirstOrganizationGet(ctx context.Context) (*siteapi.SiteFirstOrganizationResource, error) {
	offer, err := h.Naming.Offer(ctx, auth.GetSiteAuth(ctx).User)
	if err != nil {
		return nil, err
	}
	return new(mapper.FirstOrganizationToResource(offer)), nil
}

// SiteFirstOrganizationCreate names the signed-in User's Organization and makes its first
// Workspace (signup.Naming.Name).
func (h *Handlers) SiteFirstOrganizationCreate(ctx context.Context, req *siteapi.SiteNameOrganizationInput) (*siteapi.SiteFirstWorkspaceResult, error) {
	first, err := h.Naming.Name(ctx, auth.GetSiteAuth(ctx).User.ID, string(req.Name))
	if err != nil {
		return nil, err
	}
	return new(mapper.FirstWorkspaceToResource(first)), nil
}
