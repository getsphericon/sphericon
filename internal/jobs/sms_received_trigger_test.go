package jobs_test

import (
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/automationrun"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// An Automation whose Trigger is sms.received enrolls the Contact whose text reached the Twilio
// number, a Contact known by its phone alone, and its steps see the words. Fixture: the Automation
// the fixtures trigger on sms.received, and the Contact whose phone sends the text.
func TestAnAutomationTriggeredByATextEnrollsItsSender(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	sms := env.AcmeTwilio(t)

	env.PostTwilioCallback(t, sms.Integration.HookUrl, sms.Account.AuthToken, url.Values{
		"MessageSid": {"SM0100"}, "AccountSid": {sms.Account.SID}, "From": {fixtures.ContactSmsReceivedTexterPhone},
		"To": {testhelper.TwilioNumber}, "Body": {"YES"},
	})
	onlyEnvelope(t, env, systemevent.SmsReceived)
	triggers := triggersOn(t, env, systemevent.SmsReceived)
	triggered := triggerContacts(triggers)
	require.Equal(t, []int64{fixtures.ContactSmsReceivedTexterID}, triggered)
	require.NoError(t, jobs.NewEvaluateTriggerWorker(env.Unscoped, testhelper.Module[*automations.StepExecution](env)).Work(ctx, job(triggers[0])))

	run, err := env.Unscoped.AutomationRun.Query().
		Where(automationrun.AutomationID(fixtures.AutomationOnSmsReceivedID), automationrun.ContactID(fixtures.ContactSmsReceivedTexterID)).
		Only(ctx)
	require.NoError(t, err)
	assert.Equal(t, systemevent.SmsReceived, *run.EventAction)
	assert.Equal(t, "YES", run.EventProperties["text"])
}
