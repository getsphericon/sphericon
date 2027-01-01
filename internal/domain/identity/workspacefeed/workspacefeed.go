// Package workspacefeed keeps the change position behind the Service feed of Workspaces
// (GLOSSARY "Service feed", ADR 0009). A Workspace takes the next position whenever it is created,
// an owner is added, removed, transferred, deactivated or reactivated, an owner's email or verification
// changes, or it is deleted, restored or erased (ADR 0043), and whenever the Organization it is in
// changes or is renamed (ADR 0411). An Edition's feed reads Workspaces in the order of that position,
// so what a caller saved as its cursor always names a place in the
// order of changes.
//
// An ent hook keeps it so no write path can forget it (Hook, on the application's client:
// internal/app/entclient). In a transaction, the change and its position commit together, in the
// order the positions were taken. Outside one it refuses the change, where the position would be
// a separate statement that a crash loses and a concurrent change commits out of order. The hook
// reads Memberships of any Workspace to find the one a change belongs to, which is why
// this package is on the closed list of raw-client packages in docs/architecture/workspace-scoping.md.
package workspacefeed

import (
	"context"
	"errors"
	"fmt"

	"entgo.io/ent"

	entclient "github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/membership"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/workspace"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/postgres"
)

// LockKey is the advisory lock that makes positions commit in the order they are taken:
// it is held to the end of the transaction, so a later position never commits first
// and a reader that passed a position cannot miss a Workspace committed below it. The
// Users feed (internal/domain/identity/usertombstones) and the Organizations feed
// (internal/domain/identity/organizationfeed) take the same lock: one change moves several feeds, and
// two locks taken in either order would deadlock.
const LockKey = 7_204_001

// ErrNeedsTransaction is what Hook returns for a change to the feed made outside a transaction.
var ErrNeedsTransaction = errors.New("workspace feed change outside a transaction")

// changesFeed reports whether m can change what the feed reports, before looking at
// any row: Hook narrows it to the Workspaces an owner change actually touches.
func changesFeed(m ent.Mutation) bool {
	switch mu := m.(type) {
	case *entclient.WorkspaceMutation:
		return mu.Op().Is(ent.OpCreate) || changesDeletion(mu) || changesOrganization(mu)
	case *entclient.OrganizationMutation:
		return changesName(mu)
	case *entclient.MembershipMutation:
		if mu.Op().Is(ent.OpCreate) {
			role, ok := mu.Role()
			return ok && memberships.IsOwner(role)
		}
		if mu.Op().Is(ent.OpUpdate | ent.OpUpdateOne) {
			return changesOwnership(mu)
		}
		return mu.Op().Is(ent.OpDelete | ent.OpDeleteOne)
	case *entclient.UserMutation:
		return changesOwnerContact(mu)
	}
	return false
}

// changesOwnership reports whether m, an update of a Membership, can make or unmake an Owner: a Role
// change, a Deactivation or a Reactivation.
func changesOwnership(m *entclient.MembershipMutation) bool {
	_, role := m.Role()
	_, deactivates := m.DeactivatedAt()
	return role || deactivates || m.DeactivatedAtCleared()
}

// changesOwnerContact reports whether m is an update of a User's email or its verification: a
// change the feed reports when the User owns a Workspace.
func changesOwnerContact(m *entclient.UserMutation) bool {
	if !m.Op().Is(ent.OpUpdate | ent.OpUpdateOne) {
		return false
	}
	_, email := m.Email()
	_, verified := m.EmailVerifiedAt()
	return email || verified || m.EmailVerifiedAtCleared()
}

// changesDeletion reports whether m is an update that sets or clears discarded_at or
// erased_at: the deletion state the feed reports (ADR 0043).
func changesDeletion(m *entclient.WorkspaceMutation) bool {
	if !m.Op().Is(ent.OpUpdate | ent.OpUpdateOne) {
		return false
	}
	_, deleted := m.DiscardedAt()
	_, erased := m.ErasedAt()
	return deleted || erased || m.DiscardedAtCleared() || m.ErasedAtCleared()
}

// changesOrganization reports whether m is an update that sets the Organization a Workspace is in.
func changesOrganization(m *entclient.WorkspaceMutation) bool {
	if !m.Op().Is(ent.OpUpdate | ent.OpUpdateOne) {
		return false
	}
	_, set := m.OrganizationID()
	return set || m.OrganizationIDCleared()
}

// changesName reports whether m renames an Organization, which the entries of its Workspaces name.
func changesName(m *entclient.OrganizationMutation) bool {
	if !m.Op().Is(ent.OpUpdate | ent.OpUpdateOne) {
		return false
	}
	_, name := m.Name()
	return name
}

// Hook is the ent hook of the application's client (Client.Use): it gives a position to a change
// to the feed in the transaction the change runs in, and refuses the change outside a transaction.
// It is a no-op for every mutation that cannot change what the feed reports.
func Hook(next ent.Mutator) ent.Mutator {
	return db.RecordInTx(changesFeed, ErrNeedsTransaction, record)(next)
}

// record gives a position to a change to the feed, in the transaction the change runs in.
func record(next ent.Mutator) ent.Mutator {
	return ent.MutateFunc(func(ctx context.Context, m ent.Mutation) (ent.Value, error) {
		switch mu := m.(type) {
		case *entclient.WorkspaceMutation:
			if changesDeletion(mu) || changesOrganization(mu) {
				return db.MutateByIDs(ctx, next, mu, func(ids []int64) error { return touch(ctx, mu.Client(), ids...) })
			}
			v, err := next.Mutate(ctx, m)
			if err != nil {
				return v, err
			}
			if id, ok := mu.ID(); ok {
				err = touch(ctx, mu.Client(), id)
			}
			return v, err
		case *entclient.MembershipMutation:
			return mutateMembership(ctx, next, mu)
		case *entclient.UserMutation:
			return mutateUser(ctx, next, mu)
		case *entclient.OrganizationMutation:
			return mutateOrganization(ctx, next, mu)
		}
		return next.Mutate(ctx, m)
	})
}

func mutateMembership(ctx context.Context, next ent.Mutator, m *entclient.MembershipMutation) (ent.Value, error) {
	c := m.Client()
	// The mutation's own client is the transaction's: the hook reads across Workspaces on it.
	u := scoped.NewUnscoped(c)
	var affected []int64
	switch {
	case m.Op().Is(ent.OpCreate):
		// A new Membership names its Workspace and Role itself.
		v, err := next.Mutate(ctx, m)
		if err != nil {
			return v, err
		}
		if ws, ok := m.WorkspaceID(); ok {
			err = touch(ctx, c, ws)
		}
		return v, err
	case m.Op().Is(ent.OpDelete | ent.OpDeleteOne):
		// Only the removal of an owner is a change, and the row is gone afterwards.
		ids, err := m.IDs(ctx)
		if err != nil {
			return nil, err
		}
		affected, err = workspacesOf(ctx, u.Membership.Query().
			Where(membership.IDIn(ids...), memberships.OwnerRole()))
		if err != nil {
			return nil, err
		}
	case m.Op().Is(ent.OpUpdate | ent.OpUpdateOne):
		ids, err := m.IDs(ctx)
		if err != nil {
			return nil, err
		}
		affected, err = workspacesOf(ctx, u.Membership.Query().Where(membership.IDIn(ids...)))
		if err != nil {
			return nil, err
		}
	}
	v, err := next.Mutate(ctx, m)
	if err != nil || len(affected) == 0 {
		return v, err
	}
	return v, touch(ctx, c, affected...)
}

func mutateUser(ctx context.Context, next ent.Mutator, m *entclient.UserMutation) (ent.Value, error) {
	c := m.Client()
	return db.MutateByIDs(ctx, next, m, func(ids []int64) error {
		owned, err := workspacesOf(ctx, scoped.NewUnscoped(c).Membership.Query().
			Where(membership.UserIDIn(ids...), memberships.OwnerRole()))
		if err != nil || len(owned) == 0 {
			return err
		}
		return touch(ctx, c, owned...)
	})
}

func mutateOrganization(ctx context.Context, next ent.Mutator, m *entclient.OrganizationMutation) (ent.Value, error) {
	c := m.Client()
	return db.MutateByIDs(ctx, next, m, func(ids []int64) error {
		in, err := c.Workspace.Query().Where(workspace.OrganizationIDIn(ids...)).IDs(ctx)
		if err != nil || len(in) == 0 {
			return err
		}
		return touch(ctx, c, in...)
	})
}

// workspacesOf is the Workspaces the Memberships of q belong to.
func workspacesOf(ctx context.Context, q *entclient.MembershipQuery) ([]int64, error) {
	var ids []int64
	err := q.Unique(true).Select(membership.FieldWorkspaceID).Scan(ctx, &ids)
	return ids, err
}

// touch gives each Workspace the next position, all of them the same one. The lock is
// taken first and held to the end of the surrounding transaction.
func touch(ctx context.Context, c *entclient.Client, workspaceIDs ...int64) error {
	if err := postgres.LockTx(ctx, c, LockKey); err != nil {
		return fmt.Errorf("workspace feed lock: %w", err)
	}
	// The lock keeps the position unique: no other transaction can take the maximum
	// between this read and the update.
	feed := workspaces.NewFeed()
	top, err := feed.TopPosition(ctx, c)
	if err != nil {
		return fmt.Errorf("workspace feed position: %w", err)
	}
	if err := feed.SetPosition(ctx, c, top+1, workspaceIDs...); err != nil {
		return fmt.Errorf("workspace feed position: %w", err)
	}
	return nil
}
