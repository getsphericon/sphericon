// Package organizationfeed keeps the change position behind the Service feed of Organizations
// (GLOSSARY "Service feed", ADR 0009). An Organization takes the next position whenever it is
// created, renamed or deleted, an Organization Owner is added or removed, or an Owner's email or its
// verification changes. A Billing member changes nothing in it. The position is kept beside the
// Organization (OrganizationStanding), so it moves no revision of it. An Edition's feed reads the
// standings in the order of (feed_position, organization_id), with each Organization and its Owners,
// so what a caller saved as its cursor always names a place in the order of changes. A deleted
// Organization stays in it, with a blank name and no Owners.
//
// An ent hook keeps it so no write path can forget it, as in internal/domain/identity/workspacefeed
// (Hook, on the application's client: internal/app/entclient): in a transaction the change and its
// position commit together, and outside one it refuses the change. The hook reads Organization
// roles on the client of the mutation, which is why this package is on the closed list of
// raw-client packages in docs/architecture/workspace-scoping.md.
package organizationfeed

import (
	"context"
	"errors"
	"fmt"

	"entgo.io/ent"
	"github.com/samber/lo"

	entclient "github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/organization"
	entorganizationrole "github.com/getsphericon/sphericon/ent/organizationrole"
	"github.com/getsphericon/sphericon/ent/organizationstanding"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspacefeed"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/postgres"
	orgrole "github.com/getsphericon/sphericon/internal/vocabulary/organizationrole"
)

// The unique constraints of the tables this package writes (ADR 0106).
var _ = db.Declare(
	db.Fault("organization_standing_organization_id_key", "a standing is written ON CONFLICT (organization_id), by this feed alone"),
)

// ErrNeedsTransaction is what Hook returns for a change to the feed made outside a transaction.
var ErrNeedsTransaction = errors.New("organization feed change outside a transaction")

// changesFeed reports whether m can change what the feed reports, before looking at any row: Hook
// narrows it to the Organizations a change actually touches.
func changesFeed(m ent.Mutation) bool {
	switch mu := m.(type) {
	case *entclient.OrganizationMutation:
		return mu.Op().Is(ent.OpCreate) || changesOrganization(mu)
	case *entclient.OrganizationRoleMutation:
		if mu.Op().Is(ent.OpCreate) {
			role, ok := mu.Role()
			return ok && role == orgrole.Owner
		}
		if mu.Op().Is(ent.OpUpdate | ent.OpUpdateOne) {
			_, role := mu.Role()
			return role
		}
		return mu.Op().Is(ent.OpDelete | ent.OpDeleteOne)
	case *entclient.UserMutation:
		return mu.Op().Is(ent.OpDelete|ent.OpDeleteOne) || changesOwnerContact(mu)
	}
	return false
}

// changesOrganization reports whether m is an update of an Organization's name or deletion.
func changesOrganization(m *entclient.OrganizationMutation) bool {
	if !m.Op().Is(ent.OpUpdate | ent.OpUpdateOne) {
		return false
	}
	_, name := m.Name()
	_, deleted := m.DeletedAt()
	return name || deleted || m.DeletedAtCleared()
}

// changesOwnerContact reports whether m is an update of a User's email or its verification.
func changesOwnerContact(m *entclient.UserMutation) bool {
	if !m.Op().Is(ent.OpUpdate | ent.OpUpdateOne) {
		return false
	}
	_, email := m.Email()
	_, verified := m.EmailVerifiedAt()
	return email || verified || m.EmailVerifiedAtCleared()
}

// Hook is the ent hook of the application's client (Client.Use): it gives a position to a change
// to the feed in the transaction the change runs in, and refuses the change outside a transaction.
func Hook(next ent.Mutator) ent.Mutator {
	return db.RecordInTx(changesFeed, ErrNeedsTransaction, record)(next)
}

// record gives a position to a change to the feed, in the transaction the change runs in.
func record(next ent.Mutator) ent.Mutator {
	return ent.MutateFunc(func(ctx context.Context, m ent.Mutation) (ent.Value, error) {
		switch mu := m.(type) {
		case *entclient.OrganizationMutation:
			return mutateOrganization(ctx, next, mu)
		case *entclient.OrganizationRoleMutation:
			return mutateRole(ctx, next, mu)
		case *entclient.UserMutation:
			return mutateUser(ctx, next, mu)
		}
		return next.Mutate(ctx, m)
	})
}

func mutateOrganization(ctx context.Context, next ent.Mutator, m *entclient.OrganizationMutation) (ent.Value, error) {
	c := m.Client()
	if !m.Op().Is(ent.OpCreate) {
		return db.MutateByIDs(ctx, next, m, func(ids []int64) error { return touch(ctx, c, ids...) })
	}
	v, err := next.Mutate(ctx, m)
	if err != nil {
		return v, err
	}
	if id, ok := m.ID(); ok {
		err = touch(ctx, c, id)
	}
	return v, err
}

func mutateRole(ctx context.Context, next ent.Mutator, m *entclient.OrganizationRoleMutation) (ent.Value, error) {
	c := m.Client()
	if m.Op().Is(ent.OpCreate) {
		v, err := next.Mutate(ctx, m)
		if err != nil {
			return v, err
		}
		if id, ok := m.OrganizationID(); ok {
			err = touch(ctx, c, id)
		}
		return v, err
	}
	// Read before the write: a removed role is gone afterwards.
	ids, err := m.IDs(ctx)
	if err != nil {
		return nil, err
	}
	which := []predicate.OrganizationRole{entorganizationrole.IDIn(ids...)}
	if m.Op().Is(ent.OpDelete | ent.OpDeleteOne) {
		// The removal of a Billing member changes nothing.
		which = append(which, entorganizationrole.RoleEQ(orgrole.Owner))
	}
	return mutateRolesOf(ctx, next, m, which...)
}

func mutateUser(ctx context.Context, next ent.Mutator, m *entclient.UserMutation) (ent.Value, error) {
	// Read before the write: the deletion of a User removes their roles with the row.
	ids, err := m.IDs(ctx)
	if err != nil {
		return nil, err
	}
	return mutateRolesOf(ctx, next, m, entorganizationrole.UserIDIn(ids...), entorganizationrole.RoleEQ(orgrole.Owner))
}

// mutateRolesOf applies m and touches the Organizations of the roles which selects before it.
func mutateRolesOf(ctx context.Context, next ent.Mutator, m interface {
	ent.Mutation
	Client() *entclient.Client
}, which ...predicate.OrganizationRole) (ent.Value, error) {
	c := m.Client()
	roles, err := c.OrganizationRole.Query().Where(which...).All(ctx)
	if err != nil {
		return nil, err
	}
	v, err := next.Mutate(ctx, m)
	if err != nil || len(roles) == 0 {
		return v, err
	}
	ids := lo.Uniq(lo.Map(roles, func(r *entclient.OrganizationRole, _ int) int64 { return r.OrganizationID }))
	return v, touch(ctx, c, ids...)
}

// Feed is the positions as the placing step reads and fills them; the hook writes them too. It
// holds no dependency.
type Feed struct{}

// NewFeed builds the feed's reads and writes.
func NewFeed() *Feed { return &Feed{} }

// PositionMissing gives a position to each Organization that has none: those made before the
// feed, and those the release before this one makes while an Upgrade rolls out (ADR 0368). c is
// the client of a transaction. It takes the feed's lock only when some Organization has none, and
// reads them again under it, so of two instances starting at once one positions them.
func (f *Feed) PositionMissing(ctx context.Context, c *entclient.Client) error {
	missing := func() *entclient.OrganizationQuery {
		return c.Organization.Query().Where(organization.Not(organization.HasStanding()))
	}
	some, err := missing().Exist(ctx)
	if err != nil || !some {
		return err
	}
	if err := lock(ctx, c); err != nil {
		return err
	}
	ids, err := missing().Order(entclient.Asc(organization.FieldID)).IDs(ctx)
	if err != nil {
		return err
	}
	// One statement's parameters are limited (65535), and an Instance can have many Organizations.
	for _, batch := range lo.Chunk(ids, positionBatch) {
		if err := touch(ctx, c, batch...); err != nil {
			return err
		}
	}
	return nil
}

// positionBatch is how many Organizations PositionMissing writes in one statement.
const positionBatch = 1000

// TopPosition is the highest service feed position any Organization holds, read through c, 0 when
// none took one.
func (*Feed) TopPosition(ctx context.Context, c *entclient.Client) (int64, error) {
	top, err := c.OrganizationStanding.Query().
		Order(entclient.Desc(organizationstanding.FieldFeedPosition)).Limit(1).
		Select(organizationstanding.FieldFeedPosition).Ints(ctx)
	if err != nil || len(top) == 0 {
		return 0, err
	}
	return int64(top[0]), nil
}

// lock takes the feed's lock, held to the end of the surrounding transaction. It is the Workspace
// feed's: one change can move several feeds, and two locks taken in either order would deadlock.
func lock(ctx context.Context, c *entclient.Client) error {
	if err := postgres.LockTx(ctx, c, workspacefeed.LockKey); err != nil {
		return fmt.Errorf("organization feed lock: %w", err)
	}
	return nil
}

// touch gives each Organization the next position, all of them the same one, under lock, which is
// taken first.
func touch(ctx context.Context, c *entclient.Client, organizationIDs ...int64) error {
	if err := lock(ctx, c); err != nil {
		return err
	}
	// The lock keeps the position unique: no other transaction can take the maximum between this
	// read and the write.
	top, err := NewFeed().TopPosition(ctx, c)
	if err != nil {
		return fmt.Errorf("organization feed position: %w", err)
	}
	builders := make([]*entclient.OrganizationStandingCreate, len(organizationIDs))
	for i, id := range organizationIDs {
		builders[i] = c.OrganizationStanding.Create().SetOrganizationID(id).SetFeedPosition(top + 1)
	}
	err = c.OrganizationStanding.CreateBulk(builders...).
		OnConflictColumns(organizationstanding.FieldOrganizationID).
		Update(func(u *entclient.OrganizationStandingUpsert) { u.UpdateFeedPosition() }).
		Exec(ctx)
	if err != nil {
		return fmt.Errorf("organization feed position: %w", err)
	}
	return nil
}
