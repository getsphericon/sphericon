package eligibility_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The Control group setting (ADR 0163): Initech has no period, so its group is off at the default
// share, and Controlled has one open.

func settingScope(env *testhelper.TestEnv, workspaceID int64) *scoped.Scoped {
	return env.Bus.Act(scoped.New(env.DB, workspaceID), events.Actor{Kind: events.ActorSystem})
}

// change reads the group of the Workspace and returns what SetControlGroup answers to in made on
// the revision it read.
func change(t *testing.T, env *testhelper.TestEnv, workspaceID int64, in eligibility.SetControlGroupInput) (eligibility.ControlGroup, error) {
	t.Helper()
	m := testhelper.Module[*eligibility.ControlGroups](env)
	read, err := m.ControlGroup(t.Context(), settingScope(env, workspaceID))
	require.NoError(t, err)
	in.Revision = new(read.Revision)
	// test writes: SetControlGroup is the operation under test: every caller asserts what it answers or refuses
	return m.SetControlGroup(t.Context(), settingScope(env, workspaceID), in)
}

func TestAShareOutsideTheBoundsIsRefusedAndChangesNothing(t *testing.T) {
	env := testhelper.Setup(t)
	before, err := testhelper.Module[*eligibility.ControlGroups](env).ControlGroup(t.Context(), settingScope(env, fixtures.InitechID))
	require.NoError(t, err)

	for _, share := range []int{0, 21} {
		_, err := change(t, env, fixtures.InitechID, eligibility.SetControlGroupInput{Enabled: new(true), Share: new(share)})

		require.ErrorIs(t, err, validation.ErrOutOfRange)
		assert.True(t, validation.IsRefusal(err), "share %d: %v", share, err)
	}
	after, err := testhelper.Module[*eligibility.ControlGroups](env).ControlGroup(t.Context(), settingScope(env, fixtures.InitechID))
	require.NoError(t, err)
	assert.Equal(t, before, after)
}

func TestTurningTheGroupOnOpensAPeriodAtTheShareAndMovesTheRevision(t *testing.T) {
	env := testhelper.Setup(t)
	before, err := testhelper.Module[*eligibility.ControlGroups](env).ControlGroup(t.Context(), settingScope(env, fixtures.InitechID))
	require.NoError(t, err)
	require.False(t, before.Enabled)
	assert.Equal(t, eligibility.DefaultControlGroupShare, before.Share)

	got, err := change(t, env, fixtures.InitechID, eligibility.SetControlGroupInput{Enabled: new(true), Share: new(10)})

	require.NoError(t, err)
	assert.True(t, got.Enabled)
	assert.Equal(t, 10, got.Share)
	assert.NotNil(t, got.StartedAt)
	assert.Greater(t, got.Revision, before.Revision)
}

func TestANewShareOrAResetStartsANewPeriodAndTurningOffEndsIt(t *testing.T) {
	env := testhelper.Setup(t)
	open, err := testhelper.Module[*eligibility.ControlGroups](env).ControlGroup(t.Context(), settingScope(env, fixtures.ControlledID))
	require.NoError(t, err)
	require.True(t, open.Enabled)

	reshared, err := change(t, env, fixtures.ControlledID, eligibility.SetControlGroupInput{Share: new(open.Share + 1)})
	require.NoError(t, err)
	assert.True(t, reshared.Enabled)
	assert.Equal(t, open.Share+1, reshared.Share)
	assert.Greater(t, reshared.Revision, open.Revision)

	reset, err := change(t, env, fixtures.ControlledID, eligibility.SetControlGroupInput{Reset: true})
	require.NoError(t, err)
	assert.Equal(t, reshared.Share, reset.Share)
	assert.Greater(t, reset.Revision, reshared.Revision)

	off, err := change(t, env, fixtures.ControlledID, eligibility.SetControlGroupInput{Enabled: new(false)})
	require.NoError(t, err)
	assert.False(t, off.Enabled)
	assert.Nil(t, off.StartedAt)
	assert.Equal(t, reset.Share, off.Share, "an ended period keeps its share")
	assert.Greater(t, off.Revision, reset.Revision)
}

func TestAResetOrANewShareOfAGroupThatIsOffIsRefused(t *testing.T) {
	env := testhelper.Setup(t)

	_, err := change(t, env, fixtures.InitechID, eligibility.SetControlGroupInput{Reset: true})
	require.ErrorIs(t, err, eligibility.ErrControlGroupOff)

	_, err = change(t, env, fixtures.InitechID, eligibility.SetControlGroupInput{Share: new(eligibility.DefaultControlGroupShare + 1)})
	require.ErrorIs(t, err, eligibility.ErrControlGroupOff)
}

func TestAChangeThatTurnsTheGroupOffAndResetsItContradictsItself(t *testing.T) {
	env := testhelper.Setup(t)

	_, err := change(t, env, fixtures.ControlledID, eligibility.SetControlGroupInput{Enabled: new(false), Reset: true})

	require.ErrorIs(t, err, eligibility.ErrControlGroupTurnedOff)
}

func TestAChangeThatChangesNothingWritesNothingButIsStillRefusedOnAStaleRevision(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*eligibility.ControlGroups](env)
	open, err := m.ControlGroup(t.Context(), settingScope(env, fixtures.ControlledID))
	require.NoError(t, err)

	same, err := change(t, env, fixtures.ControlledID, eligibility.SetControlGroupInput{Enabled: new(true), Share: new(open.Share)})
	require.NoError(t, err)
	assert.Equal(t, open, same, "the revision stays where it was")

	_, err = m.SetControlGroup(t.Context(), settingScope(env, fixtures.ControlledID), eligibility.SetControlGroupInput{Revision: new(open.Revision - 1), Enabled: new(true)})
	require.ErrorIs(t, err, workspaces.ErrRevisionChanged)

	_, err = m.SetControlGroup(t.Context(), settingScope(env, fixtures.ControlledID), eligibility.SetControlGroupInput{Revision: new(open.Revision - 1), Share: new(open.Share + 1)})
	require.ErrorIs(t, err, workspaces.ErrRevisionChanged)
}
