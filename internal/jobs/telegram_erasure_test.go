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
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/starttoken"
	"github.com/getsphericon/sphericon/ent/trackedlink"
	"github.com/getsphericon/sphericon/ent/unsubscribe"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/infra/messaging/telegramtest"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/contacterasure"
	"github.com/getsphericon/sphericon/internal/vocabulary/bindingchannel"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// Erasing a Contact removes its Telegram data and keeps its refusal (ADR 0021, #962).

func eraseContact(t *testing.T, env *testhelper.TestEnv, contactID int64) {
	t.Helper()
	// test writes: the Erasure of the Contact is the operation under test of every caller: each asserts what it removes of the Contact's data and what it keeps (its Telegram data and refusal, the address in its notices' source ids)
	require.NoError(t, testhelper.Module[*contacterasure.UseCase](env).Erase(t.Context(), scoped.New(env.DB, fixtures.AcmeID),
		contacterasure.Identifier{ContactID: contactID}, contacterasure.Requester{Kind: contactevents.RequestedByAPIToken}))
}

// The time a bound user returned is erased with the Contact: no opt-out stands to keep it for
// (ADR 0154), so nothing keeps the user id.
func TestErasingABoundContactRemovesTheStampOfItsReturn(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	bot := env.JtTelegram(t)
	const user = 801001
	stop := env.PostTelegramUpdate(t, bot, testhelper.TelegramMessage(2, user, "STOP"))
	require.Equal(t, http.StatusOK, stop.Code)
	start := env.PostTelegramUpdate(t, bot, testhelper.TelegramMessage(3, user, "/start"))
	require.Equal(t, http.StatusOK, start.Code)

	eraseContactIn(t, env, fixtures.JtTelegramID, fixtures.ContactJtTelegramErasableID)

	stamps := env.Unscoped.ConsentStamp.Query().Where(consentstamp.Destination("801001")).IDsX(ctx)
	assert.Empty(t, stamps, "no consent stamp keeps the user id")
}

func TestErasingABoundContactRemovesItsTelegramDataAndKeepsItsOptOut(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := scoped.New(env.DB, fixtures.JtTelegramID)
	bot := env.JtTelegram(t)
	const user = 801001
	automationID := int64(fixtures.AutomationJtTelegramErasureID)
	queueStep(t, env, fixtures.AutomationRunJtTelegramErasureErasableID)
	runSteps(t, env)
	text, buttons := shortPaths(t, env, "801001")
	tracked := trackedLinksOf(t, env, outboundmessage.AutomationID(automationID))
	trackedPaths := shortPathsOf(tracked)
	require.Equal(t, trackedPaths, append(text, buttons...))
	trackedURLs := destinationsOf(tracked)
	require.Equal(t, []string{textLink}, trackedURLs)
	clicked := follow(t, env, text[0], browserUA)
	require.Equal(t, http.StatusFound, clicked.Code)
	tokens := env.Unscoped.StartToken.Query().Where(starttoken.ContactID(fixtures.ContactJtTelegramErasableID)).IDsX(ctx)
	require.NotEmpty(t, tokens)

	sent, clickedEvent, bound := int64(fixtures.EventJtTelegramErasableSentID), int64(fixtures.EventJtTelegramErasableClickedID), int64(fixtures.EventJtTelegramErasableBoundID)
	received, otherReceived := int64(fixtures.EventJtTelegramErasableReceivedID), int64(fixtures.EventJtTelegramBystanderReceivedID)
	stop := env.PostTelegramUpdate(t, bot, testhelper.TelegramMessage(2, user, "STOP"))
	require.Equal(t, http.StatusOK, stop.Code)

	eraseContactIn(t, env, fixtures.JtTelegramID, fixtures.ContactJtTelegramErasableID)

	bindingsLeft := env.Unscoped.Binding.Query().Where(binding.ContactID(fixtures.ContactJtTelegramErasableID)).IDsX(ctx)
	assert.Empty(t, bindingsLeft, "no Binding")
	tokensLeft := env.Unscoped.StartToken.Query().Where(starttoken.Or(
		starttoken.ContactID(fixtures.ContactJtTelegramErasableID), starttoken.IDIn(tokens...))).IDsX(ctx)
	assert.Empty(t, tokensLeft, "no Start token")
	followed := follow(t, env, text[0], browserUA)
	leadsNowhere(t, followed, "the short link leads nowhere")
	linksLeft := env.Unscoped.TrackedLink.Query().Where(trackedlink.WorkspaceID(fixtures.JtTelegramID), trackedlink.URL(textLink)).IDsX(ctx)
	assert.Empty(t, linksLeft)
	assert.False(t, env.Unscoped.Event.Query().Where(event.ID(received)).ExistX(ctx), "the person's words are gone")
	assert.True(t, env.Unscoped.Event.Query().Where(event.ID(otherReceived)).ExistX(ctx), "another Contact's stay")
	for _, id := range []int64{sent, clickedEvent, bound} {
		e := env.Unscoped.Event.GetX(ctx, id)
		assert.Nilf(t, e.ContactID, "%s keeps no Contact", e.Action)
		assert.Nilf(t, e.Email, "%s keeps no email", e.Action)
		assert.Nilf(t, e.URL, "%s keeps no url", e.Action)
		assert.NotContains(t, e.Properties, "destination", "%s keeps no Destination", e.Action)
		assert.NotContains(t, e.Properties, "url", "%s keeps no url", e.Action)
	}
	sentEvent := env.Unscoped.Event.GetX(ctx, sent)
	assert.Equal(t, "telegram", sentEvent.Properties["channel"])
	kept, err := env.Unscoped.Unsubscribe.Query().Where(unsubscribe.Destination("801001"), unsubscribe.ChannelEQ(channels.Telegram)).Only(ctx)
	require.NoError(t, err, "the opt-out stays")
	assert.Nil(t, kept.ContactID, "detached from the Contact")

	// The same Telegram user is bound to another Contact later (not through /start, which lifts
	// the opt-out in the Channel): nothing is sent to it.
	// test writes: a Binding appearing for the opted-out user's id without /start (which would lift the opt-out in the
	// Channel) is the stimulus the opt-out must survive; the fixtures cannot hold it, since a Binding is unique per user and bot.
	_, err = s.Binding().Create().SetIntegrationID(testhelper.Key(bot.Integration.ID)).SetChannel(bindingchannel.Telegram).
		SetDestination("801001").SetChatID("801001").SetContactID(fixtures.ContactJtTelegramErasureLaterID).SetBoundAt(time.Now()).Save(ctx)
	require.NoError(t, err)
	queueStep(t, env, fixtures.AutomationRunJtTelegramErasureLaterID)
	runSteps(t, env)
	assert.Empty(t, env.Telegram.RequestsOf(telegramtest.SendMessage)[1:], "the user is still opted out")
}

func TestErasingAContactRemovesTheBindingsAndStartTokensOfItsVisitors(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	const emmaID, emmaPhone = 101, 101
	visitorBindings := env.Unscoped.Binding.Query().Where(binding.VisitorID(emmaPhone)).IDsX(ctx)
	require.NotEmpty(t, visitorBindings)
	require.True(t, env.Unscoped.StartToken.Query().Where(starttoken.ID(fixtures.StartTokenEmmaPhoneOpenID)).ExistX(ctx))

	eraseContact(t, env, emmaID)

	bindingsLeft := env.Unscoped.Binding.Query().Where(binding.Or(binding.VisitorID(emmaPhone), binding.IDIn(visitorBindings...))).IDsX(ctx)
	assert.Empty(t, bindingsLeft, "the Visitor's Binding")
	tokensLeft := env.Unscoped.StartToken.Query().Where(starttoken.Or(
		starttoken.VisitorID(emmaPhone), starttoken.ID(fixtures.StartTokenEmmaPhoneOpenID))).IDsX(ctx)
	assert.Empty(t, tokensLeft, "the Visitor's Start token")
	liamBound := env.Unscoped.Binding.Query().Where(binding.ID(fixtures.BindingLiamID)).ExistX(ctx)
	assert.True(t, liamBound, "another Contact's Binding stays")
}
