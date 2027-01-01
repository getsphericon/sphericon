// Package userdeletion is the use case of User deletion (GLOSSARY, ADR 0050, ADR 0110, ADR 0111):
// a User's own immediate and irreversible removal of themself. It spans the User
// (internal/domain/identity/users), the Login throttle (internal/domain/identity/login), the
// Second factor (internal/domain/identity/secondfactors, which sits above users), the
// Organizations the User owns (internal/domain/identity/organizations) and the
// Memberships and Workspaces the User leaves, so no single module owns it.
//
// The User belongs to no Workspace, so there is no *scoped.Scoped to take: this use case holds the
// raw *ent.Client of its transaction (the User is reached by id), one of the closed list of
// docs/architecture/workspace-scoping.md (Workspace scoping).
package userdeletion

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/identity/invitations"
	"github.com/getsphericon/sphericon/internal/domain/identity/joinlinks"
	"github.com/getsphericon/sphericon/internal/domain/identity/login"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships/membershipsunchecked"
	"github.com/getsphericon/sphericon/internal/domain/identity/organizations"
	"github.com/getsphericon/sphericon/internal/domain/identity/organizationtokens"
	"github.com/getsphericon/sphericon/internal/domain/identity/secondfactors"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/domain/identity/users/usersunchecked"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/usecase/contacterasure"
)

// UseCase deletes Users.
type UseCase struct {
	bus           *events.Bus
	users         *users.Module
	removal       *usersunchecked.Module
	memberships   *memberships.Module
	invitations   *invitations.Module
	joinLinks     *joinlinks.Module
	leave         *membershipsunchecked.Module
	links         *users.Links
	factors       *secondfactors.Module
	workspaces    *workspaces.Module
	organizations *organizations.Module
	tokens        *organizationtokens.Module
	login         *login.Module[*ent.User]
	erasure       *contacterasure.UseCase
	now           func() time.Time
}

// DeletionOwners are the modules of a User's identity and the Workspaces the User leaves.
type DeletionOwners struct {
	Users         *users.Module
	Memberships   *memberships.Module
	Invitations   *invitations.Module
	JoinLinks     *joinlinks.Module
	Links         *users.Links
	SecondFactors *secondfactors.Module
	Workspaces    *workspaces.Module
	Organizations *organizations.Module
	// OrganizationTokens holds the agent connections that end with an Organization Owner's role.
	OrganizationTokens *organizationtokens.Module
	Erasure            *contacterasure.UseCase
}

// New builds the use case over the bus whose transaction it opens and the owners it coordinates.
// A password is proven through the login module using the User's Login throttle and the hasher
// the stored password was made with, and the age of a session's proof is read on now.
func New(bus *events.Bus, owners DeletionOwners, budget login.Throttle, passwords *credentials.Hasher, now func() time.Time) *UseCase {
	return &UseCase{
		organizations: owners.Organizations,
		tokens:        owners.OrganizationTokens,
		bus:           bus,
		users:         owners.Users,
		removal:       usersunchecked.New(owners.Users, bus),
		memberships:   owners.Memberships,
		invitations:   owners.Invitations,
		joinLinks:     owners.JoinLinks,
		leave:         membershipsunchecked.New(owners.Memberships, bus),
		links:         owners.Links,
		factors:       owners.SecondFactors,
		workspaces:    owners.Workspaces,
		erasure:       owners.Erasure,
		login:         login.New(login.Config[*ent.User]{Throttle: budget, Passwords: passwords}),
		now:           now,
	}
}

// ProvePasswordInput is the proof of a User with a password: the password and the Second factor
// code, blank when not given.
type ProvePasswordInput struct {
	Password string
	Code     string
}

// ProveLinkInput is the proof of a User with no password: the token of the mailed deletion link and
// the Second factor code, blank when not given.
type ProveLinkInput struct {
	Token string
	Code  string
}

// ProvePassword is the fresh proof of a User with a password (ADR 0176, ADR 0330): the password
// proven through the login module's prove path (a wrong one is login.ErrPasswordIncorrect and
// counted on the Login throttle; while its delay runs the refusal is its *ratelimit.WaitError and
// nothing is checked) and, with a Second factor, a code (ProveCode). The caller records the
// proof in the session; DELETE /me reads it there.
func (uc *UseCase) ProvePassword(ctx context.Context, userID int64, in ProvePasswordInput) error {
	u, err := uc.users.User(ctx, userID)
	if err != nil {
		return err
	}
	if err := uc.login.ProvePassword(ctx, login.ProvePasswordInput{Address: u.Email.String(), PasswordHash: u.PasswordHash, Password: in.Password}); err != nil {
		return err
	}
	return uc.proveCode(ctx, u, in.Code)
}

// ProveLink is the fresh proof of a User with no password (ADR 0176, ADR 0050): the token of the
// mailed deletion link (users.ErrConfirmLinkInvalid), after the Login throttle is consulted,
// since nothing in that proof feeds it (ADR 0025), and, with a Second factor, a code (ProveCode).
func (uc *UseCase) ProveLink(ctx context.Context, userID int64, in ProveLinkInput) error {
	u, err := uc.users.User(ctx, userID)
	if err != nil {
		return err
	}
	if err := uc.login.CheckThrottle(ctx, u.Email.String()); err != nil {
		return err
	}
	if err := uc.links.CheckDeletionLink(in.Token, u); err != nil {
		return err
	}
	return uc.proveCode(ctx, u, in.Code)
}

// proveCode spends the Second factor code of u, a wrong one counted like a wrong password (ADR
// 0025); a blank one is secondfactors.ErrInvalidCode, not counted.
func (uc *UseCase) proveCode(ctx context.Context, u *ent.User, code string) error {
	err := uc.factors.ProveCode(ctx, u.ID, code)
	if errors.Is(err, secondfactors.ErrDeletionCodeInvalid) {
		if cerr := uc.login.CountFailure(ctx, u.Email.String()); cerr != nil {
			return cerr
		}
	}
	return err
}

// Delete erases the User who asks at once and for good. It first refuses, before any read, a
// session whose proof is not fresh (users.IdentityProof.RequireFreshForDeletion): the proof is the
// session's, so nothing is proven here.
//
// The transaction opens the User's deletion on its locked row (usersunchecked.Module.DeletionIn).
// It takes the lock of the Organization Owners of each Organization the User owns
// (organizations.Module.SoleOwnedIn), then locks the Owner rows of every Workspace the User belongs to, in ascending Workspace id
// order, so two co-Owners deleting at once serialize on the Workspace and cannot deadlock: the
// later one reads the earlier one's outcome. Only then does it read the Memberships and Roles the
// decision rests on. It refuses with users.ErrSoleOwner (naming the Workspaces) while the User is
// the only Owner of a Workspace that is not in its deletion window (ADR 0043); a sole-owned
// Workspace in the window does not block and is erased on schedule. It refuses the last
// Organization Owner of an Organization the same way, in the same answer (ADR 0411). Every
// Membership then goes through its Workspace's scope with the User as actor of a
// `membership.delete` Audit entry, the User's Organization Owner roles end, each recorded in the
// Organization audit log, what the User sent Invitations and Join links by ends them, the User's
// Contacts (ADR 0231) are erased in every Workspace that holds one, and the deletion is
// applied, which publishes identityevents.UserDeleted.
func (uc *UseCase) Delete(ctx context.Context, userID int64, proof users.IdentityProof) error {
	if err := proof.RequireFreshForDeletion(uc.now()); err != nil {
		return err
	}
	u, err := uc.users.User(ctx, userID)
	if err != nil {
		return err
	}
	return uc.bus.WithinTx(ctx, func(tx *ent.Client) error {
		return uc.deleteIn(ctx, tx, u)
	})
}

// leaveOrganizationsIn ends the User's Organization Owner roles and their agent connections to those
// Organizations (ADR 0412), and answers both. What the two had sent is ended by endSentIn.
func (uc *UseCase) leaveOrganizationsIn(ctx context.Context, tx *ent.Client, leaving *ent.User) ([]organizations.Ownership, []int64, error) {
	lost, err := uc.organizations.LeaveIn(ctx, tx, leaving)
	if err != nil {
		return nil, nil, err
	}
	var connections []int64
	for _, role := range lost {
		ended, err := uc.tokens.EndOfOwnerIn(ctx, tx, role)
		if err != nil {
			return nil, nil, err
		}
		connections = append(connections, ended...)
	}
	return lost, connections, nil
}

// sent is what the User had sent Invitations by: the Organization Owner roles and agent connections
// that ended, and their Memberships.
type sent struct {
	userID      int64
	roles       []organizations.Ownership
	connections []int64
	memberships []*ent.Membership
}

// endSentIn ends the Invitations the User and their agent connections sent, and the Join links they
// made. It comes after the roles and the Memberships have ended, the order of every change that ends
// either, and holds all the Invitations first, in the one order of their ids.
func (uc *UseCase) endSentIn(ctx context.Context, tx *ent.Client, by sent) error {
	if err := uc.invitations.LockSentIn(ctx, tx, invitations.LockSentInInput{UserID: by.userID, Connections: by.connections}); err != nil {
		return err
	}
	for _, role := range by.roles {
		if err := uc.invitations.EndOfOrganizationOwnerIn(ctx, tx, invitations.EndOfOrganizationOwnerInInput{Lost: role}); err != nil {
			return err
		}
	}
	if err := uc.invitations.EndOfTokensIn(ctx, tx, by.connections...); err != nil {
		return err
	}
	for _, m := range by.memberships {
		ts := scoped.New(tx, m.WorkspaceID)
		if _, err := uc.invitations.EndOfInviterIn(ctx, ts, by.userID); err != nil {
			return err
		}
		if _, err := uc.joinLinks.EndOfCreatorIn(ctx, ts, by.userID); err != nil {
			return err
		}
	}
	return nil
}

// deleteIn is the deletion's transaction tx, for the User as read.
func (uc *UseCase) deleteIn(ctx context.Context, tx *ent.Client, proven *ent.User) error {
	userID := proven.ID
	deletion, err := uc.removal.DeletionIn(ctx, tx, proven)
	if err != nil {
		return err
	}
	unscoped, err := uc.bus.UnscopedIn(tx)
	if err != nil {
		return err
	}
	// The Organization locks come before the Membership rows SoleOwnershipIn locks.
	organizationsOwned, err := uc.organizations.SoleOwnedIn(ctx, tx, userID)
	if err != nil {
		return err
	}
	owned, err := uc.memberships.SoleOwnershipIn(ctx, unscoped, userID)
	if err != nil {
		return err
	}
	live, err := uc.workspaces.LiveIn(ctx, tx, owned.SoleOwned...)
	if err != nil {
		return err
	}
	if len(live) > 0 || len(organizationsOwned) > 0 {
		return users.RefuseSoleOwner(live, organizationsOwned)
	}
	for _, m := range owned.Held {
		ts := scoped.New(tx, m.WorkspaceID)
		// Only a sole-owned Workspace still standing here is in its deletion window.
		if slices.Contains(owned.SoleOwned, m.WorkspaceID) {
			err = uc.leave.LeaveDoomedWorkspaceIn(ctx, ts, userID)
		} else {
			_, err = uc.memberships.LeaveIn(ctx, ts, userID)
		}
		if err != nil {
			return err
		}
	}
	// The Organization roles end after the rows of the Workspaces: the end of an Organization
	// Owner's takes the Service feed's lock, which is taken after the rows.
	roles, connections, err := uc.leaveOrganizationsIn(ctx, tx, deletion.User())
	if err != nil {
		return err
	}
	// A Billing member's role goes with the User (ADR 0411), recorded as ended.
	if err := uc.organizations.LeaveBillingIn(ctx, tx, deletion.User()); err != nil {
		return err
	}
	// The Invitations and the Join links they made end with their Memberships (ADR 0354), in a
	// Workspace in its deletion window too: it may be restored.
	if err := uc.endSentIn(ctx, tx, sent{userID: userID, roles: roles, connections: connections, memberships: owned.Held}); err != nil {
		return err
	}
	// The User's Contacts are erased before the User, in every Workspace that holds one:
	// the foreign key refuses the opposite order (ADR 0231). The User's row is locked, so the
	// Instance records no new one meanwhile.
	if err := uc.erasure.EraseOfUsersIn(ctx, tx, userID); err != nil {
		return err
	}
	return uc.removal.ApplyDeletion(ctx, tx, deletion)
}
