// Package memberdeactivation is the use case of a member's Deactivation (GLOSSARY, ADR 0318): an
// Owner or Admin takes a member's access away and keeps the Membership. It composes the memberships
// module, which decides the Owner rules and marks the Membership, with the apitokens module, which
// revokes the Personal tokens and Agent connections the Membership held; apitokens sits above
// memberships, so neither can call the other and the two writes meet here, in one transaction.
package memberdeactivation

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships"
	"github.com/getsphericon/sphericon/internal/infra/events"
)

// UseCase deactivates members. Every call receives the Workspace-scoped client built by the entry
// point; the use case opens the transaction the modules it calls join.
type UseCase struct {
	bus         *events.Bus
	memberships *memberships.Module
	tokens      *apitokens.Module
}

// New builds the use case over the bus whose transaction it opens, the memberships it marks and the
// tokens it revokes.
func New(bus *events.Bus, members *memberships.Module, tokens *apitokens.Module) *UseCase {
	return &UseCase{bus: bus, memberships: members, tokens: tokens}
}

// Deactivate deactivates the Membership targetID of the Workspace s on behalf of caller, and in the
// same transaction revokes the Personal tokens and Agent connections its User holds in the
// Workspace, so a refused Deactivation (the only Owner, a missing Permission) revokes nothing. It
// returns the Membership with its User. See memberships.Module.DeactivateIn for the rules and the
// refusals.
func (u *UseCase) Deactivate(ctx context.Context, s *ent.Scoped, caller memberships.Caller, targetID int64) (*ent.Membership, error) {
	var deactivated *ent.Membership
	err := u.bus.WithinScopedTx(ctx, s, func(ts *ent.Scoped, _ events.Publisher) error {
		m, err := u.memberships.DeactivateIn(ctx, ts, caller, targetID)
		if err != nil {
			return err
		}
		deactivated = m
		return u.tokens.RevokeOfUser(ctx, ts, m.UserID)
	})
	return deactivated, err
}
