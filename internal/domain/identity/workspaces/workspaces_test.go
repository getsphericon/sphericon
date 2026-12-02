package workspaces_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestByIDIn(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*workspaces.Module](env)

	w, err := m.ByIDIn(t.Context(), env.DB, fixtures.AcmeID)
	require.NoError(t, err)
	assert.EqualValues(t, fixtures.AcmeID, w.ID)
	_, err = m.ByIDIn(t.Context(), env.DB, 999999)
	require.True(t, ent.IsNotFound(err))
}

func TestTheOldestLiveWorkspaceIsNeverADeletedOne(t *testing.T) {
	env := testhelper.Setup(t)
	a := testhelper.Module[*workspaces.Module](env)
	oldest, err := a.OldestLiveID(t.Context())
	require.NoError(t, err)
	require.EqualValues(t, fixtures.AcmeID, oldest)

	env.DeleteWorkspace(t, fixtures.AcmeID, time.Now())

	next, err := a.OldestLiveID(t.Context())
	require.NoError(t, err)
	assert.EqualValues(t, fixtures.GlobexID, next)
}

// Even a write outside the settings cannot store a country with a whitespace-only first line.
func TestTheDatabaseRefusesABlankPostalAddressLine(t *testing.T) {
	env := testhelper.Setup(t)
	// test writes: the CHECK on the stored address is the operation under test.
	err := env.DB.Workspace.UpdateOneID(fixtures.AcmeID).SetPostalLine1(" \t\n").Exec(t.Context())
	require.Error(t, err)
	assert.True(t, ent.IsConstraintError(err), "a constraint refuses it: %v", err)
}
