package jobs_test

import (
	"encoding/json"
	"strconv"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/riverqueue/river"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/scoped"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The Results of an Automation's report (ADR 0404): each Event credited to a click of one of its
// messages, over its whole history, by Channel, by Step and by version.
//
// Cartwheel's revised cart Automation (fixtures) texted Ada under version 1 and Cyd and Dot under
// version 2, which adds a second Step; all their Enrollments have ended. Cyd and Dot act here: Ada's
// click ties with her clicks of other Automations.

// stepResults is a Step's figures of the report, as what the Results add to it.
type stepResults struct {
	Version       int32
	Sent, Clicked int32
	Counts        []int32
	Rates         []float32
}

func automationReportOf(t *testing.T, env *testhelper.TestEnv, owner string, workspaceID, automationID int64) *siteapi.AutomationReport {
	t.Helper()
	report, err := env.SiteActor(t, owner).SiteAutomationReportsGet(t.Context(), siteapi.SiteAutomationReportsGetParams{
		WorkspaceID:  testhelper.EID[siteapi.EntityID](workspaceID),
		AutomationID: testhelper.EID[siteapi.EntityID](automationID),
	})
	require.NoError(t, err)
	return report
}

// Every Event is after the end of its Enrollment here. The Steps and the Channels add up to the
// main figure, each version counts its own messages, and a rate is over the tracked messages the
// click rate is over.
func TestTheAutomationsStepsAndChannelsAddUpToItsResult(t *testing.T) {
	env := testhelper.Setup(t)
	cleo := fixtures.CartwheelOwnerCleoEmail
	automationID := int64(fixtures.AutomationCartwheelCartRevisedID)
	empty := automationReportOf(t, env, cleo, fixtures.CartwheelID, automationID)
	require.Empty(t, empty.WorkspaceResults, "an empty list is a report without Results")
	id := addResultFor(t, env, cleo, fixtures.CartwheelID, "Trial started", trialStarted)
	recount(t, env)

	for _, phone := range []string{fixtures.ContactCartwheelCydPhone, fixtures.ContactCartwheelDotPhone} {
		// test writes: the Events whose credits the report is read for
		env.ShopEvent(t, fixtures.CartwheelID, phone, trialStarted)
	}
	env.PerformEnqueuedJobs(t, jobs.ResultCreditEventArgs{})

	report := automationReportOf(t, env, cleo, fixtures.CartwheelID, automationID)
	ids := lo.Map(report.WorkspaceResults, func(r siteapi.AutomationWorkspaceResult, _ int) siteapi.EntityID { return r.ResultID })
	require.Equal(t, []siteapi.EntityID{id}, ids)
	total := report.WorkspaceResults[0]
	assert.EqualValues(t, 2, total.Count)
	assert.EqualValues(t, 2, total.AfterEnd)
	assert.InDelta(t, 1.0/3, total.Rate, 1e-6, "two of its six tracked texts")
	assert.True(t, total.Counting.Null)
	sending := lo.Map(total.Channels, func(c siteapi.AutomationChannelResult, _ int) siteapi.ChannelStateChannel { return c.Channel })
	require.Equal(t, []siteapi.ChannelStateChannel{siteapi.ChannelStateChannelSMS}, sending)
	assert.Equal(t, total.Count, total.Channels[0].Count)
	assert.InDelta(t, total.Rate, total.Channels[0].Rate, 1e-6)

	assert.Equal(t, []stepResults{
		{Sent: 4, Clicked: 2, Counts: []int32{1}, Rates: []float32{0.25}},
		{Sent: 2, Clicked: 1, Counts: []int32{1}, Rates: []float32{0.5}},
	}, lo.Map(report.Steps, func(f siteapi.AutomationStepFigures, _ int) stepResults {
		return stepResults{Sent: f.Sent, Clicked: f.Clicked, Counts: resultCounts(f.WorkspaceResults), Rates: resultRates(f.WorkspaceResults)}
	}))
	assert.Equal(t, []stepResults{
		{Version: 1, Sent: 2, Clicked: 1, Counts: []int32{0}, Rates: []float32{0}},
		{Version: 2, Sent: 2, Clicked: 1, Counts: []int32{1}, Rates: []float32{0.5}},
		{Version: 2, Sent: 2, Clicked: 1, Counts: []int32{1}, Rates: []float32{0.5}},
	}, lo.Map(report.VersionSteps, func(f siteapi.AutomationVersionStepFigures, _ int) stepResults {
		return stepResults{Version: f.Version, Sent: f.Sent, Clicked: f.Clicked, Counts: resultCounts(f.WorkspaceResults), Rates: resultRates(f.WorkspaceResults)}
	}))

	token := env.ScopedBearerFor(t, fixtures.CartwheelID, apitokens.ScopeAutomationsRead)
	external, err := env.ExternalWithToken(t, token).AutomationsReport(t.Context(), externalapi.AutomationsReportParams{
		AutomationID: testhelper.EID[externalapi.EntityID](automationID),
	})
	require.NoError(t, err)
	siteJSON, err := json.Marshal(report.WorkspaceResults)
	require.NoError(t, err)
	externalJSON, err := json.Marshal(external.WorkspaceResults)
	require.NoError(t, err)
	assert.JSONEq(t, string(siteJSON), string(externalJSON))

	called, err := env.MCPClient(t, token).CallTool(t.Context(), &mcp.CallToolParams{
		Name: "automations_report", Arguments: map[string]any{"automationId": testhelper.EID[externalapi.EntityID](automationID)},
	})
	require.NoError(t, err)
	require.False(t, called.IsError, "%v", called.Content)
	structured, err := json.Marshal(called.Content)
	require.NoError(t, err)
	assert.Contains(t, string(structured), "Trial started")
}

// A Result before the Enrollment ended is in the main figure alone, one after it in the "after the
// end" figure too.
func TestAResultAfterTheEnrollmentEndedIsCountedApart(t *testing.T) {
	// The send claims its message outside the Step's transaction.
	env := testhelper.Setup(t, testhelper.Committed())
	lux := fixtures.LumenOwnerLuxEmail
	addResultFor(t, env, lux, fixtures.LumenID, "Trial started", trialStarted)
	recount(t, env)
	owner := env.SiteActor(t, lux)
	lumen := testhelper.EID[siteapi.EntityID](fixtures.LumenID)
	// test writes: an Automation that texts a link and then waits, so its Enrollment stays active
	draft, err := owner.SiteAutomationsCreate(t.Context(), &siteapi.CreateAutomationInput{
		PublicName: siteapi.NewOptName("Cart texts"), Name: "Cart, then wait", Trigger: testhelper.SiteTrigger("cart_left"),
		Steps: testhelper.SitePathEdit(
			siteapi.SMSStepInput{Text: "Your cart: https://example.com/cart Stop: {{ unsubscribe_url }}"},
			siteapi.WaitStepInput{Seconds: 86400},
		),
	}, siteapi.SiteAutomationsCreateParams{WorkspaceID: lumen})
	require.NoError(t, err)
	automationID, err := strconv.ParseInt(string(draft.ID), 10, 64)
	require.NoError(t, err)
	// test writes: publishing starts the sends the clicks are made of
	_, err = owner.SiteAutomationsPublish(t.Context(),
		&siteapi.RevisionInput{Revision: siteapi.Revision(env.AutomationRevision(t.Context(), t, automationID))},
		siteapi.SiteAutomationsPublishParams{WorkspaceID: lumen, AutomationID: draft.ID})
	require.NoError(t, err)
	confirmSMSIn(t, env, fixtures.LumenID, beaPhone)
	// The Events are recorded without ShopEvent, which runs queued Steps until there are none: the
	// waiting Enrollment would queue its own again and again.
	shop := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.LumenID, apitokens.ScopeEventsWrite))
	record := func(action string, job river.JobArgs) {
		// test writes: the Events that enroll Bea and that the report counts
		require.NoError(t, testhelper.RecordEvents(t.Context(), shop, &externalapi.RecordEventsInput{Events: []externalapi.EventInput{{
			SubjectID: externalapi.NewOptNilString("shopper-" + beaPhone), Phone: externalapi.NewOptNilString(beaPhone), Action: action,
		}}}))
		env.PerformEnqueuedJobs(t, job)
	}
	record("cart_left", jobs.EvaluateTriggerArgs{})
	texted := env.RunNextStep(t, env.Steps())
	require.True(t, texted, "the first Step texts her")
	msg := env.Unscoped.OutboundMessage.Query().Where(outboundmessage.AutomationID(automationID)).OnlyX(t.Context())
	links := trackedLinksOf(t, env, outboundmessage.ID(msg.ID))
	require.NotEmpty(t, links, "the text's link goes out short: %+v", msg)
	env.FollowShortLink(t, links[0].Token)

	record(trialStarted, jobs.ResultCreditEventArgs{})
	// test writes: the end of the Enrollment is the boundary under test
	exited, err := env.ExitEnrollment(t.Context(), scoped.New(env.DB, fixtures.LumenID), automationID, fixtures.ContactLumenBeaID)
	require.NoError(t, err)
	require.True(t, exited)
	record(trialStarted, jobs.ResultCreditEventArgs{})

	total := automationReportOf(t, env, lux, fixtures.LumenID, automationID).WorkspaceResults[0]
	assert.EqualValues(t, 2, total.Count)
	assert.EqualValues(t, 1, total.AfterEnd)
	assert.InDelta(t, 1, total.Rate, 1e-6)
}

// The report names the Result that has the matcher of the Automation's goal, its filter included.
func TestTheAutomationReportNamesTheResultOfItsGoal(t *testing.T) {
	env := testhelper.Setup(t)
	john := fixtures.OwnerJohnEmail
	const pro = `{"kind":"group","combinator":"and","entries":[{"kind":"property","key":"plan","test":{"kind":"text","operator":"eq","value":"pro"}}]}`
	siteFilter := testhelper.ConditionInput[siteapi.EventFilterInput](t, pro)
	goalFilter := testhelper.ConditionInput[externalapi.EventFilterInput](t, pro)
	addResultFor(t, env, john, fixtures.AcmeID, "Any trial", "trial_began")
	filtered := resultOf("Pro trial", "trial_began")
	filtered.Matcher.Filter = siteapi.NewOptEventFilterInput(siteFilter)
	// test writes: the filtered Result is the one the goal with that filter names
	proTrial, err := env.SiteActor(t, john).SiteWorkspaceResultsCreate(t.Context(), filtered,
		siteapi.SiteWorkspaceResultsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	require.NoError(t, err)
	author := env.ExternalScoped(t, apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsWrite)
	goalResult := func(name string, goal externalapi.EventMatcherInput) siteapi.NilEntityID {
		// test writes: the goal is what the report's Result is chosen by
		created, err := author.AutomationsCreate(t.Context(), &externalapi.CreateAutomationInput{
			PublicName: externalapi.NewOptName("Trials"), Name: externalapi.Name(name),
			Trigger: testhelper.ExternalTrigger("signed_up"), GoalEvent: externalapi.NewOptNilEventMatcherInput(goal),
		}, externalapi.AutomationsCreateParams{})
		require.NoError(t, err)
		id, err := strconv.ParseInt(string(created.Response.ID), 10, 64)
		require.NoError(t, err)
		return automationReportOf(t, env, john, fixtures.AcmeID, id).GoalResultID
	}

	assert.Equal(t, siteapi.NewNilEntityID(proTrial.ID), goalResult("To a pro trial", testhelper.ExternalMatcher("trial_began", goalFilter)))
	assert.True(t, goalResult("To a purchase", testhelper.ExternalMatcher("bought")).Null, "no Result of the goal's matcher")
}
