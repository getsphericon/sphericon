package apitokens

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/apitoken"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships/access"
	"github.com/getsphericon/sphericon/internal/domain/identity/oauthclients"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// ErrInvalidToken is the refusal of a presented token that is malformed, unknown, of a Workspace that is not live,
// revoked, expired, of a Deactivated member, or its secret does not match: an unauthenticated request.
var ErrInvalidToken = validation.Unauthorized("apitokens: invalid token", i18n.ErrorsTokenInvalid)

// Authenticated is a token Authenticate accepted: its row, with its Membership (its User and
// Workspace) and its OAuth client loaded, who acts with it, and whether it is an Agent connection
// (ADR 0061), whose scopes may lock its sends (ADR 0132).
type Authenticated struct {
	Token           *ent.APIToken
	Actor           events.Actor
	AgentConnection bool
}

// Authenticate accepts the presented token, an API token, a Personal token or an Agent connection,
// and names who acts with it. A User's own token acts as its User, with itself as the credential
// (ADR 0061, ADR 0132), and is admitted as the User's own session is (admission.AdmitMembership:
// the Two-factor requirement, a token carries no Second factor step); the Workspace's API token is
// no User's, acts as itself and is not admitted. A token that cannot be used is ErrInvalidToken;
// a failure to read it is returned as it is, never as ErrInvalidToken, so a database outage is no
// answer about the token.
func (m *Module) Authenticate(ctx context.Context, presented string) (Authenticated, error) {
	parsed := credentials.APIToken.Parse(presented)
	if parsed == nil {
		return Authenticated{}, ErrInvalidToken
	}
	token, err := m.ent.APIToken.Query().
		Where(apitoken.Prefix(parsed.Prefix), apitoken.HasWorkspaceWith(workspaces.Live())).
		WithMembership(func(q *ent.MembershipQuery) { q.WithUser().WithWorkspace() }).
		WithOauthClient().
		First(ctx)
	if ent.IsNotFound(err) {
		return Authenticated{}, ErrInvalidToken
	}
	if err != nil {
		return Authenticated{}, err
	}
	now := m.now()
	if token.RevokedAt != nil || (token.ExpiresAt != nil && token.ExpiresAt.Before(now)) ||
		!credentials.VerifySecret(parsed.Secret, token.SecretHash) {
		return Authenticated{}, ErrInvalidToken
	}
	tok := events.ActorToken{ID: token.ID, Name: token.Name}
	ms := token.Edges.Membership
	if ms == nil {
		return Authenticated{Token: token, Actor: events.APITokenActor(tok)}, nil
	}
	if access.IsDeactivated(ms) {
		return Authenticated{}, ErrInvalidToken
	}
	if err := m.admit.AdmitMembership(ctx, ms, now); err != nil {
		return Authenticated{}, err
	}
	if !agentConnection(token) {
		return Authenticated{Token: token, Actor: events.PersonalTokenActor(ms.UserID, ms.Edges.User.Name, tok)}, nil
	}
	c := token.Edges.OauthClient
	actor := events.AgentConnectionActor(ms.UserID, ms.Edges.User.Name, tok,
		events.AgentConnectionClient{Name: c.Name, Host: oauthclients.ClientHost(c.ClientID)})
	return Authenticated{Token: token, Actor: actor, AgentConnection: true}, nil
}
