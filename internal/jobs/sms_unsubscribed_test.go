package jobs_test

import (
	"fmt"
	"regexp"
	"strconv"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/automationrun"
	"github.com/getsphericon/sphericon/ent/broadcastrecipient"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/messaging/twilio/twiliotest"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/systemevent"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A new SMS opt-out of a Contact's number is the customer-facing sms.unsubscribed, as a Telegram
// stop is telegram.unsubscribed: Webhook endpoints, Rules and Automations learn of it.

// The opt-out reaches an endpoint that selects sms.unsubscribed with the public body: the Contact,
// and in its data how the person stopped and the number.
func TestAnSMSOptOutIsDeliveredToTheEndpointsThatSelectIt(t *testing.T) {
	env := testhelper.Setup(t)
	account := env.AcmeTwilio(t)
	textIn(t, env, account, "SM0401", fixtures.ContactTexterPhone, "STOP")

	env.PerformEnqueuedJobs(t, jobs.WebhookEventArgs{})

	d := deliveryTo(t, env, fixtures.WebhookAcmeSmsStopsID)
	assert.Equal(t, systemevent.SmsUnsubscribed, d.EventName)
	body := bodyOf(t, d)
	assert.Equal(t, systemevent.SmsUnsubscribed, body["type"])
	assert.Equal(t, testhelper.ID(fixtures.ContactTexterID), body["contactId"])
	data, ok := body["data"].(map[string]any)
	require.True(t, ok, "the body carries the Event's data")
	assert.Equal(t, events.UnsubscribedByKeyword, data["via"])
	assert.Equal(t, fixtures.ContactTexterPhone, data["phone"])
}

// An Automation may start on sms.unsubscribed: a STOP from a Contact's number enrolls the Contact,
// and its steps see how it stopped. Fixture: the Automation on sms.unsubscribed.
func TestAnAutomationTriggeredByAnSMSOptOutEnrollsItsContact(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	account := env.AcmeTwilio(t)
	textIn(t, env, account, "SM0402", fixtures.ContactTexterPhone, "STOP")
	onlyEnvelope(t, env, systemevent.SmsUnsubscribed)
	triggers := triggersOn(t, env, systemevent.SmsUnsubscribed)
	triggered := triggerContacts(triggers)
	require.Equal(t, []int64{fixtures.ContactTexterID}, triggered)

	require.NoError(t, jobs.NewEvaluateTriggerWorker(env.Unscoped, testhelper.Module[*automations.StepExecution](env)).Work(ctx, job(triggers[0])))

	run, err := env.Unscoped.AutomationRun.Query().
		Where(automationrun.AutomationID(fixtures.AutomationOnSmsUnsubscribedID), automationrun.ContactID(fixtures.ContactTexterID)).
		Only(ctx)
	require.NoError(t, err)
	assert.Equal(t, systemevent.SmsUnsubscribed, *run.EventAction)
	assert.Equal(t, events.UnsubscribedByKeyword, run.EventProperties["via"])
}

// unsubscribeTail is the unsubscribe link a text ends with, its token captured.
var unsubscribeTail = regexp.MustCompile(`/e/u/(\S+)$`)

// unsubscribeLink is the token of the unsubscribe link the only text Twilio got, sent to the
// number to, ends with.
func unsubscribeLink(t *testing.T, env *testhelper.TestEnv, to string) string {
	t.Helper()
	sent := env.Twilio.Messages()
	recipients := lo.Map(sent, func(m twiliotest.Message, _ int) string { return m.To })
	require.Equal(t, []string{to}, recipients)
	require.Regexp(t, unsubscribeTail, sent[0].Body, "the text ends with the unsubscribe link")
	return unsubscribeTail.FindStringSubmatch(sent[0].Body)[1]
}

// The unsubscribe link of a Broadcast's text names the Broadcast on the opt-out of the Contact it
// was sent to (ADR 0115), and the Broadcast counts the opt-out once. Lacuna's draft "Sale: ... Stop:
// <unsubscribe link>" goes to Bea, Textham's one number that can be texted.
func TestAnSMSBroadcastsLinkNamesTheBroadcastAndCountsOnce(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	env.LacunaTwilio(t)
	id := int64(fixtures.BroadcastLacunaSmsLinksID)
	// test writes: the send signs the unsubscribe token into Bea's text, naming the Broadcast and her message: only a send mints a token the link follows, so the text is not a fixture; the test then follows it and asserts the opt-out counts once
	sendErr := env.SendBroadcastThrough(t, testhelper.Module[*outboundmessages.Module](env), id)
	require.NoError(t, sendErr)
	token := unsubscribeLink(t, env, fixtures.ContactLacunaBeaPhone)

	// test writes: following the unsubscribe link is the operation under test: it must name the Broadcast on the opt-out and count it once
	err := env.SiteAnonymous(t).SitePublicUnsubscribesPerform(ctx, siteapi.SitePublicUnsubscribesPerformParams{Token: token})

	require.NoError(t, err)
	unsubscribed := env.QueuedMessages(t, systemevent.SmsUnsubscribed)
	unsubscribedIDs := lo.Map(unsubscribed, func(m testhelper.QueuedMessage, _ int) string { return fmt.Sprint(m.Data["contactId"]) })
	require.Equal(t, []string{strconv.Itoa(fixtures.ContactLacunaBeaID)}, unsubscribedIDs)
	data := unsubscribed[0].Data
	assert.Equal(t, strconv.FormatInt(id, 10), fmt.Sprint(data["broadcastId"]))
	assert.Equal(t, events.UnsubscribedByLink, data["via"])
	assert.NotContains(t, data, "automationId")
	text := env.Unscoped.OutboundMessage.Query().Where(outboundmessage.BroadcastID(id), outboundmessage.ContactID(fixtures.ContactLacunaBeaID)).OnlyX(ctx)
	attributions := queuedArgs[jobs.BroadcastUnsubscribeEventArgs](t, env, jobs.BroadcastUnsubscribeEventArgs{}.Kind())
	attributed := lo.Map(attributions, func(args jobs.BroadcastUnsubscribeEventArgs, _ int) int64 { return args.MessageID })
	require.Equal(t, []int64{text.ID}, attributed, "the public Event is no second attribution fact")
	env.PerformEnqueuedJobs(t, jobs.BroadcastUnsubscribeEventArgs{})
	counted := env.Unscoped.BroadcastRecipient.Query().Where(
		broadcastrecipient.BroadcastID(id), broadcastrecipient.ContactID(fixtures.ContactLacunaBeaID),
	).OnlyX(ctx)
	assert.NotNil(t, counted.UnsubscribedAt, "the Broadcast counts the opt-out")
}

// A number that moved to another Contact after its text went out is that Contact's opt-out when the
// link is followed, but names no Automation on it: the person who stopped received no text of it.
// The text's own attribution fact still counts the opt-out on the message (ADR 0115).
func TestAnSMSLinkOfANumberNowAnotherContactsNamesNoAutomation(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	env.AcmeTwilio(t)
	queueStep(t, env, fixtures.AutomationRunJobsSMSStopLinkConfirmedID)
	runSteps(t, env)
	token := unsubscribeLink(t, env, fixtures.ContactTexterConfirmedPhone)
	// test writes: the number moving to another Contact between the text and the click is the concurrent
	// change the link's resolution is checked against: the link names the number, not the Contact.
	env.Unscoped.Contact.UpdateOneID(fixtures.ContactTexterConfirmedID).ClearPhone().ExecX(ctx)
	// test writes: the other half of that move, the number arriving at the other Contact.
	env.Unscoped.Contact.UpdateOneID(fixtures.ContactTexterID).SetPhone(fixtures.ContactTexterConfirmedPhone).ExecX(ctx)

	// test writes: following the link after the number moved to another Contact is the operation under test: it opts out that Contact but names no Automation
	err := env.SiteAnonymous(t).SitePublicUnsubscribesPerform(ctx, siteapi.SitePublicUnsubscribesPerformParams{Token: token})

	require.NoError(t, err)
	unsubscribed := env.QueuedMessages(t, systemevent.SmsUnsubscribed)
	unsubscribedIDs := lo.Map(unsubscribed, func(m testhelper.QueuedMessage, _ int) string { return fmt.Sprint(m.Data["contactId"]) })
	require.Equal(t, []string{strconv.Itoa(fixtures.ContactTexterID)}, unsubscribedIDs, "the number's holder stopped")
	data := unsubscribed[0].Data
	assert.Equal(t, events.UnsubscribedByLink, data["via"])
	assert.NotContains(t, data, "automationId", "the holder received no text of the Automation")
	assert.NotContains(t, data, "broadcastId")
	text := env.Unscoped.OutboundMessage.Query().Where(outboundmessage.AutomationRunID(fixtures.AutomationRunJobsSMSStopLinkConfirmedID)).OnlyX(ctx)
	attributions := queuedArgs[jobs.BroadcastUnsubscribeEventArgs](t, env, jobs.BroadcastUnsubscribeEventArgs{}.Kind())
	attributed := lo.Map(attributions, func(args jobs.BroadcastUnsubscribeEventArgs, _ int) int64 { return args.MessageID })
	assert.Equal(t, []int64{text.ID}, attributed)
}
