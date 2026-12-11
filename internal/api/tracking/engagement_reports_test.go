package tracking_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The reports count tracked messages only and the untracked ones beside them (ADR 0120): a message
// sent to a Destination that refused tracking leaves the Engagement rates' denominator and a
// Broadcast's opened and clicked figures, and is counted as untracked.

// globexUsageMessage is Globex's one Broadcast message in every analytics window, sent tracked
// (outbound_messages.yml).
const globexUsageMessage = 901

// globexEmail is Globex's email report of the last 7 days, as its Owner reads it.
func globexEmail(t *testing.T, env *testhelper.TestEnv) *siteapi.SiteAnalyticsEmailReport {
	t.Helper()
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
	report, err := jane.SiteAnalyticsEmailReport(t.Context(), siteapi.SiteAnalyticsEmailReportParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.GlobexID),
		Range:       siteapi.NewOptSiteAnalyticsRange(siteapi.SiteAnalyticsRange7d),
	})
	require.NoError(t, err)
	return report
}

// With one tracked and one untracked Broadcast message in the window, the rates are over the
// tracked one and the untracked one is counted beside them; the series has every email sent.
func TestTheEngagementRatesCountTrackedMessagesAndTheUntrackedOnesBeside(t *testing.T) {
	env := testhelper.Setup(t)
	globexTracking(t, env, fixtures.ContactGlobexReaderEmail, externalapi.EngagementTrackingStateDenied)
	sendToReader(t, env)
	trackingGet(t, env, openPath(t, env, globexUsageMessage))
	env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})

	report := globexEmail(t, env)

	email := report.Current
	assert.Equal(t, siteapi.FigureConfidenceLow, email.Opened.Confidence)
	assert.Equal(t, siteapi.FigureConfidenceLow, email.OpenRate.Confidence)
	assert.Equal(t, siteapi.FigureConfidenceLow, email.ClickToOpenRate.Confidence)
	assert.Equal(t, int32(1), email.Cohort.Tracked, "the denominator is the tracked message")
	assert.Equal(t, int32(1), email.Cohort.Untracked)
	assert.Equal(t, int32(1), email.Opened.Value)
	assert.InDelta(t, 1, email.OpenRate.Value, 1e-6)
	assert.Equal(t, int32(2), email.Surfaces.Broadcast, "both messages were sent")
	sent := lo.SumBy(report.Timeseries, func(p siteapi.SiteAnalyticsEmailPoint) int32 { return p.Sent })
	assert.Equal(t, int32(2), sent, "the series reconciles with the cards")
}

// A Broadcast's figures report its untracked count beside what it sent, on /site and on /api, and
// its open and click rates are over its tracked messages: none here.
func TestABroadcastsFiguresReportItsUntrackedCount(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	globexTracking(t, env, fixtures.ContactGlobexReaderEmail, externalapi.EngagementTrackingStateDenied)
	sendToReader(t, env)
	env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})

	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
	site, err := jane.SiteEmailBroadcastsGet(ctx, siteapi.SiteEmailBroadcastsGetParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.GlobexID), ID: testhelper.EID[siteapi.EntityId](fixtures.BroadcastGlobexID)})
	require.NoError(t, err)
	api := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.GlobexID, apitokens.ScopeBroadcastsRead))
	report, err := api.BroadcastsReport(ctx, externalapi.BroadcastsReportParams{ID: testhelper.EID[externalapi.EntityId](fixtures.BroadcastGlobexID)})
	require.NoError(t, err)

	assert.Equal(t, siteapi.FigureConfidenceLow, site.Stats.OpenedCount.Confidence)
	assert.Equal(t, siteapi.FigureConfidenceLow, site.Stats.OpenRate.Confidence)
	assert.Equal(t, siteapi.FigureConfidenceLow, site.Stats.ClickToOpenRate.Confidence)
	assert.Equal(t, int32(1), site.Stats.SentCount)
	assert.Equal(t, int32(1), site.Stats.UntrackedCount)
	assert.Zero(t, site.Stats.OpenRate.Value, "no tracked message to open")
	assert.Equal(t, externalapi.FigureConfidenceLow, report.Response.OpenedCount.Value.Confidence)
	assert.Equal(t, externalapi.FigureConfidenceLow, report.Response.OpenRate.Value.Confidence)
	assert.Equal(t, int32(1), report.Response.SentCount)
	assert.Equal(t, int32(1), report.Response.UntrackedCount)
}

// Umbrella's tracking mix Broadcast (broadcasts.yml): of its three messages one is tracked, one was
// opened and clicked before its tracking was withdrawn and one went out untracked. Its opened and
// clicked are counted over the tracked one, and its rates over it too.
func TestABroadcastsOpenedAndClickedAreCountedOverItsTrackedMessages(t *testing.T) {
	env := testhelper.Setup(t)
	api := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.UmbrellaID, apitokens.ScopeBroadcastsRead))

	report, err := api.BroadcastsReport(t.Context(), externalapi.BroadcastsReportParams{ID: testhelper.EID[externalapi.EntityId](fixtures.BroadcastUmbrellaTrackingMixID)})
	require.NoError(t, err)

	assert.Equal(t, int32(3), report.Response.SentCount)
	assert.Equal(t, int32(2), report.Response.UntrackedCount)
	assert.Equal(t, int32(1), report.Response.OpenedCount.Value.Value)
	assert.Equal(t, int32(1), report.Response.ClickedCount)
	assert.InDelta(t, 1, report.Response.OpenRate.Value.Value, 1e-6, "opened ÷ the tracked message")
	assert.InDelta(t, 1, report.Response.ClickRate, 1e-6, "clicked ÷ the tracked message")
}
