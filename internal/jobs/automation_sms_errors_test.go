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
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging/twilio/twiliotest"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/holdreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/skipreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// What Twilio answers at send time is sorted by whom it concerns (ADR 0079): the account, the rate,
// the number, a number that reaches no handset, or nothing anyone can tell. Twilio is the fake REST
// API, scripted to refuse.

// A refusal of the account (credentials Twilio no longer accepts, a suspended account) holds the
// Integration: the Enrollment waits at its step, the attention list names the Integration, and
// its owner's repair lets the step send: new credentials on its Connection, or a save of the Integration once the
// account works again.
func TestATwilioAccountRefusalHoldsTheIntegrationUntilItsOwnerRepairsIt(t *testing.T) {
	type step func(t *testing.T, env *testhelper.TestEnv, account testhelper.TwilioAccount)
	cases := map[string]struct{ refuse, repair step }{
		"credentials refused": {
			refuse: func(_ *testing.T, env *testhelper.TestEnv, account testhelper.TwilioAccount) {
				env.Twilio.RevokeAPIKey(account.Key)
			},
			repair: replaceJcSmsKey,
		},
		"account not active": {
			refuse: func(_ *testing.T, env *testhelper.TestEnv, _ testhelper.TwilioAccount) {
				env.Twilio.RefuseSends(twiliotest.AccountNotActive)
			},
			repair: func(t *testing.T, env *testhelper.TestEnv, _ testhelper.TwilioAccount) {
				t.Helper()
				env.Twilio.AcceptSends()
				saveJcSmsKeySender(t, env)
			},
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			ctx := t.Context()
			// IntegrationJcSmsKey calls Twilio with its Connection's API key, which a refusal of credentials revokes.
			account := env.JcSmsKeyTwilio(t)
			automationID := int64(fixtures.AutomationJbSmsHelloID)
			runID := standingOn(t, env, automationID, fixtures.ContactJcSmsTessID)
			mod := stepperAt(env, testhelper.Module[*outboundmessages.Module](env), passingClock())
			c.refuse(t, env, account)

			stepped := env.RunNextStep(t, mod)
			require.True(t, stepped)

			held := env.Unscoped.AutomationRun.GetX(ctx, runID)
			assert.Equal(t, automationrun.ProgressStateActive, held.ProgressState)
			heldJob := stepJob(t, env, runID, 0)
			queued := queuedSteps(t, env)
			assert.Equal(t, []map[string]any{heldJob}, queued, "the held step is asked again later")
			route, err := testhelper.Module[*outboundmessages.Module](env).Route(ctx, env.DB.Scoped(fixtures.JcSmsID), "sms", new(testhelper.Key(account.Integration.ID)))
			require.NoError(t, err)
			assert.Equal(t, holdreason.ProviderRefused, route.Hold)
			attention := attentionOf(t, env, fixtures.JcSmsOwnerEmail, fixtures.JcSmsID)
			_, named := testhelper.AttentionItemAbout(attention, siteapi.AttentionKindIntegrationProviderRefused, testhelper.Key(account.Integration.ID))
			assert.True(t, named, "the attention list names the Integration")
			sentWhileHeld := env.QueuedMatching(t, systemevent.MessageSent, nil)
			assert.Empty(t, sentWhileHeld)

			// test writes: the owner's repair is the change under test: it lifts the hold, and the held step sends.
			c.repair(t, env, account)
			env.RunQueuedSteps(t, mod)

			done := env.Unscoped.AutomationRun.GetX(ctx, runID)
			assert.Equal(t, automationrun.ProgressStateCompleted, done.ProgressState)
			sent := env.QueuedOne(t, systemevent.MessageSent, nil)
			assert.Equal(t, fixtures.ContactJcSmsTessPhone, sent.Data["destination"])
		})
	}
}

// A refusal of the key a Connection no longer has holds nothing, though it lands after the replacement.
func TestARefusalOfAConnectionsReplacedKeyDoesNotHoldTheIntegration(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	account := env.JcSmsKeyTwilio(t)
	s := env.DB.Scoped(fixtures.JcSmsID)
	sentWith, err := testhelper.Module[*integrations.Module](env).Get(ctx, s, fixtures.IntegrationJcSmsKeyID)
	require.NoError(t, err)
	replaceJcSmsKey(t, env, account)

	// test writes: the late refusal of the replaced key is the operation under test.
	err = integrations.NewStanding(time.Now).RecordRefused(ctx, s, sentWith)

	require.NoError(t, err)
	route, err := testhelper.Module[*outboundmessages.Module](env).Route(ctx, s, "sms", new(testhelper.Key(account.Integration.ID)))
	require.NoError(t, err)
	assert.Empty(t, route.Hold)
}

// While an Integration is held, its steps do not ask Twilio even once Twilio would accept again.
func TestAHeldTwilioIntegrationSendsNothing(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	env.AcmeTwilio(t)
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
}

// replaceJcSmsKey gives the Connection of IntegrationJcSmsKey a new API key of the account.
func replaceJcSmsKey(t *testing.T, env *testhelper.TestEnv, account testhelper.TwilioAccount) {
	t.Helper()
	key := env.Twilio.AddAPIKey(account.Account)
	// test writes: the owner replacing the refused key is part of the recovery the caller verifies by sending the held step.
	_, err := env.SiteActor(t, fixtures.JcSmsOwnerEmail).SiteConnectionsUpdate(t.Context(), &siteapi.UpdateConnectionInput{
		Name:          fixtures.ConnectionJcSmsTwilioKeyName,
		Authorization: siteapi.NewOptConnectionSettings(siteapi.ConnectionSettings{"apiKeySid": key.SID, "apiKeySecret": key.Secret}),
	}, siteapi.SiteConnectionsUpdateParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.JcSmsID), ID: testhelper.EID[siteapi.EntityId](fixtures.ConnectionJcSmsTwilioKeyID),
	})
	require.NoError(t, err)
}

// saveJcSmsKeySender saves IntegrationJcSmsKey as it is, as its owner does once its account works again.
func saveJcSmsKeySender(t *testing.T, env *testhelper.TestEnv) {
	t.Helper()
	// test writes: the save lifts the provider hold, as the caller verifies by sending the held step.
	_, err := env.SiteActor(t, fixtures.JcSmsOwnerEmail).SiteIntegrationsSaveCredentials(t.Context(), &siteapi.SiteSaveIntegrationCredentialsInput{
		Config: siteapi.SiteIntegrationConfigInput{OneOf: siteapi.NewConnectedSmsConfigInputSiteIntegrationConfigInputSum(siteapi.ConnectedSmsConfigInput{
			ConnectionId: testhelper.EID[siteapi.EntityId](fixtures.ConnectionJcSmsTwilioKeyID), From: testhelper.JcSmsKeyNumber,
			Dependencies: siteapi.NewOptIntegrationOptionDependencies(siteapi.IntegrationOptionDependencies{"senderKind": "number"}),
		})},
	}, siteapi.SiteIntegrationsSaveCredentialsParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.JcSmsID), ID: testhelper.EID[siteapi.EntityId](fixtures.IntegrationJcSmsKeyID),
	})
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

// attentionOf is what needs attention in the Workspace ws, as its Owner reads it.
func attentionOf(t *testing.T, env *testhelper.TestEnv, owner string, ws int64) []siteapi.SiteAttentionItem {
	t.Helper()
	res, err := env.SiteActor(t, owner).SiteAttentionGet(t.Context(), siteapi.SiteAttentionGetParams{WorkspaceId: testhelper.EID[siteapi.EntityId](ws)})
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
			sent := env.QueuedOne(t, systemevent.MessageSent, nil)
			assert.Equal(t, fixtures.ContactTexterConfirmedPhone, sent.Data["destination"])
		})
	}
}

// A refusal of the number, or one that tells nothing of whom it concerns, fails that message with
// Twilio's safe code, suppresses nothing, and the Enrollment goes on to its next step.
func TestATwilioRefusalOfTheNumberFailsThatMessageAndTheRunGoesOn(t *testing.T) {
	cases := map[string]struct {
		refusal twiliotest.Refusal
		reason  string
	}{
		"invalid number":  {twiliotest.InvalidTo, "message_refused: provider refused the message (error 21211)"},
		"an unknown code": {twiliotest.Unknown, "message_refused: provider refused the message (error 29999)"},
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
			suppressed := env.Unscoped.Suppression.Query().Where(entsuppression.WorkspaceID(fixtures.AcmeID), entsuppression.ChannelEQ(channels.SMS),
				entsuppression.Destination(fixtures.ContactTexterConfirmedPhone)).IDsX(ctx)
			assert.Empty(t, suppressed, "the refused number is not suppressed")
			sent := env.QueuedMatching(t, systemevent.MessageSent, nil)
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
	account := env.JcSmsAlphaTwilio(t)
	runID := standingOn(t, env, fixtures.AutomationJcSmsHelloAlphaID, fixtures.ContactJcSmsTessID)
	env.Twilio.RefuseNextSend(twiliotest.FromNotCapable)

	runSteps(t, env)

	msg := env.Unscoped.OutboundMessage.Query().Where(outboundmessage.AutomationRunID(runID)).OnlyX(ctx)
	assert.Equal(t, outboundmessage.DeliveryStateFailed, msg.DeliveryState)
	assert.Contains(t, lo.FromPtr(msg.Failure), "message_refused: ")
	assert.Contains(t, lo.FromPtr(msg.Failure), "(error 21606)")
	run := env.Unscoped.AutomationRun.GetX(ctx, runID)
	assert.Equal(t, automationrun.ProgressStateCompleted, run.ProgressState, "the Enrollment goes on")
	route, err := testhelper.Module[*outboundmessages.Module](env).Route(ctx, env.DB.Scoped(fixtures.JcSmsID), "sms", new(testhelper.Key(account.Integration.ID)))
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

	suppressed := env.Unscoped.Suppression.Query().Where(entsuppression.WorkspaceID(fixtures.AcmeID), entsuppression.ChannelEQ(channels.SMS), entsuppression.Destination(fixtures.ContactTexterConfirmedPhone)).OnlyX(ctx)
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
