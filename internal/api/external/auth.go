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

func (h *Handlers) MeGet(ctx context.Context) (externalapi.MeGetRes, error) {
	// The security handler admitted the token, so the request carries it.
	token, err := h.Tokens.Get(ctx, auth.TokenScoped(ctx), auth.GetTokenAuth(ctx).TokenID)
	if err != nil {
		return nil, err
	}

	info := mapper.APITokenToInfo(token)
	return &info, nil
}

func (h *Handlers) TokensList(ctx context.Context, params externalapi.TokensListParams) (externalapi.TokensListRes, error) {
	page, err := h.Tokens.Page(ctx, auth.TokenScoped(ctx), pagination.NewestParamsOf(params.Cursor, params.Limit))
	if err != nil {
		return nil, err
	}
	return mapper.APITokenList(page), nil
}

func (h *Handlers) TokensCreate(ctx context.Context, req *externalapi.CreateAPITokenInput, _ externalapi.TokensCreateParams) (externalapi.TokensCreateRes, error) {
	// A token can only mint scopes it holds itself (tokens:write is not a way to
	// gain send or any other power).
	minted, err := h.Tokens.MintWithin(ctx, auth.TokenScoped(ctx), auth.GetTokenAuth(ctx).Scopes, inputs.ApiTokenCreate(req))
	if err != nil {
		return nil, fmt.Errorf("create token: %w", err)
	}
	return mintedResponse(minted), nil
}

// InitialTokensCreate mints the Instance's first token, which no caller token can mint yet: the
// request presents the bootstrap token instead (apitokens.Module.Bootstrap).
func (h *Handlers) InitialTokensCreate(ctx context.Context, req *externalapi.CreateAPITokenInput) (externalapi.InitialTokensCreateRes, error) {
	minted, err := h.Tokens.Bootstrap(ctx, BootstrapToken(ctx), inputs.ApiTokenCreate(req))
	if err != nil {
		return nil, err
	}
	return mintedResponse(minted), nil
}

// TokensGet reads one API token of the Workspace, never its secret.
func (h *Handlers) TokensGet(ctx context.Context, params externalapi.TokensGetParams) (externalapi.TokensGetRes, error) {
	token, err := h.Tokens.Read(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.TokenID))
	if err != nil {
		return nil, err
	}
	info := mapper.APITokenToInfo(token)
	return &info, nil
}

func (h *Handlers) TokensDelete(ctx context.Context, params externalapi.TokensDeleteParams) (externalapi.TokensDeleteRes, error) {
	id := resources.EntityKey(params.TokenID)

	err := h.Tokens.Revoke(ctx, auth.TokenScoped(ctx), id)
	if err != nil {
		return nil, err
	}
	return &externalapi.TokensDeleteNoContent{}, nil
}

// mintedResponse answers a minted token with its secret, once, and the Location of its read.
func mintedResponse(m apitokens.Minted) *externalapi.CreateAPITokenResponseHeaders {
	minted := mapper.TokenMinted(m)
	return &minted
}
