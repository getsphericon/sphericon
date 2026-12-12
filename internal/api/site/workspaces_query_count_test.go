package site_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The Workspace list is the console's most frequent read: it runs the same number of queries for a
// User of one Workspace and of several, each with a Hold, a Send cap and a serving Tracking domain,
// and every row still carries them.
func TestSiteWorkspacesListRunsTheSameQueriesForOneWorkspaceAndSeveral(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	// Pru belongs to Cyberdyne alone; Dora to PiedPiper and Aviato, as the fixtures have them. Each
	// has a fixture Hold, lapsed until the test lifts it, a Send cap and a serving Tracking domain.
	holdOf := map[int64]int64{
		fixtures.CyberdyneID: fixtures.HoldCyberdyneLapsedID,
		fixtures.PiedPiperID: fixtures.HoldPiedPiperLapsedID,
		fixtures.AviatoID:    fixtures.HoldAviatoLapsedID,
	}
	for ws, hold := range holdOf {
		env.ExtendHold(ctx, ws, hold, time.Now().Add(time.Hour))
	}
	one := env.SiteActor(t, fixtures.ProviderOnlyOwnerPruEmail)
	several := env.SiteActor(t, fixtures.SoleOwnerDoraEmail)
	n := testhelper.CountQueries(env)

	oneList, err := one.SiteWorkspacesList(ctx)
	require.NoError(t, err)
	oneQueries := n.Swap(0)
	severalList, err := several.SiteWorkspacesList(ctx)
	require.NoError(t, err)
	severalQueries := n.Load()

	assert.Equal(t, []siteapi.EntityId{testhelper.EID[siteapi.EntityId](fixtures.CyberdyneID)}, listedWorkspaceIDs(oneList))
	assert.Equal(t, lo.Map([]int64{fixtures.PiedPiperID, fixtures.AviatoID}, func(id int64, _ int) siteapi.EntityId { return testhelper.EID[siteapi.EntityId](id) }),
		listedWorkspaceIDs(severalList))
	for _, w := range append(oneList, severalList...) {
		assert.NotEmpty(t, holdKeys(w.Holds), "a Hold")
		assert.False(t, w.SendCap.IsNull(), "a Send cap")
		assert.Positive(t, w.ShortLinkLength)
	}
	assert.Positive(t, oneQueries)
	assert.Equal(t, oneQueries, severalQueries)
}
