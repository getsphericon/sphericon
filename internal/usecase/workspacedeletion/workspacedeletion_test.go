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
	"github.com/getsphericon/sphericon/internal/domain/identity/invitations"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/insights/analyticsstore"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/workspacedeletion"
)

// setup is the use case on a clock that stands ago after the deletion of Razed, the Workspace the
// fixtures hold deleted past its window and not yet erased (RazedSecond is deleted at the same moment).
func setup(t *testing.T, ago time.Duration) (*testhelper.TestEnv, *workspacedeletion.UseCase) {
	t.Helper()
	env := testhelper.Setup(t)
	at := env.AfterDeletion(t, fixtures.RazedID, ago)
	clock := func() time.Time { return at }
	return env, workspacedeletion.New(env.DB, env.Bus, workspacedeletion.Modules{
		Workspaces: workspaces.New(env.DB, env.Bus, clock), Images: testhelper.Module[*images.Module](env),
		Invitations: testhelper.Module[*invitations.Module](env), Analytics: analyticsstore.New(env.Bus, clock),
	}, clock)
}

func razed(t *testing.T, env *testhelper.TestEnv) *ent.Workspace {
	t.Helper()
	return env.DB.Workspace.GetX(t.Context(), fixtures.RazedID)
}

// assertErased checks what a run that left Razed whole erased: RazedSecond and InRazedAll, past their window
// besides Razed, each with its tombstone, and Doomed, inside its window, none. It names them rather than read the
// run's count, which covers every Workspace of the instance past its window.
func assertErased(t *testing.T, env *testhelper.TestEnv) {
	t.Helper()
	second := env.DB.Workspace.GetX(t.Context(), fixtures.RazedSecondID)
	assert.NotNil(t, second.ErasedAt, "RazedSecond is past its window and is erased")
	all := env.DB.Workspace.GetX(t.Context(), fixtures.InRazedAllID)
	assert.NotNil(t, all.ErasedAt, "InRazedAll is past its window and is erased")
	inside := env.DB.Workspace.GetX(t.Context(), fixtures.DoomedID)
	assert.Nil(t, inside.ErasedAt, "Doomed is inside its window and is not erased")
}

// A live Workspace is not due: the erase leaves its name and its collect key.
func TestEraseDueLeavesALiveWorkspace(t *testing.T) {
	env, m := setup(t, 0)
	before := env.DB.Workspace.GetX(t.Context(), fixtures.InitechID)

	_, err := m.EraseDue(t.Context())

	require.NoError(t, err)
	got := env.DB.Workspace.GetX(t.Context(), fixtures.InitechID)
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
		if err := m.Client().Workspace.UpdateOneID(fixtures.RazedID).ClearDiscardedAt().Exec(ctx); err != nil {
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
	env, m := setup(t, testhelper.DeletionWindow+time.Hour)
	name := razed(t, env).Name
	env.DB.Use(hook.If(restoredJustBefore, tombstoneWrite))

	_, err := m.EraseDue(t.Context())

	require.NoError(t, err)
	assertErased(t, env)
	got := razed(t, env)
	assert.Nil(t, got.ErasedAt)
	assert.Equal(t, name, got.Name)
}

// A Workspace whose erase fails does not stop the others: Razed, listed before RazedSecond (by id,
// workspaces.Module.DueForErase), fails on its Contacts, RazedSecond and InRazedAll are erased still, and
// the run counts at least those two it tombstoned and reports the failure.
func TestAWorkspaceWhoseEraseFailsDoesNotStopTheOthers(t *testing.T) {
	env, m := setup(t, testhelper.DeletionWindow+time.Hour)
	down := errors.New("contacts down")
	env.DB.Use(failingDeleteOf(fixtures.ContactRazedErasableID, down))

	_, err := m.EraseDue(t.Context())

	require.ErrorIs(t, err, down)
	assertErased(t, env)
	failed := razed(t, env)
	assert.Nil(t, failed.ErasedAt)
	second := env.DB.Workspace.GetX(t.Context(), fixtures.RazedSecondID)
	assert.NotNil(t, second.ErasedAt)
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

// An erase whose deletes keep writing rows gives up after its passes: each delete of Razed's
// Events writes another, so no pass finds nothing left, and the Workspace gets no tombstone.
func TestAnEraseThatNeverSettlesWritesNoTombstone(t *testing.T) {
	env, m := setup(t, testhelper.DeletionWindow+time.Hour)
	var written []int64
	env.DB.Use(writeEventAfterEventDelete(&written))

	_, err := m.EraseDue(t.Context())

	require.ErrorContains(t, err, "rows are still being written")
	require.NotEmpty(t, written, "deleting Razed's Events wrote more")
	assertErased(t, env)
	unsettled := razed(t, env)
	assert.Nil(t, unsettled.ErasedAt)
}
