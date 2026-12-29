package site

import (
	"context"

	"github.com/getsphericon/sphericon/internal/api/auth"
)

// SiteUserCredentialsDelete ends every Personal token and Agent connection of the session User, in
// every Workspace and Organization (organizationaccess.UseCase.RevokeAllOfUser).
func (h *Handlers) SiteUserCredentialsDelete(ctx context.Context) error {
	return h.OrganizationAccess.RevokeAllOfUser(ctx, auth.GetSiteAuth(ctx).User)
}
