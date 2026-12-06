package workspaceview_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/hook"
	"github.com/getsphericon/sphericon/ent/membership"
	"github.com/getsphericon/sphericon/ent/workspace"
	"github.com/getsphericon/sphericon/internal/domain/content/images"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/workspacedeletion"
	"github.com/getsphericon/sphericon/internal/usecase/workspaceview"
)

var restoredAt = time.Date(2026, time.October, 19, 12, 0, 0, 0, time.UTC)

func clock() time.Time { return restoredAt }

// restoreEnv is the test's Instance on the clock restoredAt.
func restoreEnv(t *testing.T) *testhelper.TestEnv {
	t.Helper()
	return testhelper.Setup(t, testhelper.WithClock(clock))
}

// deletedAgo puts Initech into deletion, deleted ago before restoredAt.
func deletedAgo(t *testing.T, env *testhelper.TestEnv, ago time.Duration) {
	t.Helper()
	env.DeleteWorkspace(t, fixtures.InitechID, restoredAt.Add(-ago))
}

func initech(t *testing.T, env *testhelper.TestEnv) *ent.Workspace {
	t.Helper()
	return env.DB.Workspace.GetX(t.Context(), fixtures.InitechID)
}

// restore is Olga, an Owner of Initech, restoring it.
func restore(t *testing.T, env *testhelper.TestEnv) (workspaceview.View, error) {
	t.Helper()
	return testhelper.Module[*workspaceview.UseCase](env).Restore(t.Context(), workspaceview.RestoreInput{
		UserID: fixtures.InitechOwnerOlgaID, WorkspaceID: fixtures.InitechID, Actor: events.Actor{Kind: events.ActorUser},
	})
}

func TestRestoreInsideTheWindowBringsTheWorkspaceBack(t *testing.T) {
	env := restoreEnv(t)
	deletedAgo(t, env, testhelper.DeletionWindow-time.Hour)

	v, err := restore(t, env)

	require.NoError(t, err)
	stored := initech(t, env)
	assert.Nil(t, stored.DiscardedAt)
	assert.Equal(t, int64(fixtures.InitechID), v.Summary.Workspace.ID, "the View is of the restored Workspace")
	assert.Nil(t, v.Summary.Workspace.DiscardedAt)
	assert.Equal(t, membership.RoleOwner, v.Membership.Role, "as its Owner reads it")
}

func TestRestoreAfterTheWindowIsRefused(t *testing.T) {
	env := restoreEnv(t)
	deletedAgo(t, env, testhelper.DeletionWindow+time.Hour)

	_, err := restore(t, env)

	require.ErrorIs(t, err, workspaces.ErrNotRestorable)
	require.ErrorIs(t, err, lifecycle.ErrInvalidTransition)
	stored := initech(t, env)
	assert.NotNil(t, stored.DiscardedAt, "a Workspace past its window stays deleted")
}

// An erased Workspace has no Memberships left, so the real Restore finds no Owner: the API
// answers 404, as for any Workspace the caller cannot see.
func TestRestoreAfterErasureFindsNoOwner(t *testing.T) {
	env := restoreEnv(t)
	deletedAgo(t, env, testhelper.DeletionWindow+time.Hour)
	_, err := workspacedeletion.New(env.DB, env.Bus, workspaces.New(env.DB, env.Bus, clock), testhelper.Module[*images.Module](env), clock).EraseDue(t.Context())
	require.NoError(t, err)

	_, err = restore(t, env)

	require.ErrorIs(t, err, workspaces.ErrNotFound)
	stored := initech(t, env)
	assert.NotNil(t, stored.ErasedAt)
}

// erasedJustBefore is an ent hook on the Workspace's compare-and-swap write: an erase that read
// the same state writes first, so the write that follows holds a stale read. It is registered on
// the restore's write only (restoreWrite), so the writes it causes do not run it again.
func erasedJustBefore(next ent.Mutator) ent.Mutator {
	return hook.WorkspaceFunc(func(ctx context.Context, m *ent.WorkspaceMutation) (ent.Value, error) {
		// test writes: a concurrent mover simulated inside a hook is the race under test
		if err := m.Client().Workspace.UpdateOneID(fixtures.InitechID).SetErasedAt(restoredAt).Exec(ctx); err != nil {
			return nil, err
		}
		return next.Mutate(ctx, m)
	})
}

// restoreWrite is the restore's compare-and-swap: the conditional update that clears discarded_at.
var restoreWrite = hook.And(hook.HasOp(ent.OpUpdate), hook.HasClearedFields(workspace.FieldDiscardedAt))

// A restore whose compare-and-swap finds the row moved after its locked read is a lost race: a bare
// refusal, and the Workspace is not brought back. The lock leaves no other writer this gap, so the
// hook stands in for one.
func TestARestoreThatLosesItsCompareAndSwapIsRefused(t *testing.T) {
	env := restoreEnv(t)
	deletedAgo(t, env, time.Hour)
	env.Bus.Use(hook.If(erasedJustBefore, restoreWrite))

	_, err := restore(t, env)

	require.ErrorIs(t, err, lifecycle.ErrInvalidTransition)
	require.NotErrorIs(t, err, workspaces.ErrNotRestorable)
	stored := initech(t, env)
	assert.NotNil(t, stored.DiscardedAt, "the Workspace stays deleted")
}
