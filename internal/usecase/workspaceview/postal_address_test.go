package workspaceview_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/kernel/postaladdress"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/workspaceview"
)

// updateAs saves the Workspace's name and postal address as the member userID does in the settings,
// on the revision the Workspace reads now.
func updateAs(t *testing.T, env *testhelper.TestEnv, userID, workspaceID int64, name string, address patch.Field[postaladdress.Address]) (*ent.Workspace, error) {
	t.Helper()
	member, err := testhelper.Module[*memberships.Module](env).Scope(t.Context(), env.User(t, userID), workspaceID)
	require.NoError(t, err)
	s, m := member.Scope, member.Membership
	ws := env.DB.Workspace.GetX(t.Context(), m.WorkspaceID)
	// test writes: Update is the operation under test: every caller asserts the postal address it stores or refuses
	v, err := testhelper.Module[*workspaceview.UseCase](env).Update(t.Context(), s, memberships.Caller{Membership: m},
		workspaceview.UpdateInput{Revision: new(ws.Revision), Name: name, PostalAddress: address})
	return v.Summary.Workspace, err
}

// Address fields are trimmed, and an explicit null clears the address. Globex
// has no marketing email armed, so it may be cleared.
func TestUpdateTrimsThePostalAddress(t *testing.T) {
	env := testhelper.Setup(t)

	set, setErr := updateAs(t, env, fixtures.OwnerJaneID, fixtures.GlobexID, fixtures.GlobexName, patch.Set(postaladdress.Address{Country: "IS", Line1: "  1 Main St  "}))
	cleared, clearErr := updateAs(t, env, fixtures.OwnerJaneID, fixtures.GlobexID, fixtures.GlobexName, patch.Clear[postaladdress.Address]())

	require.NoError(t, setErr)
	require.NoError(t, clearErr)
	assert.Equal(t, "1 Main St", *set.PostalLine1)
	assert.Empty(t, cleared.PostalCountry)
}

// Only taking away an address the Workspace has is checked: a Workspace with none, whose settings
// edit omits the address, is renamed though its email is armed.
func TestARenameWithoutAPostalAddressIsNotRefusedWhileEmailIsArmed(t *testing.T) {
	env := testhelper.Setup(t)
	const name = "Postless Renamed"

	_, err := updateAs(t, env, fixtures.PostlessOwnerID, fixtures.PostlessID, name, patch.Keep[postaladdress.Address]())

	require.NoError(t, err)
	stored := env.DB.Workspace.GetX(t.Context(), fixtures.PostlessID)
	assert.Equal(t, name, stored.Name)
}
