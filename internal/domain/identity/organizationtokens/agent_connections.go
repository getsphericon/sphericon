package organizationtokens

import (
	"context"
	"errors"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/organization"
	"github.com/getsphericon/sphericon/ent/organizationoauthrefreshtoken"
	"github.com/getsphericon/sphericon/ent/organizationtoken"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/user"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships"
	"github.com/getsphericon/sphericon/internal/domain/identity/oauthclients"
	"github.com/getsphericon/sphericon/internal/domain/identity/organizationaudit"
	"github.com/getsphericon/sphericon/internal/domain/identity/organizations"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/identityevents"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/vocabulary/apiversion"
	orgrole "github.com/getsphericon/sphericon/internal/vocabulary/organizationrole"
)

// An agent connection to an Organization (ADR 0412) is an organization_tokens row that names an
// OAuth client; created_by_id is the Organization Owner who consented. It does what an Organization
// token does, is accepted by /mcp alone, and ends with that User's Organization Owner role, their
// deletion and the Organization's. Any Organization Owner sees it and ends it.

var errRefreshReuse = errors.New("organizationtokens: refresh token reuse")

// isAgentConnection is the agent connections that are not ended.
func isAgentConnection() predicate.OrganizationToken {
	return organizationtoken.And(organizationtoken.OauthClientIDNotNil(), organizationtoken.RevokedAtIsNil())
}

// AgentConnections lists the agent connections of the caller's Organization, the oldest first, each
// with the User who made it.
func (m *Module) AgentConnections(ctx context.Context, c organizations.Caller) ([]*ent.OrganizationToken, error) {
	if err := c.Require(orgrole.Owner); err != nil {
		return nil, err
	}
	return m.ent.OrganizationToken.Query().
		Where(organizationtoken.OrganizationID(c.OrganizationID), isAgentConnection()).
		WithCreatedBy().
		Order(ent.Asc(organizationtoken.FieldID)).
		All(ctx)
}

// RevokeAgentConnectionInInput is the agent connection to end and who ends it.
type RevokeAgentConnectionInInput struct {
	Caller organizations.Caller
	ID     int64
}

// RevokeAgentConnectionIn ends the agent connection id of the caller's Organization now, on tx,
// whoever made it. Any other is apitokens.ErrAgentConnectionNotFound. The Invitations it sent are
// the caller's to end in the same transaction.
func (m *Module) RevokeAgentConnectionIn(ctx context.Context, tx events.InTx, in RevokeAgentConnectionInInput) error {
	c, id := in.Caller, in.ID
	if err := c.Require(orgrole.Owner); err != nil {
		return err
	}
	if err := m.requireOwnerIn(ctx, tx, c); err != nil {
		return err
	}
	ended, err := m.endIn(ctx, tx, c.Actor, organizationtoken.ID(id), organizationtoken.OrganizationID(c.OrganizationID))
	if err == nil && len(ended) == 0 {
		return apitokens.AgentConnectionNotFound()
	}
	return err
}

// EndOfOwnerIn ends, on the transaction of the change that took the role away, the agent connections
// the lost Owner made to the Organization and the codes that would still become one (ADR 0412), and
// answers the connections it ended, whose Invitations the caller ends.
func (m *Module) EndOfOwnerIn(ctx context.Context, tx events.InTx, lost organizations.Ownership) ([]int64, error) {
	// The codes go first: that waits for an exchange in flight, whose connection is then ended.
	if err := m.clients.EndOrganizationCodesIn(ctx, tx, oauthclients.OrganizationCodes{OrganizationID: lost.OrganizationID, UserID: lost.UserID}); err != nil {
		return nil, err
	}
	return m.endIn(ctx, tx, events.Actor{Kind: events.ActorSystem},
		organizationtoken.OrganizationID(lost.OrganizationID), organizationtoken.CreatedByID(lost.UserID))
}

// OfUser selects what a User takes back of their own agent connections: all of them, or those made
// at or after Since, the confirmation of an email change being undone (ADR 0198).
type OfUser struct {
	User  *ent.User
	Since *time.Time
}

// RevokeOfUserIn ends, on the transaction tx, the User's agent connections to every Organization and
// every code of theirs that would still become one, recorded as theirs (ADR 0382), and answers the
// connections it ended, whose Invitations the caller ends.
func (m *Module) RevokeOfUserIn(ctx context.Context, tx events.InTx, of OfUser) ([]int64, error) {
	if err := m.clients.EndOrganizationCodesIn(ctx, tx, oauthclients.OrganizationCodes{UserID: of.User.ID}); err != nil {
		return nil, err
	}
	which := []predicate.OrganizationToken{organizationtoken.CreatedByID(of.User.ID)}
	if of.Since != nil {
		which = append(which, organizationtoken.CreatedAtGTE(*of.Since))
	}
	return m.endIn(ctx, tx, events.SessionActor(of.User.ID, of.User.Name), which...)
}

// endIn ends the live agent connections that which selects, on the transaction tx, records each as
// actor's and answers their ids.
func (m *Module) endIn(ctx context.Context, tx events.InTx, actor events.Actor, which ...predicate.OrganizationToken) ([]int64, error) {
	u, err := m.bus.UnscopedIn(tx)
	if err != nil {
		return nil, err
	}
	found, err := u.OrganizationToken.Query().
		Where(append(which, isAgentConnection())...).
		Order(ent.Asc(organizationtoken.FieldID)).
		IDs(ctx)
	if err != nil {
		return nil, err
	}
	var ended []int64
	for _, id := range found {
		err := lifecycle.Latch(ctx, func(ctx context.Context) (bool, error) {
			n, err := u.OrganizationToken.Update().
				Where(organizationtoken.ID(id), organizationtoken.RevokedAtIsNil()).
				SetRevokedAt(m.now()).
				Save(ctx)
			return n > 0, err
		})
		// Revoked meanwhile: there is nothing left to end.
		if errors.Is(err, lifecycle.ErrInvalidTransition) {
			continue
		}
		if err != nil {
			return nil, err
		}
		ended = append(ended, id)
		token, err := u.OrganizationToken.Get(ctx, id)
		if err != nil {
			return nil, err
		}
		if err := m.audit.RecordIn(ctx, u, organizationaudit.RecordInput{
			OrganizationID: token.OrganizationID, Actor: actor, Entry: organizationaudit.AgentDisconnect(token),
		}); err != nil {
			return nil, err
		}
	}
	return ended, nil
}

// ConnectedOrganizations is the Organizations the User has an agent connection to, the oldest first.
func (m *Module) ConnectedOrganizations(ctx context.Context, userID int64) ([]*ent.Organization, error) {
	return m.ent.Organization.Query().
		Where(organization.HasTokensWith(organizationtoken.CreatedByID(userID), isAgentConnection())).
		Order(ent.Asc(organization.FieldID)).
		All(ctx)
}

// HasCode reports whether code is the authorization code of an Organization's consent, which
// ExchangeCode takes.
func (m *Module) HasCode(ctx context.Context, code string) (bool, error) {
	_, err := m.clients.OrganizationCode(ctx, m.ent, code)
	if ent.IsNotFound(err) {
		return false, nil
	}
	return err == nil, err
}

// HasRefreshToken reports whether refresh is the refresh token of an agent connection to an
// Organization, which Refresh takes.
func (m *Module) HasRefreshToken(ctx context.Context, refresh string) (bool, error) {
	return m.ent.OrganizationOAuthRefreshToken.Query().
		Where(organizationoauthrefreshtoken.TokenHash(credentials.HashSecret(refresh))).
		Exist(ctx)
}

// ExchangeCode is apitokens.Module.ExchangeCode for the code of an Organization's consent: it makes
// the agent connection with every scope of an Organization and the first refresh token. The User is
// still an Organization Owner, or the grant is invalid. It is recorded in the Organization audit log
// and the User is told by mail (ADR 0382).
func (m *Module) ExchangeCode(ctx context.Context, in oauthclients.CodeClaim) (*apitokens.Issued, error) {
	var out *apitokens.Issued
	err := m.bus.WithinTx(ctx, func(tx *ent.Client) error {
		unscoped, err := m.bus.UnscopedIn(tx)
		if err != nil {
			return err
		}
		grant, err := m.clients.OrganizationCode(ctx, unscoped, in.Code)
		if err != nil {
			return db.NotFoundAs(err, oauthclients.UnknownCode())
		}
		// The User's row before the Organization's locks, the order of a User deletion.
		owner, err := unscoped.User.Query().Where(user.ID(grant.UserID)).ForShare().Only(ctx)
		if err != nil {
			return db.NotFoundAs(err, oauthclients.UnknownCode())
		}
		if err := m.organizations.LockOwnersIn(ctx, tx, grant.OrganizationID); err != nil {
			return err
		}
		if err := m.organizations.HoldIn(ctx, tx, grant.OrganizationID); err != nil {
			return grantRefusal(err)
		}
		if err := m.clients.ClaimOrganizationCodeIn(ctx, unscoped, grant, in); err != nil {
			return err
		}
		if err := m.requireStillOwnerIn(ctx, tx, grant.OrganizationID, grant.UserID); err != nil {
			return err
		}
		now := m.now()
		issued := credentials.OrganizationToken.Generate()
		scopes := lo.Map(Scopes, func(s Scope, _ int) string { return string(s) })
		token, err := tx.OrganizationToken.Create().
			SetOrganizationID(grant.OrganizationID).
			SetName(grant.Edges.Client.Name).
			SetPrefix(issued.Prefix).
			SetSecretHash(credentials.HashSecret(issued.Secret)).
			SetScopes(scopes).
			SetAPIVersion(apiversion.Current).
			SetExpiresAt(now.Add(apitokens.AccessTokenTTL)).
			SetCreatedByID(grant.UserID).
			SetOauthClientID(grant.ClientID).
			Save(ctx)
		if err != nil {
			return err
		}
		refresh, err := newRefreshToken(ctx, unscoped, token.ID, now)
		if err != nil {
			return err
		}
		if err := m.audit.Record(ctx, tx, organizationaudit.RecordInput{
			OrganizationID: grant.OrganizationID, Actor: events.SessionActor(owner.ID, owner.Name),
			Entry: organizationaudit.AgentConnect(token),
		}); err != nil {
			return err
		}
		out = &apitokens.Issued{AccessToken: issued.Value, RefreshToken: refresh, Scopes: scopes}
		return m.bus.PublishIn(ctx, tx, &identityevents.CredentialCreated{
			Action: identityevents.NameUserAgentConnectionCreated, UserID: owner.ID, Email: owner.Email.String(),
			Name: token.Name, OrganizationID: grant.OrganizationID, CreatedAt: token.CreatedAt,
		})
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// requireStillOwnerIn holds, on tx, the User's Organization Owner role, without which a grant makes
// and renews nothing (ADR 0412).
func (m *Module) requireStillOwnerIn(ctx context.Context, tx *ent.Client, organizationID, userID int64) error {
	return grantRefusal(m.requireOwnerIn(ctx, tx,
		organizations.Caller{OrganizationID: organizationID, UserID: userID, Role: orgrole.Owner}))
}

// grantRefusal answers a role or an Organization that is gone as the grant being invalid.
func grantRefusal(err error) error {
	if errors.Is(err, organizations.ErrNotFound) || errors.Is(err, memberships.ErrOrganizationOwnerRequired) {
		return oauthclients.InvalidGrant("the person who approved it is no longer an Organization Owner")
	}
	return err
}

// Refresh is apitokens.Module.Refresh for an agent connection to an Organization: the row keeps its
// id and prefix, its secret and expiry rotate, and a used refresh token revokes it: revoked then
// runs in the transaction of the revocation, for the caller to end what the connection sent.
func (m *Module) Refresh(ctx context.Context, in apitokens.RefreshInput, revoked func(tx events.InTx, connections []int64) error) (*apitokens.Issued, error) {
	unknown := oauthclients.InvalidGrant("unknown or expired refresh token")
	row, err := m.ent.OrganizationOAuthRefreshToken.Query().
		Where(organizationoauthrefreshtoken.TokenHash(credentials.HashSecret(in.RefreshToken))).
		WithOrganizationToken(func(q *ent.OrganizationTokenQuery) { q.WithOauthClient() }).
		Only(ctx)
	if err != nil {
		return nil, db.NotFoundAs(err, unknown)
	}
	token := row.Edges.OrganizationToken
	switch {
	case token.Edges.OauthClient == nil, token.Edges.OauthClient.ClientID != in.ClientID:
		return nil, oauthclients.InvalidGrant("refresh token was issued to another client")
	case row.UsedAt != nil:
		return nil, m.revokeGrant(ctx, token.ID, revoked)
	case token.RevokedAt != nil, token.CreatedByID == nil, !row.ExpiresAt.After(m.now()):
		return nil, unknown
	}
	scopes, err := apitokens.NarrowScopes(token.Scopes, in.Scope)
	if err != nil {
		return nil, err
	}
	var out *apitokens.Issued
	err = m.bus.WithinTx(ctx, func(tx *ent.Client) error {
		unscoped, err := m.bus.UnscopedIn(tx)
		if err != nil {
			return err
		}
		if err := m.requireStillOwnerIn(ctx, tx, token.OrganizationID, *token.CreatedByID); err != nil {
			return err
		}
		now := m.now()
		// Single use: only the request that flips used_at wins.
		err = lifecycle.Latch(ctx, func(ctx context.Context) (bool, error) {
			claimed, err := unscoped.OrganizationOAuthRefreshToken.Update().
				Where(organizationoauthrefreshtoken.ID(row.ID), organizationoauthrefreshtoken.UsedAtIsNil(), organizationoauthrefreshtoken.ExpiresAtGT(now)).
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
		secret := credentials.GenerateTokenSecret()
		rotated, err := tx.OrganizationToken.Update().
			Where(organizationtoken.ID(token.ID), organizationtoken.RevokedAtIsNil()).
			SetScopes(scopes).
			SetSecretHash(credentials.HashSecret(secret)).
			SetExpiresAt(now.Add(apitokens.AccessTokenTTL)).
			Save(ctx)
		if err != nil {
			return err
		}
		if rotated == 0 {
			return unknown
		}
		if _, err := unscoped.OrganizationOAuthRefreshToken.Delete().
			Where(organizationoauthrefreshtoken.OrganizationTokenID(token.ID), organizationoauthrefreshtoken.ExpiresAtLT(now)).
			Exec(ctx); err != nil {
			return err
		}
		next, err := newRefreshToken(ctx, unscoped, token.ID, now)
		if err != nil {
			return err
		}
		out = &apitokens.Issued{AccessToken: credentials.OrganizationToken.Value(token.Prefix, secret), RefreshToken: next, Scopes: scopes}
		return nil
	})
	if errors.Is(err, errRefreshReuse) {
		return nil, m.revokeGrant(ctx, token.ID, revoked)
	}
	if err != nil {
		return nil, err
	}
	return out, nil
}

// revokeGrant ends the connection whose rotated refresh token was replayed, so its credentials may
// be stolen (ADR 0016), and answers invalid_grant.
func (m *Module) revokeGrant(ctx context.Context, id int64, revoked func(tx events.InTx, connections []int64) error) error {
	err := m.bus.WithinTx(ctx, func(tx *ent.Client) error {
		ended, err := m.endIn(ctx, tx, events.Actor{Kind: events.ActorSystem}, organizationtoken.ID(id))
		if err != nil {
			return err
		}
		return revoked(tx, ended)
	})
	if err != nil {
		return err
	}
	return oauthclients.InvalidGrant("refresh token was already used; the grant is revoked")
}

// newRefreshToken stores a fresh refresh token of the connection tokenID, valid from now, and
// returns its plaintext.
func newRefreshToken(ctx context.Context, u *scoped.Unscoped, tokenID int64, now time.Time) (string, error) {
	plain := credentials.GenerateTokenSecret()
	_, err := u.OrganizationOAuthRefreshToken.Create().
		SetTokenHash(credentials.HashSecret(plain)).
		SetOrganizationTokenID(tokenID).
		SetExpiresAt(now.Add(apitokens.RefreshTokenTTL)).
		Save(ctx)
	return plain, err
}
