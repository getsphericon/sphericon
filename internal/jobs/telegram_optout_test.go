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

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/binding"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/unsubscribe"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/contacts/bindings"
	"github.com/getsphericon/sphericon/internal/domain/contacts/channelstop"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactconsent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/domain/contacts/topics"
	"github.com/getsphericon/sphericon/internal/domain/contacts/unsubscribes"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/sending/callbackinterpretation"
	"github.com/getsphericon/sphericon/internal/domain/sending/inbound"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/infra/messaging/telegram/telegramtest"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/unsubscriberecording"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/inboundadapter"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/skipreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// Opting out and back in on Telegram (ADR 0077): every way of stopping is the person's Channel-wide
// opt-out, keyed by their Telegram user id; the ways back lift it. The bots are the fake Bot API.

const optOutUser = 4101

func pressed(updateID, from, messageID int64, callbackID, data string) string {
	return fmt.Sprintf(`{"update_id":%d,"callback_query":{"id":%q,"from":{"id":%d,"is_bot":false,"first_name":"P"},"message":{"message_id":%d,"date":1767225600,"chat":{"id":%d,"type":"private"}},"chat_instance":"1","data":%q}}`,
		updateID, callbackID, from, messageID, from, data)
}

func memberStatus(updateID, user int64, status string) string {
	return fmt.Sprintf(`{"update_id":%d,"my_chat_member":{"chat":{"id":%d,"type":"private"},"from":{"id":%d,"is_bot":false},"date":1767225600,"new_chat_member":{"user":{"id":1,"is_bot":true},"status":%q}}}`,
		updateID, user, user, status)
}

// boundBob adds bot A of JlTgBob to the fake Bot API and returns it: the bot Bob is Bound to as the
// opt-out user (BindingJlTgBobBob), the Workspace whose Contacts a stop of that user reaches.
func boundBob(t *testing.T, env *testhelper.TestEnv) testhelper.TelegramBot {
	t.Helper()
	return env.JlTelegram(t, fixtures.JlTgBobID, fixtures.IntegrationJlTgBobBotAID)
}

func mustInt(t *testing.T, s string) int64 {
	t.Helper()
	n, err := strconv.ParseInt(s, 10, 64)
	require.NoError(t, err)
	return n
}

func optedOut(t *testing.T, env *testhelper.TestEnv, user int64) bool {
	t.Helper()
	return env.Unscoped.Unsubscribe.Query().Where(
		unsubscribe.ChannelEQ(channels.Telegram), unsubscribe.Destination(strconv.FormatInt(user, 10)),
		unsubscribes.FromSource(sendingsource.Everything()),
	).ExistX(t.Context())
}

// unsubscribedContacts are the Contacts of the telegram.unsubscribed Events queued, in their order.
func unsubscribedContacts(t *testing.T, env *testhelper.TestEnv) []int64 {
	t.Helper()
	unsubscribed := testhelper.Queued[*contactevents.TelegramUnsubscribed](t, env, systemevent.TelegramUnsubscribed)
	return lo.Map(unsubscribed, func(e *contactevents.TelegramUnsubscribed, _ int) int64 { return e.ContactID })
}

// requestParams are the values of the parameter name of the requests, in their order.
func requestParams(reqs []telegramtest.Request, name string) []string {
	return lo.Map(reqs, func(r telegramtest.Request, _ int) string { return r.String(name) })
}

func TestEachWayToStopIsTheChannelWideOptOutAndTelegramUnsubscribed(t *testing.T) {
	ways := []struct {
		name string
		via  string
		post func(*testing.T, *testhelper.TestEnv, testhelper.TelegramBot)
	}{
		{"/stop", events.UnsubscribedByKeyword, func(t *testing.T, env *testhelper.TestEnv, b testhelper.TelegramBot) {
			t.Helper()
			env.PostTelegramUpdate(t, b, testhelper.TelegramMessage(1001, optOutUser, "/stop"))
		}},
		{"a keyword", events.UnsubscribedByKeyword, func(t *testing.T, env *testhelper.TestEnv, b testhelper.TelegramBot) {
			t.Helper()
			env.PostTelegramUpdate(t, b, testhelper.TelegramMessage(1001, optOutUser, "  Стоп "))
		}},
		{"the button", events.UnsubscribedByButton, func(t *testing.T, env *testhelper.TestEnv, b testhelper.TelegramBot) {
			t.Helper()
			env.PostTelegramUpdate(t, b, pressed(1001, optOutUser, 77, "cb-1", "unsubscribe"))
		}},
		{"blocking the bot", events.UnsubscribedByBlock, func(t *testing.T, env *testhelper.TestEnv, b testhelper.TelegramBot) {
			t.Helper()
			env.PostTelegramUpdate(t, b, memberStatus(1001, optOutUser, "kicked"))
		}},
	}
	for _, w := range ways {
		t.Run(w.name, func(t *testing.T) {
			env := testhelper.Setup(t)
			bot := boundBob(t, env)

			w.post(t, env, bot)

			stopped := optedOut(t, env, optOutUser)
			assert.True(t, stopped)
			row := env.Unscoped.Unsubscribe.Query().Where(
				unsubscribe.ChannelEQ(channels.Telegram), unsubscribe.Destination(strconv.FormatInt(optOutUser, 10)),
			).OnlyX(t.Context())
			assert.Equal(t, w.via, string(lo.FromPtr(row.Via)), "the opt-out keeps how the person stopped")
			recorded := env.QueuedMessages(t, systemevent.TelegramUnsubscribed)
			recordedContacts := lo.Map(recorded, func(m testhelper.QueuedMessage, _ int) string { return fmt.Sprint(m.Data["contactId"]) })
			require.Equal(t, []string{strconv.Itoa(fixtures.ContactJlTgBobBobID)}, recordedContacts)
			assert.Equal(t, w.via, recorded[0].Data["via"])
			assert.Equal(t, strconv.FormatInt(optOutUser, 10), recorded[0].Data["destination"], "the Event names the user")
			received := env.QueuedMatching(t, systemevent.TelegramReceived, nil)
			assert.Empty(t, received, "a stop is not a message")
		})
	}
}

func TestStoppingTwiceRecordsOneOptOut(t *testing.T) {
	env := testhelper.Setup(t)
	bot := boundBob(t, env)

	env.PostTelegramUpdate(t, bot, testhelper.TelegramMessage(1001, optOutUser, "STOP"))
	env.PostTelegramUpdate(t, bot, testhelper.TelegramMessage(1002, optOutUser, "/stop"))

	optedOutUsers := env.Unscoped.Unsubscribe.Query().
		Where(unsubscribe.WorkspaceID(fixtures.JlTgBobID), unsubscribe.ChannelEQ(channels.Telegram)).
		Select(unsubscribe.FieldDestination).StringsX(t.Context())
	assert.Equal(t, []string{strconv.Itoa(optOutUser)}, optedOutUsers)
	unsubscribed := unsubscribedContacts(t, env)
	assert.Equal(t, []int64{fixtures.ContactJlTgBobBobID}, unsubscribed)
}

func TestAStopFromAnUnknownDestinationIsKeptAndNothingElseIsRecorded(t *testing.T) {
	env := testhelper.Setup(t)
	bot := boundBob(t, env)

	env.PostTelegramUpdate(t, bot, testhelper.TelegramMessage(1001, 9191, "STOP"))

	stopped := optedOut(t, env, 9191)
	assert.True(t, stopped)
	unsubscribed := env.QueuedMatching(t, systemevent.TelegramUnsubscribed, nil)
	assert.Empty(t, unsubscribed)
	received := env.QueuedMatching(t, systemevent.TelegramReceived, nil)
	assert.Empty(t, received)
}

func TestAStopSkipsTheNextTelegramStepAndTheEmailStepsStillSend(t *testing.T) {
	env := testhelper.Setup(t)
	bot := boundBob(t, env)
	automationID := int64(fixtures.AutomationJlTgBobThenEmailID)
	env.PostTelegramUpdate(t, bot, testhelper.TelegramMessage(1001, optOutUser, "/stop"))
	runID := standingOn(t, env, automationID, fixtures.ContactJlTgBobBobID)

	runSteps(t, env)

	assert.Empty(t, env.Telegram.RequestsOf(telegramtest.SendMessage))
	skipped := env.Unscoped.OutboundMessage.Query().Where(outboundmessage.AutomationRunID(runID), outboundmessage.DeliveryStateEQ(outboundmessage.DeliveryStateSkipped)).OnlyX(t.Context())
	assert.Equal(t, skipreason.UnsubscribedEverything, *skipped.SkippedReason)
	subjects := lo.Map(env.CustomerMail.Messages(), func(m messaging.EmailMessage, _ int) string { return m.Subject })
	assert.Equal(t, []string{"Still here"}, subjects)
}

func TestAStopGivenToOneBotSilencesTheWorkspacesOtherBots(t *testing.T) {
	env := testhelper.Setup(t)
	// Bob is Bound to the user on both bots (BindingJlTgBothBotsOnA, BindingJlTgBothBotsOnB); the Automation sends through bot B.
	botA := env.JlTelegram(t, fixtures.JlTgBothBotsID, fixtures.IntegrationJlTgBothBotsBotAID)
	env.JlTelegram(t, fixtures.JlTgBothBotsID, fixtures.IntegrationJlTgBothBotsBotBID)
	automationID := int64(fixtures.AutomationJlTgBothBotsFromBID)
	env.PostTelegramUpdate(t, botA, testhelper.TelegramMessage(1001, optOutUser, "STOP"))
	runID := standingOn(t, env, automationID, fixtures.ContactJlTgBothBotsBobID)

	runSteps(t, env)

	assert.Empty(t, env.Telegram.RequestsOf(telegramtest.SendMessage))
	skipped := env.Unscoped.OutboundMessage.Query().Where(outboundmessage.AutomationRunID(runID), outboundmessage.DeliveryStateEQ(outboundmessage.DeliveryStateSkipped)).OnlyX(t.Context())
	assert.Equal(t, skipreason.UnsubscribedEverything, *skipped.SkippedReason)
}

func TestUnblockingTheBotAndAnyLaterStartLiftTheOptOut(t *testing.T) {
	lifts := map[string]func(*testing.T, *testhelper.TestEnv, testhelper.TelegramBot){
		"unblocking": func(t *testing.T, env *testhelper.TestEnv, b testhelper.TelegramBot) {
			t.Helper()
			env.PostTelegramUpdate(t, b, memberStatus(1002, optOutUser, "member"))
		},
		"a bare /start": func(t *testing.T, env *testhelper.TestEnv, b testhelper.TelegramBot) {
			t.Helper()
			env.PostTelegramUpdate(t, b, testhelper.TelegramMessage(1002, optOutUser, "/start"))
		},
		"a /start with a token the bot does not know": func(t *testing.T, env *testhelper.TestEnv, b testhelper.TelegramBot) {
			t.Helper()
			env.PostTelegramUpdate(t, b, testhelper.TelegramMessage(1002, optOutUser, "/start nope"))
		},
	}
	for name, lift := range lifts {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			bot := boundBob(t, env)
			env.PostTelegramUpdate(t, bot, memberStatus(1001, optOutUser, "kicked"))
			stopped := optedOut(t, env, optOutUser)
			require.True(t, stopped)

			lift(t, env, bot)

			stillStopped := optedOut(t, env, optOutUser)
			assert.False(t, stillStopped)
			d, err := eligibility.New().Check(t.Context(), env.DB.Scoped(fixtures.JlTgBobID), eligibility.CheckInput{Channel: channels.Telegram, Destination: strconv.Itoa(optOutUser), Mode: eligibility.Marketing(sendingsource.Broadcasts())})
			require.NoError(t, err)
			assert.True(t, d.Eligible)
		})
	}
}

// resubscribed are the telegram.resubscribed Events queued, as the Contact and the bot each names.
func resubscribed(t *testing.T, env *testhelper.TestEnv) []string {
	t.Helper()
	queued := testhelper.Queued[*contactevents.TelegramResubscribed](t, env, systemevent.TelegramResubscribed)
	return lo.Map(queued, func(e *contactevents.TelegramResubscribed, _ int) string {
		return fmt.Sprintf("contact:%d bot:%d user:%s", e.ContactID, e.IntegrationID, e.Destination)
	})
}

// A `/start` or an unblock that lifts the opt-out and binds no chat is the person coming back (ADR
// 0211): it records telegram.resubscribed for every Contact the user is Bound to, on any bot, as the
// stop recorded telegram.unsubscribed for each, naming the bot asked; a redelivered update records
// nothing more.
func TestAReturnThatLiftsTheOptOutRecordsTelegramResubscribed(t *testing.T) {
	returns := map[string]func(int64) string{
		"a bare /start": func(id int64) string { return testhelper.TelegramMessage(id, optOutUser, "/start") },
		"a /start with a token the bot does not know": func(id int64) string {
			return testhelper.TelegramMessage(id, optOutUser, "/start nope")
		},
		"unblocking": func(id int64) string { return memberStatus(id, optOutUser, "member") },
	}
	for name, update := range returns {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			// Bob is Bound to the user on bot A and Carol on bot B (BindingJlTgCarolBobOnA, BindingJlTgCarolCarolOnB).
			bot := env.JlTelegram(t, fixtures.JlTgCarolID, fixtures.IntegrationJlTgCarolBotAID)
			env.PostTelegramUpdate(t, bot, memberStatus(1001, optOutUser, "kicked"))

			env.PostTelegramUpdate(t, bot, update(1002))
			env.PostTelegramUpdate(t, bot, update(1002))

			returned := resubscribed(t, env)
			assert.ElementsMatch(t, []string{
				fmt.Sprintf("contact:%d bot:%s user:%d", fixtures.ContactJlTgCarolBobID, bot.Integration.ID, optOutUser),
				fmt.Sprintf("contact:%d bot:%s user:%d", fixtures.ContactJlTgCarolCarolID, bot.Integration.ID, optOutUser),
			}, returned)
		})
	}
}

// Restarting a blocked bot unblocks it and sends `/start`, the unblock first: the unblock lifts the
// opt-out and records the return, and the `/start` after it has nothing to lift and records none.
func TestRestartingABlockedBotRecordsOneReturn(t *testing.T) {
	env := testhelper.Setup(t)
	bot := boundBob(t, env)
	env.PostTelegramUpdate(t, bot, memberStatus(1001, optOutUser, "kicked"))

	env.PostTelegramUpdate(t, bot, memberStatus(1002, optOutUser, "member"))
	env.PostTelegramUpdate(t, bot, testhelper.TelegramMessage(1003, optOutUser, "/start"))

	returned := resubscribed(t, env)
	assert.Equal(t, []string{fmt.Sprintf("contact:%d bot:%s user:%d", fixtures.ContactJlTgBobBobID, bot.Integration.ID, optOutUser)}, returned)
}

// The telegram.resubscribed an unblock records is read back as a return (ADR 0141): the Consent
// history of Bob's Telegram user shows the block's opt-out of everything and the unblock's return
// to it.
func TestAnUnblockThatLiftsTheOptOutIsAReturnInTheConsentHistory(t *testing.T) {
	env := testhelper.Setup(t)
	bot := boundBob(t, env)
	env.PostTelegramUpdate(t, bot, memberStatus(1001, optOutUser, "kicked"))

	env.PostTelegramUpdate(t, bot, memberStatus(1002, optOutUser, "member"))

	consent, err := testhelper.Module[*contactconsent.Module](env).Read(t.Context(), env.DB.Scoped(fixtures.JlTgBobID), fixtures.ContactJlTgBobBobID)
	require.NoError(t, err)
	telegram, ok := lo.Find(consent.Channels, func(c contactconsent.Channel) bool { return c.Channel == channels.Telegram })
	require.True(t, ok)
	user, ok := lo.Find(telegram.History, func(h contactconsent.DestinationHistory) bool {
		return lo.FromPtr(h.Destination) == strconv.Itoa(optOutUser)
	})
	require.True(t, ok)
	facts := lo.Map(user.Entries, func(e contactconsent.HistoryEntry, _ int) string {
		return fmt.Sprintf("%s source=%s changed nothing=%t", e.Kind, lo.FromPtr(e.SendingSource).Kind(), e.ChangedNothing)
	})
	// Not their order: telegram.unsubscribed occurs when it is recorded, telegram.resubscribed at
	// the update's date.
	assert.ElementsMatch(t, []string{
		"opted_out source=everything changed nothing=false",
		"returned source=everything changed nothing=false",
	}, facts)
}

// A `/start <token>` that binds the chat of an opted-out user lifts the opt-out and records
// telegram.bound only: the new Binding is the evidence of the return (ADR 0211).
func TestAStartThatBindsAChatRecordsTelegramBoundAndNoResubscribed(t *testing.T) {
	env := testhelper.Setup(t)
	bot := boundBob(t, env)
	other := env.JlTelegram(t, fixtures.JlTgBobID, fixtures.IntegrationJlTgBobBotBID)
	// A minute before the start: two bots' observations are ordered by when they occurred.
	env.PostTelegramUpdate(t, bot, testhelper.TelegramMessageAt(1001, optOutUser, time.Date(2025, 12, 31, 23, 59, 0, 0, time.UTC).Unix(), "/stop"))

	// test writes: the Binding the start of the second bot makes is the operation under test: the new Binding is the evidence of the return.
	env.BindTelegramIn(t, fixtures.JlTgBobID, other, fixtures.ContactJlTgBobBobID, optOutUser, 1002)

	stillStopped := optedOut(t, env, optOutUser)
	assert.False(t, stillStopped)
	env.QueuedOne(t, systemevent.TelegramBound, map[string]any{"contactId": fixtures.ContactJlTgBobBobID, "integrationId": other.Integration.ID})
	returned := resubscribed(t, env)
	assert.Empty(t, returned)
}

// A `/start` or an unblock from a user with no opt-out lifts nothing and records no return.
func TestAReturnWithNoOptOutRecordsNoResubscribed(t *testing.T) {
	env := testhelper.Setup(t)
	bot := boundBob(t, env)

	env.PostTelegramUpdate(t, bot, testhelper.TelegramMessage(1001, optOutUser, "/start"))
	env.PostTelegramUpdate(t, bot, memberStatus(1002, optOutUser, "member"))

	returned := resubscribed(t, env)
	assert.Empty(t, returned)
}

func TestADeactivatedUserLosesTheBindingAndHasNoOptOut(t *testing.T) {
	env := testhelper.Setup(t)
	bot := boundBob(t, env)
	row := env.Unscoped.Integration.GetX(t.Context(), testhelper.Key(bot.Integration.ID))
	// Telegram sends no update for a deleted account (a send learns it), so the fact is handed to the
	// interpreter as an adapter would hand it.
	res := inbound.Result{ReachabilityChanges: []inbound.ReachabilityChange{
		{ID: "1", Destination: strconv.Itoa(optOutUser), Reachable: false, Reason: inbound.Deactivated},
	}}

	// test writes: interpreting the deactivation is the transition whose effects the test checks.
	err := callbackinterpretation.New(env.Unscoped, env.Bus, testhelper.Module[*integrations.Module](env), testhelper.Module[*outboundmessages.Module](env), bindings.NewChats(env.Bus, time.Now), time.Now).Interpret(t.Context(), events.Ingest(env.DB.Scoped(fixtures.JlTgBobID)), callbackinterpretation.InterpretInput{Integration: row, Adapter: inboundadapter.Telegram, Result: res})

	require.NoError(t, err)
	bound := env.Unscoped.Binding.Query().Where(binding.WorkspaceID(fixtures.JlTgBobID), binding.Destination(strconv.Itoa(optOutUser))).AllX(t.Context())
	assert.Empty(t, bound)
	env.QueuedOne(t, systemevent.TelegramUnbound, map[string]any{"contactId": fixtures.ContactJlTgBobBobID})
	stopped := optedOut(t, env, optOutUser)
	assert.False(t, stopped)
	unsubscribed := env.QueuedMatching(t, systemevent.TelegramUnsubscribed, nil)
	assert.Empty(t, unsubscribed)
}

func TestAPressOnTheUnsubscribeButtonIsAttributedAndAnswered(t *testing.T) {
	env := testhelper.Setup(t)
	bot := boundBob(t, env)
	automationID := int64(fixtures.AutomationJlTgBobUnsubscribeButtonID)
	runID := standingOn(t, env, automationID, fixtures.ContactJlTgBobBobID)
	runSteps(t, env)
	sends := env.Telegram.RequestsOf(telegramtest.SendMessage)
	sentChats := requestParams(sends, "chat_id")
	require.Equal(t, []string{strconv.Itoa(optOutUser)}, sentChats)
	assert.JSONEq(t, `{"inline_keyboard":[[{"text":"Stop messages","callback_data":"unsubscribe"}]]}`, sends[0].String("reply_markup"))
	sent := env.Unscoped.OutboundMessage.Query().Where(outboundmessage.AutomationRunID(runID)).OnlyX(t.Context())
	require.NotNil(t, sent.ProviderMessageID, "the id Telegram gave the message is kept to resolve a press")
	messageID := sent.ProviderMessageID

	posted := env.PostTelegramUpdate(t, bot, pressed(1005, optOutUser, mustInt(t, *messageID), "cb-77", "unsubscribe"))

	assert.Equal(t, 200, posted.Code)
	stopped := optedOut(t, env, optOutUser)
	assert.True(t, stopped)
	unsubscribed := env.QueuedOne(t, systemevent.TelegramUnsubscribed, map[string]any{
		"contactId": fixtures.ContactJlTgBobBobID, "via": events.UnsubscribedByButton,
	})
	assert.Equal(t, strconv.FormatInt(automationID, 10), fmt.Sprint(unsubscribed.Data["automationId"]), "attributed to the Automation the message came from")
	answers := env.Telegram.RequestsOf(telegramtest.AnswerCallbackQuery)
	answered := requestParams(answers, "callback_query_id")
	require.Equal(t, []string{"cb-77"}, answered)
	assert.Equal(t, bot.Token, answers[0].Token)
}

func TestAPressOnAnotherButtonIsAnsweredAndChangesNothing(t *testing.T) {
	env := testhelper.Setup(t)
	bot := boundBob(t, env)

	env.PostTelegramUpdate(t, bot, pressed(1005, optOutUser, 9, "cb-9", "something-else"))

	stopped := optedOut(t, env, optOutUser)
	assert.False(t, stopped)
	answers := env.Telegram.RequestsOf(telegramtest.AnswerCallbackQuery)
	answered := requestParams(answers, "callback_query_id")
	assert.Equal(t, []string{"cb-9"}, answered)
}

func TestAnAnswerThatFailsDoesNotFailTheRecordedPress(t *testing.T) {
	env := testhelper.Setup(t)
	bot := boundBob(t, env)
	env.Telegram.Fail(telegramtest.AnswerCallbackQuery, telegramtest.BadRequest("query is too old"))

	posted := env.PostTelegramUpdate(t, bot, pressed(1005, optOutUser, 9, "cb-old", "unsubscribe"))

	assert.Equal(t, 200, posted.Code)
	stopped := optedOut(t, env, optOutUser)
	assert.True(t, stopped)
}

func TestABlockedSendIsTheOptOutAndTheBindingIsNotAccepted(t *testing.T) {
	env := testhelper.Setup(t)
	// Bob is Bound to two chats of the bot, users 4101 and 4102 (BindingJlTgTwoChatsFirst, BindingJlTgTwoChatsSecond).
	env.JlTelegram(t, fixtures.JlTgTwoChatsID, fixtures.IntegrationJlTgTwoChatsBotID)
	automationID := int64(fixtures.AutomationJlTgTwoChatsHelloID)
	env.Telegram.FailChat(telegramtest.SendMessage, optOutUser, telegramtest.Blocked)
	runID := standingOn(t, env, automationID, fixtures.ContactJlTgTwoChatsBobID)

	runSteps(t, env)

	blocked := optedOut(t, env, optOutUser)
	assert.True(t, blocked)
	accepted := optedOut(t, env, 4102)
	assert.False(t, accepted)
	unsubscribed := env.QueuedOne(t, systemevent.TelegramUnsubscribed, map[string]any{"via": events.UnsubscribedByBlock, "automationId": automationID})
	assert.Equal(t, strconv.Itoa(fixtures.ContactJlTgTwoChatsBobID), fmt.Sprint(unsubscribed.Data["contactId"]))
	msg := env.Unscoped.OutboundMessage.Query().Where(outboundmessage.AutomationRunID(runID)).OnlyX(t.Context())
	assert.Equal(t, outboundmessage.DeliveryStateSent, msg.DeliveryState)
	assert.Equal(t, "4102", msg.Destination, "the first Binding that accepted it, not the blocked one")
}

func TestASendToOnlyABlockedChatIsSkippedAsUnsubscribed(t *testing.T) {
	env := testhelper.Setup(t)
	boundBob(t, env)
	automationID := int64(fixtures.AutomationJlTgBobHelloID)
	env.Telegram.FailChat(telegramtest.SendMessage, optOutUser, telegramtest.Blocked)
	runID := standingOn(t, env, automationID, fixtures.ContactJlTgBobBobID)

	runSteps(t, env)

	stopped := optedOut(t, env, optOutUser)
	assert.True(t, stopped)
	msg := env.Unscoped.OutboundMessage.Query().Where(outboundmessage.AutomationRunID(runID)).OnlyX(t.Context())
	assert.Equal(t, outboundmessage.DeliveryStateSkipped, msg.DeliveryState)
	assert.Equal(t, skipreason.UnsubscribedEverything, *msg.SkippedReason)
}

func TestARecordedOptOutByHandOnTelegramCoversTheUser(t *testing.T) {
	env := testhelper.Setup(t)
	boundBob(t, env)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.JlTgBobID, apitokens.ScopeContactsWrite))

	// test writes: recording the opt-out by hand through /api is the operation under test: it must cover the Telegram user
	createdAnswer, err := c.UnsubscribesCreate(t.Context(), &externalapi.CreateUnsubscribeInput{
		Channel:     externalapi.NewOptConsentChannel(externalapi.ConsentChannelTelegram),
		Destination: strconv.Itoa(optOutUser),
	}, externalapi.UnsubscribesCreateParams{})

	require.NoError(t, err)
	created := createdAnswer.Response
	assert.Equal(t, externalapi.ConsentChannelTelegram, created.Channel)
	assert.Equal(t, externalapi.SendingSource{Kind: externalapi.SendingSourceKindEverything}, created.SendingSource)
	stopped := optedOut(t, env, optOutUser)
	assert.True(t, stopped)
	unsubscribed := env.QueuedOne(t, systemevent.TelegramUnsubscribed, map[string]any{"via": events.UnsubscribedByAPI})
	assert.Equal(t, strconv.Itoa(fixtures.ContactJlTgBobBobID), fmt.Sprint(unsubscribed.Data["contactId"]))
}

func TestAManualTelegramSuppressionStopsEverySendToTheUser(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeSuppressionsWrite)

	// test writes: creating the manual Telegram suppression through /api is the operation under test: it must stop every send to the user
	createdAnswer, err := c.SuppressionsCreate(t.Context(), &externalapi.CreateSuppressionInput{
		Channel:     externalapi.NewOptSuppressionChannel(externalapi.SuppressionChannelTelegram),
		Destination: strconv.Itoa(optOutUser),
	}, externalapi.SuppressionsCreateParams{})

	require.NoError(t, err)
	created := createdAnswer.Response
	assert.Equal(t, externalapi.SuppressionChannelTelegram, created.Channel)
	d, err := eligibility.New().Check(t.Context(), env.DB.Scoped(fixtures.AcmeID), eligibility.CheckInput{Channel: channels.Telegram, Destination: strconv.Itoa(optOutUser), Mode: eligibility.Transactional()})
	require.NoError(t, err)
	assert.Equal(t, skipreason.Suppressed, d.Reason)
}

func TestAManualTelegramDestinationThatIsNoUserIdIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeSuppressionsWrite)

	// test writes: creating the manual suppression for a destination that is no user id is the operation under test: it must be refused
	_, err := c.SuppressionsCreate(t.Context(), &externalapi.CreateSuppressionInput{
		Channel:     externalapi.NewOptSuppressionChannel(externalapi.SuppressionChannelTelegram),
		Destination: "@alice",
	}, externalapi.SuppressionsCreateParams{})

	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
}

// stopFrom is Bob stopping in Telegram from a message of JlTgBob that came from broadcastID or
// automationID, through the button on a received message (the Channel stops' StopTelegram).
func stopFrom(t *testing.T, env *testhelper.TestEnv, broadcastID, automationID int64) {
	t.Helper()
	msg := &ent.OutboundMessage{ContactID: new(int64(fixtures.ContactJlTgBobBobID))}
	if broadcastID != 0 {
		// The parked recipient has received its message, a fixture.
		msg = env.Unscoped.OutboundMessage.GetX(t.Context(), fixtures.OutboundMessageJlTgBobStopID)
	}
	if automationID != 0 {
		msg.AutomationID = &automationID
	}
	err := env.Bus.WithinScopedTx(t.Context(), env.DB.Scoped(fixtures.JlTgBobID), func(ts *ent.Scoped, _ events.Publisher) error {
		// test writes: the Telegram stop from the button on a received message is the operation under test: its attribution to the Broadcast or Automation is asserted
		return testhelper.Module[*channelstop.Module](env).StopTelegram(t.Context(), ts, channelstop.TelegramStop{
			Destination: strconv.Itoa(optOutUser), Via: events.UnsubscribedByButton,
			OutboundMessageID: msg.ID, ContactID: lo.FromPtr(msg.ContactID), BroadcastID: lo.FromPtr(msg.BroadcastID), AutomationID: lo.FromPtr(msg.AutomationID),
			At: time.Now(), DedupKey: "test:stop",
		})
	})
	require.NoError(t, err)
}

// The Broadcast counts a Telegram stop made from its message when the broadcasts consumer works
// message.unsubscribed: the recipient row is the broadcasts module's (ADR 0102), and a repeated
// job counts nothing more.
func TestATelegramStopOfABroadcastsMessageCountsTheUnsubscribeOnceItsConsumerRuns(t *testing.T) {
	env := testhelper.Setup(t)
	boundBob(t, env)

	stopFrom(t, env, fixtures.BroadcastJlTgBobArchivedID, 0)
	before := env.Unscoped.BroadcastRecipient.GetX(t.Context(), fixtures.BroadcastRecipientJlTgBobBobID).UnsubscribedAt
	env.PerformEnqueuedJobs(t, jobs.BroadcastUnsubscribeEventArgs{})
	counted := env.Unscoped.BroadcastRecipient.GetX(t.Context(), fixtures.BroadcastRecipientJlTgBobBobID).UnsubscribedAt
	env.PerformEnqueuedJobs(t, jobs.BroadcastUnsubscribeEventArgs{})
	again := env.Unscoped.BroadcastRecipient.GetX(t.Context(), fixtures.BroadcastRecipientJlTgBobBobID).UnsubscribedAt

	assert.Nil(t, before, "the opt-out's transaction leaves the count to the consumer")
	require.NotNil(t, counted)
	require.NotNil(t, again)
	assert.True(t, counted.Equal(*again), "counted once")
}

func TestATelegramStopOfAMessageWithoutABroadcastCountsNothing(t *testing.T) {
	env := testhelper.Setup(t)
	boundBob(t, env)

	stopFrom(t, env, 0, fixtures.AutomationJlTgBobHelloID)
	env.PerformEnqueuedJobs(t, jobs.BroadcastUnsubscribeEventArgs{})

	attributed := env.JobsOf(t, jobs.BroadcastUnsubscribeEventArgs{}.Kind())
	assert.Empty(t, attributed)
	assert.Nil(t, env.Unscoped.BroadcastRecipient.GetX(t.Context(), fixtures.BroadcastRecipientJlTgBobBobID).UnsubscribedAt)
}

// A `/start` lifts an opt-out of everything a Telegram unsubscribe link made, so a second click on
// the link is a new opt-out: it records telegram.unsubscribed again, attributed to the Broadcast,
// and its attribution fact, however often the same link was followed before.
func TestATelegramLinkClickedAgainAfterAStartIsANewOptOut(t *testing.T) {
	env := testhelper.Setup(t)
	bot := boundBob(t, env)
	link := linktarget.Unsubscribe{
		Channel: channels.Telegram, Source: sendingsource.Everything(), Destination: strconv.Itoa(optOutUser),
		WorkspaceID: fixtures.JlTgBobID, ContactID: fixtures.ContactJlTgBobBobID, BroadcastID: fixtures.BroadcastJlTgBobArchivedID,
		OutboundMessageID: fixtures.OutboundMessageJlTgBobStopID,
	}
	clock := testhelper.NewClock(time.Now())
	u := unsubscriberecording.New(env.Bus, testhelper.Module[*outboundmessages.Module](env), testhelper.Module[*automations.Module](env), testhelper.Module[*unsubscribes.Module](env),
		testhelper.Module[*channelstop.Module](env), testhelper.Module[*contactconsent.Module](env), testhelper.Module[*topics.Module](env), clock.Now)
	scope := env.DB.Scoped(fixtures.JlTgBobID)
	// test writes: the first click of the unsubscribe link is the operation under test: it records the opt-out the later START lifts
	require.NoError(t, u.RecordLink(t.Context(), scope, link))
	firstOptOut := env.Unscoped.Unsubscribe.Query().Where(
		unsubscribe.ChannelEQ(channels.Telegram), unsubscribe.Destination(strconv.Itoa(optOutUser)),
	).OnlyX(t.Context())
	// The start is sent after the click (Telegram dates it, to the second), the second click after it.
	env.PostTelegramUpdate(t, bot, testhelper.TelegramMessageAt(1002, optOutUser, clock.Now().Unix()+1, "/start"))
	stoppedAfterStart := optedOut(t, env, optOutUser)
	require.False(t, stoppedAfterStart)
	clock.Advance(2 * time.Second)

	// test writes: the second click after the START is the operation under test: it must record a new opt-out attributed to the Broadcast
	require.NoError(t, u.RecordLink(t.Context(), scope, link))

	stopped := optedOut(t, env, optOutUser)
	assert.True(t, stopped)
	secondOptOut := env.Unscoped.Unsubscribe.Query().Where(
		unsubscribe.ChannelEQ(channels.Telegram), unsubscribe.Destination(strconv.Itoa(optOutUser)),
	).OnlyX(t.Context())
	recorded := env.QueuedMatching(t, systemevent.TelegramUnsubscribed, map[string]any{
		"contactId": fixtures.ContactJlTgBobBobID, "broadcastId": fixtures.BroadcastJlTgBobArchivedID, "via": events.UnsubscribedByLink,
	})
	recordedKeys := lo.Map(recorded, func(m testhelper.QueuedMessage, _ int) any { return m.Data["dedupId"] })
	assert.Equal(t, []any{
		fmt.Sprintf("opt-out:%d/unsubscribed/%d", firstOptOut.ID, fixtures.ContactJlTgBobBobID),
		fmt.Sprintf("opt-out:%d/unsubscribed/%d", secondOptOut.ID, fixtures.ContactJlTgBobBobID),
	}, recordedKeys, "each opt-out records its own Event")
	attributed := queuedArgs[jobs.BroadcastUnsubscribeEventArgs](t, env, jobs.BroadcastUnsubscribeEventArgs{}.Kind())
	attributedMessages := lo.Map(attributed, func(args jobs.BroadcastUnsubscribeEventArgs, _ int) int64 { return args.MessageID })
	assert.Equal(t, []int64{fixtures.OutboundMessageJlTgBobStopID, fixtures.OutboundMessageJlTgBobStopID}, attributedMessages,
		"and its own attribution fact")
}

// A telegram.unsubscribed names the bot it came through: one made by the link of a message names
// the bot the message went out through, so the Contact's page ties the opt-out to that chat's user.
func TestATelegramLinkOptOutNamesTheBotOfItsMessage(t *testing.T) {
	env := testhelper.Setup(t)
	bot := boundBob(t, env)
	link := linktarget.Unsubscribe{
		Channel: channels.Telegram, Source: sendingsource.Everything(), Destination: strconv.Itoa(optOutUser),
		WorkspaceID: fixtures.JlTgBobID, ContactID: fixtures.ContactJlTgBobBobID, BroadcastID: fixtures.BroadcastJlTgBobArchivedID,
		OutboundMessageID: fixtures.OutboundMessageJlTgBobStopID,
	}
	u := unsubscriberecording.New(env.Bus, testhelper.Module[*outboundmessages.Module](env), testhelper.Module[*automations.Module](env), testhelper.Module[*unsubscribes.Module](env),
		testhelper.Module[*channelstop.Module](env), testhelper.Module[*contactconsent.Module](env), testhelper.Module[*topics.Module](env), time.Now)

	// test writes: the link click is the operation under test: the telegram.unsubscribed it records must name the bot the message went out through
	require.NoError(t, u.RecordLink(t.Context(), env.DB.Scoped(fixtures.JlTgBobID), link))

	unsubscribed := testhelper.Queued[*contactevents.TelegramUnsubscribed](t, env, systemevent.TelegramUnsubscribed)
	bots := lo.Map(unsubscribed, func(e *contactevents.TelegramUnsubscribed, _ int) int64 { return e.IntegrationID })
	assert.Equal(t, []int64{testhelper.Key(bot.Integration.ID)}, bots)
}
