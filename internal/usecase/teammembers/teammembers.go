// Package teammembers is the use case of the Team page's members (GLOSSARY, ADRs 0318 and 0325):
// the list of a Workspace's members and the changes of a Membership, each answered with whether the
// member made the Workspace's standing Join link. It composes the memberships module, which decides
// the Owner rules and marks the Membership, with the apitokens module, which revokes the Personal
// tokens and Agent connections the Membership held, and with the joinlinks module, which ends the
// Join link the member made; apitokens and joinlinks sit above memberships, so none of them can call
// another and the writes meet here, in one transaction.
package teammembers

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/identity/joinlinks"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships"
	"github.com/getsphericon/sphericon/internal/infra/events"
)

// Member is a Membership, loaded with its User, and whether its member made the Workspace's
// standing Join link.
type Member struct {
	Membership  *ent.Membership
	HasJoinLink bool
}

// UseCase lists and changes members. Every call receives the Workspace-scoped client built by the
// entry point; a write opens the transaction the modules it calls join.
type UseCase struct {
	bus         *events.Bus
	memberships *memberships.Module
	tokens      *apitokens.Module
	joinLinks   *joinlinks.Module
}

// New builds the use case over the bus whose transaction it opens, the memberships it reads and
// marks, the tokens it revokes and the Join links it reads and ends.
func New(bus *events.Bus, members *memberships.Module, tokens *apitokens.Module, links *joinlinks.Module) *UseCase {
	return &UseCase{bus: bus, memberships: members, tokens: tokens, joinLinks: links}
}

// List is the Workspace's members, each with whether they made the standing Join link.
func (u *UseCase) List(ctx context.Context, s *ent.Scoped) ([]Member, error) {
	rows, err := u.memberships.Members(ctx, s)
	if err != nil {
		return nil, err
	}
	madeLink, err := u.madeJoinLink(ctx, s)
	if err != nil {
		return nil, err
	}
	out := make([]Member, len(rows))
	for i, m := range rows {
		out[i] = Member{Membership: m, HasJoinLink: madeLink(m)}
	}
	return out, nil
}

// ChangeRole changes the Role of a Membership. See memberships.Module.ChangeRole for the rules and
// the refusals.
func (u *UseCase) ChangeRole(ctx context.Context, s *ent.Scoped, caller memberships.Caller, in memberships.ChangeRoleInput) (Member, error) {
	m, err := u.memberships.ChangeRole(ctx, s, caller, in)
	if err != nil {
		return Member{}, err
	}
	return u.member(ctx, s, m)
}

// Reactivate gives a Deactivated Membership its access back. See memberships.Module.Reactivate for
// the rules and the refusals.
func (u *UseCase) Reactivate(ctx context.Context, s *ent.Scoped, caller memberships.Caller, targetID int64) (Member, error) {
	m, err := u.memberships.Reactivate(ctx, s, caller, targetID)
	if err != nil {
		return Member{}, err
	}
	return u.member(ctx, s, m)
}

// Deactivate deactivates the Membership targetID of the Workspace s on behalf of caller, and in the
// same transaction revokes the Personal tokens and Agent connections its User holds in the
// Workspace and ends the Join link they made (ADR 0325), so a refused Deactivation (the only Owner,
// a missing Permission) revokes nothing. It returns the Membership with its User. See
// memberships.Module.DeactivateIn for the rules and the refusals.
func (u *UseCase) Deactivate(ctx context.Context, s *ent.Scoped, caller memberships.Caller, targetID int64) (Member, error) {
	var deactivated *ent.Membership
	err := u.bus.WithinScopedTx(ctx, s, func(ts *ent.Scoped, _ events.Publisher) error {
		m, err := u.memberships.DeactivateIn(ctx, ts, caller, targetID)
		if err != nil {
			return err
		}
		deactivated = m
		if err := u.tokens.RevokeOfUser(ctx, ts, m.UserID); err != nil {
			return err
		}
		return u.joinLinks.EndOfCreatorIn(ctx, ts, m.UserID)
	})
	if err != nil {
		return Member{}, err
	}
	return u.member(ctx, s, deactivated)
}

// DeleteForGood deletes a Deactivated Membership and, in the same transaction, ends the Join link
// they made (ADR 0325). See memberships.Module.DeleteForGoodIn for the rules and the refusals.
func (u *UseCase) DeleteForGood(ctx context.Context, s *ent.Scoped, caller memberships.Caller, targetID int64) error {
	return u.bus.WithinScopedTx(ctx, s, func(ts *ent.Scoped, _ events.Publisher) error {
		target, err := u.memberships.DeleteForGoodIn(ctx, ts, caller, targetID)
		if err != nil {
			return err
		}
		return u.joinLinks.EndOfCreatorIn(ctx, ts, target.UserID)
	})
}

// Leave removes User userID's own Membership and, in the same transaction, ends the Join link they
// made (ADR 0325). The only Owner is refused with memberships.ErrOnlyOwnerLeaves. See
// memberships.Module.LeaveIn for the rules.
func (u *UseCase) Leave(ctx context.Context, s *ent.Scoped, userID int64) error {
	err := u.bus.WithinScopedTx(ctx, s, func(ts *ent.Scoped, _ events.Publisher) error {
		if err := u.memberships.LeaveIn(ctx, ts, userID); err != nil {
			return err
		}
		return u.joinLinks.EndOfCreatorIn(ctx, ts, userID)
	})
	return memberships.RefuseOnlyOwnerLeaving(err)
}

// member is m with whether its member made the standing Join link.
func (u *UseCase) member(ctx context.Context, s *ent.Scoped, m *ent.Membership) (Member, error) {
	madeLink, err := u.madeJoinLink(ctx, s)
	if err != nil {
		return Member{}, err
	}
	return Member{Membership: m, HasJoinLink: madeLink(m)}, nil
}

// madeJoinLink reads who made the standing Join link once and says whether a Membership's member did.
func (u *UseCase) madeJoinLink(ctx context.Context, s *ent.Scoped) (func(*ent.Membership) bool, error) {
	creator, err := u.joinLinks.CreatorID(ctx, s)
	if err != nil {
		return nil, err
	}
	return func(m *ent.Membership) bool { return creator != nil && m.UserID == *creator }, nil
}
