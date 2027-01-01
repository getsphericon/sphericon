// Package organizationpeople reads the people of an Organization over all its Workspaces (ADR
// 0411). It is the one place that reads Memberships over several Workspaces, by the Organization's
// id: nobody else learns who the other clients of an agency are (ADR 0177).
package organizationpeople

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/invitation"
	"github.com/getsphericon/sphericon/ent/membership"
	entorganizationrole "github.com/getsphericon/sphericon/ent/organizationrole"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/user"
	"github.com/getsphericon/sphericon/ent/workspace"
	"github.com/getsphericon/sphericon/internal/domain/identity/invitations"
	"github.com/getsphericon/sphericon/internal/domain/identity/organizations"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	orgrole "github.com/getsphericon/sphericon/internal/vocabulary/organizationrole"
)

// Person is everyone behind one address in an Organization: a User with a Membership in one of its
// Workspaces or a role in it, or an address one of them is invited to.
type Person struct {
	Email emailaddress.Address
	// Name and UserID are nil for an address that is only invited: the name of a User who is in no
	// Workspace of the Organization is not the Organization's to know.
	Name             *string
	UserID           *int64
	OrganizationRole *orgrole.Role
	// Memberships and Invitations carry their Workspace, in the order the Workspaces were made. A
	// Deactivated Membership is among them; an Invitation is what a pending one gives in one
	// Workspace, so one that admits to several is named for each.
	Memberships []*ent.Membership
	Invitations []*ent.InvitationWorkspace
	// BillingInvitationID is the pending Invitation of the address to be a Billing member, nil for
	// none.
	BillingInvitationID *int64
}

// ListInput is the page of the list, and the text whose people it is narrowed to: a part of a name
// or of an address, whatever its case.
type ListInput struct {
	Page   pagination.Params
	Search string
}

// Module reads the people of Organizations.
type Module struct {
	unscoped *scoped.Unscoped
	now      func() time.Time
}

// New builds the module; now says which Invitations are still pending.
func New(unscoped *scoped.Unscoped, now func() time.Time) *Module {
	return &Module{unscoped: unscoped, now: now}
}

// List is a page of the people of the caller's Organization, for an Organization Owner alone: by
// name, or by address for who has none. A Workspace in its deletion window is among theirs until it
// is erased.
func (m *Module) List(ctx context.Context, c organizations.Caller, in ListInput) (pagination.Page[Person], error) {
	if err := c.Require(orgrole.Owner); err != nil {
		return pagination.Page[Person]{}, err
	}
	of := scope{
		workspaces: workspace.And(workspace.OrganizationID(c.OrganizationID), workspace.ErasedAtIsNil()),
		id:         c.OrganizationID,
		at:         m.now(),
	}
	ids, err := m.unscoped.Workspace.Query().Where(of.workspaces).IDs(ctx)
	if err != nil {
		return pagination.Page[Person]{}, fmt.Errorf("list the Workspaces of organization %d: %w", c.OrganizationID, err)
	}
	of.workspaceIDs = ids
	emails, err := m.emails(ctx, of, strings.TrimSpace(in.Search))
	if err != nil {
		return pagination.Page[Person]{}, err
	}
	start := min(in.Page.Offset(), len(emails))
	people, err := m.people(ctx, of, emails[start:min(start+in.Page.PageSize, len(emails))])
	if err != nil {
		return pagination.Page[Person]{}, err
	}
	return pagination.NewPage(people, in.Page, len(emails)), nil
}

// scope is the Organization a list reads: its id, its Workspaces and the moment of the read.
type scope struct {
	id           int64
	workspaces   predicate.Workspace
	workspaceIDs []int64
	at           time.Time
}

func (s scope) users() predicate.User {
	return user.Or(
		user.HasMembershipsWith(membership.HasWorkspaceWith(s.workspaces)),
		user.HasOrganizationRolesWith(entorganizationrole.OrganizationID(s.id)),
	)
}

func (s scope) invitations() predicate.Invitation {
	return invitation.And(invitation.Or(invitations.AdmitsTo(s.workspaceIDs...), invitations.BillingOf(s.id)), invitations.PendingAt(s.at))
}

// emails is the address of everyone who matches search, in the order of the list. The two sources,
// Users and invited addresses, are merged here: a page is cut from the merged order.
func (m *Module) emails(ctx context.Context, s scope, search string) ([]emailaddress.Address, error) {
	users := m.unscoped.User.Query().Where(s.users())
	invited := m.unscoped.Invitation.Query().Where(s.invitations())
	if search != "" {
		part := emailaddress.Address(search)
		users = users.Where(user.Or(user.NameContainsFold(search), user.EmailContainsFold(part)))
		invited = invited.Where(invitation.EmailContainsFold(part))
	}
	found, err := users.All(ctx)
	if err != nil {
		return nil, fmt.Errorf("list the Users of organization %d: %w", s.id, err)
	}
	offers, err := invited.All(ctx)
	if err != nil {
		return nil, fmt.Errorf("list the Invitations of organization %d: %w", s.id, err)
	}
	// What each address is sorted by: the name of its User, else the address. An invited address
	// that is a User's is the User's row; a search that matched the address matched the User too.
	by := make(map[emailaddress.Address]string, len(found)+len(offers))
	for _, u := range found {
		by[u.Email] = strings.ToLower(cmp.Or(u.Name, u.Email.String()))
	}
	for _, i := range offers {
		email := lo.FromPtr(i.Email)
		if _, ok := by[email]; !ok {
			by[email] = strings.ToLower(email.String())
		}
	}
	emails := lo.Keys(by)
	slices.SortFunc(emails, func(a, b emailaddress.Address) int {
		return cmp.Or(cmp.Compare(by[a], by[b]), cmp.Compare(a, b))
	})
	return emails, nil
}

// people is what the Organization of s holds about each of the addresses, in their order.
func (m *Module) people(ctx context.Context, s scope, emails []emailaddress.Address) ([]Person, error) {
	users, err := m.unscoped.User.Query().
		Where(user.EmailIn(emails...), s.users()).
		WithMemberships(func(q *ent.MembershipQuery) {
			q.Where(membership.HasWorkspaceWith(s.workspaces)).
				WithWorkspace().
				Order(ent.Asc(membership.FieldWorkspaceID))
		}).
		WithOrganizationRoles(func(q *ent.OrganizationRoleQuery) {
			q.Where(entorganizationrole.OrganizationID(s.id))
		}).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("read the Users of organization %d: %w", s.id, err)
	}
	places, billing, err := m.invited(ctx, s, emails)
	if err != nil {
		return nil, err
	}
	byEmail := lo.KeyBy(users, func(u *ent.User) emailaddress.Address { return u.Email })
	return lo.Map(emails, func(email emailaddress.Address, _ int) Person {
		person := Person{Email: email, Invitations: places[email]}
		if id, ok := billing[email]; ok {
			person.BillingInvitationID = &id
		}
		if u, ok := byEmail[email]; ok {
			person.Name, person.UserID = &u.Name, &u.ID
			person.Memberships = u.Edges.Memberships
			if len(u.Edges.OrganizationRoles) > 0 {
				person.OrganizationRole = &u.Edges.OrganizationRoles[0].Role
			}
		}
		return person
	}), nil
}

// invited is what the pending Invitations of each of the addresses give in the Workspaces of s, each
// with its Workspace, in the order the Workspaces were made, and the one to be a Billing member.
func (m *Module) invited(ctx context.Context, s scope, emails []emailaddress.Address) (of map[emailaddress.Address][]*ent.InvitationWorkspace, billing map[emailaddress.Address]int64, err error) {
	offers, err := m.unscoped.Invitation.Query().
		Where(invitation.EmailIn(emails...), s.invitations()).
		WithPlaces().
		Order(ent.Asc(invitation.FieldID)).
		All(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("read the Invitations of organization %d: %w", s.id, err)
	}
	found, err := m.unscoped.Workspace.Query().Where(s.workspaces).All(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("read the Workspaces of organization %d: %w", s.id, err)
	}
	byID := lo.KeyBy(found, func(w *ent.Workspace) int64 { return w.ID })
	of = map[emailaddress.Address][]*ent.InvitationWorkspace{}
	billing = map[emailaddress.Address]int64{}
	for _, offer := range offers {
		if offer.OrganizationRole != nil {
			billing[lo.FromPtr(offer.Email)] = offer.ID
		}
		for _, place := range invitations.PlacesOf(offer) {
			if place.Edges.Workspace = byID[place.WorkspaceID]; place.Edges.Workspace != nil {
				of[lo.FromPtr(offer.Email)] = append(of[lo.FromPtr(offer.Email)], place)
			}
		}
	}
	for _, places := range of {
		slices.SortStableFunc(places, func(a, b *ent.InvitationWorkspace) int { return cmp.Compare(a.WorkspaceID, b.WorkspaceID) })
	}
	return of, billing, nil
}
