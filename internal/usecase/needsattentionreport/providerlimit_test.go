package needsattentionreport_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/needsattentionreport"
)

// Which scheduled Broadcasts a Provider limit holds back is the broadcasts module's to test
// (ScheduledOverLimits). Fixtures: Bothcap's Connection has sent its maximum of one a day, and its
// Broadcast to three Contacts, over its Send cap of 2 too, starts in 2 hours.
func TestAScheduledBroadcastOverTheProviderLimitIsAnItemBesideTheSpentLimit(t *testing.T) {
	env := testhelper.Setup(t)

	items := itemsOf(t, env, fixtures.BothcapID)

	item, ok := itemAbout(items, needsattentionreport.KindScheduledBroadcastOverProviderLimit, fixtures.BroadcastBothcapID)
	require.True(t, ok)
	assert.Equal(t, needsattentionreport.SeverityDegraded, item.Severity)
	assert.Equal(t, 3, item.Count, "the estimated audience")
	assert.NotNil(t, item.EstimatedCompletionAt)
	assert.Equal(t, &needsattentionreport.ProviderLimit{ConnectionID: fixtures.ConnectionBothcapID, ConnectionName: fixtures.ConnectionBothcapName, PerDay: 1}, item.ProviderLimit)
	_, spent := itemAbout(items, needsattentionreport.KindProviderLimitSpent, fixtures.ConnectionBothcapID)
	assert.True(t, spent, "what is happening now is shown beside what is to come")
	_, overCap := itemAbout(items, needsattentionreport.KindScheduledBroadcastOverSendCap, fixtures.BroadcastBothcapID)
	assert.False(t, overCap, "one item for both limits")
}
