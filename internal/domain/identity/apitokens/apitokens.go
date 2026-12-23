// Package apitokens owns minting and revoking workspace API tokens. Every entry
// point that creates one (the /api token endpoints, bootstrap, the /site settings
// screen) calls it, so the rules are written once: a name is required, scopes come
// from the contract's vocabulary, and a token minted by another token can never
// carry a scope its minter lacks. Handlers stay thin adapters: authorization of
// the caller (scope, role), call, map errors.
//
// OAuth issuing keeps its own rules: its scopes are fixed by the consent screen, and the token
// endpoint's exchange of a code or a refresh token (ExchangeCode, Refresh) issues,
// rotates and revokes an Agent connection and its refresh tokens, which this package owns (ADR 0110). An
// Agent connection is an API token tied to the approving User's Membership and naming the client
// approved (ADR 0061). A Personal token
// is a User's own token that names no client, minted by hand (MintPersonal). The
// Workspace's API tokens below are the rows without a Membership; an Agent connection is listed// and revoked through AgentConnections and RevokeAgentConnection, a Personal token through
// PersonalTokens and RevokePersonal. Which row is which is decided once, in kinds.go.
package apitokens

import (
	"context"
	"crypto/subtle"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/apitoken"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/apiversion"
)

// The unique constraints of the tables this package writes (ADR 0106).
var _ = db.Declare(
	db.Fault("api_tokens_prefix_key", "the prefix is drawn at random (credentials.APIToken.Generate)"),
	db.Fault("oauth_refresh_tokens_token_hash_key", "the refresh token is drawn at random and stored as its hash"),
)

var (
	// ErrScopeEscalation: a token asked to mint a scope it does not hold itself.
	ErrScopeEscalation = validation.Denied("apitokens: cannot grant a scope the minting token lacks", i18n.ErrorsTokenScopeEscalation)
	// ErrExpiryEscalation: a token that expires asked to mint one that outlives it.
	ErrExpiryEscalation = validation.Denied("apitokens: cannot outlive the minting token", i18n.ErrorsTokenExpiryEscalation)
	// ErrNotFound: no such token in this Workspace (unknown or foreign); for Revoke and
	// Rename, also one already revoked.
	ErrNotFound = validation.NotFound("apitokens: token not found", i18n.ErrorsTokenNotFound)
	// ErrBootstrapTokenInvalid: the instance has no bootstrap token, or the request presented
	// another one.
	ErrBootstrapTokenInvalid = validation.Unauthorized("apitokens: invalid bootstrap token", i18n.ErrorsBootstrapTokenInvalid)
)

// Bootstrap mints the first token of an Instance, which no caller token can mint yet: for a request
// that presents the Instance's bootstrap token, a token with any scope of the vocabulary, into the
// oldest live Workspace. The token presented must be the one configured, compared in constant time,
// and an Instance without one admits none (ErrBootstrapTokenInvalid).
func (m *Module) Bootstrap(ctx context.Context, presented string, in Input) (Minted, error) {
	if m.bootstrapToken == "" || subtle.ConstantTimeCompare([]byte(presented), []byte(m.bootstrapToken)) != 1 {
		return Minted{}, ErrBootstrapTokenInvalid
	}
	id, err := m.workspaces.OldestLiveID(ctx)
	if err != nil {
		return Minted{}, fmt.Errorf("apitokens: bootstrap workspace: %w", err)
	}
	// The bootstrap token names the Workspace rather than a login, so the scope is the ingest
	// actor's: no one is audited for the first token.
	return m.Mint(ctx, events.Ingest(m.ent.Scoped(id)), in)
}

// ErrUnknownScope is a scope that is not in the vocabulary (Scopes).
var ErrUnknownScope = validation.RefuseField(fieldname.Scopes, "apitokens: unknown scope", i18n.ErrorsTokenScopeUnknown)

// unknownScope refuses the scope named scope.
func unknownScope(scope string) error {
	return ErrUnknownScope.Args(map[string]any{"Scope": scope})
}

// Input is what a caller chooses when minting.
type Input struct {
	Name      string
	Scopes    []string
	ExpiresAt *time.Time
}

// Minted is a created token and its full secret value, shown to the caller once;
// only a SHA-256 hash and the public prefix are stored.
type Minted struct {
	Token *ent.APIToken
	Value string
}

// Mint creates a token with any scope of the vocabulary. The caller has already
// been authorized to hold that power: a Membership whose Role holds tokens:manage on /site,
// or the bootstrap token (Bootstrap). A token minting another token goes through MintWithin.
func (m *Module) Mint(ctx context.Context, s *ent.Scoped, in Input) (Minted, error) {
	name, scopes, err := checked(in)
	if err != nil {
		return Minted{}, err
	}
	return mint(ctx, s, newToken{name: name, scopes: scopes, expiresAt: in.ExpiresAt})
}

// checked is the name of in by the name rule (validation.Name) and its sorted, distinct scopes,
// or the refusal of the name or of a scope outside the vocabulary.
func checked(in Input) (name string, scopes []string, err error) {
	if name, err = validation.Name(in.Name); err != nil {
		return "", nil, err
	}
	scopes = slices.Compact(slices.Sorted(slices.Values(in.Scopes)))
	for _, sc := range scopes {
		if !validScope(sc) {
			return "", nil, unknownScope(sc)
		}
	}
	return name, scopes, nil
}

// newToken is the row mint stores: the Workspace's when owner is nil and otherwise that
// Membership's own, and an Agent connection's when it names the OAuth client approved.
type newToken struct {
	name        string
	scopes      []string
	expiresAt   *time.Time
	owner       *int64
	oauthClient *int64
}

// mint stores the token t and returns it with its secret.
func mint(ctx context.Context, s *ent.Scoped, t newToken) (Minted, error) {
	issued := credentials.APIToken.Generate()

	create := s.APIToken().Create().
		SetName(t.name).
		SetPrefix(issued.Prefix).
		SetSecretHash(credentials.HashSecret(issued.Secret)).
		SetScopes(t.scopes).
		SetAPIVersion(apiversion.Current).
		SetNillableExpiresAt(t.expiresAt).
		SetNillableMembershipID(t.owner).
		SetNillableOauthClientID(t.oauthClient)
	token, err := create.Save(ctx)
	if err != nil {
		return Minted{}, err
	}
	return Minted{Token: token, Value: issued.Value}, nil
}

// Minter is the token that mints another: the scopes it holds and when it expires, nil for never.
type Minter struct {
	Scopes    []string
	ExpiresAt *time.Time
}

// MintWithin is Mint for a token acting as minter: every requested scope must be
// among the minter's own, so tokens:write cannot be turned into send or any other
// power the minter does not already have, and the new token expires no later than a
// minter that expires (ErrExpiryEscalation).
func (m *Module) MintWithin(ctx context.Context, s *ent.Scoped, minter Minter, in Input) (Minted, error) {
	for _, sc := range in.Scopes {
		if !slices.Contains(minter.Scopes, sc) {
			return Minted{}, ErrScopeEscalation
		}
	}
	if minter.ExpiresAt != nil && (in.ExpiresAt == nil || in.ExpiresAt.After(*minter.ExpiresAt)) {
		return Minted{}, ErrExpiryEscalation
	}
	return m.Mint(ctx, s, in)
}

// List returns the Workspace's API tokens in display order, oldest first; Agent connections are
// not among them. A revoked token stays listed, marked by its revoked_at. Both the /site
// settings screen and the /api token read call it, so the shape of the query is written once.
func (m *Module) List(ctx context.Context, s *ent.Scoped) ([]*ent.APIToken, error) {
	return s.APIToken().Query().Where(isWorkspaceToken()).Order(ent.Asc(apitoken.FieldID)).All(ctx)
}

// ListPage is List one page at a time, in the same order, with the exact totals (ADR 0342).
func (m *Module) ListPage(ctx context.Context, s *ent.Scoped, p pagination.Params) (pagination.Page[*ent.APIToken], error) {
	return pagination.List(ctx, p, s.APIToken().Query().Where(isWorkspaceToken()).Order(ent.Asc(apitoken.FieldID)))
}

// Get returns the Workspace's token with the id, revoked or not and Agent connection or not (the
// credential a request presents, read back by /api's "me"), or ErrNotFound when the Workspace
// has none with that id.
func (m *Module) Get(ctx context.Context, s *ent.Scoped, id int64) (*ent.APIToken, error) {
	token, err := s.APIToken().Get(ctx, id)
	if err != nil {
		return nil, db.NotFoundAs(err, ErrNotFound)
	}
	return token, nil
}

// Read returns the Workspace's API token with the id as List shows it, revoked or not, or
// ErrNotFound when the Workspace has none with that id or it is an Agent connection or a Personal
// token.
func (m *Module) Read(ctx context.Context, s *ent.Scoped, id int64) (*ent.APIToken, error) {
	token, err := s.APIToken().Query().Where(apitoken.ID(id), isWorkspaceToken()).Only(ctx)
	if err != nil {
		return nil, db.NotFoundAs(err, ErrNotFound)
	}
	return token, nil
}

// Revoke retires an active API token now (it stays listed with revoked_at). A token that is unknown,
// belongs to another Workspace, is a User's (an Agent connection or a Personal token) or is already
// revoked is ErrNotFound.
func (m *Module) Revoke(ctx context.Context, s *ent.Scoped, id int64) error {
	err := m.revoke(ctx, s, apitoken.ID(id), isWorkspaceToken())
	if errors.Is(err, lifecycle.ErrInvalidTransition) {
		return ErrNotFound
	}
	return err
}

// revoke retires now the active tokens of the Workspace s that which selects, and is
// lifecycle.ErrInvalidTransition when there is none: what that means is the caller's to say.
func (m *Module) revoke(ctx context.Context, s *ent.Scoped, which ...predicate.APIToken) error {
	return lifecycle.Latch(ctx, func(ctx context.Context) (bool, error) {
		n, err := s.APIToken().Update().
			Where(which...).
			Where(apitoken.RevokedAtIsNil()).
			SetRevokedAt(m.now()).
			Save(ctx)
		return n > 0, err
	})
}

// Rename changes the name of an active API token and returns the updated row. A token that is
// unknown, belongs to another Workspace, is a User's (an Agent connection or a Personal token) or is
// revoked is ErrNotFound; a name the name rule refuses is its refusal (validation.Name).
func (m *Module) Rename(ctx context.Context, s *ent.Scoped, id int64, name string) (*ent.APIToken, error) {
	name, err := validation.Name(name)
	if err != nil {
		return nil, err
	}
	n, err := s.APIToken().Update().
		Where(apitoken.ID(id), isWorkspaceToken(), apitoken.RevokedAtIsNil()).
		SetName(name).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	if n == 0 {
		return nil, ErrNotFound
	}
	return s.APIToken().Get(ctx, id)
}

func validScope(scope string) bool {
	return slices.Contains(Scopes, Scope(scope))
}
