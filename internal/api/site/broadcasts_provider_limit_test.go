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
