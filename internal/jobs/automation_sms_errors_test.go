package jobs_test

import (
	"strings"
	"testing"
	"time"

	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	entsuppression "github.com/getsphericon/sphericon/ent/suppression"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/deliverystate"
	"github.com/getsphericon/sphericon/internal/vocabulary/holdreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/runstate"
	"github.com/getsphericon/sphericon/internal/vocabulary/skipreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/suppressionfact"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// What a Provider answers at send time is sorted by whom it concerns (ADR 0079): the account, the
// rate, the number, a number that reaches no handset, or nothing anyone can tell. env.SMS is scripted
// to refuse.

// A refusal of the account (credentials the Provider no longer accepts, a suspended account) holds the
// Connection and every Integration through it: the Enrollment waits at its step, the attention list
// names the Connection, and its owner's repair lets the step send: new credentials saved on the
// Connection (ADR 0327), a save of the Integration is not one.
func TestAnSMSAccountRefusalHoldsTheIntegrationUntilItsOwnerRepairsIt(t *testing.T) {
	type step func(t *testing.T, env *testhelper.TestEnv)
	cases := map[string]struct{ refuse, repair step }{
		"credentials refused": {
			refuse: func(_ *testing.T, env *testhelper.TestEnv) {
				env.SMS.RevokeCredential(jcSmsKeySecret)
			},
			repair: replaceJcSmsKey,
		},
		"account not active": {
			refuse: func(_ *testing.T, env *testhelper.TestEnv) {
				env.SMS.RefuseAll(integrationv1.FailureKind_FAILURE_KIND_AUTHENTICATION, 20005)
			},
			repair: func(t *testing.T, env *testhelper.TestEnv) {
				t.Helper()
				env.SMS.AcceptAll()
				replaceJcSmsKey(t, env)
			},
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			ctx := t.Context()
			// IntegrationJcSmsKey calls the Provider with its Connection's API key, which a refusal of credentials revokes.
			account := env.SMSSender(fixtures.IntegrationJcSmsKeyID, fixtures.IntegrationJcSmsKeyIngestKey)
			automationID := int64(fixtures.AutomationJbSmsHelloID)
			runID := standingOn(t, env, automationID, fixtures.ContactJcSmsTessID)
			mod := stepperAt(env, testhelper.Module[*outboundmessages.Module](env), passingClock())
			c.refuse(t, env)

			stepped := env.RunNextStep(t, mod)
			require.True(t, stepped)

			held := env.Unscoped.AutomationRun.GetX(ctx, runID)
			assert.Equal(t, runstate.ProgressStateActive, held.ProgressState)
			heldJob := stepJob(t, env, runID, 0)
			queued := queuedSteps(t, env)
			assert.Equal(t, []map[string]any{heldJob}, queued, "the held step is asked again later")
			route, err := testhelper.Module[*outboundmessages.Module](env).Route(ctx, env.DB.Scoped(fixtures.JcSmsID), "sms", new(testhelper.Key(account.ID)))
			require.NoError(t, err)
			assert.Equal(t, holdreason.ProviderRefused, route.Hold)
			attention := attentionOf(t, env, fixtures.JcSmsOwnerEmail, fixtures.JcSmsID)
			_, named := testhelper.AttentionItemAbout(attention, siteapi.AttentionKindConnectionProviderRefused, fixtures.ConnectionJcSmsTwilioKeyID)
			assert.True(t, named, "the attention list names the Connection")
			sentWhileHeld := env.QueuedMatching(t, systemevent.MessageSent, nil)
			assert.Empty(t, sentWhileHeld)

			// test writes: the owner's repair is the change under test: it lifts the hold, and the held step sends.
			c.repair(t, env)
			env.RunQueuedSteps(t, mod)

			done := env.Unscoped.AutomationRun.GetX(ctx, runID)
			assert.Equal(t, runstate.ProgressStateCompleted, done.ProgressState)
			sent := env.QueuedOne(t, systemevent.MessageSent, nil)
			assert.Equal(t, fixtures.ContactJcSmsTessPhone, sent.Data["destination"])
		})
	}
}

// A refusal of the key a Connection no longer has holds nothing, though it lands after the replacement.
func TestARefusalOfAConnectionsReplacedKeyDoesNotHoldTheIntegration(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	account := env.SMSSender(fixtures.IntegrationJcSmsKeyID, fixtures.IntegrationJcSmsKeyIngestKey)
	s := env.DB.Scoped(fixtures.JcSmsID)
	sentWith, err := testhelper.Module[*integrations.Module](env).Get(ctx, s, fixtures.IntegrationJcSmsKeyID)
	require.NoError(t, err)
	replaceJcSmsKey(t, env)

	// test writes: the late refusal of the replaced key is the operation under test.
	err = integrations.NewStanding(testhelper.Module[*connections.Module](env), time.Now).RecordRefused(ctx, s, sentWith)

	require.NoError(t, err)
	route, err := testhelper.Module[*outboundmessages.Module](env).Route(ctx, s, "sms", new(testhelper.Key(account.ID)))
	require.NoError(t, err)
	assert.Empty(t, route.Hold)
}

// While an Integration is held, its steps do not ask the Provider even once it would accept again.
func TestAHeldSMSIntegrationSendsNothing(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	runID := int64(fixtures.AutomationRunJobsSMSHelloConfirmedID)
	queueStep(t, env, runID)
	mod := stepperAt(env, testhelper.Module[*outboundmessages.Module](env), passingClock())
	env.SMS.RefuseAll(integrationv1.FailureKind_FAILURE_KIND_AUTHENTICATION, 20005)
	stepped := env.RunNextStep(t, mod)
	require.True(t, stepped)
	env.SMS.AcceptAll()

	stepped = env.RunNextStep(t, mod)
	require.True(t, stepped)

	inbox := env.SMS.Texts()
	assert.Empty(t, inbox, "while held, the step does not ask the Provider")
	held := env.Unscoped.AutomationRun.GetX(ctx, runID)
	assert.Equal(t, runstate.ProgressStateActive, held.ProgressState)
}

// jcSmsKeySecret is the secret of the API key ConnectionJcSmsTwilioKey stores (fixtures/connections.yml).
const jcSmsKeySecret = "fixturejcsmskeysecret928022"

// replaceJcSmsKey gives the Connection of IntegrationJcSmsKey a new API key of the account.
func replaceJcSmsKey(t *testing.T, env *testhelper.TestEnv) {
	t.Helper()
	// test writes: the owner replacing the refused key is part of the recovery the caller verifies by sending the held step.
	_, err := env.SiteActor(t, fixtures.JcSmsOwnerEmail).SiteConnectionsUpdate(t.Context(), &siteapi.SiteUpdateConnectionInput{
		Name:          fixtures.ConnectionJcSmsTwilioKeyName,
		Authorization: siteapi.NewOptConnectionSettings(siteapi.ConnectionSettings{"apiKeySid": "SK" + strings.Repeat("01234567", 4), "apiKeySecret": "replaced-secret"}),
	}, siteapi.SiteConnectionsUpdateParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.JcSmsID), ConnectionID: testhelper.EID[siteapi.EntityID](fixtures.ConnectionJcSmsTwilioKeyID),
	})
	require.NoError(t, err)
}

// recipientsOf is the numbers the texts the Provider accepted went to, in order: the recipients' inbox.
func recipientsOf(inbox []testhelper.Text) []string {
	return lo.Map(inbox, func(m testhelper.Text, _ int) string { return m.To })
}

// textBodies is the body of each text the Provider accepted, in order.
func textBodies(inbox []testhelper.Text) []string {
	return lo.Map(inbox, func(m testhelper.Text, _ int) string { return m.Body })
}

// attentionOf is what needs attention in the Workspace ws, as its Owner reads it.
func attentionOf(t *testing.T, env *testhelper.TestEnv, owner string, ws int64) []siteapi.SiteAttentionItem {
	t.Helper()
	res, err := env.SiteActor(t, owner).SiteAttentionGet(t.Context(), siteapi.SiteAttentionGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](ws)})
	require.NoError(t, err)
	list := res
	return list.Items
}

// A rate signal defers the send: the message is not failed, the step is asked
// again after the backoff and then sends.
func TestAnSMSRateSignalDefersTheStepAndItSendsLater(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	runID := int64(fixtures.AutomationRunJobsSMSHelloConfirmedID)
	queueStep(t, env, runID)
	mod := stepperWith(env, testhelper.Module[*outboundmessages.Module](env))
	env.SMS.RefuseNext(integrationv1.FailureKind_FAILURE_KIND_THROTTLED, 0)
	before := time.Now()

	stepped := env.RunNextStep(t, mod)
	require.True(t, stepped)

	deferred := env.Unscoped.AutomationRun.GetX(ctx, runID)
	assert.Equal(t, runstate.ProgressStateActive, deferred.ProgressState)
	recorded := env.Unscoped.OutboundMessage.Query().Where(outboundmessage.AutomationRunID(runID)).IDsX(ctx)
	assert.Empty(t, recorded, "nothing is recorded")
	textJob := stepJob(t, env, runID, 0)
	queued := queuedSteps(t, env)
	require.Equal(t, []map[string]any{textJob}, queued)
	jobs := env.JobRowsOf(t, automations.RunStepArgs{}.Kind())
	assert.GreaterOrEqual(t, jobs[0].ScheduledAt.Sub(before), outboundmessages.DeferralBackoff)

	env.RunQueuedSteps(t, mod)

	done := env.Unscoped.AutomationRun.GetX(ctx, runID)
	assert.Equal(t, runstate.ProgressStateCompleted, done.ProgressState)
	inbox := env.SMS.Texts()
	assert.Equal(t, []string{fixtures.ContactTexterConfirmedPhone}, recipientsOf(inbox), "the text went once, after the backoff")
	sent := env.QueuedOne(t, systemevent.MessageSent, nil)
	assert.Equal(t, fixtures.ContactTexterConfirmedPhone, sent.Data["destination"])
}

// A refusal of the number, or one that tells nothing of whom it concerns, fails that message with
// the Provider's safe code, suppresses nothing, and the Enrollment goes on to its next step.
func TestAnSMSRefusalOfTheNumberFailsThatMessageAndTheRunGoesOn(t *testing.T) {
	cases := map[string]struct {
		kind   integrationv1.FailureKind
		code   int32
		reason string
	}{
		"invalid number":  {integrationv1.FailureKind_FAILURE_KIND_DESTINATION, 21211, "message_refused: provider refused the message (error 21211)"},
		"an unknown code": {integrationv1.FailureKind_FAILURE_KIND_AMBIGUOUS, 29999, "message_refused: provider refused the message (error 29999)"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			ctx := t.Context()
			runID := int64(fixtures.AutomationRunJobsSMSHelloThenTagConfirmedID)
			queueStep(t, env, runID)
			env.SMS.RefuseNext(tc.kind, tc.code)

			runSteps(t, env)

			msg := env.Unscoped.OutboundMessage.Query().Where(outboundmessage.AutomationRunID(runID)).OnlyX(ctx)
			assert.Equal(t, deliverystate.Failed, msg.DeliveryState)
			assert.Equal(t, tc.reason, lo.FromPtr(msg.Failure))
			run := env.Unscoped.AutomationRun.GetX(ctx, runID)
			assert.Equal(t, runstate.ProgressStateCompleted, run.ProgressState, "the Enrollment goes on")
			inbox := env.SMS.Texts()
			assert.Empty(t, inbox, "a refusal of the number is not retried, though the Provider would accept it now")
			suppressed := env.Unscoped.Suppression.Query().Where(entsuppression.WorkspaceID(fixtures.AcmeID), entsuppression.ChannelEQ(channels.SMS),
				entsuppression.Destination(fixtures.ContactTexterConfirmedPhone)).IDsX(ctx)
			assert.Empty(t, suppressed, "the refused number is not suppressed")
			sent := env.QueuedMatching(t, systemevent.MessageSent, nil)
			assert.Empty(t, sent)
		})
	}
}

// A number the Provider says is no mobile number is suppressed on sms like a hard bounce: the message is
// Skipped as suppressed, the Enrollment goes on, and the next text to the number is skipped without
// asking the Provider.
func TestANumberTheProviderSaysIsNoMobileNumberIsSuppressed(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	runID := int64(fixtures.AutomationRunJobsSMSHelloAgainConfirmedID)
	queueStep(t, env, runID)
	env.SMS.RefuseNext(integrationv1.FailureKind_FAILURE_KIND_DEAD_NUMBER, 21614)

	runSteps(t, env)

	suppressed := env.Unscoped.Suppression.Query().Where(entsuppression.WorkspaceID(fixtures.AcmeID), entsuppression.ChannelEQ(channels.SMS), entsuppression.Destination(fixtures.ContactTexterConfirmedPhone)).OnlyX(ctx)
	assert.Equal(t, fixtures.ContactTexterConfirmedPhone, suppressed.Destination)
	assert.Equal(t, suppressionfact.Bounce, suppressed.Reason)
	assert.Equal(t, int64(fixtures.ContactTexterConfirmedID), lo.FromPtr(suppressed.ContactID))
	msgs := env.Unscoped.OutboundMessage.Query().Where(outboundmessage.AutomationRunID(runID)).
		Order(outboundmessage.ByID()).AllX(ctx)
	skipped := lo.Map(msgs, func(m *ent.OutboundMessage, _ int) string {
		return string(m.DeliveryState) + ": " + string(lo.FromPtr(m.SkippedReason))
	})
	suppressedSkip := string(deliverystate.Skipped) + ": " + string(skipreason.Suppressed)
	assert.Equal(t, []string{suppressedSkip, suppressedSkip}, skipped)
	inbox := env.SMS.Texts()
	assert.Empty(t, inbox, "the second text never reached the Provider, though it would accept it")
	run := env.Unscoped.AutomationRun.GetX(ctx, runID)
	assert.Equal(t, runstate.ProgressStateCompleted, run.ProgressState)
}
