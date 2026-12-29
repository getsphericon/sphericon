// Package organizationaccess ends a person's or a credential's access to an Organization together
// with what stands only as long as it does (ADR 0411, ADR 0412): with the Organization Owner role,
// the Invitations its holder sent from the Organization and their agent connections; with an
// Organization token or an agent connection, the Invitations sent with it. It spans the Organization,
// its Invitations and its credentials, which no module does alone. The other ways to lose the role
// or a connection are with what causes them: User deletion (usecase/userdeletion), the deletion of
// the Organization (usecase/organizationdeletion) and a first proof of an address (identity/signup).
package organizationaccess

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/identity/invitations"
	"github.com/getsphericon/sphericon/internal/domain/identity/organizations"
	"github.com/getsphericon/sphericon/internal/domain/identity/organizationtokens"
	"github.com/getsphericon/sphericon/internal/infra/events"
)

// Modules are what the use case composes.
type Modules struct {
	Organizations *organizations.Module
	Invitations   *invitations.Module
	Tokens        *organizationtokens.Module
	APITokens     *apitokens.Module
}

// UseCase ends access to Organizations over the event bus.
type UseCase struct {
	bus         *events.Bus
	orgs        *organizations.Module
	invitations *invitations.Module
	tokens      *organizationtokens.Module
	apiTokens   *apitokens.Module
}

// New returns the use case.
func New(bus *events.Bus, m Modules) *UseCase {
	return &UseCase{bus: bus, orgs: m.Organizations, invitations: m.Invitations, tokens: m.Tokens, apiTokens: m.APITokens}
}

// RemoveOwner is organizations.Module.RemoveWith with what ends with the role.
func (u *UseCase) RemoveOwner(ctx context.Context, c organizations.Caller, userID int64) error {
	return u.orgs.RemoveWith(ctx, c, userID, u.endOfOwner(ctx))
}

// HandOver is organizations.Module.HandOverWith with what ends with the caller's role.
func (u *UseCase) HandOver(ctx context.Context, c organizations.Caller, userID int64) error {
	return u.orgs.HandOverWith(ctx, c, userID, u.endOfOwner(ctx))
}

// endOfOwner ends what stands only as long as the lost role, in the transaction that takes it.
func (u *UseCase) endOfOwner(ctx context.Context) organizations.OwnerEnded {
	return func(tx events.InTx, lost organizations.Ownership) error {
		if err := u.invitations.EndOfOrganizationOwnerIn(ctx, tx, lost); err != nil {
			return err
		}
		connections, err := u.tokens.EndOfOwnerIn(ctx, tx, lost)
		if err != nil {
			return err
		}
		return u.invitations.EndOfTokensIn(ctx, tx, connections...)
	}
}

// RevokeToken revokes an Organization token and ends the Invitations sent with it.
func (u *UseCase) RevokeToken(ctx context.Context, c organizations.Caller, id int64) error {
	return u.inTx(ctx, func(tx events.InTx) error {
		if err := u.tokens.RevokeIn(ctx, tx, c, id); err != nil {
			return err
		}
		return u.invitations.EndOfTokensIn(ctx, tx, id)
	})
}

// RevokeAgentConnection disconnects an agent and ends the Invitations it sent.
func (u *UseCase) RevokeAgentConnection(ctx context.Context, c organizations.Caller, id int64) error {
	return u.inTx(ctx, func(tx events.InTx) error {
		if err := u.tokens.RevokeAgentConnectionIn(ctx, tx, c, id); err != nil {
			return err
		}
		return u.invitations.EndOfTokensIn(ctx, tx, id)
	})
}

// Refresh is organizationtokens.Module.Refresh: a connection it ends for a replayed refresh token
// takes its Invitations with it.
func (u *UseCase) Refresh(ctx context.Context, in apitokens.RefreshInput) (*apitokens.Issued, error) {
	return u.tokens.Refresh(ctx, in, func(tx events.InTx, connections []int64) error {
		return u.invitations.EndOfTokensIn(ctx, tx, connections...)
	})
}

// RevokeAllOfUser ends every Personal token and Agent connection of the User usr, those to
// Organizations too with the Invitations they sent, in one transaction (ADR 0382).
func (u *UseCase) RevokeAllOfUser(ctx context.Context, usr *ent.User) error {
	return u.inTx(ctx, func(tx events.InTx) error {
		if err := u.apiTokens.RevokeAllOfUserIn(ctx, tx, usr); err != nil {
			return err
		}
		connections, err := u.tokens.RevokeOfUserIn(ctx, tx, organizationtokens.OfUser{User: usr})
		if err != nil {
			return err
		}
		return u.invitations.EndOfTokensIn(ctx, tx, connections...)
	})
}

// inTx runs write in a transaction of the bus.
func (u *UseCase) inTx(ctx context.Context, write func(tx events.InTx) error) error {
	return u.bus.WithinWorkspaceLocksTx(ctx, nil, write)
}
