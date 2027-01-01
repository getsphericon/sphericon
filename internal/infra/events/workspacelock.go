package events

import (
	"context"
	"fmt"
	"slices"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/infra/postgres"
)

// WithinWorkspaceLockTx is WithinScopedTx holding the Workspace's lock (ADR 0099, ADR 0108): its
// first statement takes the Workspace's transaction-scoped advisory lock, held until the
// transaction ends, and fn gets the scope that stands for it, *scoped.WorkspaceLocked, which what needs
// the lock takes (the Workspace lock section of docs/architecture/lifecycles.md). A removal's check
// and a write that moves the use it checks wait for each other, and the one that waits reads what
// the other committed: the check never passes on work that becomes live before the removal commits.
//
// The lock comes before any row lock the transaction takes, so two of these never wait for each
// other in a cycle; this bus is the one caller of scoped.Scoped.LockWorkspace (forbidigo). A hot path
// (a Rule firing, an Enrollment) never takes it: it locks the row it acts on and checks it again
// under that lock.
func (b *Bus) WithinWorkspaceLockTx(ctx context.Context, s *scoped.Scoped, fn func(l *scoped.WorkspaceLocked) error) error {
	return b.within(ctx, func(tx *ent.Client, pub *txPublisher) error {
		l, err := s.InTx(tx, pub).LockWorkspace(ctx, lockWorkspace)
		if err != nil {
			return err
		}
		return fn(l)
	})
}

// WithinWorkspaceLockOneEntryTx is WithinWorkspaceLockTx for an action that records one Audit entry, as
// WithinOneEntryTx: the change fn returns of the content in rows that are not audited joins the entry of
// its target.
func (b *Bus) WithinWorkspaceLockOneEntryTx(ctx context.Context, s *scoped.Scoped, fn func(l *scoped.WorkspaceLocked) (*scoped.AuditChange, error)) error {
	return b.within(ctx, func(tx *ent.Client, pub *txPublisher) error {
		held := &heldAudit{}
		l, err := s.InTx(tx, held).LockWorkspace(ctx, lockWorkspace)
		if err != nil {
			return err
		}
		content, err := fn(l)
		if err != nil {
			return err
		}
		return held.publish(ctx, pub, s, content)
	})
}

// WithinWorkspaceLocksTx is WithinTx holding the lock of each of the Workspaces (ADR 0099), for one
// change that writes in several of them: an Invitation from the Organization (ADR 0411). The locks
// are taken in ascending Workspace id order, the one order of whoever takes several, so two such
// changes never wait for each other in a cycle.
func (b *Bus) WithinWorkspaceLocksTx(ctx context.Context, scopes []*scoped.Scoped, fn func(tx InTx) error) error {
	ordered := slices.SortedFunc(slices.Values(scopes), func(x, y *scoped.Scoped) int { return int(x.WorkspaceID() - y.WorkspaceID()) })
	return b.within(ctx, func(tx *ent.Client, pub *txPublisher) error {
		for _, s := range ordered {
			if _, err := s.InTx(tx, pub).LockWorkspace(ctx, lockWorkspace); err != nil {
				return err
			}
		}
		return fn(tx)
	})
}

// WithinWorkspaceLocksScopedTx is WithinWorkspaceLocksTx for a caller that holds no raw client, a
// use case: fn gets the scopes bound to the transaction, in the order given, and the transaction
// itself for the ...In functions of the modules it composes, one there with no scope too.
func (b *Bus) WithinWorkspaceLocksScopedTx(ctx context.Context, scopes []*scoped.Scoped, fn func(in InTx, locked []*scoped.Scoped) error) error {
	return b.WithinWorkspaceLocksTx(ctx, scopes, func(tx InTx) error {
		locked, err := b.joinAllIn(tx, scopes)
		if err != nil {
			return err
		}
		return fn(tx, locked)
	})
}

// TryWithinWorkspaceLockTx runs write in a transaction of its own on the access across Workspaces,
// holding the Workspace's lock, only when no other transaction holds it: the Secret re-encryption,
// which rewrites a version of a Rule or an Automation, never waits for an edit of the Workspace, and
// leaves the version to its next run (ADR 0169). The transaction commits only when write reports
// that it wrote, and the result says whether it did; false with no error when the lock was taken.
func TryWithinWorkspaceLockTx(ctx context.Context, c *scoped.Unscoped, workspaceID int64, write func(u *scoped.Unscoped) (bool, error)) (bool, error) {
	tx, err := c.Tx(ctx)
	if err != nil {
		return false, err
	}
	defer func() { _ = tx.Rollback() }()
	u := c.InTx(tx)
	took, err := postgres.TryLockTx(ctx, u, postgres.WorkspaceKey("workspace", workspaceID))
	if err != nil {
		return false, fmt.Errorf("lock the Workspace: %w", err)
	}
	if !took {
		return false, nil
	}
	if wrote, err := write(u); err != nil || !wrote {
		return false, err
	}
	return true, tx.Commit()
}

// lockWorkspace takes the Workspace's lock on the transaction tx.
func lockWorkspace(ctx context.Context, tx *ent.Client, workspaceID int64) error {
	if err := postgres.LockTx(ctx, tx, postgres.WorkspaceKey("workspace", workspaceID)); err != nil {
		return fmt.Errorf("lock the Workspace: %w", err)
	}
	return nil
}
