package site_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// workspaceAs is the Workspace id as its Owner, who signs in as email, reads it from the Workspace
// list.
func workspaceAs(t *testing.T, env *testhelper.TestEnv, email string, id int64) siteapi.SiteWorkspaceResource {
	t.Helper()
	list, err := env.SiteActor(t, email).SiteWorkspacesList(t.Context())
	require.NoError(t, err)
	ids := listedWorkspaceIDs(list)
	require.Contains(t, ids, testhelper.EID[siteapi.EntityId](id))
	got, found := lo.Find(list, func(w siteapi.SiteWorkspaceResource) bool {
		return w.ID == testhelper.EID[siteapi.EntityId](id)
	})
	require.True(t, found)
	return got
}

// The members see the Send cap the platform set on their Workspace (ADR 0067) with the
// Workspace's sends over the last 24 hours, through every Integration. Fixture: Allowance.
func TestSiteWorkspaceCarriesItsSendCapAndTheLast24HourSends(t *testing.T) {
	env := testhelper.Setup(t)

	got := workspaceAs(t, env, fixtures.AllowanceOwnerEmail, fixtures.AllowanceID)

	want := siteapi.NewNilSendCap(siteapi.SendCap{
		PerDay: 5000,
		// Three sends inside the window: two through the default Integration and one through the
		// SES one; the older one is outside it.
		SentLast24h: 3,
	})
	assert.Equal(t, want, got.SendCap)
}

// A Workspace without a Send cap reads null: nothing suggests a limit that does not exist.
func TestSiteWorkspaceWithoutASendCapReadsNull(t *testing.T) {
	env := testhelper.Setup(t)

	got := workspaceAs(t, env, fixtures.QuotaOwnerQuinnEmail, fixtures.QuotaID)

	assert.True(t, got.SendCap.IsNull(), "got %+v", got.SendCap)
}

// On an Instance without Send caps a stored value has no effect, so none is shown either. Fixture:
// Allowance, whose cap is stored.
func TestSiteWorkspaceOnAnInstanceWithoutSendCapsReadsNull(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithMode(config.ModeSelfHosted))

	got := workspaceAs(t, env, fixtures.AllowanceOwnerEmail, fixtures.AllowanceID)

	assert.True(t, got.SendCap.IsNull(), "got %+v", got.SendCap)
}
