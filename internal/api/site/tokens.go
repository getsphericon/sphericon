package site

import (
	"context"
	"github.com/getsphericon/sphericon/internal/api/site/resources"

	siteapi "github.com/getsphericon/sphericon/gen/site"
)

// SiteTokensList returns the workspace's API tokens (Agent connections are listed apart, ADR 0061); a
// revoked one stays listed, marked by its revoked_at.
func (h *Handlers) SiteTokensList(ctx context.Context, _ siteapi.SiteTokensListParams) ([]siteapi.SiteApiTokenResource, error) {
	scoped := workspaceScope(ctx)

	tokens, err := h.APITokens.List(ctx, scoped)
	if err != nil {
		return nil, err
	}

	items := mapper.TokensToResources(tokens)
	return items, nil
}

// SiteTokensCreate mints a workspace API token. The full secret is returned once;
// only its SHA-256 hash and public prefix are stored.
func (h *Handlers) SiteTokensCreate(ctx context.Context, req *siteapi.SiteCreateTokenInput, _ siteapi.SiteTokensCreateParams) (*siteapi.SiteCreateTokenResponse, error) {
	scoped := workspaceScope(ctx)

	// Owners and admins may grant any scope of the vocabulary.
	minted, err := h.APITokens.Mint(ctx, scoped, inputs.TokenCreate(req))
	if err != nil {
		return nil, err
	}

	return &siteapi.SiteCreateTokenResponse{
		Token:    minted.Value,
		Resource: mapper.TokenToResource(minted.Token),
	}, nil
}

// SiteTokensUpdate renames an active workspace API token.
func (h *Handlers) SiteTokensUpdate(ctx context.Context, req *siteapi.SiteUpdateTokenInput, params siteapi.SiteTokensUpdateParams) (*siteapi.SiteApiTokenResource, error) {
	scoped := workspaceScope(ctx)

	row, err := h.APITokens.Rename(ctx, scoped, resources.EntityKey(params.ID), string(req.Name))
	if err != nil {
		return nil, err
	}
	res := mapper.TokenToResource(row)
	return &res, nil
}

// SiteTokensDelete revokes (soft-deletes) a workspace API token.
func (h *Handlers) SiteTokensDelete(ctx context.Context, params siteapi.SiteTokensDeleteParams) error {
	scoped := workspaceScope(ctx)

	id := resources.EntityKey(params.ID)

	// An unknown, foreign or already-revoked id is a 404.
	err := h.APITokens.Revoke(ctx, scoped, id)
	if err != nil {
		return err
	}
	return nil
}
