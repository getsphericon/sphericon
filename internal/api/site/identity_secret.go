package site

import (
	"context"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/api/site/resources"
)

// SiteIdentitySecretGet returns the Workspace's Identity secret, none until one is generated
// (ADR 0171).
func (h *Handlers) SiteIdentitySecretGet(ctx context.Context, _ siteapi.SiteIdentitySecretGetParams) (*siteapi.SiteIdentitySecretResource, error) {
	secret, err := h.IdentityTokens.Secret(ctx, workspaceScope(ctx))
	if err != nil {
		return nil, err
	}
	return new(mapper.IdentitySecretToResource(resources.IdentitySecret{Secret: secret})), nil
}

// SiteIdentitySecretRegenerate generates the Workspace's Identity secret, replacing the one it had,
// and returns it.
func (h *Handlers) SiteIdentitySecretRegenerate(ctx context.Context, _ siteapi.SiteIdentitySecretRegenerateParams) (*siteapi.SiteIdentitySecretResource, error) {
	secret, err := h.IdentityTokens.Regenerate(ctx, workspaceScope(ctx))
	if err != nil {
		return nil, err
	}
	return new(mapper.IdentitySecretToResource(resources.IdentitySecret{Secret: secret})), nil
}
