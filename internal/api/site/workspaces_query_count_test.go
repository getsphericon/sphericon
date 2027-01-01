package site_test

import (
	"slices"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The Workspace list is the frontend's most frequent read: it runs the same number of queries for a User of one
// Workspace and of several, each with a Hold, a Send cap and a serving Tracking domain. Pru belongs to Cyberdyne
// alone and Dora to Pied Piper and Aviato; each has a fixture Hold, active inside the window of the fixtures'
// Staff holds the Instance clock stands in.
//
// request sequence: the rule compares the queries of two reads.
func TestSiteWorkspacesListRunsTheSameQueriesForOneWorkspaceAndSeveral(t *testing.T) {
	env, _ := testhelper.SetupInStaffHoldWindow(t)
	pru := env.SiteActor(t, fixtures.ProviderOnlyOwnerPruEmail)
	dora := env.SiteActor(t, fixtures.SoleOwnerDoraEmail)
	queries := testhelper.CountQueries(env)

	one, err := pru.SiteWorkspacesList(t.Context())
	require.NoError(t, err)
	forOne := queries.Swap(0)
	several, err := dora.SiteWorkspacesList(t.Context())
	require.NoError(t, err)
	forSeveral := queries.Load()

	ofPru, ofDora := listedWorkspaceIDs(one), listedWorkspaceIDs(several)
	assert.Equal(t, []siteapi.EntityID{eid(fixtures.CyberdyneID)}, ofPru)
	assert.Equal(t, []siteapi.EntityID{eid(fixtures.PiedPiperID), eid(fixtures.AviatoID)}, ofDora)
	listed := slices.Concat(one, several)
	held := lo.Map(listed, func(w siteapi.SiteWorkspaceResource, _ int) []string { return holdKeys(w.Holds) })
	assert.Equal(t, [][]string{{fixtures.HoldCyberdyneLapsedKey}, {fixtures.HoldPiedPiperLapsedKey}, {fixtures.HoldAviatoLapsedKey}}, held)
	bare := lo.Filter(listed, func(w siteapi.SiteWorkspaceResource, _ int) bool { return w.SendCap.Null || w.ShortLinkLength == 0 })
	assert.Empty(t, bare)
	assert.Positive(t, forOne)
	assert.Equal(t, forOne, forSeveral)
}
