package signup

import (
	"context"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/identity/invitations"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships"
	"github.com/getsphericon/sphericon/internal/domain/identity/organizationtokens"
	"github.com/getsphericon/sphericon/internal/domain/identity/secondfactors"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/infra/events"
)

// FirstProof ends the credentials set up before the first proof of an address (ADR 0170), and
// those added since an email change that is undone (ADR 0198).
type FirstProof struct {
	bus         *events.Bus
	users       *users.Module
	memberships *memberships.Module
	tokens      *apitokens.Module
	factors     *secondfactors.Module
	// organizations holds the agent connections to Organizations (ADR 0412).
	organizations *organizationtokens.Module
	// invitations holds what such a connection sent, which ends with it.
	invitations *invitations.Module
}

// FirstProofModules are what the first-proof steps end credentials through: the Users and their
// Memberships, the tokens and Second factor of a User, their agent connections to Organizations and
// the Invitations such a connection sent.
type FirstProofModules struct {
	Users         *users.Module
	Memberships   *memberships.Module
	Tokens        *apitokens.Module
	Factors       *secondfactors.Module
	Organizations *organizationtokens.Module
	Invitations   *invitations.Module
}

// NewFirstProof builds the first-proof steps of provider sign-in and password recovery.
func NewFirstProof(bus *events.Bus, m FirstProofModules) *FirstProof {
	return &FirstProof{bus: bus, users: m.Users, memberships: m.Memberships, tokens: m.Tokens, factors: m.Factors, organizations: m.Organizations, invitations: m.Invitations}
}

// linkToHolder links the provider's identity to the Verified User holderID who holds its email
// (users.Module.LinkToHolderIn). When that proof is the address's first, what was set up before it
// goes in the same transaction (afterProofIn).
func (m *FirstProof) linkToHolder(ctx context.Context, holderID int64, in users.ProviderLogin) (*ent.User, error) {
	var linked *ent.User
	err := m.bus.WithinTx(ctx, func(tx *ent.Client) error {
		link, err := m.users.LinkToHolderIn(ctx, tx, holderID, in)
		if err != nil {
			return err
		}
		linked, err = m.afterProofIn(ctx, tx, link.User, link.FirstProof)
		return err
	})
	return linked, err
}

// afterProofIn is the end of a step that proved u's address, on its transaction tx. When
// that proof was the address's first, it drops the ways into the account that were set up before
// it: whoever set them was not shown to control the address, so whoever proves it is the one who
// controls the account (ADR 0170). The Personal tokens and Agent connections go in every Workspace of the
// User, then the Second factor, its Recovery codes and the Passkeys. It returns the User as it
// stands afterwards, its session epoch the last one.
func (m *FirstProof) afterProofIn(ctx context.Context, tx *ent.Client, u *ent.User, firstProof bool) (*ent.User, error) {
	if !firstProof {
		return u, nil
	}
	unscoped, err := m.bus.UnscopedIn(tx)
	if err != nil {
		return nil, err
	}
	held, err := m.memberships.OfUserIn(ctx, unscoped, u.ID)
	if err != nil {
		return nil, err
	}
	for _, ms := range held {
		if err := m.tokens.RevokeOfUser(ctx, scoped.New(tx, ms.WorkspaceID), u.ID); err != nil {
			return nil, err
		}
	}
	if err := m.endOrganizationConnectionsIn(ctx, tx, organizationtokens.OfUser{User: u}); err != nil {
		return nil, err
	}
	return m.factors.ClearFactorAndPasskeysIn(ctx, tx, u.ID)
}

// dropAddedSinceIn drops, on the transaction tx, the ways into the User's account added at or after
// since, the confirmation of an email change being undone (ADR 0198): the Personal tokens and Agent
// connections in every Workspace of the User, the Second factor, Recovery codes and Passkeys, each
// only when it is that new. The Linked identities are the users module's to drop.
func (m *FirstProof) dropAddedSinceIn(ctx context.Context, tx *ent.Client, userID int64, since time.Time) error {
	unscoped, err := m.bus.UnscopedIn(tx)
	if err != nil {
		return err
	}
	held, err := m.memberships.OfUserIn(ctx, unscoped, userID)
	if err != nil {
		return err
	}
	for _, ms := range held {
		if err := m.tokens.RevokeOfUserSince(ctx, scoped.New(tx, ms.WorkspaceID), userID, since); err != nil {
			return err
		}
	}
	owner, err := tx.User.Get(ctx, userID)
	if err != nil {
		return err
	}
	if err := m.endOrganizationConnectionsIn(ctx, tx, organizationtokens.OfUser{User: owner, Since: &since}); err != nil {
		return err
	}
	return m.factors.ClearAddedSinceIn(ctx, tx, userID, since)
}

// endOrganizationConnectionsIn ends the User's agent connections to Organizations that of selects,
// and the Invitations they sent (ADR 0412).
func (m *FirstProof) endOrganizationConnectionsIn(ctx context.Context, tx *ent.Client, of organizationtokens.OfUser) error {
	connections, err := m.organizations.RevokeOfUserIn(ctx, tx, of)
	if err != nil {
		return err
	}
	return m.invitations.EndOfTokensIn(ctx, tx, connections...)
}
