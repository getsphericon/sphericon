package jobs_test

import (
	"fmt"
	"github.com/getsphericon/sphericon/internal/domain/contacts/unsubscribes"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/automationrun"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/unsubscribe"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/infra/messaging/telegram/telegramtest"
	"github.com/getsphericon/sphericon/internal/kernel/automationstep"
	"github.com/getsphericon/sphericon/internal/kernel/channels"
	"github.com/getsphericon/sphericon/internal/kernel/eventmatcher"
	"github.com/getsphericon/sphericon/internal/kernel/sendingsource"
	"github.com/getsphericon/sphericon/internal/kernel/skipreason"
	"github.com/getsphericon/sphericon/internal/kernel/systemevent"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The Telegram send step (ADR 0081): a bound Contact gets the rendered text through the bot the
// step names, a Contact with no Binding is skipped and the sequence goes on. The bot is the fake
// Bot API; the step runs through the Outbound module of the harness, which builds it as production.

// telegramAutomation creates and publishes an Automation triggered on telegram.bound that runs
// steps, and returns its id.
func telegramAutomation(t *testing.T, env *testhelper.TestEnv, steps ...automationstep.Step) int64 {
	t.Helper()
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.AcmeID)
	m := testhelper.Module[*automations.Module](env)
	created, err := m.Create(ctx, s, automations.CreateInput{
		Name: "Telegram welcome", Trigger: automations.EventTrigger{Matcher: eventmatcher.Matcher{Action: systemevent.TelegramBound}}, ExitEvents: []eventmatcher.Matcher{}, Steps: new(automationstep.Root(steps...)),
	})
	require.NoError(t, err)
	_, err = m.Publish(ctx, s, created.ID, testhelper.AutomationRevisionIn(ctx, t, s, created.ID))
	require.NoError(t, err)
	return created.ID
}

// telegramStep is a Telegram step through the bot.
func telegramStep(bot testhelper.TelegramBot, text string) automationstep.Step {
	id := testhelper.Key(bot.Integration.ID)
	return automationstep.New(automationstep.Telegram{IntegrationID: &id, Text: text})
}

// runSteps drives the queued steps through the harness's own Outbound module.
func runSteps(t *testing.T, env *testhelper.TestEnv) {
	t.Helper()
	env.RunQueuedSteps(t, stepperAt(env, testhelper.Module[*outboundmessages.Module](env), passingClock()))
}

func TestATelegramStepSendsTheRenderedAndEscapedTextToTheBoundChat(t *testing.T) {
	env := testhelper.Setup(t)
	bot := env.AcmeTelegram(t)
	env.Unscoped.Contact.UpdateOneID(fixtures.ContactBobID).SetFirstName("<i>Bob</i> & co").ExecX(t.Context())
	automationID := int64(fixtures.AutomationJobsTelegramEscapedID)
	env.BindTelegram(t, bot, fixtures.ContactBobID, 555001, 555001)
	runID := int64(fixtures.AutomationRunJobsTelegramEscapedBobID)
	queueStep(t, env, runID)

	runSteps(t, env)

	sends := env.Telegram.RequestsOf(telegramtest.SendMessage)
	chats := chatsSentTo(env)
	require.Equal(t, []string{"555001"}, chats)
	assert.Equal(t, bot.Token, sends[0].Token)
	assert.Equal(t, "HTML", sends[0].String("parse_mode"))
	assert.Equal(t, "Hi &lt;i&gt;Bob&lt;/i&gt; &amp; co, <b>welcome</b>", sends[0].String("text"))
	assert.Equal(t, automationrun.ProgressStateCompleted, env.Unscoped.AutomationRun.GetX(t.Context(), runID).ProgressState)
	msg := env.Unscoped.OutboundMessage.Query().Where(outboundmessage.AutomationRunID(runID)).OnlyX(t.Context())
	assert.Equal(t, outboundmessage.DeliveryStateSent, msg.DeliveryState)
	assert.Equal(t, channels.Telegram, msg.Channel)
	assert.Equal(t, "555001", msg.Destination)
	env.QueuedOne(t, systemevent.TelegramSent, map[string]any{
		"contactId": fixtures.ContactBobID, "automationId": automationID, "destination": "555001", "integrationId": bot.Integration.ID,
	})
}

func TestAContactWithTwoBindingsGetsTwoCallsAndOneOutboundMessage(t *testing.T) {
	env := testhelper.Setup(t)
	bot := env.AcmeTelegram(t)
	env.BindTelegram(t, bot, fixtures.ContactBobID, 555011, 555011)
	env.BindTelegram(t, bot, fixtures.ContactBobID, 555012, 555012)
	runID := int64(fixtures.AutomationRunJobsTelegramHelloBobID)
	queueStep(t, env, runID)

	runSteps(t, env)

	chats := lo.Map(env.Telegram.RequestsOf(telegramtest.SendMessage), func(r telegramtest.Request, _ int) string { return r.String("chat_id") })
	assert.Equal(t, []string{"555011", "555012"}, chats)
	destinations := env.Unscoped.OutboundMessage.Query().Where(outboundmessage.AutomationRunID(runID)).Select(outboundmessage.FieldDestination).StringsX(t.Context())
	assert.Equal(t, []string{"555011"}, destinations, "the first Binding that accepted it")
	sent := env.QueuedOne(t, systemevent.TelegramSent, nil)
	assert.Equal(t, "555011", sent.Data["destination"])
}

func TestAMixedSequenceSendsTheEmailsAndRecordsTheTelegramSkipForAContactWithNoBinding(t *testing.T) {
	env := testhelper.Setup(t)
	env.AcmeTelegram(t)
	runID := int64(fixtures.AutomationRunJobsTelegramBetweenEmailsBobID)
	queueStep(t, env, runID)

	runSteps(t, env)

	subjects := lo.Map(env.CustomerMail.Messages(), func(m messaging.EmailMessage, _ int) string { return m.Subject })
	assert.Equal(t, []string{"First", "Last"}, subjects)
	assert.Empty(t, env.Telegram.RequestsOf(telegramtest.SendMessage))
	assert.Equal(t, automationrun.ProgressStateCompleted, env.Unscoped.AutomationRun.GetX(t.Context(), runID).ProgressState)
	skipped := env.Unscoped.OutboundMessage.Query().Where(outboundmessage.AutomationRunID(runID), outboundmessage.DeliveryStateEQ(outboundmessage.DeliveryStateSkipped)).OnlyX(t.Context())
	assert.Equal(t, skipreason.NoDestination, *skipped.SkippedReason)
	telegramStepID := env.StepIDAt(t, runID, 1)
	assert.Equal(t, telegramStepID, *skipped.AutomationStepID)
	sent := env.QueuedMatching(t, systemevent.TelegramSent, nil)
	assert.Empty(t, sent)
}

func TestARenderedTextOverTheLimitFailsThatMessageAlone(t *testing.T) {
	env := testhelper.Setup(t)
	bot := env.AcmeTelegram(t)
	env.Unscoped.Contact.UpdateOneID(fixtures.ContactBobID).SetFirstName(strings.Repeat("x", 300)).ExecX(t.Context())
	automationID := telegramAutomation(t, env, telegramStep(bot, strings.Repeat("a", 4000)+"{{ first_name }}"))
	env.BindTelegram(t, bot, fixtures.ContactBobID, 555021, 555021)
	runID := enrollVia(t, env, automationID, fixtures.ContactBobID)

	err := stepOnce(t, env, stepperWith(env, testhelper.Module[*outboundmessages.Module](env)), runID)

	require.ErrorContains(t, err, "content_too_long", "the Enrollment fails with the message's reason")
	assert.Equal(t, automationrun.ProgressStateFailed, env.Unscoped.AutomationRun.GetX(t.Context(), runID).ProgressState)

	assert.Empty(t, env.Telegram.RequestsOf(telegramtest.SendMessage))
	msg := env.Unscoped.OutboundMessage.Query().Where(outboundmessage.AutomationRunID(runID)).OnlyX(t.Context())
	assert.Equal(t, outboundmessage.DeliveryStateFailed, msg.DeliveryState)
	assert.Equal(t, "content_too_long", *msg.Failure)
}

func TestATelegramStepWithAnImageSendsAPhotoWithTheCaptionAndButtons(t *testing.T) {
	env := testhelper.Setup(t)
	bot := env.AcmeTelegram(t)
	env.BindTelegram(t, bot, fixtures.ContactBobID, 555031, 555031)
	queueStep(t, env, fixtures.AutomationRunJobsTelegramPhotoBobID)

	runSteps(t, env)

	assert.Empty(t, env.Telegram.RequestsOf(telegramtest.SendMessage))
	photos := env.Telegram.RequestsOf(telegramtest.SendPhoto)
	photoChats := lo.Map(photos, func(r telegramtest.Request, _ int) string { return r.String("chat_id") })
	require.Equal(t, []string{"555031"}, photoChats)
	assert.Equal(t, "https://cdn.example.com/a.png", photos[0].String("photo"))
	assert.Equal(t, "Look <b>here</b>", photos[0].String("caption"))
	assert.Equal(t, "HTML", photos[0].String("parse_mode"))
	assert.Regexp(t,
		`^\{"inline_keyboard":\[\[\{"text":"Open","url":"https?://[^"/]+/c/[A-Za-z0-9_-]+"\}\],\[\{"text":"More","url":"https?://[^"/]+/c/[A-Za-z0-9_-]+"\}\]\]\}$`,
		photos[0].String("reply_markup"), "the link buttons are short links (ADR 0083)")
}

func TestTurningTheLinkPreviewOffSetsTheOption(t *testing.T) {
	env := testhelper.Setup(t)
	bot := env.AcmeTelegram(t)
	env.BindTelegram(t, bot, fixtures.ContactBobID, 555041, 555041)
	queueStep(t, env, fixtures.AutomationRunJobsTelegramPreviewOffBobID)

	runSteps(t, env)

	sends := env.Telegram.RequestsOf(telegramtest.SendMessage)
	chats := chatsSentTo(env)
	require.Equal(t, []string{"555041", "555041"}, chats)
	assert.JSONEq(t, `{"is_disabled":true}`, sends[0].String("link_preview_options"))
	assert.Empty(t, sends[1].String("link_preview_options"), "on by default")
}

func TestARenderedCaptionOverTheCaptionLimitFails(t *testing.T) {
	env := testhelper.Setup(t)
	bot := env.AcmeTelegram(t)
	env.Unscoped.Contact.UpdateOneID(fixtures.ContactBobID).SetFirstName(strings.Repeat("x", 100)).ExecX(t.Context())
	id := testhelper.Key(bot.Integration.ID)
	step := automationstep.New(automationstep.Telegram{
		IntegrationID: &id, Text: strings.Repeat("a", 950) + "{{ first_name }}", ImageURL: "https://cdn.example.com/a.png",
	})
	automationID := telegramAutomation(t, env, step)
	env.BindTelegram(t, bot, fixtures.ContactBobID, 555051, 555051)
	runID := enrollVia(t, env, automationID, fixtures.ContactBobID)

	err := stepOnce(t, env, stepperWith(env, testhelper.Module[*outboundmessages.Module](env)), runID)

	require.ErrorContains(t, err, "content_too_long")
	assert.Empty(t, env.Telegram.RequestsOf(telegramtest.SendPhoto))
}

func TestTheUnsubscribeLinkOptsTheChatOutOfTheAutomationOnTelegramOnly(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	bot := env.AcmeTelegram(t)
	emailOptOuts := func() []int64 {
		return env.Unscoped.Unsubscribe.Query().Where(unsubscribe.ChannelEQ(channels.Email), unsubscribe.ContactID(fixtures.ContactBobID)).IDsX(ctx)
	}
	emailBefore := emailOptOuts()
	automationID := int64(fixtures.AutomationJobsTelegramUnsubscribeLinkID)
	env.BindTelegram(t, bot, fixtures.ContactBobID, 555061, 555061)
	queueStep(t, env, fixtures.AutomationRunJobsTelegramUnsubscribeLinkBobID)
	runSteps(t, env)
	sends := env.Telegram.RequestsOf(telegramtest.SendMessage)
	chats := chatsSentTo(env)
	require.Equal(t, []string{"555061"}, chats)
	unsubscribeLink := regexp.MustCompile(`/e/u/([^"]+)"`)
	require.Regexp(t, unsubscribeLink, sends[0].String("text"), "the text carries the unsubscribe link")
	token := unsubscribeLink.FindStringSubmatch(sends[0].String("text"))[1]

	err := env.SiteAnonymous(t).SitePublicUnsubscribesPerform(ctx, siteapi.SitePublicUnsubscribesPerformParams{Token: token})

	require.NoError(t, err)
	optOut := env.Unscoped.Unsubscribe.Query().Where(unsubscribe.DestinationEQ("555061")).OnlyX(ctx)
	assert.Equal(t, channels.Telegram, optOut.Channel)
	optedOutOf, err := unsubscribes.SourceOf(optOut)
	require.NoError(t, err)
	assert.Equal(t, sendingsource.Automation(automationID), optedOutOf)
	emailAfter := emailOptOuts()
	assert.Equal(t, emailBefore, emailAfter, "email to the same Contact keeps sending")
	recorded := env.QueuedMessages(t, systemevent.TelegramUnsubscribed)
	recordedContacts := lo.Map(recorded, func(m testhelper.QueuedMessage, _ int) string { return fmt.Sprint(m.Data["contactId"]) })
	require.Equal(t, []string{strconv.Itoa(fixtures.ContactBobID)}, recordedContacts, "the link records telegram.unsubscribed")
	assert.Equal(t, events.UnsubscribedByLink, recorded[0].Data["via"])
	assert.Equal(t, strconv.FormatInt(automationID, 10), fmt.Sprint(recorded[0].Data["automationId"]))
	emailEvents := env.QueuedMatching(t, systemevent.EmailUnsubscribed, nil)
	assert.Empty(t, emailEvents, "and no email event")

	err = env.SiteAnonymous(t).SitePublicUnsubscribesPerform(ctx, siteapi.SitePublicUnsubscribesPerformParams{Token: token})

	require.NoError(t, err)
	recorded = env.QueuedMessages(t, systemevent.TelegramUnsubscribed)
	recordedContacts = lo.Map(recorded, func(m testhelper.QueuedMessage, _ int) string { return fmt.Sprint(m.Data["contactId"]) })
	assert.Equal(t, []string{strconv.Itoa(fixtures.ContactBobID)}, recordedContacts, "a second click records nothing")
}
