package jobs_test

import (
	"fmt"
	"regexp"
	"strconv"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/broadcastrecipient"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/unsubscribe"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/contacts/unsubscribes"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/messaging/telegramtest"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/deliverystate"
	"github.com/getsphericon/sphericon/internal/vocabulary/runstate"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/skipreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// A Telegram message of a sender in a Topic is sent under it (ADR 0276): the Topic is its Sending
// source, stamped on it and the one its unsubscribe link and button leave, and an opt-out of the Topic
// stops it. A hand opt-out of a Telegram chat stays of everything, so nothing here is a hand route.

// inTopicOf gives the Automation of the Workspace the Topic, through the Update that does.
func inTopicOf(t *testing.T, env *testhelper.TestEnv, workspaceID, automationID, topicID int64) {
	t.Helper()
	s := scoped.New(env.DB, workspaceID)
	// test writes: the Update under test: it gives the Automation the Topic its Telegram message is then sent under
	_, err := testhelper.Module[*automations.Module](env).Update(t.Context(), s, automationID, automations.UpdateInput{
		Revision: new(testhelper.AutomationRevisionIn(t.Context(), t, s, automationID)), Topic: patch.Set(topicID),
	})
	require.NoError(t, err)
}

// leftTopicOnTelegram records the chat's standing opt-out of the Topic.
func leftTopicOnTelegram(t *testing.T, env *testhelper.TestEnv, workspaceID int64, chat string, topicID int64) {
	t.Helper()
	// test writes: the opt-out of the Topic stands before the message is sent: the send reads it
	env.Unscoped.Unsubscribe.Create().SetWorkspaceID(workspaceID).SetDestination(chat).SetChannel(channels.Telegram).
		SetSendingSource(sendingsource.KindTopic).SetTopicID(topicID).ExecX(t.Context())
}

func TestAPressOnTheButtonOfATelegramMessageUnderATopicLeavesTheTopicNotEverything(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	bot := boundBob(t, env)
	automationID := int64(fixtures.AutomationJlTgBobUnsubscribeButtonID)
	inTopicOf(t, env, fixtures.JlTgBobID, automationID, fixtures.TopicJlTgBobID)
	runID := standingOn(t, env, automationID, fixtures.ContactJlTgBobBobID)
	runSteps(t, env)
	sent := env.Unscoped.OutboundMessage.Query().Where(outboundmessage.AutomationRunID(runID)).OnlyX(ctx)
	assert.Equal(t, sendingsource.KindTopic, *sent.SendingSource, "the message is sent under the Topic")
	assert.Equal(t, int64(fixtures.TopicJlTgBobID), *sent.TopicID)
	assert.Equal(t, automationID, *sent.AutomationID, "and still names the Automation")
	require.NotNil(t, sent.ProviderMessageID)

	posted := env.PostTelegramUpdate(t, bot, pressed(1005, optOutUser, mustInt(t, *sent.ProviderMessageID), "cb-topic", "unsubscribe"))

	assert.Equal(t, 200, posted.Code)
	left := env.Unscoped.Unsubscribe.Query().Where(
		unsubscribe.ChannelEQ(channels.Telegram), unsubscribe.Destination(strconv.FormatInt(optOutUser, 10)),
		unsubscribes.FromSource(sendingsource.Topic(fixtures.TopicJlTgBobID)),
	).ExistX(ctx)
	assert.True(t, left, "the Topic is left")
	everything := optedOut(t, env, optOutUser)
	assert.False(t, everything, "and not everything")
	env.QueuedOne(t, systemevent.TelegramUnsubscribed, map[string]any{
		"contactId": fixtures.ContactJlTgBobBobID, "via": events.UnsubscribedByButton, "scope": sendingsource.Topic(fixtures.TopicJlTgBobID).String(),
	})
}

func TestATelegramMessageOfAnAutomationWhoseTopicWasLeftIsSkippedAndTheEnrollmentMovesOn(t *testing.T) {
	env := testhelper.Setup(t)
	env.JtTelegram(t)
	automationID := int64(fixtures.AutomationJtTelegramJobsUnsubscribeLinkID)
	inTopicOf(t, env, fixtures.JtTelegramID, automationID, fixtures.TopicJtTelegramID)
	leftTopicOnTelegram(t, env, fixtures.JtTelegramID, "555011", fixtures.TopicJtTelegramID)
	runID := standingOn(t, env, automationID, fixtures.ContactJtTelegramBobID)

	runSteps(t, env)

	assert.Empty(t, env.Telegram.RequestsOf(telegramtest.SendMessage), "the Topic stops the message")
	skipped := env.Unscoped.OutboundMessage.Query().Where(outboundmessage.AutomationRunID(runID)).OnlyX(t.Context())
	assert.Equal(t, deliverystate.Skipped, skipped.DeliveryState)
	assert.Equal(t, skipreason.UnsubscribedSource, *skipped.SkippedReason)
	assert.Equal(t, runstate.ProgressStateCompleted, env.Unscoped.AutomationRun.GetX(t.Context(), runID).ProgressState,
		"a Telegram Topic opt-out skips the covered Step and the Enrollment goes on, as an email one does (exits are explicit)")
}

func TestTheUnsubscribeLinkOfATelegramMessageUnderATopicLeavesTheTopic(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	env.JtTelegram(t)
	automationID := int64(fixtures.AutomationJtTelegramJobsUnsubscribeLinkID)
	inTopicOf(t, env, fixtures.JtTelegramID, automationID, fixtures.TopicJtTelegramID)
	runID := standingOn(t, env, automationID, fixtures.ContactJtTelegramBobID)
	runSteps(t, env)
	sends := env.Telegram.RequestsOf(telegramtest.SendMessage)
	require.NotEmpty(t, sends)
	token := regexp.MustCompile(`/e/u/([^"]+)"`).FindStringSubmatch(sends[0].String("text"))[1]
	sent := env.Unscoped.OutboundMessage.Query().Where(outboundmessage.AutomationRunID(runID)).OnlyX(ctx)
	assert.Equal(t, sendingsource.KindTopic, *sent.SendingSource)

	visitor := env.SiteAnonymous(t)
	page, err := visitor.SitePublicPreferencesRead(ctx, siteapi.SitePublicPreferencesReadParams{Token: token})
	require.NoError(t, err)
	topic := siteapi.SendingSource{Kind: siteapi.SendingSourceKindTopic, TopicID: siteapi.NewOptEntityID(testhelper.EID[siteapi.EntityID](fixtures.TopicJtTelegramID))}
	assert.Equal(t, siteapi.NewOptSendingSource(topic), page.FirstAction, "the link leaves the Topic")
	// test writes: the recipient following the unsubscribe link is the operation under test: it opts the chat out of the Topic
	_, err = visitor.SitePublicPreferencesCreateOptOut(ctx, &siteapi.SitePreferenceOptOutInput{}, siteapi.SitePublicPreferencesCreateOptOutParams{Token: token})
	require.NoError(t, err)

	optOut := env.Unscoped.Unsubscribe.Query().Where(unsubscribe.DestinationEQ("555011")).OnlyX(ctx)
	left, err := unsubscribes.SourceOf(optOut)
	require.NoError(t, err)
	assert.Equal(t, sendingsource.Topic(fixtures.TopicJtTelegramID), left)
	recorded := env.QueuedOne(t, systemevent.TelegramUnsubscribed, nil)
	assert.Equal(t, strconv.FormatInt(automationID, 10), fmt.Sprint(recorded.Data["automationId"]),
		"the Event still names the Automation whose message the link was in")
}

func TestATelegramBroadcastUnderATopicSkipsWhoLeftItAndIsSentUnderIt(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	env.LacunaTelegram(t)
	id := int64(fixtures.BroadcastLacunaTelegramHelloID)
	// test writes: the Broadcast is a draft in a Topic, whose Ben has left
	env.Unscoped.Broadcast.UpdateOneID(id).SetTopicID(fixtures.TopicLacunaTelegramID).ExecX(ctx)
	leftTopicOnTelegram(t, env, fixtures.LacunaID, benChat, fixtures.TopicLacunaTelegramID)

	// test writes: the send is the operation under test: it plans the Topic's audience and sends under it
	err := env.SendBroadcastThrough(t, testhelper.Module[*outboundmessages.Module](env), id)
	require.NoError(t, err)

	assert.ElementsMatch(t, []string{tiaChat, tiaOtherChat, eveChat, fayChat}, chatsSentTo(env), "Ben left the Topic, so nothing goes to his chat")
	messages := env.Unscoped.OutboundMessage.Query().Where(outboundmessage.BroadcastID(id)).AllX(ctx)
	require.NotEmpty(t, messages)
	for _, msg := range messages {
		assert.Equal(t, sendingsource.KindTopic, *msg.SendingSource, "each message is sent under the Topic")
		assert.Equal(t, int64(fixtures.TopicLacunaTelegramID), *msg.TopicID)
	}
	frozen := lo.Map(env.Unscoped.BroadcastRecipient.Query().Where(broadcastrecipient.BroadcastID(id)).AllX(ctx), func(r *ent.BroadcastRecipient, _ int) int64 { return r.ContactID })
	assert.NotContains(t, frozen, int64(fixtures.ContactLacunaBenID), "Ben is no recipient of it")
}
