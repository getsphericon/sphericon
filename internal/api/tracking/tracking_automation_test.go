package tracking_test

import (
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// Automation emails are tracked like a Broadcast's: the token names the Outbound message and the
// Event carries the Automation (ADR 0053).

func automationReport(t *testing.T, env *testhelper.TestEnv, automationID int64) *siteapi.AutomationReport {
	t.Helper()
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	res, err := c.SiteAutomationReportsGet(t.Context(), siteapi.SiteAutomationReportsGetParams{
		WorkspaceID:  testhelper.EID[siteapi.EntityID](fixtures.AcmeID),
		AutomationID: testhelper.EID[siteapi.EntityID](automationID),
	})
	require.NoError(t, err)
	report := res
	return report
}

func automationEmailFigures(t *testing.T, report *siteapi.AutomationReport) siteapi.AutomationEmailFigures {
	t.Helper()
	email, ok := lo.Find(report.Channels, func(block siteapi.AutomationChannelFigures) bool {
		return block.OneOf.IsAutomationEmailFigures()
	})
	require.True(t, ok, "missing email report figures")
	return email.OneOf.AutomationEmailFigures
}

func TestAutomationOpensAndClicksAreEventsCarryingTheAutomation(t *testing.T) {
	env := testhelper.Setup(t)

	opened := trackingGet(t, env, openPath(t, env, fixtures.OutboundMessageAutomationTrackedID))
	assert.Equal(t, http.StatusOK, opened.Code)
	link, err := env.Tracker.ClickURL(env.Tracked(t, fixtures.OutboundMessageAutomationTrackedID), linkA)
	require.NoError(t, err)
	resp := trackingGet(t, env, strings.TrimPrefix(link, env.Tracker.Origin()))
	assert.Equal(t, http.StatusFound, resp.Code)
	assert.Equal(t, linkA, resp.Header().Get("Location"))

	opens := testhelper.Queued[*sendingevents.EmailEngagement](t, env, systemevent.EmailOpened)
	clicks := testhelper.Queued[*sendingevents.MessageClick](t, env, systemevent.MessageClicked)
	require.Equal(t, []int64{fixtures.OutboundMessageAutomationTrackedID}, lo.Map(opens, func(e *sendingevents.EmailEngagement, _ int) int64 {
		return e.OutboundMessageID
	}))
	require.Equal(t, []int64{fixtures.OutboundMessageAutomationTrackedID}, lo.Map(clicks, func(e *sendingevents.MessageClick, _ int) int64 {
		return e.OutboundMessageID
	}))
	assert.EqualValues(t, fixtures.AutomationWelcomeSeriesID, opens[0].AutomationID)
	assert.EqualValues(t, fixtures.AutomationWelcomeSeriesID, clicks[0].AutomationID)
	assert.Zero(t, opens[0].BroadcastID)
	assert.Zero(t, clicks[0].BroadcastID)
}

// The click Event of an Automation email names the version and the Step id that sent it (ADR 0191),
// as the Event resource shows them beside the Automation.
func TestAClickOfAnAutomationEmailNamesItsVersionAndStep(t *testing.T) {
	env := testhelper.Setup(t)
	hit(t, env, clickPathTo(t, env, fixtures.OutboundMessageAutomationTrackedID, linkA), personUA, personAddr)

	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	page, err := john.SiteEventsList(t.Context(), siteapi.SiteEventsListParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), Action: siteapi.NewOptString(systemevent.MessageClicked),
		ContactID: siteapi.NewOptEntityID(testhelper.EID[siteapi.EntityID](fixtures.ContactAliceID)),
	})
	require.NoError(t, err)

	require.NotEmpty(t, page.Items)
	click := page.Items[0].Properties.Value // the newest
	assert.JSONEq(t, strconv.FormatInt(fixtures.AutomationWelcomeSeriesID, 10), string(click[systemevent.AutomationIDProperty]))
	assert.JSONEq(t, `1`, string(click[systemevent.AutomationVersionProperty]), "the version by its number")
	assert.JSONEq(t, `"8cdd0b49-43f8-527f-8de5-aa77c9a36138"`, string(click[systemevent.AutomationStepIDProperty]), "the welcome email's Step")
}

// The first human open and click are stamped on the Automation's message (ADR 0053), once: a repeat
// leaves the stamp as it was, and a machine hit stamps nothing.
func TestAnAutomationMessageIsStampedOnceByAHumanHitAndNeverByAMachineOne(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	const id = fixtures.OutboundMessageAutomationTrackedID
	stamps := func() (opened, clicked *time.Time) {
		m := env.Unscoped.OutboundMessage.GetX(ctx, id)
		return m.OpenedAt, m.ClickedAt
	}

	hit(t, env, openPath(t, env, id), scannerUA, personAddr)
	hit(t, env, clickPathTo(t, env, id, linkA), scannerUA, personAddr)
	env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})
	opened, clicked := stamps()
	assert.Nil(t, opened, "a machine open stamps nothing")
	assert.Nil(t, clicked, "a machine click stamps nothing")

	hit(t, env, openPath(t, env, id), personUA, personAddr)
	hit(t, env, clickPathTo(t, env, id, linkA), personUA, personAddr)
	env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})
	opened, clicked = stamps()
	require.NotNil(t, opened, "a person's open stamps the message")
	require.NotNil(t, clicked, "a person's click stamps the message")

	hit(t, env, openPath(t, env, id), personUA, personAddr)
	hit(t, env, clickPathTo(t, env, id, linkB), personUA, personAddr)
	env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})
	again, clickedAgain := stamps()
	assert.True(t, opened.Equal(*again), "a second open leaves the stamp unchanged")
	assert.True(t, clicked.Equal(*clickedAgain), "a second click leaves the stamp unchanged")
}

func TestAutomationReportShowsOpensClicksAndTheLinkTable(t *testing.T) {
	env := testhelper.Setup(t)
	const id = fixtures.OutboundMessageAutomationTrackedID

	for range 2 {
		trackingGet(t, env, openPath(t, env, id))
	}
	for _, dest := range []string{linkA, linkA, linkB} {
		link, err := env.Tracker.ClickURL(env.Tracked(t, id), dest)
		require.NoError(t, err)
		trackingGet(t, env, strings.TrimPrefix(link, env.Tracker.Origin()))
	}
	// The mail of another Automation is not this one's figure.
	trackingGet(t, env, openPath(t, env, fixtures.OutboundMessageAutomationOnOpenID))

	report := automationReport(t, env, fixtures.AutomationWelcomeSeriesID)
	email := automationEmailFigures(t, report)
	assert.Equal(t, siteapi.FigureConfidenceLow, email.Opens.Confidence)
	assert.EqualValues(t, 2, email.Opens.Value)
	assert.EqualValues(t, 3, email.Clicks)
	links := map[string]int32{}
	for _, l := range report.Links {
		links[l.URL] = l.Clicks
	}
	assert.Equal(t, map[string]int32{linkA: 2, linkB: 1}, links)
}

// Every Event is kept (ADR 0215): an open 500 days old still counts in its Automation's report on
// /ui and /api, and neither says how long Events are kept.
func TestAnOpen500DaysOldCountsInItsAutomationsReport(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	clock.Set(env.FixturesNow())
	hit(t, env, openPath(t, env, fixtures.OutboundMessageAutomationTrackedID), personUA, personAddr)

	clock.Advance(500 * 24 * time.Hour)
	site := automationReport(t, env, fixtures.AutomationWelcomeSeriesID)
	external, err := env.ExternalScoped(t, apitokens.ScopeAutomationsRead).
		AutomationsReport(t.Context(), externalapi.AutomationsReportParams{AutomationID: testhelper.EID[externalapi.EntityID](fixtures.AutomationWelcomeSeriesID)})
	require.NoError(t, err)

	siteEmail := automationEmailFigures(t, site)
	externalEmail := externalAutomationEmailFigures(t, external)
	assert.Equal(t, int32(1), siteEmail.Opens.Value)
	assert.Equal(t, int32(1), externalEmail.Opens.Value)
	siteKeys, externalKeys := keysOf(t, site), keysOf(t, external)
	assert.NotContains(t, siteKeys, "eventsRetentionDays")
	assert.NotContains(t, externalKeys, "eventsRetentionDays")
}

func externalAutomationEmailFigures(t *testing.T, report *externalapi.AutomationReport) externalapi.AutomationEmailFigures {
	t.Helper()
	block, ok := lo.Find(report.Channels, func(block externalapi.AutomationChannelFigures) bool {
		return block.OneOf.IsAutomationEmailFigures()
	})
	require.True(t, ok, "missing email report figures")
	return block.OneOf.AutomationEmailFigures
}
