package jobs_test

import (
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"testing"

	"github.com/getsphericon/sphericon/internal/vocabulary/runstate"

	"github.com/getsphericon/sphericon/internal/domain/contacts/unsubscribes"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/unsubscribe"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/deliverystate"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/skipreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
	"github.com/getsphericon/sphericon/internal/vocabulary/unsubscribevia"
)

// The SMS send step (ADR 0081): a Contact whose phone has a Confirmation on sms gets the rendered
// text through the Twilio account the step names; a Contact with no phone, no Confirmation or an
// SMS opt-out is skipped with its reason and the sequence goes on. Twilio is the fake REST API.

// confirmSMSIn records the Confirmation an API client of the fixture Workspace ws asserts for the number.
func confirmSMSIn(t *testing.T, env *testhelper.TestEnv, ws int64, number string) {
	t.Helper()
	client := env.ExternalWithToken(t, env.ScopedBearerFor(t, ws, apitokens.ScopeContactsWrite))
	// test writes: the Confirmation an API client records for the number is its consent, and it lands after an Erasure removed the number's earlier one, so no fixture can hold it
	_, err := client.ConfirmationsCreate(t.Context(), &externalapi.CreateConfirmationInput{
		Channel: externalapi.ConsentChannelSMS, Destination: number,
		Wording: "Yes, text me offers from Acme. Reply STOP to opt out.", Source: "checkout form", Brand: "Acme",
	}, externalapi.ConfirmationsCreateParams{})
	require.NoError(t, err)
}

func TestAnSMSStepSendsTheRenderedTextToTheConfirmedPhone(t *testing.T) {
	env := testhelper.Setup(t)
	account := env.AcmeTwilio(t)
	automationID := int64(fixtures.AutomationJobsSMSRenderedID)
	runID := int64(fixtures.AutomationRunJobsSMSRenderedConfirmedID)
	queueStep(t, env, runID)

	runSteps(t, env)

	sent := env.Twilio.Messages()
	textedTo := recipientsOf(sent)
	require.Equal(t, []string{fixtures.ContactTexterConfirmedPhone}, textedTo)
	assert.Equal(t, account.Account.SID, sent[0].Account)
	assert.Equal(t, testhelper.TwilioNumber, sent[0].From)
	assert.Equal(t, "Hi Tessa & co, your cart <is> waiting", sent[0].Body, "plain text: nothing is escaped")
	assert.Equal(t, account.Integration.HookURL, sent[0].StatusCallback, "every send asks for its delivery reports at the hook")
	run := env.Unscoped.AutomationRun.GetX(t.Context(), runID)
	assert.Equal(t, runstate.ProgressStateCompleted, run.ProgressState)
	msg := env.Unscoped.OutboundMessage.Query().Where(outboundmessage.AutomationRunID(runID)).OnlyX(t.Context())
	assert.Equal(t, deliverystate.Sent, msg.DeliveryState)
	assert.Equal(t, channels.SMS, msg.Channel)
	assert.Equal(t, fixtures.ContactTexterConfirmedPhone, msg.Destination)
	assert.Equal(t, sent[0].SID, lo.FromPtr(msg.ProviderMessageID), "Twilio's SID is the provider reference")
	env.QueuedOne(t, systemevent.MessageSent, map[string]any{
		"contactId": fixtures.ContactTexterConfirmedID, "automationId": automationID, "destination": fixtures.ContactTexterConfirmedPhone,
		"integrationId": account.Integration.ID, "outboundMessageId": msg.ID, "enrollmentId": runID,
	})
	row := env.Unscoped.Event.Query().Where(event.Action(systemevent.MessageSent), event.ContactID(fixtures.ContactTexterConfirmedID)).OnlyX(t.Context())
	assert.Equal(t, msg.AutomationVersionID, row.AutomationVersionID)
	assert.Equal(t, msg.AutomationStepID, row.AutomationStepID)
}

func TestAnSMSStepThroughAMessagingServiceSendsFromTheService(t *testing.T) {
	env := testhelper.Setup(t)
	account := env.JcSmsServiceTwilio(t)
	automationID := int64(fixtures.AutomationJcSmsHelloServiceID)
	standingOn(t, env, automationID, fixtures.ContactJcSmsTessID)

	runSteps(t, env)

	sent := env.Twilio.Messages()
	textedTo := recipientsOf(sent)
	require.Equal(t, []string{fixtures.ContactJcSmsTessPhone}, textedTo)
	assert.Equal(t, testhelper.JcSmsMessagingServiceSID, sent[0].MessagingServiceSID)
	assert.Empty(t, sent[0].From)
	assert.Equal(t, account.Integration.HookURL, sent[0].StatusCallback)
}

// An SMS step then a tag step (AutomationJobsSMSHiThenTag): a Contact with no phone (Bob), one whose
// phone has no Confirmation (ContactTexter) and one that opted out of every SMS
// (ContactTexterOptedOut) each have an Enrollment there.
func TestAnSMSStepSkipsAContactItCannotTextAndMovesOn(t *testing.T) {
	cases := map[string]struct {
		run    int64
		reason skipreason.Reason
	}{
		"no phone":        {run: fixtures.AutomationRunJobsSMSHiThenTagBobID, reason: skipreason.NoDestination},
		"no Confirmation": {run: fixtures.AutomationRunJobsSMSHiThenTagTexterID, reason: skipreason.Unconfirmed},
		"an SMS opt-out":  {run: fixtures.AutomationRunJobsSMSHiThenTagOptedOutID, reason: skipreason.UnsubscribedEverything},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			env.AcmeTwilio(t)
			runID := tc.run
			queueStep(t, env, runID)

			runSteps(t, env)

			sent := env.Twilio.Messages()
			assert.Empty(t, sent)
			run := env.Unscoped.AutomationRun.GetX(t.Context(), runID)
			assert.Equal(t, runstate.ProgressStateCompleted, run.ProgressState, "the Enrollment moves on")
			skipped := env.Unscoped.OutboundMessage.Query().Where(outboundmessage.AutomationRunID(runID)).OnlyX(t.Context())
			assert.Equal(t, deliverystate.Skipped, skipped.DeliveryState)
			assert.Equal(t, channels.SMS, skipped.Channel)
			assert.Equal(t, tc.reason, lo.FromPtr(skipped.SkippedReason))
			smsSent := env.QueuedMatching(t, systemevent.MessageSent, nil)
			assert.Empty(t, smsSent)
		})
	}
}

func TestAMixedSequenceSendsTheEmailsAndRecordsTheSMSSkipForAContactWithNoPhone(t *testing.T) {
	env := testhelper.Setup(t)
	env.AcmeTwilio(t)
	runID := int64(fixtures.AutomationRunJobsSMSBetweenEmailsBobID)
	queueStep(t, env, runID)

	runSteps(t, env)

	mails := env.CustomerMail.Messages()
	subjects := lo.Map(mails, func(m messaging.EmailMessage, _ int) string { return m.Subject })
	assert.Equal(t, []string{"First", "Last"}, subjects)
	texts := env.Twilio.Messages()
	assert.Empty(t, texts)
	run := env.Unscoped.AutomationRun.GetX(t.Context(), runID)
	assert.Equal(t, runstate.ProgressStateCompleted, run.ProgressState)
	skipped := env.Unscoped.OutboundMessage.Query().Where(outboundmessage.AutomationRunID(runID), outboundmessage.DeliveryStateEQ(deliverystate.Skipped)).OnlyX(t.Context())
	assert.Equal(t, skipreason.NoDestination, lo.FromPtr(skipped.SkippedReason))
	smsStep := env.StepIDAt(t, runID, 1)
	assert.Equal(t, smsStep, lo.FromPtr(skipped.AutomationStepID))
}

// The unsubscribe link of a text is the number's Channel-wide opt-out (ADR 0077): a person who
// stops one Automation's texts stops every SMS of the Workspace, as a STOP does.
func TestTheSMSUnsubscribeLinkOptsTheNumberOutOfEverySMS(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	env.AcmeTwilio(t)
	queueStep(t, env, fixtures.AutomationRunJobsSMSStopLinkConfirmedID)
	runSteps(t, env)
	sent := env.Twilio.Messages()
	textedTo := recipientsOf(sent)
	require.Equal(t, []string{fixtures.ContactTexterConfirmedPhone}, textedTo)
	stopLink := regexp.MustCompile(`^Stop: \S+/e/u/(\S+)$`)
	require.Regexp(t, stopLink, sent[0].Body, "the text carries the unsubscribe link, appended to nothing")
	token := stopLink.FindStringSubmatch(sent[0].Body)[1]

	// test writes: the recipient following the unsubscribe link is the operation under test: the test asserts the number's opt-out of every SMS of the Workspace
	_, err := env.SiteAnonymous(t).SitePublicPreferencesCreateOptOut(ctx, &siteapi.SitePreferenceOptOutInput{}, siteapi.SitePublicPreferencesCreateOptOutParams{Token: token})

	require.NoError(t, err)
	// The number's opt-out of SMS Broadcasts (UnsubscribeTexterConfirmedBroadcasts) stays beside it.
	optOut := env.Unscoped.Unsubscribe.Query().Where(unsubscribe.DestinationEQ(fixtures.ContactTexterConfirmedPhone),
		unsubscribes.FromSource(sendingsource.Everything())).OnlyX(ctx)
	assert.Equal(t, channels.SMS, optOut.Channel)
	assert.Equal(t, unsubscribevia.Link, lo.FromPtr(optOut.Via))
	dec, err := eligibility.New().Check(ctx, env.DB.Scoped(fixtures.AcmeID), eligibility.CheckInput{Channel: channels.SMS, Destination: fixtures.ContactTexterConfirmedPhone, Mode: eligibility.Marketing(sendingsource.Broadcasts())})
	require.NoError(t, err)
	assert.Equal(t, skipreason.UnsubscribedEverything, dec.Reason, "a Broadcast's text does not go either")
	// The link of a received text attributes the opt-out to its Automation (ADR 0115), which the
	// link itself does not name: an SMS link is for everything.
	run := env.Unscoped.AutomationRun.GetX(ctx, fixtures.AutomationRunJobsSMSStopLinkConfirmedID)
	unsubscribed := env.QueuedMessages(t, systemevent.SmsUnsubscribed)
	unsubscribedContacts := lo.Map(unsubscribed, func(m testhelper.QueuedMessage, _ int) string { return fmt.Sprint(m.Data["contactId"]) })
	require.Equal(t, []string{strconv.Itoa(fixtures.ContactTexterConfirmedID)}, unsubscribedContacts)
	data := unsubscribed[0].Data
	assert.Equal(t, fixtures.ContactTexterConfirmedPhone, data["phone"])
	assert.Equal(t, events.UnsubscribedByLink, data["via"])
	assert.Equal(t, strconv.FormatInt(run.AutomationID, 10), fmt.Sprint(data["automationId"]))
	assert.NotContains(t, data, "broadcastId")
	text := env.Unscoped.OutboundMessage.Query().Where(outboundmessage.AutomationRunID(fixtures.AutomationRunJobsSMSStopLinkConfirmedID)).OnlyX(ctx)
	attributions := queuedArgs[jobs.BroadcastUnsubscribeEventArgs](t, env, jobs.BroadcastUnsubscribeEventArgs{}.Kind())
	attributed := lo.Map(attributions, func(args jobs.BroadcastUnsubscribeEventArgs, _ int) int64 { return args.MessageID })
	assert.Equal(t, []int64{text.ID}, attributed, "the public Event is no second attribution fact")
}

// A real SMS link opens the Preference page for the number, with a Channel-wide first action.
func TestTheSMSUnsubscribeLinkTellsThePageItIsAText(t *testing.T) {
	env := testhelper.Setup(t)
	env.AcmeTwilio(t)
	queueStep(t, env, fixtures.AutomationRunJobsSMSStopLinkConfirmedID)
	runSteps(t, env)
	sent := env.Twilio.Messages()
	textedTo := recipientsOf(sent)
	require.Equal(t, []string{fixtures.ContactTexterConfirmedPhone}, textedTo)
	link := regexp.MustCompile(`/e/u/\S+$`).FindString(sent[0].Body)
	require.NotEmpty(t, link)

	opened := follow(t, env, link, browserUA)

	require.Equal(t, http.StatusSeeOther, opened.Code)
	landing, err := url.Parse(opened.Header().Get("Location"))
	require.NoError(t, err)
	assert.Equal(t, "/preferences", landing.Path)
	page, err := env.SiteAnonymous(t).SitePublicPreferencesRead(t.Context(), siteapi.SitePublicPreferencesReadParams{Token: landing.Query().Get("token")})
	require.NoError(t, err)
	assert.Equal(t, siteapi.NewOptSitePreferenceChannel(siteapi.SitePreferenceChannelSMS), page.Channel)
	digits := fixtures.ContactTexterConfirmedPhone[len(fixtures.ContactTexterConfirmedPhone)-2:]
	assert.Equal(t, siteapi.NewOptSiteMaskedDestination(siteapi.SiteMaskedDestination{Label: digits}), page.Destination)
	assert.Equal(t, siteapi.NewOptSendingSource(siteapi.SendingSource{Kind: siteapi.SendingSourceKindEverything}), page.FirstAction)
}

// Send-eligibility is read when each text goes (ADR 0077): a STOP that arrives after an
// Enrollment's first text is honoured for its second.
func TestASTOPBetweenTwoTextsOfAnEnrollmentSkipsTheSecond(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	account := env.AcmeTwilio(t)
	runID := int64(fixtures.AutomationRunJobsSMSFirstSecondConfirmedID)
	queueStep(t, env, runID)
	stepper := stepperAt(env, testhelper.Module[*outboundmessages.Module](env), passingClock())
	stepped := env.RunNextStep(t, stepper)
	require.True(t, stepped)
	first := textBodies(env.Twilio.Messages())
	require.Equal(t, []string{"First"}, first)

	stopped := env.PostTwilioCallback(t, account.Integration.HookURL, account.Account.AuthToken, url.Values{
		"MessageSid": {"SM0201"}, "AccountSid": {account.Account.SID}, "From": {fixtures.ContactTexterConfirmedPhone},
		"To": {testhelper.TwilioNumber}, "Body": {"STOP"}, "NumMedia": {"0"}, "SmsStatus": {"received"},
	})
	require.Equal(t, http.StatusOK, stopped.Code, stopped.Body.String())
	env.RunQueuedSteps(t, stepper)

	sent := textBodies(env.Twilio.Messages())
	assert.Equal(t, []string{"First"}, sent, "only the text before the STOP went out")
	run := env.Unscoped.AutomationRun.GetX(ctx, runID)
	assert.Equal(t, runstate.ProgressStateCompleted, run.ProgressState)
	second := env.Unscoped.OutboundMessage.Query().Where(outboundmessage.AutomationRunID(runID), outboundmessage.DeliveryStateEQ(deliverystate.Skipped)).OnlyX(ctx)
	secondStep := env.StepIDAt(t, runID, 1)
	assert.Equal(t, secondStep, lo.FromPtr(second.AutomationStepID))
	assert.Equal(t, skipreason.UnsubscribedEverything, lo.FromPtr(second.SkippedReason))
}
