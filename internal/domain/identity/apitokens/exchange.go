package apitokens

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/apitoken"
	"github.com/getsphericon/sphericon/ent/membership"
	"github.com/getsphericon/sphericon/ent/oauthrefreshtoken"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/identity/admission"
	"github.com/getsphericon/sphericon/internal/domain/identity/oauthclients"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/identityevents"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

const (
	// AccessTokenTTL is how long an issued access token authenticates (MCP: short-lived).
	AccessTokenTTL = time.Hour
	// RefreshTokenTTL is how long a refresh token can be exchanged; every rotation starts it anew.
	RefreshTokenTTL = 30 * 24 * time.Hour
)

// ErrScopeExceedsGrant is a refresh that asks for a scope the grant does not hold (RFC 6749
// section 5.2, invalid_scope). Every other refusal of an exchange is oauthclients.ErrInvalidGrant.
var ErrScopeExceedsGrant = validation.Refuse("apitokens: scope exceeds the original grant", i18n.ErrorsOauthScopeExceedsGrant)

var (
	errUnknownRefreshToken = oauthclients.InvalidGrant("unknown or expired refresh token")
	// errRefreshReuse means a refresh token was presented that is already used (or was claimed by
	// a concurrent request): the grant is revoked.
	errRefreshReuse = errors.New("refresh token reuse")
)

// Module mints, lists and revokes the tokens of a Workspace in the scope its caller hands it, and
// issues the tokens whose request names no Workspace scope yet: it exchanges an authorization code
// or a refresh token for an Agent connection (ADR 0016, ADR 0061), the token endpoint's operations. A code or a refresh
// token is a secret that names its grant before any Workspace scope exists, so the module holds a
// *scoped.Unscoped (docs/architecture/workspace-scoping.md, Workspace scoping): it opens a
// refresh's transaction and scopes the Agent connection's writes to the Workspace the claimed
// grant names.
type Module struct {
	ent     *scoped.Unscoped
	clients *oauthclients.Module
	admit   *admission.Module
	// profile proves the identity of a User who mints a Personal token.
	profile *users.Profile
	// bus opens the transaction that makes a credential and tells its owner of it.
	bus *events.Bus
	now func() time.Time
}

// New builds the module over the ent client, which opens the transaction of a refresh, the OAuth
// clients whose codes an exchange claims, the admission of a User's own token (Authenticate), the
// proof of identity minting a Personal token takes, the bus and the Instance clock, which a token is
// revoked and expires and an exchange expires by.
func New(client *scoped.Unscoped, clients *oauthclients.Module, admit *admission.Module, profile *users.Profile, bus *events.Bus, now func() time.Time) *Module {
	return &Module{ent: client, clients: clients, admit: admit, profile: profile, bus: bus, now: now}
}

// Issued is what an exchange issues: the access token, the refresh token that replaces it and
// the scopes it carries.
type Issued struct {
	AccessToken  string
	RefreshToken string
	Scopes       []string
}

// RefreshInput is a token request with a refresh token: the token, the client it was issued to (the
// grant's, api_token.oauth_client) and the scope asked for (empty keeps the grant's).
type RefreshInput struct {
	RefreshToken string
	ClientID     string
	Scope        string
}

// ExchangeCode trades an authorization code (with its PKCE verifier) for an Agent connection, an API
// token of the approving User's Membership that expires, plus the first refresh token of the
// grant. The code is claimed through oauthclients.Module.ClaimCodeIn, which checks the request first.
// The owner is told by mail of the Agent connection made (ADR 0382).
func (m *Module) ExchangeCode(ctx context.Context, in oauthclients.CodeClaim) (*Issued, error) {
	var out *Issued
	err := m.bus.WithinTx(ctx, func(client *ent.Client) error {
		tx, err := m.bus.UnscopedIn(client)
		if err != nil {
			return err
		}
		now := m.now()
		grant, err := m.clients.ClaimCodeIn(ctx, tx, in)
		if err != nil {
			return err
		}
		// The Agent connection of the Workspace the code names: the code is the secret that names it.
		minted, err := issueAgentConnection(ctx, tx.Scoped(grant.WorkspaceID), grant, now.Add(AccessTokenTTL))
		if err != nil {
			return err
		}
		refresh, err := newRefreshToken(ctx, tx, minted.Token.ID, now)
		if err != nil {
			return err
		}
		out = &Issued{AccessToken: minted.Value, RefreshToken: refresh, Scopes: grant.Scopes}
		owner, err := tx.Membership.Query().Where(membership.ID(grant.MembershipID)).QueryUser().Only(ctx)
		if err != nil {
			return err
		}
		return m.bus.PublishIn(ctx, client, created(identityevents.NameUserAgentConnectionCreated, owner, minted.Token))
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// NarrowScopes is the scopes of a grant that holds held after a refresh that asks for asked, the
// scope parameter of the token request: the grant's while it asks for none. A scope parameter narrows
// the grant for good (RFC 6749 section 6) and never widens it (ErrScopeExceedsGrant).
func NarrowScopes(held []string, asked string) ([]string, error) {
	want := lo.Uniq(strings.Fields(asked))
	if len(want) == 0 {
		return held, nil
	}
	if !lo.Every(held, want) {
		return nil, ErrScopeExceedsGrant
	}
	return want, nil
}

// Refresh trades a refresh token for a new access token and the next refresh token. The
// Agent connection keeps its row (and prefix); only its secret and expiry rotate.
// A refresh token is single use: presenting a used one revokes the grant.
func (m *Module) Refresh(ctx context.Context, in RefreshInput) (*Issued, error) {
	row, err := m.ent.OAuthRefreshToken.Query().
		Where(oauthrefreshtoken.TokenHash(credentials.HashSecret(in.RefreshToken))).
		WithAPIToken(func(q *ent.APITokenQuery) { q.WithOauthClient() }).
		Only(ctx)
	if err != nil {
		return nil, db.NotFoundAs(err, errUnknownRefreshToken)
	}
	token := row.Edges.APIToken

	switch {
	case token.Edges.OauthClient == nil:
		// A grant with no client (a Personal token, a Workspace API token) is no Agent connection:
		// never matched against the client that presents it.
		return nil, oauthclients.InvalidGrant("refresh token has no client")
	case token.Edges.OauthClient.ClientID != in.ClientID:
		return nil, oauthclients.InvalidGrant("refresh token was issued to another client")
	case row.UsedAt != nil:
		return nil, m.revokeGrant(ctx, token)
	case token.RevokedAt != nil, !row.ExpiresAt.After(m.now()):
		return nil, errUnknownRefreshToken
	}
	scopes, err := NarrowScopes(token.Scopes, in.Scope)
	if err != nil {
		return nil, err
	}
	var access, next string
	err = m.inTx(ctx, func(tx *scoped.Unscoped) error {
		now := m.now()
		// Single use: only the request that flips used_at wins.
		err := lifecycle.Latch(ctx, func(ctx context.Context) (bool, error) {
			claimed, err := tx.OAuthRefreshToken.Update().
				Where(oauthrefreshtoken.ID(row.ID), oauthrefreshtoken.UsedAtIsNil(), oauthrefreshtoken.ExpiresAtGT(now)).
				SetUsedAt(now).
				Save(ctx)
			return claimed > 0, err
		})
		if errors.Is(err, lifecycle.ErrInvalidTransition) {
			return errRefreshReuse
		}
		if err != nil {
			return err
		}
		// The Agent connection's Workspace: the refresh token is the secret that names its grant.
		value, rotated, err := rotateAgentConnection(ctx, tx.Scoped(token.WorkspaceID), token, scopes, now.Add(AccessTokenTTL))
		if err != nil {
			return err
		}
		if !rotated {
			return errUnknownRefreshToken
		}
		access = value
		// The grant's refresh tokens that expired go as it rotates.
		if _, err := tx.OAuthRefreshToken.Delete().
			Where(oauthrefreshtoken.APITokenID(token.ID), oauthrefreshtoken.ExpiresAtLT(now)).
			Exec(ctx); err != nil {
			return err
		}
		next, err = newRefreshToken(ctx, tx, token.ID, now)
		return err
	})
	if errors.Is(err, errRefreshReuse) {
		return nil, m.revokeGrant(ctx, token)
	}
	if err != nil {
		return nil, err
	}
	return &Issued{AccessToken: access, RefreshToken: next, Scopes: scopes}, nil
}

// issueAgentConnection stores the Agent connection of the claimed code grant in the Workspace s, expiring at
// expiresAt, and returns it with its secret: the API token of the approving User's Membership, so
// it ends with it, named after the client and naming it, which tells it apart from a Personal
// token. The scopes are the consent's, which oauthclients checked against the User's Role.
func issueAgentConnection(ctx context.Context, s *scoped.Scoped, grant *ent.OAuthCode, expiresAt time.Time) (Minted, error) {
	return mint(ctx, s, newToken{
		name:        grant.Edges.Client.Name,
		scopes:      grant.Scopes,
		expiresAt:   &expiresAt,
		owner:       &grant.MembershipID,
		oauthClient: &grant.ClientID,
	})
}

// rotateAgentConnection gives the active Agent connection token of the Workspace s a fresh secret, scopes
// and expiry, keeping its row and prefix, and returns its new value; false when it was revoked
// meanwhile.
func rotateAgentConnection(ctx context.Context, s *scoped.Scoped, token *ent.APIToken, scopes []string, expiresAt time.Time) (value string, rotated bool, err error) {
	secret := credentials.GenerateTokenSecret()
	n, err := s.APIToken().Update().
		Where(apitoken.ID(token.ID), apitoken.RevokedAtIsNil()).
		SetSecretHash(credentials.HashSecret(secret)).
		SetScopes(scopes).
		SetExpiresAt(expiresAt).
		Save(ctx)
	if err != nil || n == 0 {
		return "", false, err
	}
	return credentials.APIToken.Value(token.Prefix, secret), true, nil
}

// newRefreshToken stores a fresh refresh token for the grant of the Agent connection apiTokenID on
// the transaction tx, valid from now, and returns its plaintext. Its client is the grant's.
func newRefreshToken(ctx context.Context, tx *scoped.Unscoped, apiTokenID int64, now time.Time) (string, error) {
	plain := credentials.GenerateTokenSecret()
	_, err := tx.OAuthRefreshToken.Create().
		SetTokenHash(credentials.HashSecret(plain)).
		SetAPITokenID(apiTokenID).
		SetExpiresAt(now.Add(RefreshTokenTTL)).
		Save(ctx)
	return plain, err
}

// revokeGrant revokes the grant's Agent connection unless it is revoked already (a rotated refresh token
// was replayed, so the connector's credentials may be stolen, ADR 0016) and answers invalid_grant.
func (m *Module) revokeGrant(ctx context.Context, token *ent.APIToken) error {
	err := m.revoke(ctx, m.ent.Scoped(token.WorkspaceID), apitoken.ID(token.ID))
	// A grant revoked meanwhile is what this wanted.
	if err != nil && !errors.Is(err, lifecycle.ErrInvalidTransition) {
		return err
	}
	return oauthclients.InvalidGrant("refresh token was already used; the grant is revoked")
}

// inTx runs fn in a transaction, committing when it returns nil.
func (m *Module) inTx(ctx context.Context, fn func(tx *scoped.Unscoped) error) error {
	tx, err := m.ent.Tx(ctx)
	if err != nil {
		return err
	}
	if err := fn(m.ent.InTx(tx)); err != nil {
		return errors.Join(err, tx.Rollback())
	}
	return tx.Commit()
}
