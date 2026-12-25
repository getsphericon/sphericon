// Package teammembers is the use case of the Team page's members (GLOSSARY, ADRs 0318, 0325 and
// 0354): the list of a Workspace's members and the changes of a Membership, each answered with whether
// the member made the Workspace's standing Join link. It composes the memberships module, which decides
// the Owner rules and marks the Membership, with the apitokens module, which ends the Personal tokens
// and Agent connections the Membership held, and with the invitations and joinlinks modules, which end
// what a member who may no longer invite had handed out; these modules sit above memberships, so none
// of them can call another and the writes meet here, in one transaction.
package teammembers

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/identity/invitations"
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
	invitations *invitations.Module
	joinLinks   *joinlinks.Module
}

// New builds the use case over the bus whose transaction it opens, the memberships it reads and
// marks, the tokens it revokes, the Invitations it ends and the Join links it reads and ends.
func New(bus *events.Bus, members *memberships.Module, tokens *apitokens.Module, invites *invitations.Module, links *joinlinks.Module) *UseCase {
	return &UseCase{bus: bus, memberships: members, tokens: tokens, invitations: invites, joinLinks: links}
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

// ChangeRole changes the Role of a Membership and, in the same transaction, ends the Invitations and
// the Join link of a member whose new Role may not invite, and a pending Invitation to them (ADR 0354). See
// memberships.Module.ChangeRoleIn for the rules and the refusals.
func (u *UseCase) ChangeRole(ctx context.Context, s *ent.Scoped, caller memberships.Caller, in memberships.ChangeRoleInput) (Member, error) {
	var changed *ent.Membership
	err := u.locked(ctx, s, func(ts *ent.Scoped) error {
		m, err := u.memberships.ChangeRoleIn(ctx, ts, caller, in)
		if err != nil {
			return err
		}
		changed = m
		if memberships.Allows(m.Role, memberships.PermMembersManage) {
			return nil
		}
		return u.endAdmissionsIn(ctx, ts, m)
	})
	if err != nil {
		return Member{}, err
	}
	return u.member(ctx, s, changed)
}

// Reactivate gives a Deactivated Membership its access back. See memberships.Module.Reactivate for
// the rules and the refusals.
func (u *UseCase) Reactivate(ctx context.Context, s *ent.Scoped, caller memberships.Caller, targetID int64) (Member, error) {
	var m *ent.Membership
	err := u.locked(ctx, s, func(ts *ent.Scoped) error {
		var err error
		m, err = u.memberships.ReactivateIn(ctx, ts, caller, targetID)
		return err
	})
	if err != nil {
		return Member{}, err
	}
	return u.member(ctx, s, m)
}

// Deactivate deactivates the Membership targetID of the Workspace s on behalf of caller, and in the
// same transaction revokes the Personal tokens and Agent connections its User holds in the
// Workspace and ends the Invitations and the Join link they made (ADR 0354), so a refused Deactivation (the only Owner,
// a missing Permission) revokes nothing. It returns the Membership with its User. See
// memberships.Module.DeactivateIn for the rules and the refusals.
func (u *UseCase) Deactivate(ctx context.Context, s *ent.Scoped, caller memberships.Caller, targetID int64) (Member, error) {
	var deactivated *ent.Membership
	err := u.locked(ctx, s, func(ts *ent.Scoped) error {
		m, err := u.memberships.DeactivateIn(ctx, ts, caller, targetID)
		if err != nil {
			return err
		}
		deactivated = m
		if err := u.tokens.RevokeOfUser(ctx, ts, m.UserID); err != nil {
			return err
		}
		return u.endAdmissionsIn(ctx, ts, m)
	})
	if err != nil {
		return Member{}, err
	}
	return u.member(ctx, s, deactivated)
}

// DeleteForGood deletes a Deactivated Membership and, in the same transaction, ends the Invitations
// and the Join link they made (ADR 0354). See memberships.Module.DeleteForGoodIn for the rules and the refusals.
func (u *UseCase) DeleteForGood(ctx context.Context, s *ent.Scoped, caller memberships.Caller, targetID int64) error {
	return u.locked(ctx, s, func(ts *ent.Scoped) error {
		target, err := u.memberships.DeleteForGoodIn(ctx, ts, caller, targetID)
		if err != nil {
			return err
		}
		return u.endAdmissionsIn(ctx, ts, target)
	})
}

// Leave removes User userID's own Membership and, in the same transaction, ends the Invitations and
// the Join link they made (ADR 0354). The only Owner is refused with memberships.ErrOnlyOwnerLeaves. See
// memberships.Module.LeaveIn for the rules.
func (u *UseCase) Leave(ctx context.Context, s *ent.Scoped, userID int64) error {
	err := u.locked(ctx, s, func(ts *ent.Scoped) error {
		left, err := u.memberships.LeaveIn(ctx, ts, userID)
		if err != nil {
			return err
		}
		return u.endAdmissionsIn(ctx, ts, left)
	})
	return memberships.RefuseOnlyOwnerLeaving(err)
}

// locked runs write in a transaction that holds the Workspace's lock.
func (u *UseCase) locked(ctx context.Context, s *ent.Scoped, write func(ts *ent.Scoped) error) error {
	return u.bus.WithinWorkspaceLockTx(ctx, s, func(l *ent.WorkspaceLocked, _ events.Publisher) error {
		return write(l.Scope())
	})
}

// endAdmissionsIn ends what the member of m, loaded with its User, who may no longer invite, had
// handed out: their pending Invitations and their Join link. It ends a pending Invitation to them too,
// which would give back a Role the change took away (ADR 0354).
func (u *UseCase) endAdmissionsIn(ctx context.Context, ts *ent.Scoped, m *ent.Membership) error {
	if err := u.invitations.EndOfInviterIn(ctx, ts, m.UserID); err != nil {
		return err
	}
	if err := u.invitations.EndToIn(ctx, ts, m.Edges.User.Email); err != nil {
		return err
	}
	return u.joinLinks.EndOfCreatorIn(ctx, ts, m.UserID)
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
