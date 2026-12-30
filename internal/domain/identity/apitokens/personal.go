package apitokens

import (
	"context"
	"errors"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/apitoken"
	"github.com/getsphericon/sphericon/ent/membership"
	"github.com/getsphericon/sphericon/ent/user"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships/access"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events/identityevents"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/kernel/tokenscope"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/memberrole"
)

// ErrPersonalTokenNotFound refuses a Personal token that is not in the Workspace, is already
// revoked or is another User's while the caller may not see it.
var ErrPersonalTokenNotFound = validation.NotFound("apitokens: personal token not found", i18n.ErrorsPersonalTokenNotFound)

// PersonalInput is what a User chooses when minting a Personal token. Its scopes are the
// contract's PersonalScope, the scopes a User may give a credential of their own (ADR 0061): a
// token-only scope such as tokens:write, which would let the token outlive its User, is none, and
// a request that names one is not decoded.
type PersonalInput struct {
	Name   string
	Scopes []tokenscope.PersonalScope
	// LifetimeDays is how many days the token lasts from its minting; nil, it never expires.
	LifetimeDays *int
	// User is the User of the caller's session and Proof the proof of identity they offer
	// (users.Profile.ProveIdentity).
	User  *ent.User
	Proof users.IdentityProof
}

// GrantableScopes is the scopes a User whose Role is role may give a Personal token, in the
// contract's order: each PersonalScope memberships.MayGrant allows the Role (ADR 0061).
func GrantableScopes(role memberrole.Role) []tokenscope.PersonalScope {
	return lo.Filter(tokenscope.PersonalScopes, func(scope tokenscope.PersonalScope, _ int) bool {
		return memberships.MayGrant(role, []string{string(scope)}) == nil
	})
}

// MintPersonal mints a Personal token of caller, the User's Membership of the Workspace s: a
// credential like an Agent connection but of no agent (ADR 0061). Its scopes are bounded by memberships.MayGrant, as an
// Agent connection's are on the consent screen: the first one beyond caller's Role refuses the whole
// token. It takes the proof of identity of in (users.Profile.ProveIdentity), which must still hold
// where the token is written (users.RequireStillProven), and the owner is told by mail (ADR 0382).
// There the User's row and then the Membership are read, both locked for share: a Membership without
// access is workspaces.ErrNotFound, and its Role decides the scopes. The Role of caller only refuses
// early, before the password is hashed.
// It is returned with its Membership and that Membership's User, and its secret, shown once.
func (m *Module) MintPersonal(ctx context.Context, s *ent.Scoped, caller *ent.Membership, in PersonalInput) (Minted, error) {
	requested := lo.Map(in.Scopes, func(scope tokenscope.PersonalScope, _ int) string { return string(scope) })
	name, scopes, err := checked(Input{Name: in.Name, Scopes: requested})
	if err != nil {
		return Minted{}, err
	}
	if err := memberships.MayGrant(caller.Role, scopes); err != nil {
		return Minted{}, err
	}
	if err := m.profile.ProveIdentity(ctx, in.User, in.Proof); err != nil {
		return Minted{}, err
	}
	var expiresAt *time.Time
	if in.LifetimeDays != nil {
		expiresAt = new(m.now().AddDate(0, 0, *in.LifetimeDays))
	}
	var minted Minted
	err = m.bus.WithinScopedTx(ctx, s, func(ts *ent.Scoped) error {
		unscoped, err := m.bus.UnscopedIn(ts)
		if err != nil {
			return err
		}
		held, err := unscoped.User.Query().Where(user.ID(in.User.ID)).ForShare().Only(ctx)
		if err != nil {
			return err
		}
		if err := users.RequireStillProven(held, in.User); err != nil {
			return err
		}
		member, err := ts.Membership().Query().
			Where(membership.ID(caller.ID), access.Active()).
			ForShare().
			Only(ctx)
		if err != nil {
			return db.NotFoundAs(err, workspaces.ErrNotFound)
		}
		if err := memberships.MayGrant(member.Role, scopes); err != nil {
			return err
		}
		minted, err = mint(ctx, ts, newToken{name: name, scopes: scopes, expiresAt: expiresAt, owner: &member.ID})
		if err != nil {
			return err
		}
		minted.Token, err = ts.APIToken().Query().
			Where(apitoken.ID(minted.Token.ID)).
			WithMembership(func(q *ent.MembershipQuery) { q.WithUser() }).
			Only(ctx)
		if err != nil {
			return err
		}
		return m.bus.PublishIn(ctx, ts, created(identityevents.NameUserPersonalTokenCreated, held, minted.Token))
	})
	if err != nil {
		return Minted{}, err
	}
	return minted, nil
}

// PersonalTokens lists the active Personal tokens of the Workspace s that caller may see, oldest
// first, each with its Membership and that Membership's User: the caller's own, or every member's
// when the Role holds members:manage, the Policy of an Agent connection (ADR 0061).
func (m *Module) PersonalTokens(ctx context.Context, s *ent.Scoped, caller *ent.Membership) ([]*ent.APIToken, error) {
	return s.APIToken().Query().
		Where(isPersonalToken(), visibleTo(caller), apitoken.RevokedAtIsNil()).
		WithMembership(func(q *ent.MembershipQuery) { q.WithUser() }).
		Order(ent.Asc(apitoken.FieldID)).
		All(ctx)
}

// RevokeOfUser retires now every active Personal token and Agent connection the User holds in the
// Workspace s, and the authorization codes that would still become one: at a Deactivation (ADR 0318),
// and for the credentials set up before the User's address was first proven (ADR 0170). The caller
// runs it in a transaction. The codes go first: that waits for an exchange in flight, whose Agent
// connection is then revoked with the rest.
func (m *Module) RevokeOfUser(ctx context.Context, s *ent.Scoped, userID int64) error {
	if err := m.clients.EndCodesOfUser(ctx, s, userID); err != nil {
		return err
	}
	err := m.revoke(ctx, s, apitoken.HasMembershipWith(membership.UserID(userID)))
	if errors.Is(err, lifecycle.ErrInvalidTransition) {
		// None left to revoke.
		return nil
	}
	return err
}

// RevokeOfUserSince is RevokeOfUser of the credentials minted at or after since: the undoing of
// an email change (ADR 0198). Every authorization code goes, whenever approved.
func (m *Module) RevokeOfUserSince(ctx context.Context, s *ent.Scoped, userID int64, since time.Time) error {
	if err := m.clients.EndCodesOfUser(ctx, s, userID); err != nil {
		return err
	}
	err := m.revoke(ctx, s, apitoken.HasMembershipWith(membership.UserID(userID)), apitoken.CreatedAtGTE(since))
	if errors.Is(err, lifecycle.ErrInvalidTransition) {
		// None that new.
		return nil
	}
	return err
}

// RevokePersonal retires the active Personal token id of the Workspace s now on behalf of caller: the
// caller's own, or anyone's when the Role holds members:manage. One the caller may not see is
// ErrPersonalTokenNotFound, as an unknown one is.
func (m *Module) RevokePersonal(ctx context.Context, s *ent.Scoped, caller *ent.Membership, id int64) error {
	err := m.revoke(ctx, s, apitoken.ID(id), isPersonalToken(), visibleTo(caller))
	if errors.Is(err, lifecycle.ErrInvalidTransition) {
		return ErrPersonalTokenNotFound
	}
	return err
}
