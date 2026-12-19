package site_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestSiteDataSourcesReportsQuietInputsAlongsideRecentDelivery(t *testing.T) {
	clock := testhelper.NewClock(time.Now().Truncate(time.Second))
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	ctx := t.Context()
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteEventSourcesAddInputParams{WorkspaceId: acme(), Platform: "segment"}
	// test writes: create the healthy, paused and archived feeds and observe their effect on the summary.
	const body = `{"type":"track","anonymousId":"a","event":"Viewed pricing","messageId":"summary"}`
	quiet, err := owner.SiteEventSourcesAddInput(ctx, &siteapi.SiteCreateEventSourceInput{Name: "Quiet"}, params)
	require.NoError(t, err)
	postEventSourceInput(t, env, quiet.Key, body, http.StatusOK)
	clock.Advance(2 * 24 * time.Hour)

	healthy, err := owner.SiteEventSourcesAddInput(ctx, &siteapi.SiteCreateEventSourceInput{Name: "Website"}, params)
	require.NoError(t, err)
	paused, err := owner.SiteEventSourcesAddInput(ctx, &siteapi.SiteCreateEventSourceInput{Name: "Paused"}, params)
	require.NoError(t, err)
	require.NoError(t, owner.SiteEventSourcesDisable(ctx, siteapi.SiteEventSourcesDisableParams{
		WorkspaceId: acme(), Platform: "segment", InputId: paused.Resource.InputId,
	}))

	latest := clock.Now()
	postEventSourceInput(t, env, healthy.Key, body, http.StatusOK)
	clock.Advance(time.Minute)
	archived, err := owner.SiteEventSourcesAddInput(ctx, &siteapi.SiteCreateEventSourceInput{Name: "Archived"}, params)
	require.NoError(t, err)
	postEventSourceInput(t, env, archived.Key, body, http.StatusOK)
	require.NoError(t, owner.SiteEventSourcesArchive(ctx, siteapi.SiteEventSourcesArchiveParams{
		WorkspaceId: acme(), Platform: "segment", InputId: archived.Resource.InputId,
	}))

	read := func() siteapi.SiteDataSourceSummary {
		t.Helper()
		rows, err := owner.SiteDataSourcesList(ctx, siteapi.SiteDataSourcesListParams{WorkspaceId: acme()})
		require.NoError(t, err)
		result := lo.Filter(rows, func(s siteapi.SiteDataSourceSummary, _ int) bool { return s.ProviderId == "segment" })
		require.Equal(t, []string{"segment"}, lo.Map(result, dataSourceProviderID))
		return result[0]
	}
	summary := read()
	assert.EqualValues(t, 3, summary.ConnectionCount)
	assert.EqualValues(t, 2, summary.EnabledCount)
	assert.EqualValues(t, 1, summary.AttentionCount)
	assert.False(t, summary.Disabled)
	assert.WithinDuration(t, latest, time.Time(summary.LastActivityAt.Value), 0)

	for _, inputID := range []siteapi.EntityId{healthy.Resource.InputId, quiet.Resource.InputId} {
		require.NoError(t, owner.SiteEventSourcesDisable(ctx, siteapi.SiteEventSourcesDisableParams{
			WorkspaceId: acme(), Platform: "segment", InputId: inputID,
		}))
	}
	summary = read()
	assert.True(t, summary.Disabled)
	assert.Zero(t, summary.AttentionCount)
	assert.EqualValues(t, 3, summary.ConnectionCount)
	assert.WithinDuration(t, latest, time.Time(summary.LastActivityAt.Value), 0)
}

func dataSourceProviderID(summary siteapi.SiteDataSourceSummary, _ int) string {
	return summary.ProviderId
}
