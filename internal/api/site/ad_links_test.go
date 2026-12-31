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

func TestAdLinksShowTheTaggedVisitsAndThePaidOnesWithoutACampaignID(t *testing.T) {
	env := testhelper.Setup(t)
	const day = 24 * time.Hour
	owner := env.SiteActor(t, fixtures.AdLinksOwnerEmail)
	links := func(workspaceID int64) *siteapi.SiteAdLinks {
		got, err := owner.SiteAnalyticsAdLinks(t.Context(), siteapi.SiteAnalyticsAdLinksParams{WorkspaceID: testhelper.EID[siteapi.EntityID](workspaceID)})
		require.NoError(t, err)
		return got
	}

	// A Workspace beside one with visits: they are not its own.
	quiet := links(fixtures.AdLinksQuietID)
	assert.True(t, quiet.LastTaggedAt.Null)
	assert.Zero(t, quiet.UntaggedVisits)
	assert.Empty(t, quiet.Untagged)
	assert.Equal(t, []string{"google_ads", "meta_ads", "microsoft_advertising", "tiktok_ads"},
		lo.Map(quiet.Links, func(l siteapi.SiteAdLink, _ int) string { return l.ID }))

	got := links(fixtures.AdLinksID)

	assert.WithinDuration(t, env.FixturesNow().Add(-day), time.Time(got.LastTaggedAt.Value), time.Minute)
	assert.Equal(t, int32(7), got.UntaggedVisits, "a placeholder is no id, and a known source of an unknown medium is no ad")
	require.NotEmpty(t, got.Untagged)
	assert.WithinDuration(t, env.FixturesNow().Add(-3*day), time.Time(got.Untagged[0].LastAt), time.Minute)
	assert.Equal(t, []siteapi.SiteUntaggedPaidVisits{
		{ClickID: "gclid", Visits: 2},
		{Source: "google", Medium: "cpc", Visits: 1},
		{Source: "facebook", Medium: "paid_social", Campaign: "Spring", Visits: 1},
		{Source: "fb", Medium: "paid_social", Visits: 1},
		{Source: "tiktok", Medium: "paid_social", Visits: 1},
		{Medium: "weird", Campaign: "Sale {50%}", ClickID: "msclkid", Visits: 1},
	}, lo.Map(got.Untagged, func(g siteapi.SiteUntaggedPaidVisits, _ int) siteapi.SiteUntaggedPaidVisits {
		g.LastAt = siteapi.Timestamp{}
		return g
	}))

	many := links(fixtures.AdLinksManyID)

	largest := lo.Times(20, func(i int) string { return fmt.Sprintf("campaign-%d", 4393100+i) })
	assert.ElementsMatch(t, largest, lo.Map(many.Untagged, func(g siteapi.SiteUntaggedPaidVisits, _ int) string { return g.Campaign }),
		"the largest taggings alone are listed, and the unpaid visits, more than any of them, take no place")
	assert.Equal(t, int32(21), many.UntaggedVisits, "every paid visit is counted")
}
