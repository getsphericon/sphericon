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
	txErr := env.Bus.WithinTx(t.Context(), func(tx *ent.Client, _ events.Publisher) error {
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
	txErr := env.Bus.WithinTx(t.Context(), func(tx *ent.Client, _ events.Publisher) error {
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

// switchAcme switches Acme's confirmed opt-in to on in a transaction of its own, as the Owner, and runs
// meanwhile in it before the switch writes, as another writer's commit does.
func switchAcme(t *testing.T, env *testhelper.TestEnv, on bool, meanwhile func(*ent.Scoped)) workspacesunchecked.SwitchedConfirmedOptIn {
	t.Helper()
	var switched workspacesunchecked.SwitchedConfirmedOptIn
	err := env.Bus.WithinScopedTx(t.Context(), env.DB.Scoped(fixtures.AcmeID).As(ent.Actor{Kind: ent.ActorUser, ID: "owner"}, nil),
		func(ts *ent.Scoped, _ events.Publisher) error {
			meanwhile(ts)
			var err error
			// test writes: SwitchConfirmedOptInIn is the operation under test: every caller asserts what it switched and recorded
			switched, err = unchecked(env, env.FixturesNow()).SwitchConfirmedOptInIn(t.Context(), ts, workspacesunchecked.SwitchConfirmedOptInInput{On: on, Recorded: 3})
			return err
		})
	require.NoError(t, err)
	return switched
}

// A setting changed while the Confirmations were recorded, in the switch's transaction before it
// writes, does not undo the switch (it is decided on its revision before), and a second switch to
// the same state writes nothing and has no entry.
func TestSwitchingConfirmedOptInHoldsOverAnotherSettingAndOnlyOnce(t *testing.T) {
	env := testhelper.Setup(t)

	first := switchAcme(t, env, true, func(ts *ent.Scoped) {
		// test writes: a setting changed in the switch's transaction before its write, the change the switch must not undo
		_, err := events.Unaudited(ts).UpdateWorkspace().SetName("Acme renamed").Save(t.Context())
		require.NoError(t, err)
	})
	second := switchAcme(t, env, true, func(*ent.Scoped) {})

	assert.True(t, first.Workspace.RequireConfirmedOptIn)
	assert.Equal(t, "Acme renamed", first.Workspace.Name, "the other writer's setting stays")
	require.NotNil(t, first.Audit)
	assert.Equal(t, 3, first.Audit.Diff["confirmations_recorded"])
	assert.True(t, second.Workspace.RequireConfirmedOptIn)
	assert.Nil(t, second.Audit, "the second switch changes nothing")
}
