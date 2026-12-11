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
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID),
		ID:          testhelper.EID[siteapi.EntityId](fixtures.BroadcastSentID),
	})
	require.NoError(t, err)
	b := res
	return b.Stats
}

func TestBroadcastReportCountsTheDeliveryResult(t *testing.T) {
	env := testhelper.Setup(t)

	stats := broadcastStats(t, env)

	assert.EqualValues(t, 3, stats.DeliveredCount)
	assert.EqualValues(t, 1, stats.BouncedCount)
	assert.EqualValues(t, 1, stats.ComplainedCount)
}

func TestExternalBroadcastReportCountsTheDeliveryResult(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeBroadcastsRead)

	res, err := c.BroadcastsReport(t.Context(), externalapi.BroadcastsReportParams{ID: testhelper.EID[externalapi.EntityId](fixtures.BroadcastSentID)})
	require.NoError(t, err)
	r := res
	assert.EqualValues(t, 3, r.Response.DeliveredCount.Value)
	assert.EqualValues(t, 1, r.Response.BouncedCount.Value)
	assert.EqualValues(t, 1, r.Response.ComplainedCount.Value)
}

func TestAutomationReportCountsTheDeliveryResult(t *testing.T) {
	env := testhelper.Setup(t)
	trackingGet(t, env, openPath(t, env, fixtures.OutboundMessageAutomationTrackedID))

	report := automationReport(t, env, fixtures.AutomationWelcomeSeriesID)

	assert.EqualValues(t, 1, report.Opens.Value)
	// Two messages of the Automation: both delivered, one bounced, one complained. The other
	// Automation's message is not its figure.
	assert.EqualValues(t, 2, report.Delivered)
	assert.EqualValues(t, 1, report.Bounced)
	assert.EqualValues(t, 1, report.Complained)
}
