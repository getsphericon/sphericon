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

// The console reads the Provider limit's warning in the review and its item in Needs attention, each
// naming the Connection. Fixtures: Daycap's later Broadcast does not fit beside the earlier one.
func TestSiteProviderLimitWarningNamesTheConnection(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.DaycapOwnerEmail)
	ws := testhelper.EID[siteapi.EntityID](fixtures.DaycapID)

	review, err := c.SiteBroadcastsReview(t.Context(), siteapi.SiteBroadcastsReviewParams{
		WorkspaceID: ws, BroadcastID: testhelper.EID[siteapi.EntityID](fixtures.BroadcastDaycapLaterID),
	})
	require.NoError(t, err)
	items := attentionOf(t, c, ws)

	w, ok := lo.Find(review.Warnings, func(w siteapi.ReviewWarning) bool { return w.Code == siteapi.ReviewWarningCodeProviderLimit })
	require.True(t, ok)
	assert.Equal(t, fixtures.ConnectionDaycapSharedName, w.Figures.Connection.Value.Name)
	assert.EqualValues(t, 5, w.Figures.PerDay.Value)
	item, ok := testhelper.AttentionItemAbout(items, siteapi.AttentionKindScheduledBroadcastOverProviderLimit, fixtures.BroadcastDaycapLaterID)
	require.True(t, ok)
	assert.Equal(t, fixtures.ConnectionDaycapSharedName, item.ProviderLimit.Value.ConnectionName)
	assert.EqualValues(t, 5, item.ProviderLimit.Value.PerDay)
	assert.False(t, item.EstimatedCompletionAt.Null)
}

// The review takes the start planned as Schedule names it (ADR 0272). Fixtures: Daycap's shared draft
// fits now and not after the two Broadcasts scheduled before it; its Connection of the full draft is
// spent now and free three days on.
func TestSiteReviewWarnsForThePlannedStart(t *testing.T) {
	env := testhelper.SetupAtFixturesNow(t)
	c := env.SiteActor(t, fixtures.DaycapOwnerEmail)
	ws := testhelper.EID[siteapi.EntityID](fixtures.DaycapID)
	at := func(after time.Duration) siteapi.OptLocalDateTime {
		return siteapi.NewOptLocalDateTime(siteapi.LocalDateTime(env.FixturesNow().UTC().Add(after).Format("2006-01-02T15:04")))
	}
	warned := func(id int64, params siteapi.SiteBroadcastsReviewParams) bool {
		params.WorkspaceID, params.BroadcastID = ws, testhelper.EID[siteapi.EntityID](id)
		review, err := c.SiteBroadcastsReview(t.Context(), params)
		require.NoError(t, err)
		return lo.ContainsBy(review.Warnings, func(w siteapi.ReviewWarning) bool { return w.Code == siteapi.ReviewWarningCodeProviderLimit })
	}
	localTime := siteapi.NewOptSiteReviewStartKind(siteapi.SiteReviewStartKindLocalTime)

	assert.False(t, warned(fixtures.BroadcastDaycapSharedDraftID, siteapi.SiteBroadcastsReviewParams{}))
	assert.True(t, warned(fixtures.BroadcastDaycapSharedDraftID, siteapi.SiteBroadcastsReviewParams{At: at(5 * time.Hour)}))
	assert.True(t, warned(fixtures.BroadcastDaycapFullDraftID, siteapi.SiteBroadcastsReviewParams{}))
	assert.False(t, warned(fixtures.BroadcastDaycapFullDraftID, siteapi.SiteBroadcastsReviewParams{At: at(72 * time.Hour)}))
	assert.False(t, warned(fixtures.BroadcastDaycapFullDraftID, siteapi.SiteBroadcastsReviewParams{At: at(72 * time.Hour), Kind: localTime}))

	for _, params := range []siteapi.SiteBroadcastsReviewParams{
		{At: siteapi.NewOptLocalDateTime("tomorrow")},
		{At: siteapi.NewOptLocalDateTime("2027-02-30T10:00")},
		{At: siteapi.NewOptLocalDateTime("2027-02-30T10:00"), Kind: localTime},
	} {
		params.WorkspaceID, params.BroadcastID = ws, testhelper.EID[siteapi.EntityID](fixtures.BroadcastDaycapFullDraftID)
		_, err := c.SiteBroadcastsReview(t.Context(), params)
		testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	}
}
