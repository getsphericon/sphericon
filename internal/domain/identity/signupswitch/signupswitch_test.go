package signupswitch_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/internal/domain/identity/signupswitch"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestTheSwitchFollowsTheModeUntilAStaffMemberSetsIt(t *testing.T) {
	for mode, want := range map[config.Mode]bool{config.ModeSaaS: true, config.ModeSelfHosted: false} {
		t.Run(string(mode), func(t *testing.T) {
			env := testhelper.Setup(t, testhelper.WithMode(mode))
			sw := testhelper.Module[*signupswitch.Module](env)

			open, err := sw.Open(t.Context())

			require.NoError(t, err)
			assert.Equal(t, want, open)
			state, err := sw.State(t.Context())
			require.NoError(t, err)
			assert.Equal(t, signupswitch.State{Open: want, ModeDefault: want, Set: false}, state)
		})
	}
}

func TestAStaffMembersChoiceOverridesTheModeBothWays(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithMode(config.ModeSelfHosted))
	sw := testhelper.Module[*signupswitch.Module](env)

	opened, err := sw.SetIn(t.Context(), env.DB, true)
	require.NoError(t, err)
	assert.True(t, opened.Changed)
	assert.Equal(t, signupswitch.State{Open: true, ModeDefault: false, Set: true}, opened.State)
	open, err := sw.Open(t.Context())
	require.NoError(t, err)
	assert.True(t, open)

	closed, err := sw.SetIn(t.Context(), env.DB, false)
	require.NoError(t, err)
	assert.True(t, closed.Changed)
	open, err = sw.Open(t.Context())
	require.NoError(t, err)
	assert.False(t, open)
}

func TestSettingTheValueTheSwitchHoldsChangesNothing(t *testing.T) {
	env := testhelper.Setup(t)
	sw := testhelper.Module[*signupswitch.Module](env)
	_, err := sw.SetIn(t.Context(), env.DB, false)
	require.NoError(t, err)

	again, err := sw.SetIn(t.Context(), env.DB, false)

	require.NoError(t, err)
	assert.False(t, again.Changed)
	assert.Nil(t, again.Diff)
}
