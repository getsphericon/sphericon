package jobs_test

import (
	"fmt"
	"regexp"
	"strconv"
	"testing"

	"github.com/getsphericon/sphericon/internal/vocabulary/runstate"

	"github.com/getsphericon/sphericon/internal/domain/contacts/unsubscribes"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/unsubscribe"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/infra/messaging/telegram/telegramtest"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/deliverystate"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/skipreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// The Telegram send step (ADR 0081): a bound Contact gets the rendered text through the bot the
// step names, a Contact with no Binding is skipped and the sequence goes on. The bot is the fake
// Bot API; the step runs through the Outbound module of the harness, which builds it as production.

// runSteps drives the queued steps through the harness's own Outbound module.
func runSteps(t *testing.T, env *testhelper.TestEnv) {
	t.Helper()
	env.RunQueuedSteps(t, stepperAt(env, testhelper.Module[*outboundmessages.Module](env), passingClock()))
}

func TestATelegramStepSendsTheRenderedAndEscapedTextToTheBoundChat(t *testing.T) {
	env := testhelper.Setup(t)
	bot := env.JtTelegram(t)
	automationID := int64(fixtures.AutomationJtTelegramEscapedID)
	runID := int64(fixtures.AutomationRunJtTelegramEscapedMarkupID)
	queueStep(t, env, runID)

	runSteps(t, env)

	sends := env.Telegram.RequestsOf(telegramtest.SendMessage)
	chats := chatsSentTo(env)
	require.Equal(t, []string{"555001"}, chats)
	assert.Equal(t, bot.Token, sends[0].Token)
	assert.Equal(t, "HTML", sends[0].String("parse_mode"))
	assert.Equal(t, "Hi &lt;i&gt;Bob&lt;/i&gt; &amp; co, <b>welcome</b>", sends[0].String("text"))
	assert.Equal(t, runstate.ProgressStateCompleted, env.Unscoped.AutomationRun.GetX(t.Context(), runID).ProgressState)
	msg := env.Unscoped.OutboundMessage.Query().Where(outboundmessage.AutomationRunID(runID)).OnlyX(t.Context())
	assert.Equal(t, deliverystate.Sent, msg.DeliveryState)
	assert.Equal(t, channels.Telegram, msg.Channel)
	assert.Equal(t, "555001", msg.Destination)
	env.QueuedOne(t, systemevent.MessageSent, map[string]any{
		"contactId": fixtures.ContactJtTelegramMarkupID, "automationId": automationID, "destination": "555001", "integrationId": bot.Integration.ID,
	})
}

func TestAContactWithTwoBindingsGetsTwoCallsAndOneOutboundMessage(t *testing.T) {
	env := testhelper.Setup(t)
	env.JtTelegram(t)
	runID := int64(fixtures.AutomationRunJtTelegramJobsHelloTwoChatsID)
	queueStep(t, env, runID)

	runSteps(t, env)

	chats := lo.Map(env.Telegram.RequestsOf(telegramtest.SendMessage), func(r telegramtest.Request, _ int) string { return r.String("chat_id") })
	assert.Equal(t, []string{"555151", "555152"}, chats)
	destinations := env.Unscoped.OutboundMessage.Query().Where(outboundmessage.AutomationRunID(runID)).Select(outboundmessage.FieldDestination).StringsX(t.Context())
	assert.Equal(t, []string{"555151"}, destinations, "the first Binding that accepted it")
	sent := env.QueuedOne(t, systemevent.MessageSent, nil)
	assert.Equal(t, "555151", sent.Data["destination"])
}

func TestAMixedSequenceSendsTheEmailsAndRecordsTheTelegramSkipForAContactWithNoBinding(t *testing.T) {
	env := testhelper.Setup(t)
	env.JtTelegram(t)
	runID := int64(fixtures.AutomationRunJtTelegramJobsBetweenEmailsNoChatID)
	queueStep(t, env, runID)

	runSteps(t, env)

	subjects := lo.Map(env.CustomerMail.Messages(), func(m messaging.EmailMessage, _ int) string { return m.Subject })
	assert.Equal(t, []string{"First", "Last"}, subjects)
	assert.Empty(t, env.Telegram.RequestsOf(telegramtest.SendMessage))
	assert.Equal(t, runstate.ProgressStateCompleted, env.Unscoped.AutomationRun.GetX(t.Context(), runID).ProgressState)
	skipped := env.Unscoped.OutboundMessage.Query().Where(outboundmessage.AutomationRunID(runID), outboundmessage.DeliveryStateEQ(deliverystate.Skipped)).OnlyX(t.Context())
	assert.Equal(t, skipreason.NoDestination, *skipped.SkippedReason)
	telegramStepID := env.StepIDAt(t, runID, 1)
	assert.Equal(t, telegramStepID, *skipped.AutomationStepID)
	sent := env.QueuedMatching(t, systemevent.MessageSent, map[string]any{"channel": channels.Telegram})
	assert.Empty(t, sent)
}

func TestARenderedTextOverTheLimitFailsThatMessageAlone(t *testing.T) {
	env := testhelper.Setup(t)
	env.JtTelegram(t)
	runID := standingOn(t, env, fixtures.AutomationJtTelegramOverLimitID, fixtures.ContactJtTelegramLongNameID)

	err := stepOnce(t, env, stepperWith(env, testhelper.Module[*outboundmessages.Module](env)), runID)

	require.ErrorContains(t, err, "content_too_long", "the Enrollment fails with the message's reason")
	assert.Equal(t, runstate.ProgressStateFailed, env.Unscoped.AutomationRun.GetX(t.Context(), runID).ProgressState)

	assert.Empty(t, env.Telegram.RequestsOf(telegramtest.SendMessage))
	msg := env.Unscoped.OutboundMessage.Query().Where(outboundmessage.AutomationRunID(runID)).OnlyX(t.Context())
	assert.Equal(t, deliverystate.Failed, msg.DeliveryState)
	assert.Equal(t, "content_too_long", *msg.Failure)
}

func TestATelegramStepWithAnImageSendsAPhotoWithTheCaptionAndButtons(t *testing.T) {
	env := testhelper.Setup(t)
	env.JtTelegram(t)
	queueStep(t, env, fixtures.AutomationRunJtTelegramJobsPhotoBobID)

	runSteps(t, env)

	assert.Empty(t, env.Telegram.RequestsOf(telegramtest.SendMessage))
	photos := env.Telegram.RequestsOf(telegramtest.SendPhoto)
	photoChats := lo.Map(photos, func(r telegramtest.Request, _ int) string { return r.String("chat_id") })
	require.Equal(t, []string{"555011"}, photoChats)
	assert.Equal(t, "https://cdn.example.com/a.png", photos[0].String("photo"))
	assert.Equal(t, "Look <b>here</b>", photos[0].String("caption"))
	assert.Equal(t, "HTML", photos[0].String("parse_mode"))
	assert.Regexp(t,
		`^\{"inline_keyboard":\[\[\{"text":"Open","url":"https?://[^"/]+/c/[A-Za-z0-9_-]+"\}\],\[\{"text":"More","url":"https?://[^"/]+/c/[A-Za-z0-9_-]+"\}\]\]\}$`,
		photos[0].String("reply_markup"), "the link buttons are short links (ADR 0083)")
}

func TestTurningTheLinkPreviewOffSetsTheOption(t *testing.T) {
	env := testhelper.Setup(t)
	env.JtTelegram(t)
	queueStep(t, env, fixtures.AutomationRunJtTelegramJobsPreviewOffBobID)

	runSteps(t, env)

	sends := env.Telegram.RequestsOf(telegramtest.SendMessage)
	chats := chatsSentTo(env)
	require.Equal(t, []string{"555011", "555011"}, chats)
	assert.JSONEq(t, `{"is_disabled":true}`, sends[0].String("link_preview_options"))
	assert.Empty(t, sends[1].String("link_preview_options"), "on by default")
}

func TestARenderedCaptionOverTheCaptionLimitFails(t *testing.T) {
	env := testhelper.Setup(t)
	env.JtTelegram(t)
	runID := standingOn(t, env, fixtures.AutomationJtTelegramCaptionOverLimitID, fixtures.ContactJtTelegramCaptionNameID)

	err := stepOnce(t, env, stepperWith(env, testhelper.Module[*outboundmessages.Module](env)), runID)

	require.ErrorContains(t, err, "content_too_long")
	assert.Empty(t, env.Telegram.RequestsOf(telegramtest.SendPhoto))
}

func TestTheUnsubscribeLinkOptsTheChatOutOfTheAutomationOnTelegramOnly(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	bot := env.JtTelegram(t)
	emailOptOuts := func() []int64 {
		return env.Unscoped.Unsubscribe.Query().Where(unsubscribe.ChannelEQ(channels.Email), unsubscribe.ContactID(fixtures.ContactJtTelegramBobID)).IDsX(ctx)
	}
	emailBefore := emailOptOuts()
	automationID := int64(fixtures.AutomationJtTelegramJobsUnsubscribeLinkID)
	queueStep(t, env, fixtures.AutomationRunJtTelegramJobsUnsubscribeLinkBobID)
	runSteps(t, env)
	sends := env.Telegram.RequestsOf(telegramtest.SendMessage)
	chats := chatsSentTo(env)
	require.Equal(t, []string{"555011"}, chats)
	unsubscribeLink := regexp.MustCompile(`/e/u/([^"]+)"`)
	require.Regexp(t, unsubscribeLink, sends[0].String("text"), "the text carries the unsubscribe link")
	token := unsubscribeLink.FindStringSubmatch(sends[0].String("text"))[1]

	visitor := env.SiteAnonymous(t)
	read := siteapi.SitePublicPreferencesReadParams{Token: token}
	page, err := visitor.SitePublicPreferencesRead(ctx, read)
	require.NoError(t, err)
	assert.Equal(t, siteapi.NewOptSiteMaskedDestination(siteapi.SiteMaskedDestination{Label: "@" + bot.Username}), page.Destination)
	assert.True(t, page.HasContact)
	source := siteapi.SendingSource{Kind: siteapi.SendingSourceKindAutomation, AutomationID: siteapi.NewOptEntityID(testhelper.EID[siteapi.EntityID](automationID))}
	assert.Equal(t, siteapi.NewOptSendingSource(source), page.FirstAction)
	assert.Contains(t, page.Sources, siteapi.SitePreferenceSource{
		Source: source, PublicName: siteapi.NewOptString("Messages about your account"), State: siteapi.SitePreferenceSourceStateReceiving,
	})

	// test writes: the recipient following the unsubscribe link is the operation under test: the test asserts it opts the chat out of the Automation on Telegram only
	_, err = visitor.SitePublicPreferencesCreateOptOut(ctx, &siteapi.SitePreferenceOptOutInput{}, siteapi.SitePublicPreferencesCreateOptOutParams{Token: token})

	require.NoError(t, err)
	optOut := env.Unscoped.Unsubscribe.Query().Where(unsubscribe.DestinationEQ("555011")).OnlyX(ctx)
	assert.Equal(t, channels.Telegram, optOut.Channel)
	optedOutOf, err := unsubscribes.SourceOf(optOut)
	require.NoError(t, err)
	assert.Equal(t, sendingsource.Automation(automationID), optedOutOf)
	emailAfter := emailOptOuts()
	assert.Equal(t, emailBefore, emailAfter, "email to the same Contact keeps sending")
	recorded := env.QueuedMessages(t, systemevent.TelegramUnsubscribed)
	recordedContacts := lo.Map(recorded, func(m testhelper.QueuedMessage, _ int) string { return fmt.Sprint(m.Data["contactId"]) })
	require.Equal(t, []string{strconv.Itoa(fixtures.ContactJtTelegramBobID)}, recordedContacts, "the link records telegram.unsubscribed")
	assert.Equal(t, events.UnsubscribedByLink, recorded[0].Data["via"])
	assert.Equal(t, strconv.FormatInt(automationID, 10), fmt.Sprint(recorded[0].Data["automationId"]))
	emailEvents := env.QueuedMatching(t, systemevent.EmailUnsubscribed, nil)
	assert.Empty(t, emailEvents, "and no email event")

	// test writes: following the same unsubscribe link a second time is the operation under test: the test asserts it records no second event
	_, err = env.SiteAnonymous(t).SitePublicPreferencesCreateOptOut(ctx, &siteapi.SitePreferenceOptOutInput{}, siteapi.SitePublicPreferencesCreateOptOutParams{Token: token})

	require.NoError(t, err)
	recorded = env.QueuedMessages(t, systemevent.TelegramUnsubscribed)
	recordedContacts = lo.Map(recorded, func(m testhelper.QueuedMessage, _ int) string { return fmt.Sprint(m.Data["contactId"]) })
	assert.Equal(t, []string{strconv.Itoa(fixtures.ContactJtTelegramBobID)}, recordedContacts, "a second click records nothing")

	enrollmentsBefore := enrollmentsOf(t, env, automationID, fixtures.ContactJtTelegramBobID)
	runBefore := env.Unscoped.AutomationRun.GetX(ctx, fixtures.AutomationRunJtTelegramJobsUnsubscribeLinkBobID)

	// test writes: a return on the same recent link lifts the Telegram opt-out and records the source's return.
	_, err = visitor.SitePublicPreferencesCreateReturn(ctx, &siteapi.SitePreferenceReturnInput{
		Source: siteapi.SendingSourceInput(source),
	}, siteapi.SitePublicPreferencesCreateReturnParams{Token: token})
	require.NoError(t, err)
	standing := env.Unscoped.Unsubscribe.Query().Where(unsubscribe.ID(optOut.ID)).ExistX(ctx)
	assert.False(t, standing)
	enrollmentsAfter := enrollmentsOf(t, env, automationID, fixtures.ContactJtTelegramBobID)
	runAfter := env.Unscoped.AutomationRun.GetX(ctx, fixtures.AutomationRunJtTelegramJobsUnsubscribeLinkBobID)
	assert.Equal(t, enrollmentsBefore, enrollmentsAfter)
	assert.Equal(t, runBefore.ProgressState, runAfter.ProgressState)

	returns := env.QueuedMessages(t, systemevent.TelegramResubscribed)
	records := lo.Map(returns, func(m testhelper.QueuedMessage, _ int) [3]string {
		return [3]string{fmt.Sprint(m.Data["source"]), fmt.Sprint(m.Data["via"]), fmt.Sprint(m.Data["automationId"])}
	})
	assert.Equal(t, [][3]string{{string(sendingsource.KindAutomation), events.ResubscribedViaPage, strconv.FormatInt(automationID, 10)}}, records)
}
