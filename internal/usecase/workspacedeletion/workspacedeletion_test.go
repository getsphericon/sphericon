package workspacedeletion_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/hook"
	"github.com/getsphericon/sphericon/ent/workspace"
	"github.com/getsphericon/sphericon/internal/domain/content/images"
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
	return env, workspacedeletion.New(env.DB, env.Bus, workspaces.New(env.DB, env.Bus, clock), testhelper.Module[*images.Module](env), clock)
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

// A Workspace whose erase fails does not stop the others: Initech, listed before Umbrella (by id,
// workspaces.Module.DueForErase), fails on its Contacts, Umbrella is erased still, and the run
// counts the one it tombstoned and reports the failure.
func TestAWorkspaceWhoseEraseFailsDoesNotStopTheOthers(t *testing.T) {
	env, m := setup(t)
	deletedAgo(t, env, testhelper.DeletionWindow+time.Hour)
	env.DeleteWorkspace(t, fixtures.UmbrellaID, now.Add(-testhelper.DeletionWindow-time.Hour))
	down := errors.New("contacts down")
	env.Bus.Use(failingDeleteOf(fixtures.ContactErasableID, down))

	erased, err := m.EraseDue(t.Context())

	require.ErrorIs(t, err, down)
	assert.Equal(t, 1, erased)
	failed := initech(t, env)
	assert.Nil(t, failed.ErasedAt)
	umbrella := env.DB.Workspace.GetX(t.Context(), fixtures.UmbrellaID)
	assert.NotNil(t, umbrella.ErasedAt)
}

// failingDeleteOf is an ent hook that fails with err every delete of Contacts that takes the
// Contact id.
func failingDeleteOf(id int64, err error) ent.Hook {
	return hook.If(func(next ent.Mutator) ent.Mutator {
		return hook.ContactFunc(func(ctx context.Context, m *ent.ContactMutation) (ent.Value, error) {
			ids, idsErr := m.IDs(ctx)
			if idsErr != nil {
				return nil, idsErr
			}
			if lo.Contains(ids, id) {
				return nil, err
			}
			return next.Mutate(ctx, m)
		})
	}, deletesOf(ent.TypeContact))
}

// An erase whose deletes keep writing rows gives up after its passes: each delete of Initech's
// Events writes another, so no pass finds nothing left, and the Workspace gets no tombstone.
func TestAnEraseThatNeverSettlesWritesNoTombstone(t *testing.T) {
	env, m := setup(t)
	deletedAgo(t, env, testhelper.DeletionWindow+time.Hour)
	var written []int64
	env.Bus.Use(writeEventAfterEventDelete(&written))

	erased, err := m.EraseDue(t.Context())

	require.ErrorContains(t, err, "rows are still being written")
	require.NotEmpty(t, written, "deleting Initech's Events wrote more")
	assert.Zero(t, erased)
	unsettled := initech(t, env)
	assert.Nil(t, unsettled.ErasedAt)
}
