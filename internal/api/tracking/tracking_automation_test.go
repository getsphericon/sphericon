package tracking_test

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/sending/linkclick"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/reportday"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// Automation emails are tracked like a Broadcast's: the token names the Outbound message and the
// Event carries the Automation (ADR 0053).

// automationReport is the Automation's report of the last 30 days, as its module computes it.
func automationReport(t *testing.T, env *testhelper.TestEnv, workspaceID, automationID int64) *automations.Report {
	t.Helper()
	report, err := testhelper.Module[*automations.Reports](env).ReportOf(t.Context(), scoped.New(env.DB, workspaceID), automationID,
		automations.ReportInput{Period: reportday.Last(30)})
	require.NoError(t, err)
	return &report
}

func automationEmailFigures(t *testing.T, report *automations.Report) automations.ChannelFigures {
	t.Helper()
	email, ok := lo.Find(report.Channels, func(block automations.ChannelFigures) bool {
		return block.Channel == channels.Email
	})
	require.True(t, ok, "missing email report figures")
	return email
}

func TestAnAutomationOpenIsAnEventCarryingTheAutomation(t *testing.T) {
	env := testhelper.Setup(t)
	pixel := openPath(t, env, fixtures.OutboundMessageAutomationTrackedID)

	opened := trackingGet(t, env, pixel)

	assert.Equal(t, http.StatusOK, opened.Code)
	opens := testhelper.Queued[*sendingevents.EmailEngagement](t, env, systemevent.EmailOpened)
	messageIDs := lo.Map(opens, func(e *sendingevents.EmailEngagement, _ int) int64 { return e.OutboundMessageID })
	require.Equal(t, []int64{fixtures.OutboundMessageAutomationTrackedID}, messageIDs)
	assert.EqualValues(t, fixtures.AutomationWelcomeSeriesID, opens[0].AutomationID)
	assert.Zero(t, opens[0].BroadcastID)
}

func TestAnAutomationClickIsAnEventCarryingTheAutomation(t *testing.T) {
	env := testhelper.Setup(t)
	click := clickPathTo(t, env, fixtures.OutboundMessageAutomationTrackedID, linkA)

	followed := trackingGet(t, env, click)

	assert.Equal(t, http.StatusFound, followed.Code)
	assert.Equal(t, linkA, followed.Header().Get("Location"))
	clicks := testhelper.Queued[*sendingevents.MessageClick](t, env, systemevent.MessageClicked)
	messageIDs := lo.Map(clicks, func(e *sendingevents.MessageClick, _ int) int64 { return e.OutboundMessageID })
	require.Equal(t, []int64{fixtures.OutboundMessageAutomationTrackedID}, messageIDs)
	assert.EqualValues(t, fixtures.AutomationWelcomeSeriesID, clicks[0].AutomationID)
	assert.Zero(t, clicks[0].BroadcastID)
}

// The click Event of an Automation email names the version and the Step id that sent it (ADR 0191).
func TestAClickOfAnAutomationEmailNamesItsVersionAndStep(t *testing.T) {
	env := testhelper.Setup(t)
	path := clickPathTo(t, env, fixtures.OutboundMessageAutomationTrackedID, linkA)

	hit(t, env, path, personUA, personAddr)

	click, err := env.Unscoped.Event.Query().Where(event.Action(systemevent.MessageClicked), event.ContactID(fixtures.ContactAliceID)).
		Order(ent.Desc(event.FieldID)).First(t.Context())
	require.NoError(t, err)
	properties := testhelper.Document(t, click.Properties)
	var got map[string]json.RawMessage
	require.NoError(t, json.Unmarshal([]byte(properties), &got))
	automationID := testhelper.JSONValue[int64](t, got[systemevent.AutomationIDProperty])
	version := testhelper.JSONValue[int64](t, got[systemevent.AutomationVersionProperty])
	step := testhelper.JSONValue[string](t, got[systemevent.AutomationStepIDProperty])
	assert.Equal(t, int64(fixtures.AutomationWelcomeSeriesID), automationID)
	assert.Equal(t, int64(1), version, "the version by its number")
	assert.Equal(t, "8cdd0b49-43f8-527f-8de5-aa77c9a36138", step, "the welcome email's Step")
}

// stampsOf is when the Automation message was first opened and clicked, once the projection ran.
func stampsOf(t *testing.T, env *testhelper.TestEnv, messageID int64) (opened, clicked *time.Time) {
	t.Helper()
	env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})
	m := env.Unscoped.OutboundMessage.GetX(t.Context(), messageID)
	return m.OpenedAt, m.ClickedAt
}

// A machine hit stamps nothing (ADR 0053).
func TestAMachineOpenStampsNoAutomationMessage(t *testing.T) {
	env := testhelper.Setup(t)
	pixel := openPath(t, env, fixtures.OutboundMessageAutomationTrackedID)

	hit(t, env, pixel, scannerUA, personAddr)

	opened, _ := stampsOf(t, env, fixtures.OutboundMessageAutomationTrackedID)
	assert.Nil(t, opened)
}

func TestAMachineClickStampsNoAutomationMessage(t *testing.T) {
	env := testhelper.Setup(t)
	path := clickPathTo(t, env, fixtures.OutboundMessageAutomationTrackedID, linkA)

	hit(t, env, path, scannerUA, personAddr)

	_, clicked := stampsOf(t, env, fixtures.OutboundMessageAutomationTrackedID)
	assert.Nil(t, clicked)
}

// stampedAt is when the rows of the stamped Automation message say it was opened and clicked.
var stampedAt = time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)

// The first human open and click are stamped on the Automation's message (ADR 0053), once: a hit
// on a message already stamped leaves the stamp.
func TestAnAutomationMessageIsStampedOnceByAHumanOpen(t *testing.T) {
	env := testhelper.Setup(t)
	pixel := openPath(t, env, fixtures.OutboundMessageEngagedStampedID)

	hit(t, env, pixel, personUA, personAddr)

	opened, _ := stampsOf(t, env, fixtures.OutboundMessageEngagedStampedID)
	require.NotNil(t, opened)
	assert.True(t, stampedAt.Equal(*opened), "a second open leaves the stamp unchanged")
}

func TestAnAutomationMessageIsStampedOnceByAHumanClick(t *testing.T) {
	env := testhelper.Setup(t)
	link := clickPathTo(t, env, fixtures.OutboundMessageEngagedStampedID, linkB)

	hit(t, env, link, personUA, personAddr)

	_, clicked := stampsOf(t, env, fixtures.OutboundMessageEngagedStampedID)
	require.NotNil(t, clicked)
	assert.True(t, stampedAt.Equal(*clicked), "a second click leaves the stamp unchanged")
}

// The report counts every open and click of the Automation, and lists its links; the mail of
// another Automation is not its figure. Two opens and a click of each link are rows.
func TestAutomationReportShowsOpensClicksAndTheLinkTable(t *testing.T) {
	env := testhelper.Setup(t)
	link := clickPathTo(t, env, fixtures.OutboundMessageEngagedWelcomedID, linkA)

	trackingGet(t, env, link)

	report := automationReport(t, env, fixtures.EngagedID, fixtures.AutomationEngagedWelcomedID)
	email := automationEmailFigures(t, report)
	links := lo.SliceToMap(report.Links, func(l linkclick.Clicks) (string, int) { return l.URL, l.Clicks })
	assert.Equal(t, 2, email.Opens)
	assert.Equal(t, 3, email.Clicks)
	assert.Equal(t, map[string]int{linkA: 2, linkB: 1}, links)
}

// Every Event is kept (ADR 0215): an open 500 days old still counts in its Automation's report.
func TestAnOpen500DaysOldCountsInItsAutomationsReport(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	clock.Set(env.FixturesNow())
	pixel := openPath(t, env, fixtures.OutboundMessageAutomationTrackedID)

	hit(t, env, pixel, personUA, personAddr)

	clock.Advance(500 * 24 * time.Hour)
	email := automationEmailFigures(t, automationReport(t, env, fixtures.AcmeID, fixtures.AutomationWelcomeSeriesID))
	assert.Equal(t, 1, email.Opens)
}
