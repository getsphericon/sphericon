// Package organizationtokens owns the credentials of an Organization (ADR 0412). An Organization
// token is what a script manages an Organization's Workspaces and people with through /api. An
// Organization Owner makes and revokes one in the console and the Organization audit log records
// both; no operation of /api makes one. It shares the API token's secret format, hashing, expiry,
// revocation and last use, under a prefix of its own, belongs to the Organization and outlives the
// User who made it. An agent connection (agent_connections.go) is a row of the same kind that an
// Organization Owner's consent made for an OAuth client: it also names that User and ends with their
// Organization Owner role.
package organizationtokens

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/organizationtoken"
	"github.com/getsphericon/sphericon/internal/domain/identity/oauthclients"
	"github.com/getsphericon/sphericon/internal/domain/identity/organizationaudit"
	"github.com/getsphericon/sphericon/internal/domain/identity/organizations"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/apiversion"
	orgrole "github.com/getsphericon/sphericon/internal/vocabulary/organizationrole"
)

// The unique constraints of the tables this package writes (ADR 0106).
var _ = db.Declare(
	db.Fault("organization_tokens_prefix_key", "the prefix is drawn at random (credentials.OrganizationToken.Generate)"),
	db.Fault("organization_oauth_refresh_tokens_token_hash_key", "the refresh token is drawn at random and stored as its hash"),
)

// lastUseGranularity is how often a token's last use is written: a script calls many times a minute.
const lastUseGranularity = time.Minute

var (
	// ErrInvalidToken is the refusal of a presented token that is malformed, unknown, revoked,
	// expired, or whose secret does not match: an unauthenticated request.
	ErrInvalidToken = validation.Unauthorized("organizationtokens: invalid token", i18n.ErrorsTokenInvalid)
	// ErrNotFound is a token that is not an active one of the caller's Organization.
	ErrNotFound = validation.NotFound("organizationtokens: token not found", i18n.ErrorsTokenNotFound)
	// errUnknownScope is a scope that is not in the vocabulary (Scopes).
	errUnknownScope = validation.RefuseField(fieldname.Scopes, "organizationtokens: unknown scope", i18n.ErrorsTokenScopeUnknown)
)

// Modules are what is built above this module: Revoked ends, in the transaction of the revocation,
// what works only while the token does.
type Modules struct {
	Revoked func(ctx context.Context, tx *ent.Client, tokenID int64) error
}

// Module makes, lists, revokes and accepts Organization tokens and agent connections.
type Module struct {
	ent           *ent.Unscoped
	bus           *events.Bus
	organizations *organizations.Module
	clients       *oauthclients.Module
	audit         *organizationaudit.Log
	now           func() time.Time
	ended         func(ctx context.Context, tx *ent.Client, tokenID int64) error
}

// New builds the module over the Instance clock.
func New(unscoped *ent.Unscoped, bus *events.Bus, organizationModule *organizations.Module, clients *oauthclients.Module, now func() time.Time, mods Modules) *Module {
	if now == nil {
		panic("organizationtokens: the Instance clock is required")
	}
	return &Module{ent: unscoped, bus: bus, organizations: organizationModule, clients: clients, audit: organizationaudit.New(), now: now, ended: mods.Revoked}
}

// Input is what an Organization Owner chooses when making a token.
type Input struct {
	Name      string
	Scopes    []string
	ExpiresAt *time.Time
}

// Minted is a new token and its full secret value, shown to the caller once; only a SHA-256 hash
// and the public prefix are stored.
type Minted struct {
	Token *ent.OrganizationToken
	Value string
}

// Mint makes a token of the caller's Organization, who is an Organization Owner, and records it in
// the Organization audit log, in one transaction.
func (m *Module) Mint(ctx context.Context, c organizations.Caller, in Input) (Minted, error) {
	if err := c.Require(orgrole.Owner); err != nil {
		return Minted{}, err
	}
	name, err := validation.Name(in.Name)
	if err != nil {
		return Minted{}, err
	}
	scopes := slices.Compact(slices.Sorted(slices.Values(in.Scopes)))
	for _, s := range scopes {
		if !slices.Contains(Scopes, Scope(s)) {
			return Minted{}, errUnknownScope.Args(map[string]any{"Scope": s})
		}
	}
	issued := credentials.OrganizationToken.Generate()
	var token *ent.OrganizationToken
	err = m.bus.WithinTx(ctx, func(tx *ent.Client) error {
		// No token outlives the deletion of its Organization (ADR 0411).
		if err := m.organizations.HoldIn(ctx, tx, c.OrganizationID); err != nil {
			return err
		}
		token, err = tx.OrganizationToken.Create().
			SetOrganizationID(c.OrganizationID).
			SetName(name).
			SetPrefix(issued.Prefix).
			SetSecretHash(credentials.HashSecret(issued.Secret)).
			SetScopes(scopes).
			SetAPIVersion(apiversion.Current).
			SetNillableExpiresAt(in.ExpiresAt).
			SetCreatedByID(c.UserID).
			Save(ctx)
		if err != nil {
			return err
		}
		return m.audit.Record(ctx, tx, organizationaudit.RecordInput{
			OrganizationID: c.OrganizationID, Actor: c.Actor, Entry: organizationaudit.TokenCreate(token),
		})
	})
	if err != nil {
		return Minted{}, err
	}
	return Minted{Token: token, Value: issued.Value}, nil
}

// List is the tokens of the caller's Organization, the oldest first; a revoked one stays listed,
// marked by its revoked_at.
func (m *Module) List(ctx context.Context, c organizations.Caller) ([]*ent.OrganizationToken, error) {
	if err := c.Require(orgrole.Owner); err != nil {
		return nil, err
	}
	return m.ent.OrganizationToken.Query().
		Where(organizationtoken.OrganizationID(c.OrganizationID), organizationtoken.OauthClientIDIsNil()).
		Order(ent.Asc(organizationtoken.FieldID)).
		All(ctx)
}

// Revoke retires an active token of the caller's Organization now and records it in the
// Organization audit log. Any other token is ErrNotFound.
func (m *Module) Revoke(ctx context.Context, c organizations.Caller, id int64) error {
	if err := c.Require(orgrole.Owner); err != nil {
		return err
	}
	return m.bus.WithinTx(ctx, func(tx *ent.Client) error {
		err := lifecycle.Latch(ctx, func(ctx context.Context) (bool, error) {
			n, err := tx.OrganizationToken.Update().
				Where(organizationtoken.ID(id), organizationtoken.OrganizationID(c.OrganizationID), organizationtoken.RevokedAtIsNil(),
					// An agent connection is ended where it is listed (RevokeAgentConnection).
					organizationtoken.OauthClientIDIsNil()).
				SetRevokedAt(m.now()).
				Save(ctx)
			return n > 0, err
		})
		if errors.Is(err, lifecycle.ErrInvalidTransition) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		if err := m.ended(ctx, tx, id); err != nil {
			return err
		}
		token, err := tx.OrganizationToken.Get(ctx, id)
		if err != nil {
			return err
		}
		return m.audit.Record(ctx, tx, organizationaudit.RecordInput{
			OrganizationID: c.OrganizationID, Actor: c.Actor, Entry: organizationaudit.TokenRevoke(token),
		})
	})
}

// EndOfOrganizationIn removes, on tx, the tokens and agent connections of the Organization id, the
// codes that would still become one and the Idempotency-Keys they sent, for its deletion, which has claimed it (organizations.Module.ClaimIn).
func (m *Module) EndOfOrganizationIn(ctx context.Context, tx events.InTx, id int64) error {
	u, err := m.bus.UnscopedIn(tx)
	if err != nil {
		return err
	}
	if err := m.clients.EndOrganizationCodesIn(ctx, tx, oauthclients.OrganizationCodes{OrganizationID: id}); err != nil {
		return err
	}
	_, err = u.OrganizationToken.Delete().Where(organizationtoken.OrganizationID(id)).Exec(ctx)
	return err
}

// Authenticated is a token Authenticate accepted and who acts with it: an Organization token
// itself, or an agent connection's User.
type Authenticated struct {
	Token *ent.OrganizationToken
	Actor events.Actor
	// UserID is the User an agent connection acts for, 0 for an Organization token.
	UserID int64
}

// Authenticate accepts the presented token and notes its use, at most once a minute. A token that
// cannot be used is ErrInvalidToken; a failure to read it is returned as it is.
func (m *Module) Authenticate(ctx context.Context, presented string) (Authenticated, error) {
	parsed := credentials.OrganizationToken.Parse(presented)
	if parsed == nil {
		return Authenticated{}, ErrInvalidToken
	}
	token, err := m.ent.OrganizationToken.Query().
		Where(organizationtoken.Prefix(parsed.Prefix)).
		WithCreatedBy().
		WithOauthClient().
		Only(ctx)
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
	if err := m.recordUse(ctx, token, now); err != nil {
		return Authenticated{}, err
	}
	tok := events.ActorToken{ID: token.ID, Name: token.Name}
	client := token.Edges.OauthClient
	if client == nil {
		return Authenticated{Token: token, Actor: events.OrganizationTokenActor(tok)}, nil
	}
	user := token.Edges.CreatedBy
	if user == nil {
		return Authenticated{}, ErrInvalidToken
	}
	actor := events.AgentConnectionActor(user.ID, user.Name, tok,
		events.AgentConnectionClient{Name: client.Name, Host: oauthclients.ClientHost(client.ClientID)})
	return Authenticated{Token: token, Actor: actor, UserID: user.ID}, nil
}

// recordUse stores now as the token's last use, unless one within lastUseGranularity is stored.
func (m *Module) recordUse(ctx context.Context, token *ent.OrganizationToken, now time.Time) error {
	if token.LastUsedAt != nil && token.LastUsedAt.After(now.Add(-lastUseGranularity)) {
		return nil
	}
	return m.ent.OrganizationToken.Update().
		Where(organizationtoken.ID(token.ID), organizationtoken.Or(
			organizationtoken.LastUsedAtIsNil(), organizationtoken.LastUsedAtLTE(now.Add(-lastUseGranularity)),
		)).SetLastUsedAt(now).Exec(ctx)
}
