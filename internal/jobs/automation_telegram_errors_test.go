package jobs_test

import (
	"fmt"
	"net/http"
	"strconv"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/binding"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/scoped"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging/telegramtest"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/deliverystate"
	"github.com/getsphericon/sphericon/internal/vocabulary/holdreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/runstate"
	"github.com/getsphericon/sphericon/internal/vocabulary/skipreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// What Telegram answers at send time is sorted by whom it concerns (ADR 0079): the bot, the rate,
// the message or the chat. The bot is the fake Bot API, scripted to refuse.

// queuedField is the value of key in the payload of each queued event, printed, in the order they
// were published.
func queuedField(msgs []testhelper.QueuedMessage, key string) []string {
	return lo.Map(msgs, func(m testhelper.QueuedMessage, _ int) string { return fmt.Sprint(m.Data[key]) })
}

// contactsBindings is the destination of each Binding of the Contact, in no particular order.
func contactsBindings(t *testing.T, env *testhelper.TestEnv, contactID int64) []string {
	t.Helper()
	return env.Unscoped.Binding.Query().Where(binding.ContactID(contactID)).Select(binding.FieldDestination).StringsX(t.Context())
}

// A 401 holds the bot: the Enrollment waits at its step with the Hold, nothing is recorded as sent,
// and saving the Integration with a token Telegram accepts lets the same step send.
func TestATelegramUnauthorizedHoldsTheBotUntilItsTokenIsSavedAgain(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	bot := env.JtTelegram(t)
	runID := int64(fixtures.AutomationRunJtTelegramJobsHelloBobID)
	queueStep(t, env, runID)
	mod := stepperAt(env, testhelper.Module[*outboundmessages.Module](env), passingClock())
	rotated := env.Telegram.Rotate(bot.ID) // the owner revoked the token in @BotFather

	stepped := env.RunNextStep(t, mod)
	require.True(t, stepped)

	run := env.Unscoped.AutomationRun.GetX(ctx, runID)
	assert.Equal(t, runstate.ProgressStateActive, run.ProgressState)
	heldJob := stepJob(t, env, runID, 0)
	queued := queuedSteps(t, env)
	assert.Equal(t, []map[string]any{heldJob}, queued, "the held step is asked again later")
	route, err := testhelper.Module[*outboundmessages.Module](env).Route(ctx, scoped.New(env.DB, fixtures.JtTelegramID), "telegram", new(testhelper.Key(bot.Integration.ID)))
	require.NoError(t, err)
	assert.Equal(t, holdreason.ProviderRefused, route.Hold, "the Send route reports the Hold")
	sentWhileHeld := env.QueuedMatching(t, systemevent.MessageSent, nil)
	assert.Empty(t, sentWhileHeld)

	// While held, the step does not even ask Telegram.
	asked := chatsSentTo(env)
	stepped = env.RunNextStep(t, mod)
	require.True(t, stepped)
	askedAfter := chatsSentTo(env)
	assert.Equal(t, asked, askedAfter)

	c := env.SiteActor(t, fixtures.JtTelegramOwnerEmail)
	// test writes: attaching the bot Connection lifts the provider refusal hold.
	_, err = testhelper.SaveTelegramToken(t, c, testhelper.EID[siteapi.EntityID](fixtures.JtTelegramID), bot.Integration.ID, rotated)
	require.NoError(t, err)

	env.RunQueuedSteps(t, mod)

	assert.Equal(t, runstate.ProgressStateCompleted, env.Unscoped.AutomationRun.GetX(ctx, runID).ProgressState)
	sent := env.QueuedMatching(t, systemevent.MessageSent, nil)
	assert.Equal(t, []string{"555011"}, queuedField(sent, "destination"))
}

// A bot Telegram refused at a send and accepts again (the Owner unblocked it on Telegram's side) is
// saved with its same token, through either API: the token is checked with Telegram anew, the hold
// goes and the waiting step sends.
func TestAHeldTelegramIntegrationSavedWithTheSameTokenSendsAgain(t *testing.T) {
	cases := map[string]struct {
		save func(t *testing.T, env *testhelper.TestEnv, bot testhelper.TelegramBot) error
	}{
		"site": {save: func(t *testing.T, env *testhelper.TestEnv, bot testhelper.TelegramBot) error {
			t.Helper()
			// test writes: saving the bot's credentials again is the change under test: only a save lifts the Hold.
			_, err := saveTelegramToken(t, env, bot)
			return err
		}},
		"external": {save: func(t *testing.T, env *testhelper.TestEnv, bot testhelper.TelegramBot) error {
			t.Helper()
			// test writes: saving the bot's credentials again is the change under test: only a save lifts the Hold.
			_, err := saveTelegramTokenExternal(t, env, bot)
			return err
		}},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			bot, runID, mod := heldTelegram(t, env)
			env.Telegram.Clear()

			err := tc.save(t, env, bot)

			require.NoError(t, err)
			hold := holdOf(t, env, bot)
			assert.Empty(t, hold, "the hold is lifted")
			env.RunQueuedSteps(t, mod)
			done := env.Unscoped.AutomationRun.GetX(t.Context(), runID)
			assert.Equal(t, runstate.ProgressStateCompleted, done.ProgressState)
			sent := env.QueuedMatching(t, systemevent.MessageSent, nil)
			assert.Equal(t, []string{"555011"}, queuedField(sent, "destination"))
		})
	}
}

// When Telegram still refuses the token, saving it again is refused as a bad token is, and the
// Integration stays held: nothing is sent.
func TestAHeldTelegramIntegrationSavedWithATokenTelegramStillRefusesStaysHeld(t *testing.T) {
	env := testhelper.Setup(t)
	bot, runID, mod := heldTelegram(t, env)
	env.Telegram.Clear()
	env.Telegram.Revoke(bot.Token)

	// test writes: saving the bot's credentials again is the change under test: only a save lifts the Hold.
	_, err := saveTelegramToken(t, env, bot)

	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, map[string]string(refused.Fields), "authorization")
	hold := holdOf(t, env, bot)
	assert.Equal(t, holdreason.ProviderRefused, hold)
	stepped := env.RunNextStep(t, mod)
	require.True(t, stepped)
	waiting := env.Unscoped.AutomationRun.GetX(t.Context(), runID)
	assert.Equal(t, runstate.ProgressStateActive, waiting.ProgressState)
	sent := env.QueuedMatching(t, systemevent.MessageSent, nil)
	assert.Empty(t, sent)
}

// heldTelegram connects a bot whose Enrollment waits at a step held by Telegram's 401 on the send:
// the token itself stays known to Telegram, which refuses sends until the test clears the script.
func heldTelegram(t *testing.T, env *testhelper.TestEnv) (testhelper.TelegramBot, int64, *automations.StepExecution) {
	t.Helper()
	bot := env.JtTelegram(t)
	runID := int64(fixtures.AutomationRunJtTelegramJobsHelloBobID)
	queueStep(t, env, runID)
	mod := stepperAt(env, testhelper.Module[*outboundmessages.Module](env), passingClock())
	env.Telegram.Fail(telegramtest.SendMessage, telegramtest.Unauthorized)
	stepped := env.RunNextStep(t, mod)
	require.True(t, stepped)
	hold := holdOf(t, env, bot)
	require.Equal(t, holdreason.ProviderRefused, hold)
	return bot, runID, mod
}

// holdOf is the Hold the Send route reports for the bot's Integration, empty when it sends.
func holdOf(t *testing.T, env *testhelper.TestEnv, bot testhelper.TelegramBot) holdreason.Reason {
	t.Helper()
	route, err := testhelper.Module[*outboundmessages.Module](env).Route(t.Context(), scoped.New(env.DB, fixtures.JtTelegramID), "telegram", new(testhelper.Key(bot.Integration.ID)))
	require.NoError(t, err)
	return route.Hold
}

// saveTelegramToken saves the Integration with its same token through the Site API, as an Owner
// does once the bot works again, and returns the answer.
func saveTelegramToken(t *testing.T, env *testhelper.TestEnv, bot testhelper.TelegramBot) (*siteapi.ConnectionResource, error) {
	t.Helper()
	c := env.SiteActor(t, fixtures.JtTelegramOwnerEmail)
	// test writes: callers verify that attaching the Connection lifts the hold or that a refused token keeps it.
	return testhelper.SaveTelegramToken(t, c, testhelper.EID[siteapi.EntityID](fixtures.JtTelegramID), bot.Integration.ID, bot.Token)
}

// saveTelegramTokenExternal saves the bot's token on its own Connection through the External API.
func saveTelegramTokenExternal(t *testing.T, env *testhelper.TestEnv, bot testhelper.TelegramBot) (*externalapi.ConnectionsGetOKHeaders, error) {
	t.Helper()
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.JtTelegramID, apitokens.ScopeIntegrationsWrite))
	ctx := t.Context()
	row, err := env.SiteActor(t, fixtures.JtTelegramOwnerEmail).SiteIntegrationsGet(ctx, siteapi.SiteIntegrationsGetParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.JtTelegramID), IntegrationID: bot.Integration.ID,
	})
	require.NoError(t, err)
	cfg, ok := row.Config.OneOf.GetSiteGenericConfig()
	require.True(t, ok)
	// test writes: the bot's saved token replaces the one of its own Connection, which lifts the credential hold.
	return c.ConnectionsUpdate(ctx, &externalapi.UpdateConnectionInput{
		Name: externalapi.Name(row.Name), Authorization: externalapi.NewOptConnectionSettings(externalapi.ConnectionSettings{"token": bot.Token}),
	}, externalapi.ConnectionsUpdateParams{ConnectionID: externalapi.EntityID(cfg.ConnectionID.Value),
		IfMatch: testhelper.ETag(env.ConnectionRevision(ctx, t, testhelper.Key(cfg.ConnectionID.Value)))})
}

// A 429 is a Deferral of at least retry_after: the message is not failed, the step is asked again
// later and then sends.
func TestATelegramTooManyRequestsDefersTheStepAndItSendsLater(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	env.JtTelegram(t)
	runID := int64(fixtures.AutomationRunJtTelegramJobsHelloBobID)
	queueStep(t, env, runID)
	mod := stepperWith(env, testhelper.Module[*outboundmessages.Module](env))
	env.Telegram.FailOnce(telegramtest.SendMessage, telegramtest.TooManyRequests(120))
	before := time.Now()

	stepped := env.RunNextStep(t, mod)
	require.True(t, stepped)

	assert.Equal(t, runstate.ProgressStateActive, env.Unscoped.AutomationRun.GetX(ctx, runID).ProgressState)
	deferredJob := stepJob(t, env, runID, 0)
	queued := queuedSteps(t, env)
	require.Equal(t, []map[string]any{deferredJob}, queued)
	jobs := env.JobRowsOf(t, automations.RunStepArgs{}.Kind())
	assert.GreaterOrEqual(t, jobs[0].ScheduledAt.Sub(before), 120*time.Second, "not before retry_after")

	env.RunQueuedSteps(t, mod)

	assert.Equal(t, runstate.ProgressStateCompleted, env.Unscoped.AutomationRun.GetX(ctx, runID).ProgressState)
	chats := chatsSentTo(env)
	assert.Equal(t, []string{"555011", "555011"}, chats)
	sent := env.QueuedMatching(t, systemevent.MessageSent, nil)
	assert.Equal(t, []string{"555011"}, queuedField(sent, "destination"))
}

// A 400 about the content fails that Contact's message with Telegram's description, and no other.
func TestATelegramContentRefusalFailsThatMessageWithTelegramsReason(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	env.JtTelegram(t)
	runID := int64(fixtures.AutomationRunJtTelegramJobsHelloBobID)
	queueStep(t, env, runID)
	env.Telegram.Fail(telegramtest.SendMessage, telegramtest.BadEntities)

	err := stepOnce(t, env, stepperWith(env, testhelper.Module[*outboundmessages.Module](env)), runID)

	require.ErrorContains(t, err, "cannot_parse_entities")
	msg := env.Unscoped.OutboundMessage.Query().Where(outboundmessage.AutomationRunID(runID)).OnlyX(ctx)
	assert.Equal(t, deliverystate.Failed, msg.DeliveryState)
	assert.Contains(t, *msg.Failure, "cannot_parse_entities")
	assert.Equal(t, runstate.ProgressStateFailed, env.Unscoped.AutomationRun.GetX(ctx, runID).ProgressState)
	stays, err := env.Unscoped.Binding.Query().Where(binding.Destination("555011")).Only(ctx)
	require.NoError(t, err, "the Binding stays")
	assert.Equal(t, int64(fixtures.ContactJtTelegramBobID), lo.FromPtr(stays.ContactID))
}

// Any other 403 (the bot may not start the conversation) will recur on every attempt: it fails that
// message with a safe provider refusal code.
func TestATelegramForbiddenThatIsNeitherBlockNorDeactivationFailsTheMessage(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	env.JtTelegram(t)
	runID := int64(fixtures.AutomationRunJtTelegramJobsHelloBobID)
	queueStep(t, env, runID)
	env.Telegram.Fail(telegramtest.SendMessage, telegramtest.CantInitiate)

	err := stepOnce(t, env, stepperWith(env, testhelper.Module[*outboundmessages.Module](env)), runID)

	require.ErrorContains(t, err, "provider_refused")
	msg := env.Unscoped.OutboundMessage.Query().Where(outboundmessage.AutomationRunID(runID)).OnlyX(ctx)
	assert.Equal(t, deliverystate.Failed, msg.DeliveryState)
	assert.Contains(t, *msg.Failure, "provider_refused")
	stays, err := env.Unscoped.Binding.Query().Where(binding.Destination("555011")).Only(ctx)
	require.NoError(t, err, "the Binding stays")
	assert.Equal(t, int64(fixtures.ContactJtTelegramBobID), lo.FromPtr(stays.ContactID))
}

// A 403 that is neither block nor deactivation concerns that chat only: the Contact's other chat
// still gets the message, which is then Sent. Only when no chat took it does it fail, with Telegram's
// description. No Binding goes either way.
func TestATelegramForbiddenChatDoesNotKeepTheContactsOtherChatFromTheMessage(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	env.JtTelegram(t)
	runID := int64(fixtures.AutomationRunJtTelegramJobsHelloTwoChatsID)
	queueStep(t, env, runID)
	env.Telegram.FailChat(telegramtest.SendMessage, 555151, telegramtest.CantInitiate)

	err := stepOnce(t, env, stepperWith(env, testhelper.Module[*outboundmessages.Module](env)), runID)

	require.NoError(t, err)
	msg := env.Unscoped.OutboundMessage.Query().Where(outboundmessage.AutomationRunID(runID)).OnlyX(ctx)
	assert.Equal(t, deliverystate.Sent, msg.DeliveryState)
	sent := env.QueuedMatching(t, systemevent.MessageSent, nil)
	assert.Equal(t, []string{"555152"}, queuedField(sent, "destination"))
	bindings := contactsBindings(t, env, fixtures.ContactJtTelegramTwoChatsID)
	assert.ElementsMatch(t, []string{"555151", "555152"}, bindings, "no Binding goes")
}

func TestATelegramMessageFailsWhenEveryChatForbidsIt(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	env.JtTelegram(t)
	runID := int64(fixtures.AutomationRunJtTelegramJobsHelloTwoChatsID)
	queueStep(t, env, runID)
	env.Telegram.Fail(telegramtest.SendMessage, telegramtest.CantInitiate)

	err := stepOnce(t, env, stepperWith(env, testhelper.Module[*outboundmessages.Module](env)), runID)

	require.ErrorContains(t, err, "provider_refused")
	msg := env.Unscoped.OutboundMessage.Query().Where(outboundmessage.AutomationRunID(runID)).OnlyX(ctx)
	assert.Equal(t, deliverystate.Failed, msg.DeliveryState)
	assert.Contains(t, *msg.Failure, "provider_refused")
	chats := chatsSentTo(env)
	assert.ElementsMatch(t, []string{"555151", "555152"}, chats, "each chat was tried")
}

// A deactivated user and a missing chat remove the Binding and record telegram.unbound gone; the other
// Binding of the Contact still gets the message, and with none left the step is Skipped
// no_destination and the sequence goes on.
func TestATelegramDeadChatLosesItsBinding(t *testing.T) {
	for name, gone := range map[string]telegramtest.Failure{
		"deactivated": telegramtest.Deactivated, "chat not found": telegramtest.ChatNotFound,
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			ctx := t.Context()
			env.JtTelegram(t)
			runID := int64(fixtures.AutomationRunJtTelegramJobsHelloAgainTwoChatsID)
			queueStep(t, env, runID)
			mod := stepperAt(env, testhelper.Module[*outboundmessages.Module](env), passingClock())
			env.Telegram.FailChat(telegramtest.SendMessage, 555151, gone)

			stepped := env.RunNextStep(t, mod)
			require.True(t, stepped)

			left := contactsBindings(t, env, fixtures.ContactJtTelegramTwoChatsID)
			assert.Equal(t, []string{"555152"}, left)
			unbound := env.QueuedMatching(t, systemevent.TelegramUnbound, nil)
			assert.Equal(t, []string{strconv.Itoa(fixtures.ContactJtTelegramTwoChatsID)}, queuedField(unbound, "contactId"))
			assert.Equal(t, []string{"gone"}, queuedField(unbound, "via"), "Telegram no longer reaches the chat")
			sent := env.QueuedMatching(t, systemevent.MessageSent, nil)
			assert.Equal(t, []string{"555152"}, queuedField(sent, "destination"), "the other chat got it")

			env.Telegram.FailChat(telegramtest.SendMessage, 555152, gone)
			env.RunQueuedSteps(t, mod)

			left = contactsBindings(t, env, fixtures.ContactJtTelegramTwoChatsID)
			assert.Empty(t, left)
			unbound = env.QueuedMatching(t, systemevent.TelegramUnbound, nil)
			assert.Equal(t, []string{strconv.Itoa(fixtures.ContactJtTelegramTwoChatsID), strconv.Itoa(fixtures.ContactJtTelegramTwoChatsID)}, queuedField(unbound, "contactId"))
			skipped := env.Unscoped.OutboundMessage.Query().
				Where(outboundmessage.AutomationRunID(runID), outboundmessage.DeliveryStateEQ(deliverystate.Skipped)).OnlyX(ctx)
			assert.Equal(t, skipreason.NoDestination, *skipped.SkippedReason)
			assert.Equal(t, runstate.ProgressStateCompleted, env.Unscoped.AutomationRun.GetX(ctx, runID).ProgressState)
		})
	}
}
