package site

import (
	"context"

	"github.com/getsphericon/sphericon/internal/api/site/resources"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
)

// SitePersonalTokensList returns the Workspace's active Personal tokens the caller may see: their
// own, or every member's with members:manage (the Policy of apitokens.Module.PersonalTokens).
func (h *Handlers) SitePersonalTokensList(ctx context.Context, _ siteapi.SitePersonalTokensListParams) ([]siteapi.SitePersonalTokenResource, error) {
	tokens, err := h.APITokens.PersonalTokens(ctx, workspaceScope(ctx), callerMembership(ctx))
	if err != nil {
		return nil, err
	}
	return mapper.PersonalTokensToResources(tokens), nil
}

// SitePersonalTokensCreate mints a Personal token of the caller's own. The full secret is returned
// once; only its SHA-256 hash and public prefix are stored. It takes the User's proof of identity.
func (h *Handlers) SitePersonalTokensCreate(ctx context.Context, req *siteapi.SiteCreatePersonalTokenInput, _ siteapi.SitePersonalTokensCreateParams) (*siteapi.SiteCreatePersonalTokenResponse, error) {
	in := inputs.PersonalTokenCreate(req)
	in.User, in.Proof = h.identityProof(ctx, req.CurrentPassword)
	minted, err := h.APITokens.MintPersonal(ctx, workspaceScope(ctx), callerMembership(ctx), in)
	if err != nil {
		return nil, err
	}
	return new(mapper.PersonalTokenMintedToResource(minted)), nil
}

// SitePersonalTokensDelete revokes a Personal token: the caller's own, or anyone's with
// members:manage.
func (h *Handlers) SitePersonalTokensDelete(ctx context.Context, params siteapi.SitePersonalTokensDeleteParams) error {
	return h.APITokens.RevokePersonal(ctx, workspaceScope(ctx), callerMembership(ctx), resources.EntityKey(params.PersonalTokenID))
}

// SitePersonalTokensGrantableScopes returns the scopes the caller's Role may give a Personal token.
func (h *Handlers) SitePersonalTokensGrantableScopes(ctx context.Context, _ siteapi.SitePersonalTokensGrantableScopesParams) ([]siteapi.PersonalScope, error) {
	return mapper.PersonalScopesToResources(apitokens.GrantableScopes(callerMembership(ctx).Role)), nil
}
