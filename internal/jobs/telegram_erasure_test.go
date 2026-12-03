package jobs_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/binding"
	"github.com/getsphericon/sphericon/ent/consentstamp"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/starttoken"
	"github.com/getsphericon/sphericon/ent/trackedlink"
	"github.com/getsphericon/sphericon/ent/unsubscribe"
	"github.com/getsphericon/sphericon/internal/domain/contacts/bindings"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/contacts/engagementtracking"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/domain/contacts/unsubscribes"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging/telegram/telegramtest"
	"github.com/getsphericon/sphericon/internal/kernel/channels"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/contacterasure"
)

// Erasing a Contact removes its Telegram data and keeps its refusal (ADR 0021, #962).

func eraseContact(t *testing.T, env *testhelper.TestEnv, contactID int64) {
	t.Helper()
	require.NoError(t, contacterasure.New(env.Bus, testhelper.Module[*broadcasts.Module](env), testhelper.Module[*contacts.Module](env), testhelper.Module[*unsubscribes.Module](env), testhelper.Module[*bindings.Chats](env), testhelper.Module[*engagementtracking.Module](env), testhelper.Module[*outboundmessages.Module](env), testhelper.Module[*orders.Module](env), testhelper.Module[*automations.Module](env), time.Now).Erase(t.Context(), env.DB.Scoped(fixtures.AcmeID),
		contacterasure.Identifier{ContactID: contactID}, contacterasure.Requester{Kind: contacterasure.RequesterAPIToken}))
}

// The time a bound user returned is erased with the Contact: no opt-out stands to keep it for
// (ADR 0154), so nothing keeps the user id.
func TestErasingABoundContactRemovesTheStampOfItsReturn(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	bot := env.AcmeTelegram(t)
	const user = 801002
	env.BindTelegram(t, bot, fixtures.ContactTelegramErasableID, user, 1)
	stop := env.PostTelegramUpdate(t, bot, testhelper.TelegramMessage(2, user, "STOP"))
	require.Equal(t, http.StatusOK, stop.Code)
	start := env.PostTelegramUpdate(t, bot, testhelper.TelegramMessage(3, user, "/start"))
	require.Equal(t, http.StatusOK, start.Code)

	eraseContact(t, env, fixtures.ContactTelegramErasableID)

	stamps := env.DB.ConsentStamp.Query().Where(consentstamp.Destination("801002")).IDsX(ctx)
	assert.Empty(t, stamps, "no consent stamp keeps the user id")
}

func TestErasingABoundContactRemovesItsTelegramDataAndKeepsItsOptOut(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.AcmeID)
	bot := env.AcmeTelegram(t)
	const user = 801001
	step := telegramStep(bot, `See <a href="`+textLink+`">the offer</a>`)
	automationID := telegramAutomation(t, env, step)
	env.BindTelegram(t, bot, fixtures.ContactTelegramErasableID, user, 1)
	enrollVia(t, env, automationID, fixtures.ContactTelegramErasableID)
	runSteps(t, env)
	text, buttons := shortPaths(t, env, "801001")
	tracked := trackedLinksOf(t, env, outboundmessage.AutomationID(automationID))
	trackedPaths := shortPathsOf(tracked)
	require.Equal(t, trackedPaths, append(text, buttons...))
	trackedURLs := destinationsOf(tracked)
	require.Equal(t, []string{textLink}, trackedURLs)
	clicked := follow(t, env, text[0], browserUA)
	require.Equal(t, http.StatusFound, clicked.Code)
	tokens := env.DB.StartToken.Query().Where(starttoken.ContactID(fixtures.ContactTelegramErasableID)).IDsX(ctx)
	require.NotEmpty(t, tokens)

	sent, clickedEvent, bound := int64(fixtures.EventTelegramErasableSentID), int64(fixtures.EventTelegramErasableClickedID), int64(fixtures.EventTelegramErasableBoundID)
	received, otherReceived := int64(fixtures.EventTelegramErasableReceivedID), int64(fixtures.EventTelegramBystanderReceivedID)
	stop := env.PostTelegramUpdate(t, bot, testhelper.TelegramMessage(2, user, "STOP"))
	require.Equal(t, http.StatusOK, stop.Code)

	eraseContact(t, env, fixtures.ContactTelegramErasableID)

	bindingsLeft := env.DB.Binding.Query().Where(binding.ContactID(fixtures.ContactTelegramErasableID)).IDsX(ctx)
	assert.Empty(t, bindingsLeft, "no Binding")
	tokensLeft := env.DB.StartToken.Query().Where(starttoken.Or(
		starttoken.ContactID(fixtures.ContactTelegramErasableID), starttoken.IDIn(tokens...))).IDsX(ctx)
	assert.Empty(t, tokensLeft, "no Start token")
	followed := follow(t, env, text[0], browserUA)
	leadsNowhere(t, followed, "the short link leads nowhere")
	linksLeft := env.DB.TrackedLink.Query().Where(trackedlink.URL(textLink)).IDsX(ctx)
	assert.Empty(t, linksLeft)
	assert.False(t, env.DB.Event.Query().Where(event.ID(received)).ExistX(ctx), "the person's words are gone")
	assert.True(t, env.DB.Event.Query().Where(event.ID(otherReceived)).ExistX(ctx), "another Contact's stay")
	for _, id := range []int64{sent, clickedEvent, bound} {
		e := env.DB.Event.GetX(ctx, id)
		assert.Nilf(t, e.ContactID, "%s keeps no Contact", e.Action)
		assert.Nilf(t, e.Email, "%s keeps no email", e.Action)
		assert.Nilf(t, e.URL, "%s keeps no url", e.Action)
		assert.Emptyf(t, e.Properties, "%s keeps no Destination or url", e.Action)
	}
	kept, err := env.DB.Unsubscribe.Query().Where(unsubscribe.Destination("801001"), unsubscribe.ChannelEQ(channels.Telegram)).Only(ctx)
	require.NoError(t, err, "the opt-out stays")
	assert.Nil(t, kept.ContactID, "detached from the Contact")

	// The same Telegram user is bound to another Contact later (not through /start, which lifts
	// the opt-out in the Channel): nothing is sent to it.
	// test writes: a Binding made without /start, which would lift the opt-out in the Channel.
	_, err = s.Binding().Create().SetIntegrationID(int64(bot.Integration.ID)).SetChannel(binding.ChannelTelegram).
		SetDestination("801001").SetChatID("801001").SetContactID(fixtures.ContactAliceID).SetBoundAt(time.Now()).Save(ctx)
	require.NoError(t, err)
	enrollVia(t, env, automationID, fixtures.ContactAliceID)
	runSteps(t, env)
	assert.Empty(t, env.Telegram.RequestsOf(telegramtest.SendMessage)[1:], "the user is still opted out")
}

func TestErasingAContactRemovesTheBindingsAndStartTokensOfItsVisitors(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	const emmaID, emmaPhone = 101, 101
	visitorBindings := env.DB.Binding.Query().Where(binding.VisitorID(emmaPhone)).IDsX(ctx)
	require.NotEmpty(t, visitorBindings)
	require.True(t, env.DB.StartToken.Query().Where(starttoken.ID(fixtures.StartTokenEmmaPhoneOpenID)).ExistX(ctx))

	eraseContact(t, env, emmaID)

	bindingsLeft := env.DB.Binding.Query().Where(binding.Or(binding.VisitorID(emmaPhone), binding.IDIn(visitorBindings...))).IDsX(ctx)
	assert.Empty(t, bindingsLeft, "the Visitor's Binding")
	tokensLeft := env.DB.StartToken.Query().Where(starttoken.Or(
		starttoken.VisitorID(emmaPhone), starttoken.ID(fixtures.StartTokenEmmaPhoneOpenID))).IDsX(ctx)
	assert.Empty(t, tokensLeft, "the Visitor's Start token")
	liamBound := env.DB.Binding.Query().Where(binding.ID(fixtures.BindingLiamID)).ExistX(ctx)
	assert.True(t, liamBound, "another Contact's Binding stays")
}
