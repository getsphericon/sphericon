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

// globexEmail is Globex's email report of the last 7 days, as its Owner reads it.
func globexEmail(t *testing.T, env *testhelper.TestEnv) *siteapi.SiteAnalyticsEmailReport {
	t.Helper()
	return emailReportOf(t, env, fixtures.OwnerJaneEmail, fixtures.GlobexID)
}

// emailOf is the shop's email report of the last 7 days, as its Owner reads it.
func emailOf(t *testing.T, env *testhelper.TestEnv, shop consentShop) *siteapi.SiteAnalyticsEmailReport {
	t.Helper()
	return emailReportOf(t, env, shop.owner, shop.workspace)
}

// emailReportOf is the Workspace's email report of the last 7 days, as its Owner reads it.
func emailReportOf(t *testing.T, env *testhelper.TestEnv, owner string, workspaceID int64) *siteapi.SiteAnalyticsEmailReport {
	t.Helper()
	jane := env.SiteActor(t, owner)
	report, err := jane.SiteAnalyticsEmailReport(t.Context(), siteapi.SiteAnalyticsEmailReportParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](workspaceID),
		Range:       siteapi.NewOptSiteAnalyticsRange(siteapi.SiteAnalyticsRange7d),
	})
	require.NoError(t, err)
	return report
}

// With one tracked and one untracked Broadcast message in the window (MailMix: the tracked one
// opened, the other sent to a Destination that had refused tracking), the rates are over the
// tracked one and the untracked one is counted beside them; the series has every email sent.
func TestTheEngagementRatesCountTrackedMessagesAndTheUntrackedOnesBeside(t *testing.T) {
	env := testhelper.Setup(t)
	env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})

	report := emailReportOf(t, env, fixtures.MailMixOwnerEmail, fixtures.MailMixID)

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
	env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})

	owner := env.SiteActor(t, fixtures.MailUntrackedOwnerEmail)
	site, err := owner.SiteEmailBroadcastsGet(ctx, siteapi.SiteEmailBroadcastsGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.MailUntrackedID), BroadcastID: testhelper.EID[siteapi.EntityID](fixtures.BroadcastMailUntrackedID)})
	require.NoError(t, err)
	api := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.MailUntrackedID, apitokens.ScopeBroadcastsRead))
	report, err := api.EmailBroadcastsReport(ctx, externalapi.EmailBroadcastsReportParams{BroadcastID: testhelper.EID[externalapi.EntityID](fixtures.BroadcastMailUntrackedID)})
	require.NoError(t, err)

	assert.Equal(t, siteapi.FigureConfidenceLow, site.Stats.OpenedCount.Confidence)
	assert.Equal(t, siteapi.FigureConfidenceLow, site.Stats.OpenRate.Confidence)
	assert.Equal(t, siteapi.FigureConfidenceLow, site.Stats.ClickToOpenRate.Confidence)
	assert.Equal(t, int32(1), site.Stats.SentCount)
	assert.Equal(t, int32(1), site.Stats.UntrackedCount)
	assert.Zero(t, site.Stats.OpenRate.Value, "no tracked message to open")
	assert.Equal(t, externalapi.FigureConfidenceLow, report.OpenedCount.Value.Confidence)
	assert.Equal(t, externalapi.FigureConfidenceLow, report.OpenRate.Value.Confidence)
	assert.Equal(t, int32(1), report.SentCount)
	assert.Equal(t, int32(1), report.UntrackedCount)
}

// Umbrella's tracking mix Broadcast (broadcasts.yml): of its three messages one is tracked, one was
// opened and clicked before its tracking was withdrawn and one went out untracked. Its opened and
// clicked are counted over the tracked one, and its rates over it too.
func TestABroadcastsOpenedAndClickedAreCountedOverItsTrackedMessages(t *testing.T) {
	env := testhelper.Setup(t)
	api := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.UmbrellaID, apitokens.ScopeBroadcastsRead))

	report, err := api.EmailBroadcastsReport(t.Context(), externalapi.EmailBroadcastsReportParams{BroadcastID: testhelper.EID[externalapi.EntityID](fixtures.BroadcastUmbrellaTrackingMixID)})
	require.NoError(t, err)

	assert.Equal(t, int32(3), report.SentCount)
	assert.Equal(t, int32(2), report.UntrackedCount)
	assert.Equal(t, int32(1), report.OpenedCount.Value.Value)
	assert.Equal(t, int32(1), report.ClickedCount)
	assert.InDelta(t, 1, report.OpenRate.Value.Value, 1e-6, "opened ÷ the tracked message")
	assert.InDelta(t, 1, report.ClickRate, 1e-6, "clicked ÷ the tracked message")
}
