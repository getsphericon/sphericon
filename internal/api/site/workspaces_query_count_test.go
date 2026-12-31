package site_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The Workspace list is the frontend's most frequent read: it runs the same number of queries for a
// User of one Workspace and of several, each with a Hold, a Send cap and a serving Tracking domain,
// and every row still carries them.
func TestSiteWorkspacesListRunsTheSameQueriesForOneWorkspaceAndSeveral(t *testing.T) {
	// Pru belongs to Cyberdyne alone; Dora to PiedPiper and Aviato, as the fixtures have them. Each
	// has a fixture Hold, active inside the window of the fixtures' Staff holds the Instance clock
	// stands in, a Send cap and a serving Tracking domain.
	env, _ := testhelper.SetupInStaffHoldWindow(t)
	ctx := t.Context()
	one := env.SiteActor(t, fixtures.ProviderOnlyOwnerPruEmail)
	several := env.SiteActor(t, fixtures.SoleOwnerDoraEmail)
	n := testhelper.CountQueries(env)

	oneList, err := one.SiteWorkspacesList(ctx)
	require.NoError(t, err)
	oneQueries := n.Swap(0)
	severalList, err := several.SiteWorkspacesList(ctx)
	require.NoError(t, err)
	severalQueries := n.Load()

	assert.Equal(t, []siteapi.EntityID{testhelper.EID[siteapi.EntityID](fixtures.CyberdyneID)}, listedWorkspaceIDs(oneList))
	assert.Equal(t, lo.Map([]int64{fixtures.PiedPiperID, fixtures.AviatoID}, func(id int64, _ int) siteapi.EntityID { return testhelper.EID[siteapi.EntityID](id) }),
		listedWorkspaceIDs(severalList))
	for _, w := range append(oneList, severalList...) {
		assert.NotEmpty(t, holdKeys(w.Holds), "a Hold")
		assert.False(t, w.SendCap.IsNull(), "a Send cap")
		assert.Positive(t, w.ShortLinkLength)
	}
	assert.Positive(t, oneQueries)
	assert.Equal(t, oneQueries, severalQueries)
}
