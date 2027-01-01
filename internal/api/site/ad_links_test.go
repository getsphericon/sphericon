package site_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The Workspace is beside one with visits: they are not its own.
func TestSiteAnalyticsAdLinksOfAWorkspaceWithNoVisits(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.AdLinksOwnerEmail)
	params := siteapi.SiteAnalyticsAdLinksParams{WorkspaceID: eid(fixtures.AdLinksQuietID)}

	links, err := owner.SiteAnalyticsAdLinks(t.Context(), params)

	require.NoError(t, err)
	assert.True(t, links.LastTaggedAt.Null)
	assert.Equal(t, int32(0), links.UntaggedVisits)
	assert.Empty(t, links.Untagged)
	platforms := lo.Map(links.Links, func(l siteapi.SiteAdLink, _ int) string { return l.ID })
	assert.Equal(t, []string{"google_ads", "meta_ads", "microsoft_advertising", "tiktok_ads"}, platforms)
}

func TestSiteAnalyticsAdLinksShowsTheTaggedVisitsAndThePaidOnesWithoutACampaignID(t *testing.T) {
	env := testhelper.SetupAtFixturesNow(t)
	const day = 24 * time.Hour
	owner := env.SiteActor(t, fixtures.AdLinksOwnerEmail)
	params := siteapi.SiteAnalyticsAdLinksParams{WorkspaceID: eid(fixtures.AdLinksID)}

	links, err := owner.SiteAnalyticsAdLinks(t.Context(), params)

	require.NoError(t, err)
	assert.WithinDuration(t, env.FixturesNow().Add(-day), time.Time(links.LastTaggedAt.Value), time.Minute)
	assert.Equal(t, int32(7), links.UntaggedVisits, "a placeholder is no id, and a known source of an unknown medium is no ad")
	taggings := lo.Map(links.Untagged, func(g siteapi.SiteUntaggedPaidVisits, _ int) siteapi.SiteUntaggedPaidVisits {
		g.LastAt = siteapi.Timestamp{}
		return g
	})
	assert.Equal(t, []siteapi.SiteUntaggedPaidVisits{
		{ClickID: "gclid", Visits: 2},
		{Source: "google", Medium: "cpc", Visits: 1},
		{Source: "facebook", Medium: "paid_social", Campaign: "Spring", Visits: 1},
		{Source: "fb", Medium: "paid_social", Visits: 1},
		{Source: "tiktok", Medium: "paid_social", Visits: 1},
		{Medium: "weird", Campaign: "Sale {50%}", ClickID: "msclkid", Visits: 1},
	}, taggings)
	assert.WithinDuration(t, env.FixturesNow().Add(-3*day), time.Time(links.Untagged[0].LastAt), time.Minute)
}

func TestSiteAnalyticsAdLinksListsTheLargestTaggingsAlone(t *testing.T) {
	env := testhelper.SetupAtFixturesNow(t)
	owner := env.SiteActor(t, fixtures.AdLinksOwnerEmail)
	params := siteapi.SiteAnalyticsAdLinksParams{WorkspaceID: eid(fixtures.AdLinksManyID)}

	links, err := owner.SiteAnalyticsAdLinks(t.Context(), params)

	require.NoError(t, err)
	campaigns := lo.Map(links.Untagged, func(g siteapi.SiteUntaggedPaidVisits, _ int) string { return g.Campaign })
	largest := lo.Times(20, func(i int) string { return fmt.Sprintf("campaign-%d", 4393100+i) })
	assert.ElementsMatch(t, largest, campaigns, "the unpaid visits, more than any of them, take no place")
	assert.Equal(t, int32(21), links.UntaggedVisits, "every paid visit is counted")
}
