// Package userdeletion is the use case of User deletion (GLOSSARY, ADR 0050, ADR 0110, ADR 0111):
// a User's own immediate and irreversible removal of themself. It spans the User
// (internal/domain/identity/users), the Login throttle (internal/domain/identity/login), the
// Second factor (internal/domain/identity/secondfactors, which sits above users) and the
// Memberships and Workspaces the User leaves, so no single module owns it.
//
// The User belongs to no Workspace, so there is no *ent.Scoped to take: this use case holds the
// raw *ent.Client of its transaction (the User is reached by id), one of the closed list of
// docs/architecture/workspace-scoping.md (Workspace scoping).
package userdeletion

import (
	"context"
	"errors"
	"slices"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/identity/login"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships/membershipsunchecked"
	"github.com/getsphericon/sphericon/internal/domain/identity/secondfactors"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/domain/identity/users/usersunchecked"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/usecase/contacterasure"
)

// Request is a User's ask to delete themself.
type Request struct {
	// UserID is the signed-in User who asks.
	UserID int64
	// Email is the address the User typed to confirm; it must be their own.
	Email string
	// Password proves a User who has one.
	Password string
	// Token is the mailed deletion link that proves a User with no password.
	Token string
	// Code is the Second factor code (a TOTP code or a Recovery code) of a User who has one.
	Code string
}

// UseCase deletes Users.
type UseCase struct {
	bus         *events.Bus
	users       *users.Module
	removal     *usersunchecked.Module
	memberships *memberships.Module
	leave       *membershipsunchecked.Module
	links       *users.Links
	factors     *secondfactors.Module
	workspaces  *workspaces.Module
	login       *login.Module[*ent.User]
	erasure     *contacterasure.UseCase
}

// New builds the use case over the bus whose transaction it opens, and the Memberships the User
// leaves (the leave of a doomed Workspace is membershipsunchecked's, built here). budget is the Login throttle
// of the Users (throttle.KindLogin), the budget every proof of a signed-in User feeds, and passwords
// the hasher the stored passwords were made with: the password is proven through the login
// module's one prove path over them. The Workspaces say which of the User's sole-owned ones are live.
func New(bus *events.Bus, usersModule *users.Module, members *memberships.Module, links *users.Links, factors *secondfactors.Module, ws *workspaces.Module, budget login.Throttle, passwords *credentials.Hasher, erasure *contacterasure.UseCase) *UseCase {
	return &UseCase{
		bus: bus, users: usersModule, removal: usersunchecked.New(usersModule, bus),
		memberships: members, leave: membershipsunchecked.New(members, bus), links: links, factors: factors,
		workspaces: ws, erasure: erasure,
		login: login.New(login.Config[*ent.User]{Throttle: budget, Passwords: passwords}),
	}
}

// Delete erases the User who asks at once and for good, after their proof:
//
//   - the typed email must be theirs (users.ErrDeletionEmailMismatch);
//   - a User with a password proves it through the login module's prove path (a wrong one is
//     login.ErrPasswordIncorrect and counted on the Login throttle); a User with none proves the
//     mailbox with the deletion link (users.ErrConfirmLinkInvalid), after the Login throttle is
//     consulted, since nothing in that proof feeds it (ADR 0025). While the delay runs the
//     refusal is its *ratelimit.WaitError and nothing is checked;
//   - a User with a Second factor confirms with a code, spent inside the deletion's transaction
//     so only if it commits; a wrong one is secondfactors.ErrDeletionCodeInvalid, counted like a
//     wrong password, and a blank one secondfactors.ErrInvalidCode, not counted.
//
// The transaction opens the User's deletion on its locked row (usersunchecked.Module.DeletionIn), which
// re-checks the proof there: a password set or removed since it was read is users.ErrProofStale.
// It then locks the Owner rows of every Workspace the User belongs to, in ascending Workspace id
// order, so two co-Owners deleting at once serialize on the Workspace and cannot deadlock: the
// later one reads the earlier one's outcome. Only then does it read the Memberships and Roles the
// decision rests on. It refuses with users.ErrSoleOwner (naming the Workspaces) while the User is
// the only Owner of a Workspace that is not in its deletion window (ADR 0043); a sole-owned
// Workspace in the window does not block and is erased on schedule. Every Membership then goes
// through its Workspace's scope with the User as actor of a `membership.delete` Audit entry, and
// the User's Internal Contacts (ADR 0231) are erased in every Workspace that holds one, and the
// deletion is applied, which publishes identityevents.UserDeleted.
func (uc *UseCase) Delete(ctx context.Context, req Request) error {
	u, err := uc.users.DeletionSubject(ctx, req.UserID, req.Email)
	if err != nil {
		return err
	}
	hadPassword := u.PasswordHash != ""
	if hadPassword {
		if err := uc.login.ProvePassword(ctx, login.ProvePasswordInput{Address: u.Email.String(), PasswordHash: u.PasswordHash, Password: req.Password}); err != nil {
			return err
		}
	} else {
		if err := uc.login.CheckThrottle(ctx, u.Email.String()); err != nil {
			return err
		}
		if err := uc.links.CheckDeletionLink(req.Token, u); err != nil {
			return err
		}
	}

	err = uc.bus.WithinPurgeTx(ctx, func(tx *ent.Client) error {
		return uc.deleteIn(ctx, tx, u, req.Code)
	})
	if errors.Is(err, secondfactors.ErrDeletionCodeInvalid) {
		// The wrong code is counted like a wrong password (ADR 0025), after the rollback.
		if cerr := uc.login.CountFailure(ctx, u.Email.String()); cerr != nil {
			return cerr
		}
	}
	return err
}

// deleteIn is the deletion's transaction tx, for the User proven as read for the proof.
func (uc *UseCase) deleteIn(ctx context.Context, tx *ent.Client, proven *ent.User, code string) error {
	userID := proven.ID
	deletion, err := uc.removal.DeletionIn(ctx, tx, proven)
	if err != nil {
		return err
	}
	unscoped, err := uc.bus.UnscopedIn(tx)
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
	if len(live) > 0 {
		return users.RefuseSoleOwner(live)
	}
	if err := uc.factors.DeletionCode(ctx, tx, deletion.User(), code); err != nil {
		return err
	}
	for _, m := range owned.Held {
		ts := tx.Scoped(m.WorkspaceID)
		// Only a sole-owned Workspace still standing here is in its deletion window.
		if slices.Contains(owned.SoleOwned, m.WorkspaceID) {
			err = uc.leave.LeaveDoomedWorkspaceIn(ctx, ts, userID)
		} else {
			err = uc.memberships.LeaveIn(ctx, ts, userID)
		}
		if err != nil {
			return err
		}
	}
	// The User's Internal Contacts are erased before the User, in every Workspace that holds one:
	// the foreign key refuses the opposite order (ADR 0231). The User's row is locked, so the
	// Instance records no new one meanwhile.
	if err := uc.erasure.EraseInternalIn(ctx, tx, userID); err != nil {
		return err
	}
	return uc.removal.ApplyDeletion(ctx, tx, deletion)
}
