package suspension_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/identity/suspension"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// setDefault sets the default Send cap to perDay (nil clears it) in a transaction of its own, as
// the Staff's change does, and returns what SetIn reported.
func setDefault(t *testing.T, client *ent.Client, d *suspension.DefaultSendCap, perDay *int) (map[string]any, bool) {
	t.Helper()
	tx, err := client.Tx(t.Context())
	require.NoError(t, err)
	// test writes: SetIn is the operation under test: every caller asserts the change and diff it reports
	change, err := d.SetIn(t.Context(), tx.Client(), perDay)
	require.NoError(t, err)
	require.NoError(t, tx.Commit())
	return change.Diff, change.Changed
}

// startingCap is the Send cap a Workspace created now starts with.
func startingCap(t *testing.T, client *ent.Client, d *suspension.DefaultSendCap) *int {
	t.Helper()
	sendCap, err := d.StartingIn(t.Context(), client)
	require.NoError(t, err)
	return sendCap
}

// On an Instance with Send caps a new Workspace starts with the default as it stands, and each
// change of the default reports the old and the new value.
func TestANewWorkspaceStartsWithTheDefaultSendCapAsItStands(t *testing.T) {
	env := testhelper.Setup(t)
	d := suspension.NewDefaultSendCap(env.DB, true)

	before := startingCap(t, env.DB, d)
	assert.Nil(t, before, "an Instance starts with no default")

	change, changed := setDefault(t, env.DB, d, new(500))
	set := startingCap(t, env.DB, d)
	assert.True(t, changed)
	assert.Equal(t, map[string]any{"to": 500}, change)
	assert.Equal(t, new(500), set)

	change, changed = setDefault(t, env.DB, d, new(2000))
	assert.True(t, changed)
	assert.Equal(t, map[string]any{"from": 500, "to": 2000}, change)

	change, changed = setDefault(t, env.DB, d, nil)
	cleared := startingCap(t, env.DB, d)
	assert.True(t, changed)
	assert.Equal(t, map[string]any{"from": 2000}, change)
	assert.Nil(t, cleared)
}

// Clearing a default that was never set changes nothing.
func TestClearingNoDefaultSendCapChangesNothing(t *testing.T) {
	env := testhelper.Setup(t)
	d := suspension.NewDefaultSendCap(env.DB, true)

	_, changed := setDefault(t, env.DB, d, nil)
	assert.False(t, changed, "clearing none")
}

// Setting the default it already has changes nothing.
func TestSettingTheSameDefaultSendCapChangesNothing(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithDefaultSendCap(500))
	d := suspension.NewDefaultSendCap(env.DB, true)

	_, changed := setDefault(t, env.DB, d, new(500))
	kept := startingCap(t, env.DB, d)
	assert.False(t, changed, "the same value")
	assert.Equal(t, new(500), kept)
}

// A default outside the contract's bounds is refused and leaves the stored one.
func TestADefaultSendCapOutsideItsBoundsIsRefused(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithDefaultSendCap(500))
	d := suspension.NewDefaultSendCap(env.DB, true)

	_, err := d.SetIn(t.Context(), env.DB, new(0))
	kept := startingCap(t, env.DB, d)

	require.ErrorIs(t, err, validation.ErrOutOfRange)
	assert.Equal(t, new(500), kept)
}

// On an Instance without Send caps there is no default: a new Workspace starts with none, whatever
// default is stored (say, from a restored dump), none is shown, and a change is refused.
func TestAnInstanceWithoutSendCapsHasNoDefaultSendCap(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithDefaultSendCap(500))
	d := suspension.NewDefaultSendCap(env.DB, false)

	sendCap := startingCap(t, env.DB, d)
	available := d.Available()
	_, currentErr := d.Current(t.Context())
	change, setErr := d.SetIn(t.Context(), env.DB, new(700))

	assert.Nil(t, sendCap)
	assert.False(t, available)
	require.ErrorIs(t, currentErr, suspension.ErrNoSendCaps)
	require.ErrorIs(t, setErr, suspension.ErrNoSendCaps)
	assert.False(t, change.Changed)
}
