package jobs_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/resultcredit"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/contacts/engagementtracking"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailverifiedvia"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// The Result credit (ADR 0404): the Event of a Contact that a Result of the Workspace's list names
// goes to the message of that Contact's last human click inside the Attribution window.
//
// Lumen's Bea was texted by two Broadcasts and clicked the first one five hours before the fixtures
// load (fixtures); Emporium's Contacts each hold one click history (fixtures/events.yml).

const (
	beaPhone     = "+16175559801"
	trialStarted = "Trial Started"
	// linkScanner is software that reads a link and is no person's click (ADR 0053).
	linkScanner = "Slackbot 1.0 (+https://api.slack.com/robots)"
)

func addResultFor(t *testing.T, env *testhelper.TestEnv, owner string, workspaceID int64, name, action string) siteapi.EntityID {
	t.Helper()
	// test writes: the Result whose credits the callers assert
	created, err := env.SiteActor(t, owner).SiteWorkspaceResultsCreate(t.Context(), resultOf(name, action),
		siteapi.SiteWorkspaceResultsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](workspaceID)})
	require.NoError(t, err)
	return created.ID
}

func resultOf(name, action string) *siteapi.SiteWorkspaceResultInput {
	return &siteapi.SiteWorkspaceResultInput{Name: siteapi.Name(name), Matcher: siteapi.ResultMatcherInput{
		Selection: siteapi.WorkspaceResultSelectionInput{OneOf: siteapi.NewCustomerEventSelectionInputWorkspaceResultSelectionInputSum(siteapi.CustomerEventSelectionInput{Action: action})},
	}}
}

// does records Bea's Event through /api and works the credit it asks for.
func does(t *testing.T, env *testhelper.TestEnv, action string) {
	t.Helper()
	// test writes: the Event whose credit the callers assert
	env.ShopEvent(t, fixtures.LumenID, beaPhone, action)
	env.PerformEnqueuedJobs(t, jobs.ResultCreditEventArgs{})
}

// textFigures are the Results figures of Lumen's text Broadcast as its report shows them.
func textFigures(t *testing.T, env *testhelper.TestEnv, broadcastID int64) []siteapi.WorkspaceResultNamedFigure {
	t.Helper()
	res, err := env.SiteActor(t, fixtures.LumenOwnerLuxEmail).SiteSMSBroadcastsGet(t.Context(), siteapi.SiteSMSBroadcastsGetParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.LumenID), BroadcastID: testhelper.EID[siteapi.EntityID](broadcastID),
	})
	require.NoError(t, err)
	return res.Stats.Results
}

func resultCounts(figures []siteapi.WorkspaceResultNamedFigure) []int32 {
	return lo.Map(figures, func(f siteapi.WorkspaceResultNamedFigure, _ int) int32 { return f.Count })
}

func resultRates(figures []siteapi.WorkspaceResultNamedFigure) []float32 {
	return lo.Map(figures, func(f siteapi.WorkspaceResultNamedFigure, _ int) float32 { return f.Rate })
}

// A real click through a short link, a matching Event over the external API, and the figure in the
// Broadcast's report on the frontend, the external API and MCP. The later of two clicks has the
// credit, so the two reports add up to the Events.
func TestAnEventAfterAClickIsCountedInTheBroadcastsReport(t *testing.T) {
	env := testhelper.Setup(t)
	fresh := textFigures(t, env, fixtures.BroadcastLumenSmsFreshID)
	require.Empty(t, fresh, "an empty list is a report without Results")
	id := addResultFor(t, env, fixtures.LumenOwnerLuxEmail, fixtures.LumenID, "Trial started", trialStarted)
	env.FollowShortLink(t, "lmn996201s1")

	does(t, env, trialStarted)
	recount(t, env)

	got := textFigures(t, env, fixtures.BroadcastLumenSmsFreshID)
	assert.Equal(t, []siteapi.EntityID{id}, lo.Map(got, func(f siteapi.WorkspaceResultNamedFigure, _ int) siteapi.EntityID { return f.ResultID }))
	assert.Equal(t, siteapi.Name("Trial started"), got[0].Name)
	assert.EqualValues(t, 1, got[0].Count)
	assert.InDelta(t, 1, got[0].Rate, 1e-6, "its one tracked text earned it")
	assert.True(t, got[0].Counting.Null, "the figure is whole")
	followed := textFigures(t, env, fixtures.BroadcastLumenSmsFollowedID)
	assert.Equal(t, []int32{0}, resultCounts(followed), "the earlier click has no credit")

	token := env.ScopedBearerFor(t, fixtures.LumenID, apitokens.ScopeBroadcastsRead)
	report, err := env.ExternalWithToken(t, token).SMSBroadcastsReport(t.Context(), externalapi.SMSBroadcastsReportParams{
		BroadcastID: testhelper.EID[externalapi.EntityID](fixtures.BroadcastLumenSmsFreshID),
	})
	require.NoError(t, err)
	assert.Equal(t, []int32{1}, lo.Map(report.Results, func(f externalapi.WorkspaceResultNamedFigure, _ int) int32 { return f.Count }))

	called, err := env.MCPClient(t, token).CallTool(t.Context(), &mcp.CallToolParams{
		Name: "sms_broadcasts_report", Arguments: map[string]any{"broadcastId": testhelper.EID[externalapi.EntityID](fixtures.BroadcastLumenSmsFreshID)},
	})
	require.NoError(t, err)
	require.False(t, called.IsError, "%v", called.Content)
	structured, err := json.Marshal(called.Content)
	require.NoError(t, err)
	assert.Contains(t, string(structured), "Trial started")
}

// Three Events after one click are a count of three and a rate of one message, one Event two
// Results name counts in both, and the same job worked again credits once.
func TestEveryEventCountsAndTheRateIsOfMessages(t *testing.T) {
	env := testhelper.Setup(t)
	addResultFor(t, env, fixtures.LumenOwnerLuxEmail, fixtures.LumenID, "Trial started", trialStarted)
	addResultFor(t, env, fixtures.LumenOwnerLuxEmail, fixtures.LumenID, "Trial again", trialStarted)

	for range 3 {
		does(t, env, trialStarted)
	}
	env.RetryJobs(t, jobs.ResultCreditEventArgs{})
	env.PerformEnqueuedJobs(t, jobs.ResultCreditEventArgs{})

	got := textFigures(t, env, fixtures.BroadcastLumenSmsFollowedID)
	assert.Equal(t, []int32{3, 3}, resultCounts(got))
	assert.Equal(t, []float32{1, 1}, resultRates(got))
}

// A click by software earns nothing, and the good click before it then does.
func TestAClickBySoftwareIsPassedOverForTheGoodOneBeforeIt(t *testing.T) {
	env := testhelper.Setup(t)
	addResultFor(t, env, fixtures.LumenOwnerLuxEmail, fixtures.LumenID, "Trial started", trialStarted)
	follow(t, env, "/c/lmn996201s1", linkScanner)

	does(t, env, trialStarted)

	fresh := textFigures(t, env, fixtures.BroadcastLumenSmsFreshID)
	assert.Equal(t, []int32{0}, resultCounts(fresh))
	followed := textFigures(t, env, fixtures.BroadcastLumenSmsFollowedID)
	assert.Equal(t, []int32{1}, resultCounts(followed))
}

// Whatever carried the click, the message that has the credit is the one of the last click a
// person made of a tracked Broadcast or Automation message inside the window.
func TestTheCreditGoesToTheMessageOfTheLastClickOnAnyChannel(t *testing.T) {
	env := testhelper.Setup(t)
	addResultFor(t, env, "rita@revenue.test", fixtures.EmporiumID, "Trial started", trialStarted)
	histories := map[int64][]int64{
		fixtures.ContactClickerSmsAfterEmailID: {fixtures.OutboundEmporiumSmsClickID},
		fixtures.ContactClickerEmailAfterSmsID: {fixtures.OutboundEmporiumEmailAfterSmsID},
		// Then a click by software and a Transactional message's click, both passed over.
		fixtures.ContactClickerSoftwareID:      {fixtures.OutboundEmporiumSoftwareAutomationID},
		fixtures.ContactClickerOutsideWindowID: {},
	}
	emails := env.Unscoped.Contact.Query().Where(contact.IDIn(lo.Keys(histories)...)).Select(contact.FieldEmail).StringsX(t.Context())

	// test writes: the Events whose credits are the subject
	env.ShopEmailEvents(t, fixtures.EmporiumID, emails, trialStarted)
	env.PerformEnqueuedJobs(t, jobs.ResultCreditEventArgs{})

	for contactID, messages := range histories {
		// A report counts by Broadcast and Step, not by Contact and message, so the rows are read.
		credited, err := env.DB.Scoped(fixtures.EmporiumID).ResultCredit().Query().Where(resultcredit.ContactID(contactID)).All(t.Context())
		require.NoError(t, err)
		ids := make([]int64, len(credited))
		for i, c := range credited {
			ids[i] = c.MessageID
		}
		assert.Equal(t, messages, ids, "Contact %d", contactID)
	}
}

// A credit given is not looked for again: a narrower Attribution window moves none. A changed
// matcher drops the old one's credits.
func TestACreditIsKeptAsGivenUntilTheMatcherChanges(t *testing.T) {
	env := testhelper.Setup(t)
	id := addResultFor(t, env, fixtures.LumenOwnerLuxEmail, fixtures.LumenID, "Trial started", trialStarted)
	does(t, env, trialStarted)
	lux := env.SiteActor(t, fixtures.LumenOwnerLuxEmail)
	lumen := testhelper.EID[siteapi.EntityID](fixtures.LumenID)

	// test writes: the window narrowed after the credit was given is the write under test
	_, err := lux.SiteWorkspacesUpdateRevenueSettings(t.Context(),
		&siteapi.SiteUpdateRevenueSettingsInput{AttributionWindowDays: siteapi.NewOptAttributionWindowDays(1)},
		siteapi.SiteWorkspacesUpdateRevenueSettingsParams{WorkspaceID: lumen})
	require.NoError(t, err)
	followed := textFigures(t, env, fixtures.BroadcastLumenSmsFollowedID)
	assert.Equal(t, []int32{1}, resultCounts(followed))

	// test writes: the changed matcher is the write under test
	require.NoError(t, lux.SiteWorkspaceResultsUpdate(t.Context(), resultOf("Trial started", "Call Booked"),
		siteapi.SiteWorkspaceResultsUpdateParams{WorkspaceID: lumen, ResultID: id}))
	followedThen := textFigures(t, env, fixtures.BroadcastLumenSmsFollowedID)
	assert.Equal(t, []int32{0}, resultCounts(followedThen))
}

// A person's refusal of tracking removes the credits of their messages and keeps them from earning
// new ones.
func TestARefusalOfTrackingRemovesTheCredits(t *testing.T) {
	env := testhelper.Setup(t)
	addResultFor(t, env, fixtures.LumenOwnerLuxEmail, fixtures.LumenID, "Trial started", trialStarted)
	does(t, env, trialStarted)

	refuser := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.LumenID, apitokens.ScopeContactsWrite))
	// test writes: the refusal of tracking is the write whose reach-back is asserted
	_, err := testhelper.RecordTracking(t.Context(), refuser, externalapi.EngagementTrackingStateDenied, &externalapi.RecordEngagementTrackingInput{
		Channel: externalapi.EngagementTrackingChannelSMS, Destination: beaPhone,
	})
	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, jobs.TrackingWithdrawalArgs{})
	does(t, env, trialStarted)

	followed := textFigures(t, env, fixtures.BroadcastLumenSmsFollowedID)
	assert.Equal(t, []int32{0}, resultCounts(followed))
}

// The Workspace's default turned to no tracking is no refusal: the Events stay counted, and the
// rate, which is over tracked messages (ADR 0191), no longer holds them.
func TestADefaultTurnedToNoTrackingKeepsTheCountAndLeavesTheRate(t *testing.T) {
	env := testhelper.Setup(t)
	addResultFor(t, env, fixtures.LumenOwnerLuxEmail, fixtures.LumenID, "Trial started", trialStarted)
	does(t, env, trialStarted)

	// test writes: the default turned to no tracking is the write whose reach-back is asserted
	env.TurnTrackingDefaultOff(t, fixtures.LumenOwnerLuxEmail, fixtures.LumenID)

	got := textFigures(t, env, fixtures.BroadcastLumenSmsFollowedID)
	assert.Equal(t, []int32{1}, resultCounts(got))
	assert.Equal(t, []float32{0}, resultRates(got))
}

// Contact Erasure removes the credits of the person's Events.
func TestContactErasureRemovesTheCredits(t *testing.T) {
	env := testhelper.Setup(t)
	addResultFor(t, env, fixtures.LumenOwnerLuxEmail, fixtures.LumenID, "Trial started", trialStarted)
	does(t, env, trialStarted)

	eraseIn(t, env, fixtures.LumenID, fixtures.ContactLumenBeaID)

	followed := textFigures(t, env, fixtures.BroadcastLumenSmsFollowedID)
	assert.Equal(t, []int32{0}, resultCounts(followed))
}

// Contact Erasure removes the credit of a System Event it keeps, anonymized.
func TestContactErasureRemovesTheCreditOfASystemEventItAnonymizes(t *testing.T) {
	env := testhelper.Setup(t)
	// test writes: the Result on a System Event, whose credit the Erasure is to remove
	_, err := env.SiteActor(t, fixtures.LumenOwnerLuxEmail).SiteWorkspaceResultsCreate(t.Context(),
		&siteapi.SiteWorkspaceResultInput{Name: "Bot joined", Matcher: siteapi.ResultMatcherInput{
			Selection: siteapi.WorkspaceResultSelectionInput{OneOf: siteapi.NewWorkspaceResultSystemSelectionInputWorkspaceResultSelectionInputSum(siteapi.WorkspaceResultSystemSelectionInput{
				Kind: siteapi.WorkspaceResultSystemSelectionInputKindSystem, Action: siteapi.WorkspaceResultAction(systemevent.TelegramBound),
				Channels: []siteapi.ChannelStateChannel{},
			})},
		}}, siteapi.SiteWorkspaceResultsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.LumenID)})
	require.NoError(t, err)
	// test writes: the Binding's Event, whose credit the Erasure is to remove
	require.NoError(t, env.Bus.WithinTx(t.Context(), func(tx *ent.Client) error {
		return env.Bus.PublishIn(t.Context(), tx, &contactevents.BindingChange{
			Action: systemevent.TelegramBound, WorkspaceID: fixtures.LumenID, ContactID: fixtures.ContactLumenBeaID,
		})
	}))
	env.PerformEnqueuedJobs(t, jobs.ResultCreditEventArgs{})
	credited := textFigures(t, env, fixtures.BroadcastLumenSmsFollowedID)
	require.Equal(t, []int32{1}, resultCounts(credited))

	eraseIn(t, env, fixtures.LumenID, fixtures.ContactLumenBeaID)

	followed := textFigures(t, env, fixtures.BroadcastLumenSmsFollowedID)
	assert.Equal(t, []int32{0}, resultCounts(followed))
	kept := env.StoredEvents(t, systemevent.TelegramBound)
	require.NotEmpty(t, kept, "the Event is kept, anonymized")
}

// The last clicked message has its tracking withdrawn, and the credit goes to the good click before
// it: the Contact granted tracking by SMS, so the default turned to no tracking withdraws the email
// message alone.
func TestAWithdrawnLastClickLeavesTheCreditToTheEarlierOne(t *testing.T) {
	env := testhelper.Setup(t)
	addResultFor(t, env, "rita@revenue.test", fixtures.EmporiumID, "Trial started", trialStarted)
	email := env.Unscoped.Contact.GetX(t.Context(), fixtures.ContactClickerEmailAfterSmsID).Email.String()
	// test writes: the grant that keeps the SMS message tracked is what tells the two clicks apart
	_, err := testhelper.Module[*contacts.Intake](env).Import(t.Context(), env.DB.Scoped(fixtures.EmporiumID), contacts.ImportInput{
		Cause: events.Import(42),
		Rows: []contacts.IntakeInput{{
			Email: new(email), Phone: new("+14155557223"),
			EngagementTracking: engagementtracking.ContactObservations{SMS: &engagementtracking.Observation{State: engagementtracking.Granted}},
		}},
	})
	require.NoError(t, err)
	// test writes: the default turned to no tracking is the write that withdraws the email click
	env.TurnTrackingDefaultOff(t, "rita@revenue.test", fixtures.EmporiumID)

	// test writes: the Event whose credit is the subject
	env.ShopEmailEvents(t, fixtures.EmporiumID, []string{email}, trialStarted)
	env.PerformEnqueuedJobs(t, jobs.ResultCreditEventArgs{})

	broadcast, automation := emporiumCounts(t, env)
	assert.Equal(t, []int32{0}, broadcast, "the withdrawn email is the Broadcast's")
	assert.Equal(t, []int32{1}, automation, "the Automation's SMS, clicked before the email")
}

// An import of new Contacts, verified addresses included, asks for no credit, and a Tag applied to many is one job.
func TestBulkWorkQueuesNoJobForEachEvent(t *testing.T) {
	env := testhelper.Setup(t)
	acme := env.DB.Scoped(fixtures.AcmeID)
	// test writes: the import is the bulk write whose jobs are counted
	out, err := testhelper.Module[*contacts.Intake](env).Import(t.Context(), acme, contacts.ImportInput{
		Cause: events.Import(42),
		Rows: []contacts.IntakeInput{
			{Email: new("first@example.com"), EmailVerified: patch.Set(emailverifiedvia.Import), Tags: []string{"from-the-file"}},
			{Email: new("second@example.com"), EmailVerified: patch.Set(emailverifiedvia.Import), Tags: []string{"from-the-file"}},
		},
	})
	require.NoError(t, err)
	imported := env.JobsOf(t, jobs.ResultCreditEventArgs{}.Kind())
	ids := []int64{out.Items[0].Value.Contact.ID, out.Items[1].Value.Contact.ID}

	// test writes: the bulk Tag is the write whose jobs are counted
	require.NoError(t, testhelper.Module[*contacts.Module](env).ApplyTagToAll(t.Context(), acme, ids, "bulk"))

	assert.Empty(t, imported)
	tagged := lo.FilterMap(env.StoredEvents(t, systemevent.ContactTagged), func(e *ent.Event, _ int) (any, bool) {
		return float64(e.ID), e.Properties["tag"] == "bulk"
	})
	queued := lo.Map(env.JobsOf(t, jobs.ResultCreditEventArgs{}.Kind()), func(args map[string]any, _ int) any { return args["eventRowIds"] })
	require.NotEmpty(t, tagged)
	assert.Equal(t, []any{tagged}, queued, "one job, for both Events")
}

// linkResults is the count of each Result by clicked link, as the Broadcast's table of links shows
// them on the frontend.
func linkResults(t *testing.T, env *testhelper.TestEnv, owner string, workspaceID, broadcastID int64) map[string]map[siteapi.EntityID]int32 {
	t.Helper()
	res, err := env.SiteActor(t, owner).SiteBroadcastLinksList(t.Context(), siteapi.SiteBroadcastLinksListParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](workspaceID), BroadcastID: testhelper.EID[siteapi.EntityID](broadcastID),
	})
	require.NoError(t, err)
	return lo.SliceToMap(res.Items, func(l siteapi.SiteBroadcastLinkClicks) (string, map[siteapi.EntityID]int32) {
		return l.URL, lo.SliceToMap(l.Results, func(r siteapi.SiteBroadcastLinkResultCount) (siteapi.EntityID, int32) {
			return r.ResultID, r.Count
		})
	})
}

// A Contact who follows two links of one email: each Event goes to the link followed last before it,
// so over the links a Result adds up to its count of the Broadcast.
func TestTheTableOfLinksCountsEachResultByTheLinkFollowedLast(t *testing.T) {
	env := testhelper.Setup(t)
	trials := addResultFor(t, env, fixtures.OwnerJohnEmail, fixtures.AcmeID, "Trial started", trialStarted)
	calls := addResultFor(t, env, fixtures.OwnerJohnEmail, fixtures.AcmeID, "Call booked", "Call Booked")
	recount(t, env)
	clickEmail := func(url string) {
		link, err := env.Tracker.ClickURL(env.Tracked(t, fixtures.OutboundMessageTrackingSampleID), url)
		require.NoError(t, err)
		_, token, _ := strings.Cut(link, "/e/c/")
		resp := follow(t, env, paths.ClickEndpoint.Link(token).String(), browserUA)
		require.Equal(t, http.StatusFound, resp.Code)
	}
	// Recorded without working the Automations they start: the credit is the subject.
	happens := func(action string) {
		records(t, env, fixtures.AcmeID, externalapi.EventInput{
			SubjectID: externalapi.NewOptNilString("shopper-alice"), Email: externalapi.NewOptNilEmailAddress(aliceEmail), Action: action,
		})
		env.PerformEnqueuedJobs(t, jobs.ResultCreditEventArgs{})
	}

	clickEmail("https://dest.test/pricing")
	happens(trialStarted)
	clickEmail("https://dest.test/docs")
	happens(trialStarted)
	happens(trialStarted)
	happens("Call Booked")

	got := linkResults(t, env, fixtures.OwnerJohnEmail, fixtures.AcmeID, fixtures.BroadcastSentUntrackedID)
	assert.Equal(t, map[siteapi.EntityID]int32{trials: 1}, got["https://dest.test/pricing"])
	assert.Equal(t, map[siteapi.EntityID]int32{trials: 2, calls: 1}, got["https://dest.test/docs"])
	report, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteEmailBroadcastsGet(t.Context(), siteapi.SiteEmailBroadcastsGetParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), BroadcastID: testhelper.EID[siteapi.EntityID](fixtures.BroadcastSentUntrackedID),
	})
	require.NoError(t, err)
	whole := lo.SliceToMap(report.Stats.Results, func(f siteapi.WorkspaceResultNamedFigure) (siteapi.EntityID, int32) {
		return f.ResultID, f.Count
	})
	assert.EqualValues(t, 3, whole[trials])
	assert.EqualValues(t, 1, whole[calls])
}

// The table of links is the same on another Channel's report: a text's short link.
func TestTheTableOfLinksOfATextBroadcastCountsItsResults(t *testing.T) {
	env := testhelper.Setup(t)
	id := addResultFor(t, env, fixtures.LumenOwnerLuxEmail, fixtures.LumenID, "Trial started", trialStarted)
	recount(t, env)
	env.FollowShortLink(t, "lmn996201s1")

	does(t, env, trialStarted)

	got := linkResults(t, env, fixtures.LumenOwnerLuxEmail, fixtures.LumenID, fixtures.BroadcastLumenSmsFreshID)
	assert.Equal(t, []map[siteapi.EntityID]int32{{id: 1}}, lo.Values(got))
}

// An Event loaded as history is credited like any other where a click precedes it.
func TestAHistoryEventAfterAClickIsCredited(t *testing.T) {
	env := testhelper.Setup(t)
	addResultFor(t, env, fixtures.LumenOwnerLuxEmail, fixtures.LumenID, "Trial started", trialStarted)

	publishIn(events.WithCause(t.Context(), events.Backfill()), t, env, &events.CollectedEvent{
		WorkspaceID: fixtures.LumenID, ContactID: fixtures.ContactLumenBeaID, SubjectID: "shopper-history",
		Action: trialStarted, OccurredAt: env.FixturesNow().Add(-time.Hour),
	})
	env.PerformEnqueuedJobs(t, jobs.ResultCreditEventArgs{})

	followed := textFigures(t, env, fixtures.BroadcastLumenSmsFollowedID)
	assert.Equal(t, []int32{1}, resultCounts(followed))
}

// emporiumCounts is the count of each Result in the reports of Emporium's clicked Broadcast email
// and of its clicked Automation.
func emporiumCounts(t *testing.T, env *testhelper.TestEnv) (broadcast, automation []int32) {
	t.Helper()
	res, err := env.SiteActor(t, "rita@revenue.test").SiteEmailBroadcastsGet(t.Context(), siteapi.SiteEmailBroadcastsGetParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.EmporiumID), BroadcastID: testhelper.EID[siteapi.EntityID](fixtures.BroadcastEmporiumID),
	})
	require.NoError(t, err)
	report := automationReportOf(t, env, "rita@revenue.test", fixtures.EmporiumID, fixtures.AutomationEmporiumClicksID)
	return resultCounts(res.Stats.Results), lo.Map(report.WorkspaceResults, func(r siteapi.AutomationWorkspaceResult, _ int) int32 { return r.Count })
}
