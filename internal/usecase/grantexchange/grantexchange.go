// Package grantexchange is the two operations of the OAuth token endpoint (ADR 0016): a code or a
// refresh token is a grant of a Workspace's Agent connection (identity/apitokens) or of an agent
// connection to an Organization (identity/organizationtokens, ADR 0412), and which it is, its secret
// alone says. It spans the two and the Invitations a connection to an Organization takes with it,
// which no module does alone.
package grantexchange

import (
	"context"

	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/identity/invitations"
	"github.com/getsphericon/sphericon/internal/domain/identity/oauthclients"
	"github.com/getsphericon/sphericon/internal/domain/identity/organizationtokens"
	"github.com/getsphericon/sphericon/internal/infra/events"
)

// Modules are what the use case composes.
type Modules struct {
	APITokens          *apitokens.Module
	OrganizationTokens *organizationtokens.Module
	Invitations        *invitations.Module
}

// UseCase exchanges grants for tokens.
type UseCase struct {
	apiTokens     *apitokens.Module
	organizations *organizationtokens.Module
	invitations   *invitations.Module
}

// New returns the use case.
func New(m Modules) *UseCase {
	return &UseCase{apiTokens: m.APITokens, organizations: m.OrganizationTokens, invitations: m.Invitations}
}

// ExchangeCode exchanges an authorization code where it was stored: a consent to an Organization or
// to a Workspace.
func (u *UseCase) ExchangeCode(ctx context.Context, in oauthclients.CodeClaim) (*apitokens.Issued, error) {
	ofOrganization, err := u.organizations.HasCode(ctx, in.Code)
	if err != nil {
		return nil, err
	}
	if ofOrganization {
		return u.organizations.ExchangeCode(ctx, in)
	}
	return u.apiTokens.ExchangeCode(ctx, in)
}

// Refresh is ExchangeCode for a refresh token. A connection to an Organization that a replayed
// refresh token ends takes its Invitations with it.
func (u *UseCase) Refresh(ctx context.Context, in apitokens.RefreshInput) (*apitokens.Issued, error) {
	ofOrganization, err := u.organizations.HasRefreshToken(ctx, in.RefreshToken)
	if err != nil {
		return nil, err
	}
	if !ofOrganization {
		return u.apiTokens.Refresh(ctx, in)
	}
	return u.organizations.Refresh(ctx, in, func(tx events.InTx, connections []int64) error {
		return u.invitations.EndOfTokensIn(ctx, tx, connections...)
	})
}
