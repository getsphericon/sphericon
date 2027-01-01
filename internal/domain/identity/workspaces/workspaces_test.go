package workspaces_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/workspaceview"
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

// Elder is older than Acme and deleted, so the oldest live Workspace is Acme; once Acme is deleted
// through the production deletion, the next oldest takes over.
func TestTheOldestLiveWorkspaceIsNeverADeletedOne(t *testing.T) {
	env := testhelper.Setup(t)
	a := testhelper.Module[*workspaces.Module](env)
	oldest, err := a.OldestLiveID(t.Context(), env.DB)
	require.NoError(t, err)
	require.EqualValues(t, fixtures.AcmeID, oldest, "Elder is older and deleted")

	// test writes: the deletion moving the oldest live Workspace on is what the test checks
	_, err = testhelper.Module[*workspaceview.UseCase](env).Delete(t.Context(), scoped.New(env.DB, fixtures.AcmeID), events.Actor{Kind: events.ActorUser})
	require.NoError(t, err)

	next, err := a.OldestLiveID(t.Context(), env.DB)
	require.NoError(t, err)
	assert.EqualValues(t, fixtures.GlobexID, next)
}

func TestResolveCollectKeyNamesTheLiveWorkspaceOfTheKey(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*workspaces.Module](env)

	got, err := m.ResolveCollectKey(t.Context(), fixtures.AcmeCollectKey, 0)
	require.NoError(t, err)
	assert.EqualValues(t, fixtures.AcmeID, got.WorkspaceID)
	assert.EqualValues(t, fixtures.AcmeID, got.Scoped.WorkspaceID())

	onHost, err := m.ResolveCollectKey(t.Context(), fixtures.AcmeCollectKey, fixtures.AcmeID)
	require.NoError(t, err)
	assert.EqualValues(t, fixtures.AcmeID, onHost.WorkspaceID)
}

func TestResolveCollectKeyRefusesAKeyThatIsNotAcceptedHere(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*workspaces.Module](env)

	for name, c := range map[string]struct {
		key  string
		host int64
	}{
		"empty":                       {"", 0},
		"unknown":                     {"omck_nope", 0},
		"a Workspace that is deleted": {fixtures.ElderCollectKey, 0},
		"another Workspace's host":    {fixtures.AcmeCollectKey, fixtures.GlobexID},
	} {
		_, err := m.ResolveCollectKey(t.Context(), c.key, c.host)
		assert.ErrorIs(t, err, workspaces.ErrInvalidCollectKey, name)
	}
}
