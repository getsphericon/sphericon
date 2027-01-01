package tracking_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The Broadcast and Automation reports show the delivery result stamped on the Outbound messages
// (ADR 0053). `delayed` and `dropped` are on the timeline only: the reports have no field for them.

func broadcastStats(t *testing.T, env *testhelper.TestEnv) siteapi.SiteEmailBroadcastFigures {
	t.Helper()
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	res, err := c.SiteEmailBroadcastsGet(t.Context(), siteapi.SiteEmailBroadcastsGetParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID),
		BroadcastID: testhelper.EID[siteapi.EntityID](fixtures.BroadcastSentID),
	})
	require.NoError(t, err)
	b := res
	return b.Stats
}

func TestBroadcastReportCountsTheDeliveryResult(t *testing.T) {
	env := testhelper.Setup(t)

	stats := broadcastStats(t, env)

	assert.Equal(t, int32(3), stats.DeliveredCount)
	assert.Equal(t, int32(1), stats.BouncedCount)
	assert.Equal(t, int32(1), stats.ComplainedCount)
}

func TestExternalBroadcastReportCountsTheDeliveryResult(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeBroadcastsRead)

	res, err := c.EmailBroadcastsReport(t.Context(), externalapi.EmailBroadcastsReportParams{BroadcastID: testhelper.EID[externalapi.EntityID](fixtures.BroadcastSentID)})
	require.NoError(t, err)
	r := res
	assert.Equal(t, int32(3), r.DeliveredCount.Value)
	assert.Equal(t, int32(1), r.BouncedCount.Value)
	assert.Equal(t, int32(1), r.ComplainedCount.Value)
}

func TestAutomationReportCountsTheDeliveryResult(t *testing.T) {
	env := testhelper.Setup(t)
	pixel := openPath(t, env, fixtures.OutboundMessageAutomationTrackedID)

	trackingGet(t, env, pixel)

	email := automationEmailFigures(t, automationReport(t, env, fixtures.AcmeID, fixtures.AutomationWelcomeSeriesID))

	assert.Equal(t, 1, email.Opens)
	// Two messages of the Automation: both delivered, one bounced, one complained. The other
	// Automation's message is not its figure.
	assert.Equal(t, 2, email.Delivered)
	assert.Equal(t, 1, email.Bounced)
	assert.Equal(t, 1, email.Complained)
}
