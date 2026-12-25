package site

import (
	"context"

	"github.com/getsphericon/sphericon/internal/api/auth"
)

// SiteUserCredentialsDelete ends every Personal token and Agent connection of the session User, in
// every Workspace (apitokens.Module.RevokeAllOfUser).
func (h *Handlers) SiteUserCredentialsDelete(ctx context.Context) error {
	return h.APITokens.RevokeAllOfUser(ctx, auth.GetSiteAuth(ctx).User)
}
