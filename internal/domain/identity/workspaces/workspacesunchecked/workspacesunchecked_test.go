package workspacesunchecked_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces/workspacesunchecked"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// unchecked runs the moves of env at the moment at.
func unchecked(env *testhelper.TestEnv, at time.Time) *workspacesunchecked.Module {
	return workspacesunchecked.New(env.Bus, func() time.Time { return at })
}

// deletedAgo is the moment ago after RazedSecond's deletion: the Workspace the fixtures hold deleted
// 40 days before the load, which a test meets inside its window or past it by standing its clock there.
func deletedAgo(t *testing.T, env *testhelper.TestEnv, ago time.Duration) time.Time {
	t.Helper()
	return env.AfterDeletion(t, fixtures.RazedSecondID, ago)
}

// tombstone runs TombstoneIn on the Workspace at the moment in a transaction of its own.
func tombstone(t *testing.T, env *testhelper.TestEnv, workspaceID int64, at time.Time) (bool, error) {
	t.Helper()
	var erased bool
	var err error
	txErr := env.Bus.WithinTx(t.Context(), func(tx *ent.Client) error {
		// test writes: TombstoneIn is the operation under test: every caller asserts whether it erased and the state it leaves
		erased, err = unchecked(env, at).TombstoneIn(t.Context(), tx, workspaceID)
		return nil
	})
	require.NoError(t, txErr)
	return erased, err
}

// A Workspace deleted a day ago is still inside its 30-day window: its tombstone is refused and
// it keeps its name, so its Owner can still restore it.
func TestTombstoneInRefusesAWorkspaceInsideItsWindow(t *testing.T) {
	env := testhelper.Setup(t)
	at := deletedAgo(t, env, 24*time.Hour)
	name := env.DB.Workspace.GetX(t.Context(), fixtures.RazedSecondID).Name

	erased, err := tombstone(t, env, fixtures.RazedSecondID, at)

	require.ErrorIs(t, err, lifecycle.ErrInvalidTransition)
	require.ErrorContains(t, err, "inside its deletion window")
	assert.False(t, erased)
	got := env.DB.Workspace.GetX(t.Context(), fixtures.RazedSecondID)
	assert.Nil(t, got.ErasedAt)
	assert.Equal(t, name, got.Name)
}

// A Workspace restored before its erase reached the tombstone is no longer pending deletion, as
// the live Fading is not: the erase is finished with nothing written, not refused, and the
// Workspace keeps its name.
func TestTombstoneInFinishesAWorkspaceRestoredFirstAsANoOp(t *testing.T) {
	env := testhelper.Setup(t)
	before := env.DB.Workspace.GetX(t.Context(), fixtures.FadingID)

	erased, err := tombstone(t, env, fixtures.FadingID, env.FixturesNow())

	require.NoError(t, err)
	assert.False(t, erased)
	got := env.DB.Workspace.GetX(t.Context(), fixtures.FadingID)
	assert.Nil(t, got.ErasedAt)
	assert.Equal(t, before.Name, got.Name)
	assert.Equal(t, before.CollectKey, got.CollectKey)
}

// A Workspace deleted 31 days ago is past its 30-day window: the tombstone is written, with
// nothing that names the Workspace left on its row.
func TestTombstoneInErasesAWorkspacePastItsWindow(t *testing.T) {
	env := testhelper.Setup(t)
	at := deletedAgo(t, env, testhelper.DeletionWindow+24*time.Hour)

	erased, err := tombstone(t, env, fixtures.RazedSecondID, at)

	require.NoError(t, err)
	assert.True(t, erased)
	got := env.DB.Workspace.GetX(t.Context(), fixtures.RazedSecondID)
	assert.Equal(t, at.UTC(), got.ErasedAt.UTC())
	assert.Empty(t, got.Name)
}

// A second erase of a Workspace erased already (InErased) finds nothing pending: it is a no-op, and
// the tombstone keeps the moment it was first written.
func TestTombstoneInFinishesAWorkspaceErasedAlreadyAsANoOp(t *testing.T) {
	env := testhelper.Setup(t)
	first := env.DB.Workspace.GetX(t.Context(), fixtures.InErasedID)

	erased, err := tombstone(t, env, fixtures.InErasedID, env.FixturesNow())

	require.NoError(t, err)
	assert.False(t, erased)
	got := env.DB.Workspace.GetX(t.Context(), fixtures.InErasedID)
	assert.Equal(t, first.ErasedAt, got.ErasedAt)
	assert.Equal(t, first.CollectKey, got.CollectKey, "no fresh collect key is drawn")
}

// restoreIn runs RestoreIn on the Workspace at the moment in a transaction of its own.
func restoreIn(t *testing.T, env *testhelper.TestEnv, workspaceID int64, at time.Time) error {
	t.Helper()
	var err error
	txErr := env.Bus.WithinTx(t.Context(), func(tx *ent.Client) error {
		// test writes: RestoreIn is the operation under test: every caller asserts its refusal
		_, err = unchecked(env, at).RestoreIn(t.Context(), tx, workspaceID, events.CLIStaff())
		return nil
	})
	require.NoError(t, txErr)
	return err
}

// A Workspace past its window can no longer be restored, and the cycle names it (ADR 0208). It
// stays deleted.
func TestRestoreInNamesAWorkspacePastItsWindow(t *testing.T) {
	env := testhelper.Setup(t)
	at := deletedAgo(t, env, testhelper.DeletionWindow+24*time.Hour)
	before := env.DB.Workspace.GetX(t.Context(), fixtures.RazedSecondID)

	err := restoreIn(t, env, fixtures.RazedSecondID, at)

	require.ErrorIs(t, err, workspaces.ErrNotRestorable)
	require.ErrorIs(t, err, lifecycle.ErrInvalidTransition)
	assert.Equal(t, before.DiscardedAt, env.DB.Workspace.GetX(t.Context(), fixtures.RazedSecondID).DiscardedAt)
}

// An erased Workspace can no longer be restored either: the erased state names the refusal of the
// restore it has no move for, and the tombstone stays.
func TestRestoreInNamesAnErasedWorkspace(t *testing.T) {
	env := testhelper.Setup(t)

	err := restoreIn(t, env, fixtures.InErasedID, env.FixturesNow())

	require.ErrorIs(t, err, workspaces.ErrNotRestorable)
	require.ErrorIs(t, err, lifecycle.ErrInvalidTransition)
	assert.NotNil(t, env.DB.Workspace.GetX(t.Context(), fixtures.InErasedID).ErasedAt)
}
