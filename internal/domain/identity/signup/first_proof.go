package signup

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships"
	"github.com/getsphericon/sphericon/internal/domain/identity/secondfactors"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/infra/events"
)

// FirstProof ends the credentials set up before the first proof of an address (ADR 0170).
type FirstProof struct {
	bus         *events.Bus
	users       *users.Module
	memberships *memberships.Module
	tokens      *apitokens.Module
	factors     *secondfactors.Module
}

// NewFirstProof builds the first-proof steps of provider sign-in and password recovery.
func NewFirstProof(bus *events.Bus, accounts *users.Module, members *memberships.Module, tokens *apitokens.Module, factors *secondfactors.Module) *FirstProof {
	return &FirstProof{bus: bus, users: accounts, memberships: members, tokens: tokens, factors: factors}
}

// linkToHolder links the provider's identity to the Verified User holderID who holds its email
// (users.Module.LinkToHolderIn). When that proof is the address's first, what was set up before it
// goes in the same transaction (afterProofIn).
func (m *FirstProof) linkToHolder(ctx context.Context, holderID int64, in users.ProviderLogin) (*ent.User, int64, error) {
	var linked *ent.User
	var identityID int64
	err := m.bus.WithinTx(ctx, func(tx *ent.Client, _ events.Publisher) error {
		link, err := m.users.LinkToHolderIn(ctx, tx, holderID, in)
		if err != nil {
			return err
		}
		identityID = link.IdentityID
		linked, err = m.afterProofIn(ctx, tx, link.User, link.FirstProof)
		return err
	})
	return linked, identityID, err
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
		if err := m.tokens.RevokeOfUser(ctx, tx.Scoped(ms.WorkspaceID), u.ID); err != nil {
			return nil, err
		}
	}
	return m.factors.ClearFactorAndPasskeysIn(ctx, tx, u.ID)
}
