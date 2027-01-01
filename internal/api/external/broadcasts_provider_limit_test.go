package external_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/applink"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// /api says of the Provider limit what the frontend does: the warning in the review and the item of
// Needs attention, each with the Connection and about when the Broadcast ends.
func TestExternalProviderLimitWarningNamesTheConnection(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.DaycapID, apitokens.ScopeAttentionRead, apitokens.ScopeBroadcastsRead))

	review, err := c.EmailBroadcastsReview(t.Context(), externalapi.EmailBroadcastsReviewParams{BroadcastID: entityIDString(fixtures.BroadcastDaycapLaterID)})
	require.NoError(t, err)
	report, err := c.AttentionGet(t.Context())
	require.NoError(t, err)

	w, ok := lo.Find(review.Warnings, func(w externalapi.ReviewWarning) bool { return w.Code == externalapi.ReviewWarningCodeProviderLimit })
	require.True(t, ok)
	assert.Equal(t, fixtures.ConnectionDaycapSharedName, w.Figures.Connection.Value.Name)
	item, ok := lo.Find(report.Items, func(i externalapi.AttentionItem) bool {
		return i.Kind == externalapi.AttentionKindScheduledBroadcastOverProviderLimit && i.ProviderLimit.Value.ConnectionName == fixtures.ConnectionDaycapSharedName
	})
	require.True(t, ok)
	assert.EqualValues(t, 5, item.ProviderLimit.Value.PerDay)
	assert.True(t, item.EstimatedCompletionAt.Set)
}

// Every Channel's review takes the planned start (ADR 0272), and a value that is no time is refused.
// Fixtures: Daycap's shared draft fits now and not after the two Broadcasts scheduled before it.
func TestExternalReviewTakesThePlannedStart(t *testing.T) {
	env := testhelper.SetupAtFixturesNow(t)
	bearer := env.ScopedBearerFor(t, fixtures.DaycapID, apitokens.ScopeAttentionRead, apitokens.ScopeBroadcastsRead)
	c := env.ExternalWithToken(t, bearer)
	params := externalapi.EmailBroadcastsReviewParams{BroadcastID: entityIDString(fixtures.BroadcastDaycapSharedDraftID)}

	now, err := c.EmailBroadcastsReview(t.Context(), params)
	require.NoError(t, err)
	params.At = externalapi.NewOptTimestamp(externalapi.Timestamp(env.FixturesNow().Add(5 * time.Hour)))
	planned, err := c.EmailBroadcastsReview(t.Context(), params)
	require.NoError(t, err)

	warned := func(w externalapi.ReviewWarning) bool { return w.Code == externalapi.ReviewWarningCodeProviderLimit }
	warnedNow, warnedPlanned := lo.ContainsBy(now.Warnings, warned), lo.ContainsBy(planned.Warnings, warned)
	assert.False(t, warnedNow)
	assert.True(t, warnedPlanned)
	for _, channel := range broadcastChannels() {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, applink.At(paths.API, string(channel)+"-broadcasts", string(params.BroadcastID), "review").With(url.Values{"at": {"tomorrow"}}).String(), nil)
		req.Header.Set("Authorization", "Bearer "+bearer)

		rec := env.Serve(req)

		assert.Equal(t, http.StatusBadRequest, rec.Code, "%s: %s", channel, rec.Body)
	}
}
