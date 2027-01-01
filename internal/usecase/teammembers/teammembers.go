// Package teammembers is the use case of a Workspace's members (GLOSSARY, ADRs 0318, 0317, 0354 and
// 0411): the list of them and the changes of a Membership, each answered with whether
// the member made the Workspace's standing Join link, and the Deactivation of a person in every
// Workspace of an Organization at once. It composes the memberships module, which decides
// the Owner rules and marks the Membership, with the apitokens module, which ends the Personal tokens
// and Agent connections the Membership held, and with the invitations and joinlinks modules, which end
// what a member who may no longer invite had handed out; these modules sit above memberships, so none
// of them can call another and the writes meet here, in one transaction.
package teammembers

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/identity/invitations"
	"github.com/getsphericon/sphericon/internal/domain/identity/joinlinks"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships"
	"github.com/getsphericon/sphericon/internal/domain/identity/organizations"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/infra/events"
)

// Member is a Membership, loaded with its User, and whether its member made the Workspace's
// standing Join link.
type Member struct {
	Membership  *ent.Membership
	HasJoinLink bool
}

// UseCase lists and changes members. A call about one Workspace receives the Workspace-scoped client
// built by the entry point; a write opens the transaction the modules it calls join.
type UseCase struct {
	bus         *events.Bus
	memberships *memberships.Module
	tokens      *apitokens.Module
	invitations *invitations.Module
	joinLinks   *joinlinks.Module
	orgs        *organizations.Module
	users       *users.Module
}

// Modules are what the use case composes: the memberships it reads and marks, the tokens it revokes,
// the Invitations it ends, the Join links it reads and ends, the Organizations whose Owners act
// across Workspaces and the Users they act on.
type Modules struct {
	Memberships   *memberships.Module
	Tokens        *apitokens.Module
	Invitations   *invitations.Module
	JoinLinks     *joinlinks.Module
	Organizations *organizations.Module
	Users         *users.Module
}

// New builds the use case over the bus whose transaction it opens and the modules it composes.
func New(bus *events.Bus, mods Modules) *UseCase {
	return &UseCase{bus: bus, memberships: mods.Memberships, tokens: mods.Tokens, invitations: mods.Invitations,
		joinLinks: mods.JoinLinks, orgs: mods.Organizations, users: mods.Users}
}

// List is the Workspace's members, each with whether they made the standing Join link.
func (u *UseCase) List(ctx context.Context, s *scoped.Scoped) ([]Member, error) {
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
func (u *UseCase) ChangeRole(ctx context.Context, s *scoped.Scoped, caller memberships.Caller, in memberships.ChangeRoleInput) (Member, error) {
	var changed *ent.Membership
	err := u.locked(ctx, s, func(ts *scoped.Scoped) error {
		m, err := u.memberships.ChangeRoleIn(ctx, ts, caller, in)
		if err != nil {
			return err
		}
		changed = m
		if memberships.Allows(m.Role, memberships.PermMembersManage) {
			return nil
		}
		_, err = u.endAdmissionsIn(ctx, ts, m)
		return err
	})
	if err != nil {
		return Member{}, err
	}
	return u.member(ctx, s, changed)
}

// Reactivate gives a Deactivated Membership its access back. See memberships.Module.Reactivate for
// the rules and the refusals.
func (u *UseCase) Reactivate(ctx context.Context, s *scoped.Scoped, caller memberships.Caller, targetID int64) (Member, error) {
	var m *ent.Membership
	err := u.locked(ctx, s, func(ts *scoped.Scoped) error {
		var err error
		m, err = u.memberships.ReactivateIn(ctx, ts, caller, targetID)
		return err
	})
	if err != nil {
		return Member{}, err
	}
	return u.member(ctx, s, m)
}

// ReactivateInOrganizationInput names the Membership of a Workspace of an Organization.
type ReactivateInOrganizationInput struct {
	WorkspaceID  int64
	MembershipID int64
}

// ReactivateInOrganization is Reactivate by an Organization Owner from their Organization's people
// (ADR 0411). See memberships.Module.ReactivateForOrganizationIn for the rules and the refusals.
func (u *UseCase) ReactivateInOrganization(ctx context.Context, by memberships.OrganizationOwner, in ReactivateInOrganizationInput) error {
	s, err := u.memberships.OrganizationScope(ctx, by, in.WorkspaceID)
	if err != nil {
		return err
	}
	return u.locked(ctx, s, func(ts *scoped.Scoped) error {
		_, err := u.memberships.ReactivateForOrganizationIn(ctx, ts, by, in.MembershipID)
		return err
	})
}

// Deactivate deactivates the Membership targetID of the Workspace s on behalf of caller, and in the
// same transaction revokes the Personal tokens and Agent connections its User holds in the
// Workspace and ends the Invitations and the Join link they made (ADR 0354), so a refused Deactivation (the only Owner,
// a missing Permission) revokes nothing. It returns the Membership with its User. See
// memberships.Module.DeactivateIn for the rules and the refusals.
func (u *UseCase) Deactivate(ctx context.Context, s *scoped.Scoped, caller memberships.Caller, targetID int64) (Member, error) {
	var deactivated *ent.Membership
	err := u.locked(ctx, s, func(ts *scoped.Scoped) error {
		m, err := u.memberships.DeactivateIn(ctx, ts, caller, targetID)
		if err != nil {
			return err
		}
		deactivated = m
		return u.endAccessIn(ctx, ts, m)
	})
	if err != nil {
		return Member{}, err
	}
	return u.member(ctx, s, deactivated)
}

// DeleteForGood deletes a Deactivated Membership and, in the same transaction, ends the Invitations
// and the Join link they made (ADR 0354). See memberships.Module.DeleteForGoodIn for the rules and the refusals.
func (u *UseCase) DeleteForGood(ctx context.Context, s *scoped.Scoped, caller memberships.Caller, targetID int64) error {
	return u.locked(ctx, s, func(ts *scoped.Scoped) error {
		target, err := u.memberships.DeleteForGoodIn(ctx, ts, caller, targetID)
		if err != nil {
			return err
		}
		_, err = u.endAdmissionsIn(ctx, ts, target)
		return err
	})
}

// Leave removes User userID's own Membership and, in the same transaction, ends the Invitations and
// the Join link they made (ADR 0354). The only Owner is refused with memberships.ErrOnlyOwnerLeaves. See
// memberships.Module.LeaveIn for the rules.
func (u *UseCase) Leave(ctx context.Context, s *scoped.Scoped, userID int64) error {
	err := u.locked(ctx, s, func(ts *scoped.Scoped) error {
		left, err := u.memberships.LeaveIn(ctx, ts, userID)
		if err != nil {
			return err
		}
		_, err = u.endAdmissionsIn(ctx, ts, left)
		return err
	})
	return memberships.RefuseOnlyOwnerLeaving(err)
}

// locked runs write in a transaction that holds the Workspace's lock.
func (u *UseCase) locked(ctx context.Context, s *scoped.Scoped, write func(ts *scoped.Scoped) error) error {
	return u.bus.WithinWorkspaceLockTx(ctx, s, func(l *scoped.WorkspaceLocked) error {
		return write(l.Scope())
	})
}

// endAccessIn ends what a Deactivation of m, loaded with its User, ends beside the Membership: their
// Personal tokens and Agent connections in the Workspace, and what they had handed out.
func (u *UseCase) endAccessIn(ctx context.Context, ts *scoped.Scoped, m *ent.Membership) error {
	if err := u.tokens.RevokeOfUser(ctx, ts, m.UserID); err != nil {
		return err
	}
	_, err := u.endAdmissionsIn(ctx, ts, m)
	return err
}

// Admissions is which of the ways in that a member had a part in end with a change of their
// Membership (ADR 0354): a pending Invitation they sent, one to them, and their Join link.
type Admissions struct {
	Sent     bool
	Received bool
	JoinLink bool
}

// add is a with what ended in another Workspace.
func (a Admissions) add(b Admissions) Admissions {
	return Admissions{Sent: a.Sent || b.Sent, Received: a.Received || b.Received, JoinLink: a.JoinLink || b.JoinLink}
}

// endAdmissionsIn ends what the member of m, loaded with its User, who may no longer invite, had
// handed out: their pending Invitations and their Join link. It ends a pending Invitation to them too,
// which would give back a Role the change took away (ADR 0354). It answers what ended.
func (u *UseCase) endAdmissionsIn(ctx context.Context, ts *scoped.Scoped, m *ent.Membership) (Admissions, error) {
	sent, err := u.invitations.EndOfInviterIn(ctx, ts, m.UserID)
	if err != nil {
		return Admissions{}, err
	}
	received, err := u.invitations.EndToIn(ctx, ts, m.Edges.User.Email)
	if err != nil {
		return Admissions{}, err
	}
	link, err := u.joinLinks.EndOfCreatorIn(ctx, ts, m.UserID)
	if err != nil {
		return Admissions{}, err
	}
	return Admissions{Sent: sent > 0, Received: received > 0, JoinLink: link}, nil
}

// member is m with whether its member made the standing Join link.
func (u *UseCase) member(ctx context.Context, s *scoped.Scoped, m *ent.Membership) (Member, error) {
	madeLink, err := u.madeJoinLink(ctx, s)
	if err != nil {
		return Member{}, err
	}
	return Member{Membership: m, HasJoinLink: madeLink(m)}, nil
}

// madeJoinLink reads who made the standing Join link once and says whether a Membership's member did.
func (u *UseCase) madeJoinLink(ctx context.Context, s *scoped.Scoped) (func(*ent.Membership) bool, error) {
	creator, err := u.joinLinks.CreatorID(ctx, s)
	if err != nil {
		return nil, err
	}
	return func(m *ent.Membership) bool { return creator != nil && m.UserID == *creator }, nil
}
