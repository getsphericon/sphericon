package teammembers

import (
	"context"
	"errors"
	"slices"
	"strings"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/identity/invitations"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships/access"
	"github.com/getsphericon/sphericon/internal/domain/identity/organizations"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	orgrole "github.com/getsphericon/sphericon/internal/vocabulary/organizationrole"
)

// Deactivate everywhere (ADR 0411): an ordinary Deactivation (ADR 0318) of one person in every
// Workspace of an Organization that is not erased, in one transaction that holds the lock of each.

var (
	// ErrPersonNotFound is a User who is not among the Organization's people.
	ErrPersonNotFound = validation.NotFound("teammembers: person not found in the Organization", i18n.ErrorsMemberNotFound)
	// ErrDeactivateSelf refuses an Organization Owner who deactivates themself everywhere.
	ErrDeactivateSelf = validation.Conflict("teammembers: nobody deactivates themself everywhere", i18n.ErrorsDeactivateSelf)
	// ErrDeactivateOrganizationOwner refuses deactivating an Organization Owner everywhere: they lose
	// that role first.
	ErrDeactivateOrganizationOwner = validation.Conflict("teammembers: an Organization Owner is not deactivated everywhere", i18n.ErrorsDeactivateOrganizationOwner)
	// ErrDeactivateOnlyOwner refuses a token that deactivates everywhere a person who is the only
	// Owner of a Workspace: it cannot take the ownership (ADR 0412). Its message names them.
	ErrDeactivateOnlyOwner = validation.Conflict("teammembers: a token does not deactivate the only Owner of a Workspace", i18n.ErrorsDeactivateOnlyOwner)
)

// Everywhere is what a Deactivation everywhere does: the Workspaces where the person has access and
// loses it, the oldest first, and those of them whose only Owner they are, where whoever acts
// becomes an Owner in their place.
type Everywhere struct {
	// Person is who is deactivated.
	Person         *ent.User
	Loses          []*ent.Workspace
	BecomesOwnerOf []*ent.Workspace
	// EndsBillingRole is whether the person is a Billing member, which ends too.
	EndsBillingRole bool
	// Ends is which pending Invitations and Join links end with it, in any of the Workspaces.
	Ends Admissions
}

// PreviewEverywhere is what DeactivateEverywhere would do now, under the same refusals. It writes
// nothing, for it takes no Workspace lock. For a caller with a token BecomesOwnerOf is always empty:
// such a Workspace refuses it.
func (u *UseCase) PreviewEverywhere(ctx context.Context, c organizations.Caller, userID int64) (Everywhere, error) {
	target, scopes, err := u.targetOf(ctx, c, userID)
	if err != nil {
		return Everywhere{}, err
	}
	var out Everywhere
	err = u.bus.WithinScopesTx(ctx, scopes, func(tx events.InTx, joined []*scoped.Scoped) error {
		p, err := u.personIn(ctx, tx, c, target)
		if err != nil {
			return err
		}
		places, err := u.placesIn(ctx, p, joined)
		if err != nil {
			return err
		}
		if err := requireOwnershipTaker(ctx, c, places); err != nil {
			return err
		}
		out.Person, out.EndsBillingRole = target, p.billingMember
		for _, place := range places.active {
			ws, err := place.scope.Workspace(ctx)
			if err != nil {
				return err
			}
			out.Loses = append(out.Loses, ws)
			if place.onlyOwner {
				out.BecomesOwnerOf = append(out.BecomesOwnerOf, ws)
			}
		}
		out.Ends, err = u.endingIn(ctx, tx, c, p, places)
		return err
	})
	if err != nil {
		return Everywhere{}, err
	}
	return out, nil
}

// endingIn reads which ways in a Deactivation everywhere of p would end: what endAdmissionsIn ends
// where they have access, and the Invitations to them elsewhere and to be a Billing member.
func (u *UseCase) endingIn(ctx context.Context, tx events.InTx, c organizations.Caller, p person, places places) (Admissions, error) {
	billing, err := u.invitations.HasBillingInvitationIn(ctx, tx, invitations.HasBillingInvitationInInput{OrganizationID: c.OrganizationID, Email: p.email})
	if err != nil {
		return Admissions{}, err
	}
	out := Admissions{Received: billing}
	for _, place := range places.active {
		sent, err := u.invitations.HasSentIn(ctx, place.scope, p.userID)
		if err != nil {
			return Admissions{}, err
		}
		received, err := u.invitations.HasReceivedIn(ctx, place.scope, p.email)
		if err != nil {
			return Admissions{}, err
		}
		link, err := u.joinLinks.HasOfCreatorIn(ctx, place.scope, p.userID)
		if err != nil {
			return Admissions{}, err
		}
		out = out.add(Admissions{Sent: sent, Received: received, JoinLink: link})
	}
	for _, ts := range places.others {
		received, err := u.invitations.HasReceivedIn(ctx, ts, p.email)
		if err != nil {
			return Admissions{}, err
		}
		out.Received = out.Received || received
	}
	return out, nil
}

// DeactivateEverywhere takes the access of the User userID to every Workspace of the caller's
// Organization that is not erased, a deleted one included, all or nothing. In each it ends what
// Deactivate ends, and each pending Invitation to their address. It ends their Billing member role
// and a pending Invitation to it. Where they are the only Owner, the caller becomes an Owner first.
// Each Workspace's Audit log records both. A Workspace created while it runs is reached too: it
// claims the Organization, as a creation holds it, and starts again when it finds a Workspace it did
// not lock. Who is not among the
// Organization's people is ErrPersonNotFound, an Organization Owner
// ErrDeactivateOrganizationOwner and the caller themself ErrDeactivateSelf. A caller with a token
// takes no ownership: the only Owner of a Workspace is ErrDeactivateOnlyOwner.
func (u *UseCase) DeactivateEverywhere(ctx context.Context, c organizations.Caller, userID int64) error {
	for {
		if err := u.deactivateEverywhere(ctx, c, userID); !errors.Is(err, errWorkspaceAppeared) {
			return err
		}
	}
}

// errWorkspaceAppeared is a Workspace made after the Deactivation listed those it locks: nothing is
// written, and it lists them again.
var errWorkspaceAppeared = errors.New("teammembers: a Workspace appeared in the Organization")

func (u *UseCase) deactivateEverywhere(ctx context.Context, c organizations.Caller, userID int64) error {
	target, scopes, err := u.targetOf(ctx, c, userID)
	if err != nil {
		return err
	}
	ids := lo.Map(scopes, func(s *scoped.Scoped, _ int) int64 { return s.WorkspaceID() })
	return u.bus.WithinWorkspaceLocksScopedTx(ctx, scopes, func(tx events.InTx, locked []*scoped.Scoped) error {
		// A deletion of the person by themself locks their Memberships before their Invitations, the
		// opposite of what follows: one of the two waits here, for the other to end.
		target, err = u.users.HoldIn(ctx, tx, userID)
		if err != nil {
			return db.NotFoundAs(err, ErrPersonNotFound)
		}
		if err := u.orgs.HoldActorIn(ctx, tx, c); err != nil {
			return err
		}
		// An appointment or a handover to the person waits, so no Organization Owner is left
		// deactivated everywhere. After the Workspace locks, the one order.
		if err := u.orgs.LockOwnersIn(ctx, tx, c.OrganizationID); err != nil {
			return err
		}
		// A creation or a restore waits, and the deletion of the Organization with them.
		if err := u.orgs.ClaimIn(ctx, tx, c.OrganizationID); err != nil {
			return err
		}
		found, err := u.orgs.UnerasedIn(ctx, tx, c.OrganizationID)
		if err != nil {
			return err
		}
		if lo.ContainsBy(found, func(w *ent.Workspace) bool { return !slices.Contains(ids, w.ID) }) {
			return errWorkspaceAppeared
		}
		p, err := u.personIn(ctx, tx, c, target)
		if err != nil {
			return err
		}
		// Before the Memberships are read: an acceptance in flight is waited for, then seen.
		if err := u.invitations.LockOfPersonIn(ctx, tx, invitations.LockOfPersonInInput{OrganizationID: c.OrganizationID, Email: p.email, UserID: userID, WorkspaceIDs: ids}); err != nil {
			return err
		}
		places, err := u.placesIn(ctx, p, locked)
		if err != nil {
			return err
		}
		if err := requireOwnershipTaker(ctx, c, places); err != nil {
			return err
		}
		for _, place := range places.active {
			if err := u.deactivateIn(ctx, c, place); err != nil {
				return err
			}
		}
		// The Invitations to them end where they have no access to lose, too.
		for _, ts := range places.others {
			if _, err := u.invitations.EndToIn(ctx, ts, p.email); err != nil {
				return err
			}
		}
		if _, err := u.invitations.EndBillingInvitationsIn(ctx, tx, invitations.EndBillingInput{OrganizationID: c.OrganizationID, Email: p.email, Actor: c.Actor}); err != nil {
			return err
		}
		// Read by the delete itself, after the locks: an acceptance waited for may have given it.
		_, err = u.orgs.EndBillingMemberIn(ctx, tx, organizations.BillingMember{
			OrganizationID: c.OrganizationID, UserID: userID, Name: target.Name, Actor: c.Actor,
		})
		return err
	})
}

// requireOwnershipTaker refuses, naming the Workspaces, a caller with a token when the person is the
// only Owner of one: a token makes no Owner, so it cannot stand in (ADR 0412).
func requireOwnershipTaker(ctx context.Context, c organizations.Caller, places places) error {
	if c.TokenID == 0 {
		return nil
	}
	var names []string
	for _, place := range places.active {
		if !place.onlyOwner {
			continue
		}
		ws, err := place.scope.Workspace(ctx)
		if err != nil {
			return err
		}
		names = append(names, ws.Name)
	}
	if len(names) > 0 {
		return ErrDeactivateOnlyOwner.Args(map[string]any{"Workspaces": strings.Join(names, ", ")})
	}
	return nil
}

// deactivateIn is the Deactivation in one Workspace of a Deactivation everywhere.
func (u *UseCase) deactivateIn(ctx context.Context, c organizations.Caller, place place) error {
	// A Workspace is never left with no Owner: whoever acts takes the ownership first.
	if place.onlyOwner {
		if err := u.memberships.TakeOwnershipIn(ctx, place.scope, c.UserID, c.Actor); err != nil {
			return err
		}
	}
	m, err := u.memberships.DeactivateForOrganizationIn(ctx, place.scope, c.Owner(), place.membershipID)
	if err != nil {
		return err
	}
	return u.endAccessIn(ctx, place.scope, m)
}

// person is who is deactivated everywhere: their User, their address and whether a role in the
// Organization makes them one of its people without a Membership: the Billing member's, for an
// Organization Owner is refused.
type person struct {
	userID        int64
	email         emailaddress.Address
	billingMember bool
}

// personIn reads the User target as the one c deactivates, refusing the caller themself and an
// Organization Owner. The caller's own role is read again, and held, in the same transaction.
func (u *UseCase) personIn(ctx context.Context, tx events.InTx, c organizations.Caller, target *ent.User) (person, error) {
	if err := u.orgs.RequireOwnerIn(ctx, tx, c); err != nil {
		return person{}, err
	}
	if target.ID == c.UserID {
		return person{}, ErrDeactivateSelf
	}
	held, err := u.orgs.RoleIn(ctx, tx, organizations.RoleInInput{OrganizationID: c.OrganizationID, UserID: target.ID})
	if err != nil {
		return person{}, err
	}
	if held != nil && held.Role == orgrole.Owner {
		return person{}, ErrDeactivateOrganizationOwner
	}
	return person{userID: target.ID, email: target.Email, billingMember: held != nil}, nil
}

// targetOf is the User userID and the Workspaces a Deactivation everywhere by c reaches. Who is no
// User is ErrPersonNotFound.
func (u *UseCase) targetOf(ctx context.Context, c organizations.Caller, userID int64) (*ent.User, []*scoped.Scoped, error) {
	if err := c.Require(orgrole.Owner); err != nil {
		return nil, nil, err
	}
	target, err := u.users.User(ctx, userID)
	if err != nil {
		return nil, nil, db.NotFoundAs(err, ErrPersonNotFound)
	}
	scopes, err := u.memberships.UnerasedOrganizationScopes(ctx, c.Owner())
	if err != nil {
		return nil, nil, err
	}
	return target, scopes, nil
}

// place is a Workspace where the person has access: its scope on the transaction, their Membership
// and whether they are its only Owner.
type place struct {
	scope        *scoped.Scoped
	membershipID int64
	onlyOwner    bool
}

// places is the Organization's Workspaces as they stand to a person: those where they have access,
// and the others.
type places struct {
	active []place
	others []*scoped.Scoped
}

// placesIn reads the person's Membership in each Workspace of scopes, bound to the transaction,
// under the lock of its Owner rows. Who has neither a Membership in one nor a role in the Organization is
// ErrPersonNotFound.
func (u *UseCase) placesIn(ctx context.Context, p person, scopes []*scoped.Scoped) (places, error) {
	var out places
	member := false
	for _, ts := range scopes {
		self, err := u.memberships.LockSelfIn(ctx, ts, p.userID)
		if ent.IsNotFound(err) {
			out.others = append(out.others, ts)
			continue
		}
		if err != nil {
			return places{}, err
		}
		member = true
		if access.IsDeactivated(self.Membership) {
			out.others = append(out.others, ts)
			continue
		}
		out.active = append(out.active, place{
			scope: ts, membershipID: self.Membership.ID,
			onlyOwner: memberships.IsOwner(self.Membership.Role) && self.Owners == 1,
		})
	}
	if !member && !p.billingMember {
		return places{}, ErrPersonNotFound
	}
	return out, nil
}
