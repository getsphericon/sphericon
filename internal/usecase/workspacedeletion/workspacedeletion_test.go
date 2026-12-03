package workspacedeletion_test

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
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/workspacedeletion"
)

var now = time.Date(2026, time.October, 19, 12, 0, 0, 0, time.UTC)

func setup(t *testing.T) (*testhelper.TestEnv, *workspacedeletion.UseCase) {
	t.Helper()
	env := testhelper.Setup(t)
	clock := func() time.Time { return now }
	return env, workspacedeletion.New(env.DB, env.Bus, workspaces.New(env.DB, env.Bus, clock), clock)
}

// deletedAgo puts Initech into deletion, deleted ago before now.
func deletedAgo(t *testing.T, env *testhelper.TestEnv, ago time.Duration) {
	t.Helper()
	env.DeleteWorkspace(t, fixtures.InitechID, now.Add(-ago))
}

func initech(t *testing.T, env *testhelper.TestEnv) *ent.Workspace {
	t.Helper()
	return env.DB.Workspace.GetX(t.Context(), fixtures.InitechID)
}

// A live Workspace is not due: the erase leaves its name and its collect key.
func TestEraseDueLeavesALiveWorkspace(t *testing.T) {
	env, m := setup(t)
	before := initech(t, env)

	_, err := m.EraseDue(t.Context())

	require.NoError(t, err)
	got := initech(t, env)
	assert.Nil(t, got.ErasedAt)
	assert.Equal(t, before.Name, got.Name, "a live Workspace keeps its name")
	assert.Equal(t, before.CollectKey, got.CollectKey)
}

// restoredJustBefore is an ent hook on the Workspace's compare-and-swap write: a restore that read
// the same state writes first, so the write that follows holds a stale read. It is registered on
// the tombstone's write only (tombstoneWrite).
func restoredJustBefore(next ent.Mutator) ent.Mutator {
	return hook.WorkspaceFunc(func(ctx context.Context, m *ent.WorkspaceMutation) (ent.Value, error) {
		// test writes: a concurrent mover simulated inside a hook is the race under test
		if err := m.Client().Workspace.UpdateOneID(fixtures.InitechID).ClearDiscardedAt().Exec(ctx); err != nil {
			return nil, err
		}
		return next.Mutate(ctx, m)
	})
}

// tombstoneWrite is the erase's compare-and-swap: the conditional update that sets erased_at.
var tombstoneWrite = hook.And(hook.HasOp(ent.OpUpdate), hook.HasFields(workspace.FieldErasedAt))

// An erase that read the Workspace as pending deletion loses to a restore that wrote first: the
// stale move is finished, not an error, and no tombstone is written.
func TestAnEraseThatLosesToARestoreIsFinishedWithoutATombstone(t *testing.T) {
	env, m := setup(t)
	deletedAgo(t, env, testhelper.DeletionWindow+time.Hour)
	name := initech(t, env).Name
	env.Bus.Use(hook.If(restoredJustBefore, tombstoneWrite))

	erased, err := m.EraseDue(t.Context())

	require.NoError(t, err)
	assert.Zero(t, erased)
	got := initech(t, env)
	assert.Nil(t, got.ErasedAt)
	assert.Equal(t, name, got.Name)
}
