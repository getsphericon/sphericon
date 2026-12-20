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

func (h *Handlers) AuthMeGet(ctx context.Context) (*externalapi.ApiTokenInfo, error) {
	// The security handler admitted the token, so the request carries it.
	token, err := h.Tokens.Get(ctx, auth.TokenScoped(ctx), auth.GetTokenAuth(ctx).TokenID)
	if err != nil {
		return nil, err
	}

	info := mapper.ApiTokenToInfo(token)
	return &info, nil
}

func (h *Handlers) AuthTokensList(ctx context.Context, params externalapi.AuthTokensListParams) (*externalapi.ApiTokenList, error) {
	page, err := h.Tokens.Page(ctx, auth.TokenScoped(ctx), pagination.NewestParamsOf(params.Cursor, params.Limit))
	if err != nil {
		return nil, err
	}
	return mapper.ApiTokenList(page), nil
}

func (h *Handlers) AuthTokensCreate(ctx context.Context, req *externalapi.CreateApiTokenInput, _ externalapi.AuthTokensCreateParams) (*externalapi.CreateApiTokenResponseHeaders, error) {
	// A token can only mint scopes it holds itself (tokens:write is not a way to
	// gain send or any other power).
	minted, err := h.Tokens.MintWithin(ctx, auth.TokenScoped(ctx), auth.GetTokenAuth(ctx).Scopes, inputs.ApiTokenCreate(req))
	if err != nil {
		return nil, fmt.Errorf("create token: %w", err)
	}
	return mintedResponse(minted), nil
}

// AuthTokensBootstrap mints the Instance's first token, which no caller token can mint yet: the
// request presents the bootstrap token instead (apitokens.Module.Bootstrap).
func (h *Handlers) AuthTokensBootstrap(ctx context.Context, req *externalapi.CreateApiTokenInput, params externalapi.AuthTokensBootstrapParams) (*externalapi.CreateApiTokenResponseHeaders, error) {
	minted, err := h.Tokens.Bootstrap(ctx, params.XBootstrapToken, inputs.ApiTokenCreate(req))
	if err != nil {
		return nil, err
	}
	return mintedResponse(minted), nil
}

// AuthTokensGet reads one API token of the Workspace, never its secret.
func (h *Handlers) AuthTokensGet(ctx context.Context, params externalapi.AuthTokensGetParams) (*externalapi.ApiTokenInfo, error) {
	token, err := h.Tokens.Read(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.TokenId))
	if err != nil {
		return nil, err
	}
	info := mapper.ApiTokenToInfo(token)
	return &info, nil
}

func (h *Handlers) AuthTokensDelete(ctx context.Context, params externalapi.AuthTokensDeleteParams) error {
	id := resources.EntityKey(params.TokenId)

	err := h.Tokens.Revoke(ctx, auth.TokenScoped(ctx), id)
	if err != nil {
		return err
	}
	return nil
}

// mintedResponse answers a minted token with its secret, once, and the Location of its read.
func mintedResponse(m apitokens.Minted) *externalapi.CreateApiTokenResponseHeaders {
	minted := mapper.TokenMinted(m)
	return &minted
}
