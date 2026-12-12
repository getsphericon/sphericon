package jobs_test

import (
	"testing"
	"time"

	"github.com/riverqueue/river"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/broadcastrecipient"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// No daily job deletes a sent message for its age (ADR 0215). A thousand days on, with the daily
// prunes run, Acme's sent Broadcast keeps its Recipients and Outbound messages, its Onboarding
// drip keeps its messages, and both reports read the figures they read before: counted from the
// rows, with no stored figures to fall back on.
func TestOldMessagesOutliveTheDailyJobs(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	api := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.AcmeID, apitokens.ScopeBroadcastsRead, apitokens.ScopeAutomationsRead))

	rowsBefore := sendRows(t, env)
	broadcastBefore := sentBroadcastReport(t, api)
	automationBefore := onboardingReport(t, api)
	clock.Advance(1000 * 24 * time.Hour)
	runDailyPrunes(t, env)
	rowsAfter := sendRows(t, env)
	broadcastAfter := sentBroadcastReport(t, api)
	automationAfter := onboardingReport(t, api)

	require.NotEmpty(t, rowsBefore.recipients, "the sent Broadcast has recipients")
	require.NotEmpty(t, rowsBefore.automation, "the Onboarding drip has messages")
	assert.Equal(t, rowsBefore, rowsAfter)
	assert.Equal(t, broadcastBefore, broadcastAfter)
	assert.Equal(t, automationBefore, automationAfter)
}

// keptSends is the rows a send leaves: the sent Broadcast's Recipients and Outbound messages and
// the Onboarding drip's messages.
type keptSends struct {
	recipients, broadcast, automation []int64
}

func sendRows(t *testing.T, env *testhelper.TestEnv) keptSends {
	t.Helper()
	ctx := t.Context()
	return keptSends{
		recipients: env.DB.BroadcastRecipient.Query().Where(broadcastrecipient.BroadcastID(fixtures.BroadcastSentID)).
			Order(broadcastrecipient.ByID()).IDsX(ctx),
		broadcast: env.DB.OutboundMessage.Query().Where(outboundmessage.BroadcastID(fixtures.BroadcastSentID)).
			Order(outboundmessage.ByID()).IDsX(ctx),
		automation: env.DB.OutboundMessage.Query().Where(outboundmessage.AutomationID(fixtures.AutomationOnboardingDripID)).
			Order(outboundmessage.ByID()).IDsX(ctx),
	}
}

// sentBroadcastReport is the sent Broadcast's report on /api.
func sentBroadcastReport(t *testing.T, api *externalapi.Client) *externalapi.BroadcastReport {
	t.Helper()
	report, err := api.BroadcastsReport(t.Context(), externalapi.BroadcastsReportParams{ID: testhelper.EID[externalapi.EntityId](fixtures.BroadcastSentID)})
	require.NoError(t, err)
	return &report.Response
}

// automationFigures is what an Automation's report counts from its messages: their delivery stamps,
// what each Step sent and skipped, and the revenue over the tracked ones.
type automationFigures struct {
	Delivered, Bounced, Complained, Captured int32
	Revenue                                  externalapi.MessageRevenue
	RevenuePerRecipient                      externalapi.RevenuePerRecipient
	Steps                                    []externalapi.AutomationStepFigures
	VersionSteps                             []externalapi.AutomationVersionStepFigures
}

func onboardingReport(t *testing.T, api *externalapi.Client) automationFigures {
	t.Helper()
	r, err := api.AutomationsReport(t.Context(), externalapi.AutomationsReportParams{ID: testhelper.EID[externalapi.EntityId](fixtures.AutomationOnboardingDripID)})
	require.NoError(t, err)
	return automationFigures{
		Delivered: r.Response.Delivered, Bounced: r.Response.Bounced, Complained: r.Response.Complained, Captured: r.Response.Captured,
		Revenue: r.Response.Revenue, RevenuePerRecipient: r.Response.RevenuePerRecipient, Steps: r.Response.Steps, VersionSteps: r.Response.VersionSteps,
	}
}

// runDailyPrunes works the daily prunes the schedule runs (jobs.NewClient) over what an Instance
// sends and who sends it, on the test's clock.
func runDailyPrunes(t *testing.T, env *testhelper.TestEnv) {
	t.Helper()
	daily := []river.JobArgs{
		jobs.PruneCapturedMessagesArgs{}, jobs.PruneFrequencyCountsArgs{}, jobs.PruneUnverifiedUsersArgs{},
		jobs.PrunePasskeyChallengesArgs{}, jobs.PruneStartTokensArgs{}, jobs.EraseWorkspacesArgs{},
		jobs.PruneReceiptsArgs{}, jobs.PruneTrackingAttemptsArgs{},
	}
	env.EnqueueJobs(t, daily...)
	env.PerformEnqueuedJobs(t, daily...)
}
