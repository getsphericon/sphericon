package jobs_test

import (
	"fmt"
	"net/http"
	"testing"

	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/automationrun"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// The delivery reports of an SMS Broadcast's texts (ADR 0079): its figures count the texts
// reported delivered and undelivered, and an undelivered text can start an Automation.

// textOf is the text the Provider accepted for the number.
func textOf(t *testing.T, env *testhelper.TestEnv, number string) testhelper.Text {
	t.Helper()
	for _, m := range env.SMS.Texts() {
		if m.To == number {
			return m
		}
	}
	require.FailNowf(t, "no text", "the Provider received no text for %s", number)
	return testhelper.Text{}
}

// acceptedText is the text the Provider accepted for the number as the fixture message records it: the
// SID it was given, and the hook of the account it asked its delivery reports to be posted to.
func acceptedText(account testhelper.SMSSender, messageID int, number string) testhelper.Text {
	return testhelper.Text{ID: fmt.Sprintf("SM0000000000000000000000000%d", messageID), To: number, HookURL: account.HookURL}
}

func reportStatus(t *testing.T, env *testhelper.TestEnv, msg testhelper.Text, reported testhelper.TextReport) {
	t.Helper()
	res := env.ReportText(t, msg, reported)
	require.Equal(t, http.StatusOK, res.Code, res.Body.String())
}

// Lacuna's four confirmed phones are texted: Ada's text is delivered, Bea's undelivered, and Cyd's
// and Dot's get no final report.
func TestAnSMSBroadcastsDeliveredAndUndeliveredFiguresMatchTheReports(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	account := env.SMSSender(fixtures.IntegrationLacunaSmsID, fixtures.IntegrationLacunaSmsIngestKey)
	id := int64(fixtures.BroadcastLacunaSmsDeliveryID)

	adaText := acceptedText(account, fixtures.OutboundLacunaSmsDeliveryAdaID, fixtures.ContactLacunaAdaPhone)
	beaText := acceptedText(account, fixtures.OutboundLacunaSmsDeliveryBeaID, fixtures.ContactLacunaBeaPhone)

	reportStatus(t, env, adaText, testhelper.TextReport{})
	reportStatus(t, env, adaText, testhelper.TextDelivered)
	reportStatus(t, env, beaText, testhelper.TextUndelivered(integrationv1.FailureKind_FAILURE_KIND_AMBIGUOUS, "30003"))
	reportStatus(t, env, beaText, testhelper.TextDelivered)

	b := env.Unscoped.Broadcast.GetX(ctx, id)
	st, err := testhelper.Module[*broadcasts.Module](env).StatsFor(ctx, env.DB.Scoped(fixtures.LacunaID), b)
	require.NoError(t, err)
	assert.Equal(t, broadcasts.Stats{Channel: channels.SMS, Recipients: 4, Sent: 4, SingleZone: 4, Delivered: 1, Undelivered: 1}, counts(st[id]),
		"Cyd's and Dot's texts have no final report: they are neither")
	figures := st[id].Figures()
	assert.Equal(t, 1, *figures.Delivered)
	assert.Equal(t, 1, *figures.Undelivered)
	assert.Nil(t, figures.Bounced)
	assert.Nil(t, figures.Complained)
	assert.Nil(t, figures.Opened)
	assert.Nil(t, figures.DeliveryRate)

	// The SMS report's delivery rate is over the texts sent: one of the four is delivered.
	read, err := env.SiteActor(t, fixtures.LacunaOwnerLenaEmail).SiteSMSBroadcastsGet(ctx, siteapi.SiteSMSBroadcastsGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.LacunaID), BroadcastID: testhelper.EID[siteapi.EntityID](id)})
	require.NoError(t, err)
	assert.InDelta(t, 0.25, read.Stats.DeliveryRate, 1e-6)
}

// An Automation whose Trigger is sms.undelivered enrolls the Contact whose text the Provider could not
// deliver, and its steps see the error code. Fixture: Lacuna's Automation on sms.undelivered.
func TestAnAutomationTriggeredByAnUndeliveredTextEnrollsItsContact(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	account := env.SMSSender(fixtures.IntegrationLacunaSmsID, fixtures.IntegrationLacunaSmsIngestKey)
	text := acceptedText(account, fixtures.OutboundLacunaSmsDeliveryAdaID, fixtures.ContactLacunaAdaPhone)
	reportStatus(t, env, text, testhelper.TextUndelivered(integrationv1.FailureKind_FAILURE_KIND_CONTENT, "30007"))
	onlyEnvelope(t, env, systemevent.MessageUndelivered)
	triggers := triggersOn(t, env, systemevent.MessageUndelivered)
	triggered := triggerContacts(triggers)
	require.Equal(t, []int64{fixtures.ContactLacunaAdaID}, triggered)
	require.NoError(t, jobs.NewEvaluateTriggerWorker(env.Unscoped, testhelper.Module[*automations.StepExecution](env)).Work(ctx, job(triggers[0])))

	run, err := env.Unscoped.AutomationRun.Query().
		Where(automationrun.AutomationID(fixtures.AutomationLacunaOnSmsUndeliveredID), automationrun.ContactID(fixtures.ContactLacunaAdaID)).
		Only(ctx)
	require.NoError(t, err)
	assert.Equal(t, systemevent.MessageUndelivered, *run.EventAction)
	assert.Equal(t, "30007", run.EventProperties["errorCode"])
}

func TestALosingSMSDeliveryReportRemainsVisibleWithoutEnrollingTheContact(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	account := env.SMSSender(fixtures.IntegrationLacunaSmsID, fixtures.IntegrationLacunaSmsIngestKey)
	text := acceptedText(account, fixtures.OutboundLacunaSmsDeliveryAdaID, fixtures.ContactLacunaAdaPhone)
	reportStatus(t, env, text, testhelper.TextDelivered)
	reportStatus(t, env, text, testhelper.TextUndelivered(integrationv1.FailureKind_FAILURE_KIND_AMBIGUOUS, "30003"))

	env.QueuedOne(t, systemevent.MessageUndelivered, map[string]any{"contactId": fixtures.ContactLacunaAdaID})
	env.PerformEnqueuedJobs(t, jobs.EvaluateTriggerArgs{})
	assert.False(t, env.Unscoped.AutomationRun.Query().
		Where(automationrun.AutomationID(fixtures.AutomationLacunaOnSmsUndeliveredID), automationrun.ContactID(fixtures.ContactLacunaAdaID)).
		ExistX(ctx))
}
