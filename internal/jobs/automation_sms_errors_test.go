package jobs_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automationrun"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	entsuppression "github.com/getsphericon/sphericon/ent/suppression"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging/twilio/twiliotest"
	"github.com/getsphericon/sphericon/internal/kernel/channels"
	"github.com/getsphericon/sphericon/internal/kernel/holdreason"
	"github.com/getsphericon/sphericon/internal/kernel/skipreason"
	"github.com/getsphericon/sphericon/internal/kernel/systemevent"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// What Twilio answers at send time is sorted by whom it concerns (ADR 0079): the account, the rate,
// the number, a number that reaches no handset, or nothing anyone can tell. Twilio is the fake REST
// API, scripted to refuse.

// A refusal of the account (credentials Twilio no longer accepts, a suspended account) holds the
// Integration: the Enrollment waits at its step, the attention list names the Integration, and
// saving the Integration with working credentials lets the step send.
func TestATwilioAccountRefusalHoldsTheIntegrationUntilItIsSavedAgain(t *testing.T) {
	cases := map[string]func(t *testing.T, env *testhelper.TestEnv, account testhelper.TwilioAccount){
		"credentials refused": func(_ *testing.T, env *testhelper.TestEnv, account testhelper.TwilioAccount) {
			env.Twilio.RevokeAPIKey(account.Key)
		},
		"account not active": func(_ *testing.T, env *testhelper.TestEnv, _ testhelper.TwilioAccount) {
			env.Twilio.RefuseSends(twiliotest.AccountNotActive)
		},
	}
	for name, refuse := range cases {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			ctx := t.Context()
			account := env.ConnectTwilio(t) // revoking an API key needs an account connected with one
			automationID := smsAutomation(t, env, smsStep(account, "Hello"))
			confirmSMS(t, env, fixtures.ContactTexterPhone)
			runID := enrollVia(t, env, automationID, fixtures.ContactTexterID)
			mod := stepperAt(env, testhelper.Module[*outboundmessages.Module](env), passingClock())
			refuse(t, env, account)

			stepped := env.RunNextStep(t, mod)
			require.True(t, stepped)

			held := env.Unscoped.AutomationRun.GetX(ctx, runID)
			assert.Equal(t, automationrun.ProgressStateActive, held.ProgressState)
			heldJob := stepJob(t, env, runID, 0)
			queued := queuedSteps(t, env)
			assert.Equal(t, []map[string]any{heldJob}, queued, "the held step is asked again later")
			route, err := testhelper.Module[*outboundmessages.Module](env).Route(ctx, env.DB.Scoped(fixtures.AcmeID), "sms", new(testhelper.Key(account.Integration.ID)))
			require.NoError(t, err)
			assert.Equal(t, holdreason.ProviderRefused, route.Hold)
			attention := attentionOf(t, env)
			_, named := testhelper.AttentionItemAbout(attention, siteapi.AttentionKindIntegrationProviderRefused, testhelper.Key(account.Integration.ID))
			assert.True(t, named, "the attention list names the Integration")
			sentWhileHeld := env.QueuedMatching(t, systemevent.SmsSent, nil)
			assert.Empty(t, sentWhileHeld)

			env.Twilio.AcceptSends()
			saveTwilioKey(t, env, account, env.Twilio.AddAPIKey(account.Account))
			env.RunQueuedSteps(t, mod)

			done := env.Unscoped.AutomationRun.GetX(ctx, runID)
			assert.Equal(t, automationrun.ProgressStateCompleted, done.ProgressState)
			sent := env.QueuedOne(t, systemevent.SmsSent, nil)
			assert.Equal(t, fixtures.ContactTexterPhone, sent.Data["destination"])
		})
	}
}

// While the Integration is held, its steps do not ask Twilio even once Twilio would accept again:
// only saving the Integration lifts the hold, with the same credentials once the account works again.
func TestAHeldTwilioIntegrationSendsNothingUntilItIsSavedAgain(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	account := env.AcmeTwilio(t)
	runID := int64(fixtures.AutomationRunJobsSMSHelloConfirmedID)
	queueStep(t, env, runID)
	mod := stepperAt(env, testhelper.Module[*outboundmessages.Module](env), passingClock())
	env.Twilio.RefuseSends(twiliotest.AccountNotActive)
	stepped := env.RunNextStep(t, mod)
	require.True(t, stepped)
	env.Twilio.AcceptSends()

	stepped = env.RunNextStep(t, mod)
	require.True(t, stepped)

	inbox := env.Twilio.Messages()
	assert.Empty(t, inbox, "while held, the step does not ask Twilio")
	held := env.Unscoped.AutomationRun.GetX(ctx, runID)
	assert.Equal(t, automationrun.ProgressStateActive, held.ProgressState)

	saveTwilioKey(t, env, account, account.Key)
	env.RunQueuedSteps(t, mod)

	delivered := env.Twilio.Messages()
	assert.Equal(t, []string{fixtures.ContactTexterConfirmedPhone}, recipientsOf(delivered))
}

// saveTwilioKey saves the Integration with key, as an Owner fixing its credentials does.
func saveTwilioKey(t *testing.T, env *testhelper.TestEnv, account testhelper.TwilioAccount, key twiliotest.APIKey) {
	t.Helper()
	_, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteIntegrationsSaveCredentials(t.Context(), &siteapi.SiteSaveIntegrationCredentialsInput{Config: testhelper.SiteSaveTwilio(account.Account.SID, key.SID, key.Secret, testhelper.TwilioNumber)}, siteapi.SiteIntegrationsSaveCredentialsParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: account.Integration.ID})
	require.NoError(t, err)
}

// recipientsOf is the numbers the texts Twilio accepted went to, in order: the recipients' inbox.
func recipientsOf(inbox []twiliotest.Message) []string {
	return lo.Map(inbox, func(m twiliotest.Message, _ int) string { return m.To })
}

// textBodies is the body of each text Twilio accepted, in order.
func textBodies(inbox []twiliotest.Message) []string {
	return lo.Map(inbox, func(m twiliotest.Message, _ int) string { return m.Body })
}

// attentionOf is what needs attention in Acme, as its Owner reads it.
func attentionOf(t *testing.T, env *testhelper.TestEnv) []siteapi.SiteAttentionItem {
	t.Helper()
	res, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteAttentionGet(t.Context(), siteapi.SiteAttentionGetParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	require.NoError(t, err)
	list := res
	return list.Items
}

// A rate signal (a 429, a full queue) defers the send: the message is not failed, the step is asked
// again after the backoff and then sends.
func TestATwilioRateSignalDefersTheStepAndItSendsLater(t *testing.T) {
	for name, refusal := range map[string]twiliotest.Refusal{
		"too many requests": twiliotest.TooManyRequests, "queue full": twiliotest.QueueFull,
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			ctx := t.Context()
			env.AcmeTwilio(t)
			runID := int64(fixtures.AutomationRunJobsSMSHelloConfirmedID)
			queueStep(t, env, runID)
			mod := stepperWith(env, testhelper.Module[*outboundmessages.Module](env))
			env.Twilio.RefuseNextSend(refusal)
			before := time.Now()

			stepped := env.RunNextStep(t, mod)
			require.True(t, stepped)

			deferred := env.Unscoped.AutomationRun.GetX(ctx, runID)
			assert.Equal(t, automationrun.ProgressStateActive, deferred.ProgressState)
			recorded := env.Unscoped.OutboundMessage.Query().Where(outboundmessage.AutomationRunID(runID)).IDsX(ctx)
			assert.Empty(t, recorded, "nothing is recorded")
			textJob := stepJob(t, env, runID, 0)
			queued := queuedSteps(t, env)
			require.Equal(t, []map[string]any{textJob}, queued)
			jobs := env.JobRowsOf(t, automations.RunStepArgs{}.Kind())
			assert.GreaterOrEqual(t, jobs[0].ScheduledAt.Sub(before), outboundmessages.DeferralBackoff)

			env.RunQueuedSteps(t, mod)

			done := env.Unscoped.AutomationRun.GetX(ctx, runID)
			assert.Equal(t, automationrun.ProgressStateCompleted, done.ProgressState)
			inbox := env.Twilio.Messages()
			assert.Equal(t, []string{fixtures.ContactTexterConfirmedPhone}, recipientsOf(inbox), "the text went once, after the backoff")
			sent := env.QueuedOne(t, systemevent.SmsSent, nil)
			assert.Equal(t, fixtures.ContactTexterConfirmedPhone, sent.Data["destination"])
		})
	}
}

// A refusal of the number, or one that tells nothing of whom it concerns, fails that message with
// Twilio's words and code, suppresses nothing, and the Enrollment goes on to its next step.
func TestATwilioRefusalOfTheNumberFailsThatMessageAndTheRunGoesOn(t *testing.T) {
	cases := map[string]struct {
		refusal twiliotest.Refusal
		reason  string
	}{
		"invalid number":  {twiliotest.InvalidTo, "message_refused: Invalid 'To' Phone Number (error 21211)"},
		"an unknown code": {twiliotest.Unknown, "message_refused: Something Twilio does not explain (error 29999)"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			ctx := t.Context()
			env.AcmeTwilio(t)
			runID := int64(fixtures.AutomationRunJobsSMSHelloThenTagConfirmedID)
			queueStep(t, env, runID)
			env.Twilio.RefuseNextSend(tc.refusal)

			runSteps(t, env)

			msg := env.Unscoped.OutboundMessage.Query().Where(outboundmessage.AutomationRunID(runID)).OnlyX(ctx)
			assert.Equal(t, outboundmessage.DeliveryStateFailed, msg.DeliveryState)
			assert.Equal(t, tc.reason, lo.FromPtr(msg.Failure))
			run := env.Unscoped.AutomationRun.GetX(ctx, runID)
			assert.Equal(t, automationrun.ProgressStateCompleted, run.ProgressState, "the Enrollment goes on")
			inbox := env.Twilio.Messages()
			assert.Empty(t, inbox, "a refusal of the number is not retried, though Twilio would accept it now")
			suppressed := env.Unscoped.Suppression.Query().Where(entsuppression.WorkspaceID(fixtures.AcmeID), entsuppression.ChannelEQ(channels.SMS)).
				Select(entsuppression.FieldDestination).StringsX(ctx)
			assert.Empty(t, suppressed)
			sent := env.QueuedMatching(t, systemevent.SmsSent, nil)
			assert.Empty(t, sent)
		})
	}
}

// An alphanumeric sender ID is refused (21606) in a country that does not take sender IDs: that
// concerns the number it went to, not the account, so the message fails and the Integration keeps
// sending to the numbers it can reach.
func TestATwilioRefusalOfAnAlphanumericSenderFailsThatMessageOnly(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	account := env.AcmeTwilio(t)
	_, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteIntegrationsSaveCredentials(ctx, &siteapi.SiteSaveIntegrationCredentialsInput{Config: testhelper.SiteSaveTwilio(account.Account.SID, account.Key.SID, account.Key.Secret, "Acme Shop")}, siteapi.SiteIntegrationsSaveCredentialsParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: account.Integration.ID})
	require.NoError(t, err)

	runID := int64(fixtures.AutomationRunJobsSMSHelloConfirmedID)
	queueStep(t, env, runID)
	env.Twilio.RefuseNextSend(twiliotest.FromNotCapable)

	runSteps(t, env)

	msg := env.Unscoped.OutboundMessage.Query().Where(outboundmessage.AutomationRunID(runID)).OnlyX(ctx)
	assert.Equal(t, outboundmessage.DeliveryStateFailed, msg.DeliveryState)
	assert.Contains(t, lo.FromPtr(msg.Failure), "message_refused: ")
	assert.Contains(t, lo.FromPtr(msg.Failure), "(error 21606)")
	run := env.Unscoped.AutomationRun.GetX(ctx, runID)
	assert.Equal(t, automationrun.ProgressStateCompleted, run.ProgressState, "the Enrollment goes on")
	route, err := testhelper.Module[*outboundmessages.Module](env).Route(ctx, env.DB.Scoped(fixtures.AcmeID), "sms", new(testhelper.Key(account.Integration.ID)))
	require.NoError(t, err)
	assert.Empty(t, route.Hold, "the Integration is not held")
}

// A number Twilio says is no mobile number is suppressed on sms like a hard bounce: the message is
// Skipped as suppressed, the Enrollment goes on, and the next text to the number is skipped without
// asking Twilio.
func TestANumberTwilioSaysIsNoMobileNumberIsSuppressed(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	env.AcmeTwilio(t)
	runID := int64(fixtures.AutomationRunJobsSMSHelloAgainConfirmedID)
	queueStep(t, env, runID)
	env.Twilio.RefuseNextSend(twiliotest.NotMobile)

	runSteps(t, env)

	suppressed := env.Unscoped.Suppression.Query().Where(entsuppression.WorkspaceID(fixtures.AcmeID), entsuppression.ChannelEQ(channels.SMS)).OnlyX(ctx)
	assert.Equal(t, fixtures.ContactTexterConfirmedPhone, suppressed.Destination)
	assert.Equal(t, entsuppression.ReasonBounce, suppressed.Reason)
	assert.Equal(t, int64(fixtures.ContactTexterConfirmedID), lo.FromPtr(suppressed.ContactID))
	msgs := env.Unscoped.OutboundMessage.Query().Where(outboundmessage.AutomationRunID(runID)).
		Order(outboundmessage.ByID()).AllX(ctx)
	skipped := lo.Map(msgs, func(m *ent.OutboundMessage, _ int) string {
		return string(m.DeliveryState) + ": " + string(lo.FromPtr(m.SkippedReason))
	})
	suppressedSkip := string(outboundmessage.DeliveryStateSkipped) + ": " + string(skipreason.Suppressed)
	assert.Equal(t, []string{suppressedSkip, suppressedSkip}, skipped)
	inbox := env.Twilio.Messages()
	assert.Empty(t, inbox, "the second text never reached Twilio, though Twilio would accept it")
	run := env.Unscoped.AutomationRun.GetX(ctx, runID)
	assert.Equal(t, automationrun.ProgressStateCompleted, run.ProgressState)
}
