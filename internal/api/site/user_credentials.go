package site

import (
	"context"

	"github.com/getsphericon/sphericon/ent"

	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/domain/identity/organizationtokens"
)

// SiteUserCredentialsDelete ends every Personal token and Agent connection of the session User, in
// every Workspace (apitokens.Module.RevokeAllOfUser), and every agent connection of theirs to an
// Organization (ADR 0412).
func (h *Handlers) SiteUserCredentialsDelete(ctx context.Context) error {
	user := auth.GetSiteAuth(ctx).User
	return h.APITokens.RevokeAllOfUser(ctx, user, func(tx *ent.Client) error {
		return h.OrganizationTokens.RevokeOfUserIn(ctx, tx, organizationtokens.OfUser{User: user})
	})
}
