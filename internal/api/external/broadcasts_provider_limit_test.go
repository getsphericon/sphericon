package external_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// /api says of the Provider limit what the console does: the warning in the review and the item of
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
