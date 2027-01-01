package external_test

import (
	"net/http"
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

func daycapBearer(t *testing.T, env *testhelper.TestEnv) string {
	t.Helper()
	return env.ScopedBearerFor(t, fixtures.DaycapID, apitokens.ScopeAttentionRead, apitokens.ScopeBroadcastsRead)
}

func overProviderLimit(w externalapi.ReviewWarning) bool {
	return w.Code == externalapi.ReviewWarningCodeProviderLimit
}

// /api says of the Provider limit what the frontend does: the warning in the review and the item of
// Needs attention, each with the Connection and about when the Broadcast ends.
func TestExternalProviderLimitWarningNamesTheConnection(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, daycapBearer(t, env))
	params := externalapi.EmailBroadcastsReviewParams{BroadcastID: entityIDString(fixtures.BroadcastDaycapLaterID)}

	review, err := c.EmailBroadcastsReview(t.Context(), params)

	require.NoError(t, err)
	w, ok := lo.Find(review.Warnings, overProviderLimit)
	require.True(t, ok)
	assert.Equal(t, fixtures.ConnectionDaycapSharedName, w.Figures.Connection.Value.Name)
}

func TestExternalAttentionNamesTheConnectionOfAScheduledBroadcastOverTheProviderLimit(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, daycapBearer(t, env))

	report, err := c.AttentionGet(t.Context())

	require.NoError(t, err)
	item, ok := lo.Find(report.Items, func(i externalapi.AttentionItem) bool {
		return i.Kind == externalapi.AttentionKindScheduledBroadcastOverProviderLimit && i.ProviderLimit.Value.ConnectionName == fixtures.ConnectionDaycapSharedName
	})
	require.True(t, ok)
	assert.Equal(t, int32(5), item.ProviderLimit.Value.PerDay)
	assert.True(t, item.EstimatedCompletionAt.Set)
}

// Every Channel's review takes the planned start (ADR 0272). Fixtures: Daycap's shared draft fits now and
// not after the two Broadcasts scheduled before it.
func TestExternalReviewTakesThePlannedStart(t *testing.T) {
	for name, tc := range map[string]struct {
		in     []time.Duration
		warned bool
	}{
		"a start now":           {nil, false},
		"a start five hours on": {[]time.Duration{5 * time.Hour}, true},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.SetupAtFixturesNow(t)
			c := env.ExternalWithToken(t, daycapBearer(t, env))
			params := externalapi.EmailBroadcastsReviewParams{BroadcastID: entityIDString(fixtures.BroadcastDaycapSharedDraftID)}
			for _, in := range tc.in {
				params.At = externalapi.NewOptTimestamp(externalapi.Timestamp(env.FixturesNow().Add(in)))
			}

			got, err := c.EmailBroadcastsReview(t.Context(), params)

			require.NoError(t, err)
			warned := lo.ContainsBy(got.Warnings, overProviderLimit)
			assert.Equal(t, tc.warned, warned)
		})
	}
}

// A planned start that is no time is refused on every Channel.
func TestExternalReviewRefusesAPlannedStartThatIsNoTime(t *testing.T) {
	for _, channel := range broadcastChannels() {
		t.Run(string(channel), func(t *testing.T) {
			env := testhelper.SetupAtFixturesNow(t)
			address := applink.At(paths.API, string(channel)+"-broadcasts", testhelper.ID(fixtures.BroadcastDaycapSharedDraftID), "review").With(url.Values{"at": {"tomorrow"}}).String()

			rec := send(t, env, daycapBearer(t, env), http.MethodGet, address, "", nil)

			assert.Equal(t, http.StatusBadRequest, rec.Code, rec.Body.String())
		})
	}
}
