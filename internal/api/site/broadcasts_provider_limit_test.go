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

// The review warns of the Provider limit and names the Connection. Fixtures: Daycap's later Broadcast
// does not fit beside the earlier one.
func TestSiteBroadcastsReviewNamesTheConnectionOfTheProviderLimit(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.DaycapOwnerEmail)
	params := siteapi.SiteBroadcastsReviewParams{WorkspaceID: eid(fixtures.DaycapID), BroadcastID: eid(fixtures.BroadcastDaycapLaterID)}

	review, err := owner.SiteBroadcastsReview(t.Context(), params)

	require.NoError(t, err)
	warning, ok := lo.Find(review.Warnings, func(w siteapi.ReviewWarning) bool { return w.Code == siteapi.ReviewWarningCodeProviderLimit })
	require.True(t, ok)
	assert.Equal(t, fixtures.ConnectionDaycapSharedName, warning.Figures.Connection.Value.Name)
	assert.Equal(t, int32(5), warning.Figures.PerDay.Value)
}

// Needs attention carries the same Broadcast, with the Connection and about when it ends.
func TestSiteAttentionNamesTheConnectionOfTheProviderLimit(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.DaycapOwnerEmail)
	params := siteapi.SiteAttentionGetParams{WorkspaceID: eid(fixtures.DaycapID)}

	attention, err := owner.SiteAttentionGet(t.Context(), params)

	require.NoError(t, err)
	item, ok := testhelper.AttentionItemAbout(attention.Items, siteapi.AttentionKindScheduledBroadcastOverProviderLimit, fixtures.BroadcastDaycapLaterID)
	require.True(t, ok)
	assert.Equal(t, fixtures.ConnectionDaycapSharedName, item.ProviderLimit.Value.ConnectionName)
	assert.Equal(t, int32(5), item.ProviderLimit.Value.PerDay)
	assert.False(t, item.EstimatedCompletionAt.Null)
}

// The review takes the start planned as Schedule names it (ADR 0272). Fixtures: Daycap's shared draft
// fits now and not after the two Broadcasts scheduled before it. The Connection of Daycap's full draft
// is spent now and free three days on.
func TestSiteBroadcastsReviewWarnsForThePlannedStart(t *testing.T) {
	for name, tc := range map[string]struct {
		id     int64
		after  time.Duration
		kind   siteapi.SiteReviewStartKind
		warned bool
	}{
		"fits now":                         {fixtures.BroadcastDaycapSharedDraftID, 0, siteapi.SiteReviewStartKindMoment, false},
		"behind the scheduled ones":        {fixtures.BroadcastDaycapSharedDraftID, 5 * time.Hour, siteapi.SiteReviewStartKindMoment, true},
		"spent now":                        {fixtures.BroadcastDaycapFullDraftID, 0, siteapi.SiteReviewStartKindMoment, true},
		"free by the local time in 3 days": {fixtures.BroadcastDaycapFullDraftID, 72 * time.Hour, siteapi.SiteReviewStartKindLocalTime, false},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.SetupAtFixturesNow(t)
			owner := env.SiteActor(t, fixtures.DaycapOwnerEmail)
			params := siteapi.SiteBroadcastsReviewParams{
				WorkspaceID: eid(fixtures.DaycapID), BroadcastID: eid(tc.id),
				At:   siteapi.NewOptLocalDateTime(testhelper.SiteLocal(env.FixturesNow().Add(tc.after))),
				Kind: siteapi.NewOptSiteReviewStartKind(tc.kind),
			}

			review, err := owner.SiteBroadcastsReview(t.Context(), params)

			require.NoError(t, err)
			warned := lo.ContainsBy(review.Warnings, func(w siteapi.ReviewWarning) bool { return w.Code == siteapi.ReviewWarningCodeProviderLimit })
			assert.Equal(t, tc.warned, warned)
		})
	}
}

// With no planned start the review judges a draft now.
func TestSiteBroadcastsReviewWithoutAPlannedStartJudgesADraftNow(t *testing.T) {
	env := testhelper.SetupAtFixturesNow(t)
	owner := env.SiteActor(t, fixtures.DaycapOwnerEmail)
	params := siteapi.SiteBroadcastsReviewParams{WorkspaceID: eid(fixtures.DaycapID), BroadcastID: eid(fixtures.BroadcastDaycapSharedDraftID)}

	review, err := owner.SiteBroadcastsReview(t.Context(), params)

	require.NoError(t, err)
	warned := lo.ContainsBy(review.Warnings, func(w siteapi.ReviewWarning) bool { return w.Code == siteapi.ReviewWarningCodeProviderLimit })
	assert.False(t, warned)
}

// A date its month does not have names no planned start, whichever way the start is read.
func TestSiteBroadcastsReviewRefusesADayPastItsMonthsEnd(t *testing.T) {
	for _, kind := range []siteapi.SiteReviewStartKind{siteapi.SiteReviewStartKindMoment, siteapi.SiteReviewStartKindLocalTime} {
		t.Run(string(kind), func(t *testing.T) {
			env := testhelper.Setup(t)
			owner := env.SiteActor(t, fixtures.DaycapOwnerEmail)
			params := siteapi.SiteBroadcastsReviewParams{
				WorkspaceID: eid(fixtures.DaycapID), BroadcastID: eid(fixtures.BroadcastDaycapFullDraftID),
				At:   siteapi.NewOptLocalDateTime("2027-02-30T10:00"),
				Kind: siteapi.NewOptSiteReviewStartKind(kind),
			}

			_, err := owner.SiteBroadcastsReview(t.Context(), params)

			testhelper.SiteRefusal(t, err, http.StatusBadRequest)
		})
	}
}
