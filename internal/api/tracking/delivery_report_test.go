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

	assert.EqualValues(t, 3, stats.DeliveredCount)
	assert.EqualValues(t, 1, stats.BouncedCount)
	assert.EqualValues(t, 1, stats.ComplainedCount)
}

func TestExternalBroadcastReportCountsTheDeliveryResult(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeBroadcastsRead)

	res, err := c.EmailBroadcastsReport(t.Context(), externalapi.EmailBroadcastsReportParams{BroadcastID: testhelper.EID[externalapi.EntityID](fixtures.BroadcastSentID)})
	require.NoError(t, err)
	r := res
	assert.EqualValues(t, 3, r.DeliveredCount.Value)
	assert.EqualValues(t, 1, r.BouncedCount.Value)
	assert.EqualValues(t, 1, r.ComplainedCount.Value)
}

func TestAutomationReportCountsTheDeliveryResult(t *testing.T) {
	env := testhelper.Setup(t)
	trackingGet(t, env, openPath(t, env, fixtures.OutboundMessageAutomationTrackedID))

	email := automationEmailFigures(t, automationReport(t, env, fixtures.AutomationWelcomeSeriesID))

	assert.EqualValues(t, 1, email.Opens.Value)
	// Two messages of the Automation: both delivered, one bounced, one complained. The other
	// Automation's message is not its figure.
	assert.EqualValues(t, 2, email.Delivered)
	assert.EqualValues(t, 1, email.Bounced)
	assert.EqualValues(t, 1, email.Complained)
}
