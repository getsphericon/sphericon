package workspaceview_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/hook"
	"github.com/getsphericon/sphericon/ent/workspace"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/workspaceview"
	"github.com/getsphericon/sphericon/internal/vocabulary/memberrole"
)

// restoreEnv is the test's Instance on a clock that stands ago after the deletion of Razed, the
// Workspace the fixtures hold deleted past its window and not erased yet; the clock is returned.
func restoreEnv(t *testing.T, ago time.Duration) (*testhelper.TestEnv, time.Time) {
	t.Helper()
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	at := env.AfterDeletion(t, fixtures.RazedID, ago)
	clock.Set(at)
	return env, at
}

func razed(t *testing.T, env *testhelper.TestEnv) *ent.Workspace {
	t.Helper()
	return env.DB.Workspace.GetX(t.Context(), fixtures.RazedID)
}

// restore is the Owner of Razed restoring it.
func restore(t *testing.T, env *testhelper.TestEnv) (workspaceview.View, error) {
	t.Helper()
	// test writes: Restore is the operation under test: every caller asserts the Workspace it restores or the refusal
	return testhelper.Module[*workspaceview.UseCase](env).Restore(t.Context(), workspaceview.RestoreInput{
		UserID: fixtures.RazedOwnerID, WorkspaceID: fixtures.RazedID, Actor: events.Actor{Kind: events.ActorUser},
	})
}

func TestRestoreInsideTheWindowBringsTheWorkspaceBack(t *testing.T) {
	env, _ := restoreEnv(t, testhelper.DeletionWindow-time.Hour)

	v, err := restore(t, env)

	require.NoError(t, err)
	stored := razed(t, env)
	assert.Nil(t, stored.DiscardedAt)
	assert.Equal(t, int64(fixtures.RazedID), v.Summary.Workspace.ID, "the View is of the restored Workspace")
	assert.Nil(t, v.Summary.Workspace.DiscardedAt)
	assert.Equal(t, memberrole.Owner, v.Membership.Role, "as its Owner reads it")
}

func TestRestoreAfterTheWindowIsRefused(t *testing.T) {
	env, _ := restoreEnv(t, testhelper.DeletionWindow+time.Hour)

	_, err := restore(t, env)

	require.ErrorIs(t, err, workspaces.ErrNotRestorable)
	require.ErrorIs(t, err, lifecycle.ErrInvalidTransition)
	stored := razed(t, env)
	assert.NotNil(t, stored.DiscardedAt, "a Workspace past its window stays deleted")
}

// An erased Workspace has no Memberships left, so the real Restore finds no Owner: the API
// answers 404, as for any Workspace the caller cannot see. InErased is the tombstone the fixtures hold.
func TestRestoreAfterErasureFindsNoOwner(t *testing.T) {
	env := testhelper.Setup(t)

	_, err := testhelper.Module[*workspaceview.UseCase](env).Restore(t.Context(), workspaceview.RestoreInput{
		UserID: fixtures.RazedOwnerID, WorkspaceID: fixtures.InErasedID, Actor: events.Actor{Kind: events.ActorUser},
	})

	require.ErrorIs(t, err, workspaces.ErrNotFound)
	stored := env.DB.Workspace.GetX(t.Context(), fixtures.InErasedID)
	assert.NotNil(t, stored.ErasedAt)
	assert.NotNil(t, stored.DiscardedAt, "the tombstone stays deleted")
}

// erasedJustBefore is an ent hook on the Workspace's compare-and-swap write: an erase that read
// the same state writes first, so the write that follows holds a stale read. It is registered on
// the restore's write only (restoreWrite), so the writes it causes do not run it again.
func erasedJustBefore(erasedAt time.Time) func(ent.Mutator) ent.Mutator {
	return func(next ent.Mutator) ent.Mutator {
		return hook.WorkspaceFunc(func(ctx context.Context, m *ent.WorkspaceMutation) (ent.Value, error) {
			// test writes: a concurrent mover simulated inside a hook is the race under test
			if err := m.Client().Workspace.UpdateOneID(fixtures.RazedID).SetErasedAt(erasedAt).Exec(ctx); err != nil {
				return nil, err
			}
			return next.Mutate(ctx, m)
		})
	}
}

// restoreWrite is the restore's compare-and-swap: the conditional update that clears discarded_at.
var restoreWrite = hook.And(hook.HasOp(ent.OpUpdate), hook.HasClearedFields(workspace.FieldDiscardedAt))

// A restore whose compare-and-swap finds the row moved after its locked read is a lost race: a bare
// refusal, and the Workspace is not brought back. The lock leaves no other writer this gap, so the
// hook stands in for one.
func TestARestoreThatLosesItsCompareAndSwapIsRefused(t *testing.T) {
	env, at := restoreEnv(t, time.Hour)
	env.DB.Use(hook.If(erasedJustBefore(at), restoreWrite))

	_, err := restore(t, env)

	require.ErrorIs(t, err, lifecycle.ErrInvalidTransition)
	require.NotErrorIs(t, err, workspaces.ErrNotRestorable)
	stored := razed(t, env)
	assert.NotNil(t, stored.DiscardedAt, "the Workspace stays deleted")
}
