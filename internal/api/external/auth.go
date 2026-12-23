package external

import (
	"context"
	"fmt"

	"github.com/getsphericon/sphericon/internal/api/external/resources"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

func (h *Handlers) MeGet(ctx context.Context) (*externalapi.APITokenInfo, error) {
	// The security handler admitted the token, so the request carries it.
	token, err := h.Tokens.Get(ctx, auth.TokenScoped(ctx), auth.GetTokenAuth(ctx).TokenID)
	if err != nil {
		return nil, err
	}

	return new(mapper.APITokenToInfo(token)), nil
}

func (h *Handlers) TokensList(ctx context.Context, params externalapi.TokensListParams) (*externalapi.APITokenPage, error) {
	page, err := h.Tokens.ListPage(ctx, auth.TokenScoped(ctx), pagination.ParamsOf(params.Page, params.PageSize))
	if err != nil {
		return nil, err
	}
	return mapper.APITokenPage(page), nil
}

func (h *Handlers) TokensCreate(ctx context.Context, req *externalapi.CreateAPITokenInput, _ externalapi.TokensCreateParams) (*externalapi.CreateAPITokenResponseHeaders, error) {
	// A token can only mint scopes it holds itself (tokens:write is not a way to
	// gain send or any other power), and none that outlives it.
	token := auth.GetTokenAuth(ctx)
	minted, err := h.Tokens.MintWithin(ctx, auth.TokenScoped(ctx), apitokens.Minter{Scopes: token.Scopes, ExpiresAt: token.ExpiresAt}, inputs.ApiTokenCreate(req))
	if err != nil {
		return nil, fmt.Errorf("create token: %w", err)
	}
	return mintedResponse(minted), nil
}

// InitialTokensCreate mints the Instance's first token, which no caller token can mint yet: the
// request presents the bootstrap token instead (apitokens.Module.Bootstrap).
func (h *Handlers) InitialTokensCreate(ctx context.Context, req *externalapi.CreateAPITokenInput) (*externalapi.CreateAPITokenResponseHeaders, error) {
	minted, err := h.Tokens.Bootstrap(ctx, BootstrapToken(ctx), inputs.ApiTokenCreate(req))
	if err != nil {
		return nil, err
	}
	return mintedResponse(minted), nil
}

// TokensGet reads one API token of the Workspace, never its secret.
func (h *Handlers) TokensGet(ctx context.Context, params externalapi.TokensGetParams) (*externalapi.APITokenInfo, error) {
	token, err := h.Tokens.Read(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.TokenID))
	if err != nil {
		return nil, err
	}
	return new(mapper.APITokenToInfo(token)), nil
}

func (h *Handlers) TokensDelete(ctx context.Context, params externalapi.TokensDeleteParams) error {
	id := resources.EntityKey(params.TokenID)

	return h.Tokens.Revoke(ctx, auth.TokenScoped(ctx), id)
}

// mintedResponse answers a minted token with its secret, once, and the Location of its read.
func mintedResponse(m apitokens.Minted) *externalapi.CreateAPITokenResponseHeaders {
	return new(mapper.TokenMinted(m))
}
