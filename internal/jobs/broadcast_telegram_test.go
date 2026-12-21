package jobs_test

import (
	"fmt"
	"regexp"
	"strconv"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/broadcastrecipient"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/unsubscribe"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactconsent"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/messaging/telegram/telegramtest"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/deliverystate"
	"github.com/getsphericon/sphericon/internal/vocabulary/holdreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"
	"github.com/getsphericon/sphericon/internal/vocabulary/skipreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// A Telegram Broadcast (ADR 0080) goes to the Contacts with an eligible Binding on its bot, one
// message per Binding, and reports figures of its own. The bot is the fake Bot API, which the
// Outbound module of the harness reaches as production does.

// The chats of Lacuna's fixture Bindings on its bot (IntegrationLacunaTelegram): Tia's two, Ben's,
// Eve's and Fay's. Sid's chat there is one he stopped Broadcasts in, and Cal's is on the other bot.
const (
	tiaChat      = "77401"
	tiaOtherChat = "77402"
	benChat      = "77403"
	eveChat      = "77404"
	fayChat      = "77405"
)

// The chats of the fixture Bindings of Pacer's bot (IntegrationPacerTelegram): Tia's two, Ben's, Eve's and Fay's.
const (
	pacerTiaChat      = "91031"
	pacerTiaOtherChat = "91032"
	pacerBenChat      = "91033"
	pacerEveChat      = "91034"
	pacerFayChat      = "91035"
)

// pacerBot puts the bot of IntegrationPacerTelegram in the fake Bot API, as its fixture stores it
// (env.LacunaTelegram does the same for Lacuna's).
func pacerBot(env *testhelper.TestEnv) {
	env.Telegram.AddBotToken(fixtures.IntegrationPacerTelegramID, "pacer_fixture_bot", "910301:AAfixturetokenpacerbot0000000000000")
}

// requestsTo is the requests made to one chat.
func requestsTo(reqs []telegramtest.Request, chatID string) []telegramtest.Request {
	return lo.Filter(reqs, func(r telegramtest.Request, _ int) bool { return r.String("chat_id") == chatID })
}

func chatsSentTo(env *testhelper.TestEnv) []string {
	return lo.Map(env.Telegram.RequestsOf(telegramtest.SendMessage), func(r telegramtest.Request, _ int) string { return r.String("chat_id") })
}

// recipientContacts is the Contact of each Broadcast recipient of ids, in the order of ids.
func recipientContacts(t *testing.T, env *testhelper.TestEnv, ids []int64) []int64 {
	t.Helper()
	return lo.Map(ids, func(rid int64, _ int) int64 { return env.Unscoped.BroadcastRecipient.GetX(t.Context(), rid).ContactID })
}

func TestATelegramBroadcastFreezesOnlyBoundContactsAndSendsOncePerBinding(t *testing.T) {
	t.Run("embedded", func(t *testing.T) { telegramBroadcastReachesBindings(t) })
	t.Run("remote", func(t *testing.T) { telegramBroadcastReachesBindings(t, testhelper.RemoteProviderExecution()) })
}

func telegramBroadcastReachesBindings(t *testing.T, opts ...testhelper.Option) {
	t.Helper()
	env := testhelper.Setup(t, opts...)
	ctx := t.Context()
	bot := env.LacunaTelegram(t)
	token := env.Telegram.Rotate(bot.ID)
	owner := env.SiteActor(t, fixtures.LacunaOwnerLenaEmail)
	// test writes: rotating the credentials must preserve the original bot's Bindings and route
	_, err := testhelper.SaveTelegramToken(t, owner, testhelper.EID[siteapi.EntityID](fixtures.LacunaID), bot.Integration.ID, token)
	require.NoError(t, err)
	id := int64(fixtures.BroadcastLacunaTelegramHelloID)

	// test writes: the send is the operation under test: it must freeze only the bound Contacts and send once per Binding
	err = env.SendBroadcastThrough(t, testhelper.Module[*outboundmessages.Module](env), id)
	require.NoError(t, err)

	recipients := env.Unscoped.BroadcastRecipient.Query().Where(broadcastrecipient.BroadcastID(id)).Order(broadcastrecipient.ByContactID()).AllX(ctx)
	assert.Equal(t, []int64{fixtures.ContactLacunaTwoChatsID, fixtures.ContactLacunaBenID, fixtures.ContactLacunaEveID, fixtures.ContactLacunaFayID},
		lo.Map(recipients, func(r *ent.BroadcastRecipient, _ int) int64 { return r.ContactID }),
		"only the Contacts bound on this bot (not Sid, who stopped, nor Cal, on the other bot), once each however many Bindings")
	assert.ElementsMatch(t, []string{tiaChat, tiaOtherChat, benChat, eveChat, fayChat}, chatsSentTo(env), "one message per Binding")
	assert.Equal(t, sendstate.Sent, env.Unscoped.Broadcast.GetX(ctx, id).SendState)
	messages := env.Unscoped.OutboundMessage.Query().Where(outboundmessage.BroadcastID(id)).AllX(ctx)
	messaged := lo.Map(messages, func(m *ent.OutboundMessage, _ int) int64 { return lo.FromPtr(m.ContactID) })
	assert.ElementsMatch(t, []int64{fixtures.ContactLacunaTwoChatsID, fixtures.ContactLacunaBenID, fixtures.ContactLacunaEveID, fixtures.ContactLacunaFayID},
		messaged, "one Outbound message per Contact")
	figures := figuresOf(t, env, id)
	assert.Equal(t, 4, figures.Recipients)
	assert.Equal(t, 4, figures.Sent)
	assert.Zero(t, figures.Pending)
}

func TestATelegramBroadcastToAContactWhoStoppedIsNotFrozen(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	env.LacunaTelegram(t)
	id := int64(fixtures.BroadcastLacunaTelegramHelloID)
	mod := testhelper.Module[*outboundmessages.Module](env)

	ids, err := planAudience(ctx, env, mod, id)
	require.NoError(t, err)
	for _, rid := range ids {
		require.NoError(t, deliverRecipient(ctx, env, mod, rid))
	}

	frozen := recipientContacts(t, env, ids)
	assert.ElementsMatch(t, []int64{fixtures.ContactLacunaTwoChatsID, fixtures.ContactLacunaBenID, fixtures.ContactLacunaEveID, fixtures.ContactLacunaFayID},
		frozen, "Sid stopped, so he is not a recipient; Tia, Ben, Eve and Fay are")
	assert.ElementsMatch(t, []string{tiaChat, tiaOtherChat, benChat, eveChat, fayChat}, chatsSentTo(env))
	figures := figuresOf(t, env, id)
	assert.Equal(t, broadcasts.Stats{Recipients: 4, Sent: 4}, figures)
}

// A recipient whose Binding on the Broadcast's bot is gone by the send is skipped: Cal, on the other
// bot, is a pending recipient of Lost with no Binding on its bot.
func TestATelegramBroadcastRecipientWithALostBindingIsSkipped(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	env.LacunaTelegram(t)
	id := int64(fixtures.BroadcastLacunaTelegramLostID)
	mod := testhelper.Module[*outboundmessages.Module](env)
	rid := env.RecipientOf(ctx, id, fixtures.ContactLacunaOtherBotID)

	require.NoError(t, deliverRecipient(ctx, env, mod, rid))

	assert.Empty(t, chatsSentTo(env))
	skipped := env.Unscoped.OutboundMessage.Query().Where(outboundmessage.BroadcastID(id), outboundmessage.DeliveryStateEQ(deliverystate.Skipped)).OnlyX(ctx)
	assert.Equal(t, int64(fixtures.ContactLacunaOtherBotID), lo.FromPtr(skipped.ContactID))
	assert.Equal(t, skipreason.NoDestination, *skipped.SkippedReason)
	figures := figuresOf(t, env, id)
	assert.Equal(t, broadcasts.Stats{Recipients: 1, Skipped: 1, SkippedBy: map[skipreason.Reason]int{skipreason.NoDestination: 1}}, figures)
}

// Lacuna's Segment Chatham holds Ben, Eve and Fay, each in one chat of the bot.
func TestATelegramBroadcastPacesAtALoweredProviderLimit(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	pacerBot(env)
	id := int64(fixtures.BroadcastPacerTelegramChathamID)
	del := testhelper.Module[*broadcasts.Delivery](env)
	s := env.DB.Scoped(fixtures.PacerID)

	// test writes: planning is the operation under test: it must freeze Ben, Eve and Fay, each bound in one chat
	ids, err := del.Plan(ctx, s, id)
	require.NoError(t, err)
	// test writes: pacing is the operation under test: the test asserts the times it assigns at the lowered provider limit
	times, err := del.Pace(ctx, s, id, ids)
	require.NoError(t, err)

	frozen := recipientContacts(t, env, ids)
	require.ElementsMatch(t, []int64{fixtures.ContactPacerBenID, fixtures.ContactPacerEveID, fixtures.ContactPacerFayID}, frozen, "Ben, Eve and Fay")
	require.NotEmpty(t, times)
	offsets := lo.Map(times, func(at time.Time, _ int) time.Duration { return at.Sub(times[0]) })
	require.Equal(t, []time.Duration{0, 500 * time.Millisecond, time.Second}, offsets, "two a second is 500ms apart")
	assert.True(t, env.Unscoped.Broadcast.GetX(ctx, id).LastScheduledAt.Equal(times[2].Truncate(time.Microsecond)), "the progress estimate reads the last scheduled send")
}

// The pacer spaces sends by the calls they make: a Contact with two chats takes two steps, so the
// next Contact starts one second after it at two calls a second, and the bucket never goes negative.
// Tia has two chats; Ben, Eve and Fay one each.
func TestATelegramBroadcastPaceReservesOneStepPerChatOfARecipient(t *testing.T) {
	start := time.Now()
	env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return start }))
	ctx := t.Context()
	pacerBot(env)
	id := int64(fixtures.BroadcastPacerTelegramHelloID)
	del := testhelper.Module[*broadcasts.Delivery](env)
	s := env.DB.Scoped(fixtures.PacerID)

	// test writes: planning is the operation under test: it must freeze the Contacts with their chats, Tia having two
	ids, err := del.Plan(ctx, s, id)
	require.NoError(t, err)
	frozen := recipientContacts(t, env, ids)
	require.ElementsMatch(t, []int64{fixtures.ContactPacerTiaID, fixtures.ContactPacerBenID, fixtures.ContactPacerEveID, fixtures.ContactPacerFayID}, frozen)
	// test writes: pacing is the operation under test: the test asserts a Contact with two chats takes two steps and the bucket never goes negative
	times, err := del.Pace(ctx, s, id, ids)
	require.NoError(t, err)

	chats := map[int64]int{fixtures.ContactPacerTiaID: 2}
	// Whoever goes first starts at once, and each next one waits one 500ms step per call the one
	// before it makes.
	want := lo.Map(frozen, func(_ int64, i int) time.Duration {
		if i == 0 {
			return 0
		}
		return time.Duration(max(chats[frozen[i-1]], 1)) * 500 * time.Millisecond
	})
	gaps := lo.Map(times, func(at time.Time, i int) time.Duration {
		if i == 0 {
			return at.Sub(start)
		}
		return at.Sub(times[i-1])
	})
	assert.Equal(t, want, gaps)
}

// Lacuna's Segment Chatham holds Ben, Eve and Fay, bound on the bot, and Cal, bound only on the
// other one; Tia, bound on the bot, lives elsewhere.
func TestATelegramBroadcastToASegmentFreezesOnlyItsBoundContacts(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	env.LacunaTelegram(t)
	id := int64(fixtures.BroadcastLacunaTelegramChathamID)

	// test writes: the send to the Segment is the operation under test: it must freeze only the Contacts bound on the bot
	err := env.SendBroadcastThrough(t, testhelper.Module[*outboundmessages.Module](env), id)
	require.NoError(t, err)

	recipients := env.Unscoped.BroadcastRecipient.Query().Where(broadcastrecipient.BroadcastID(id)).AllX(ctx)
	assert.ElementsMatch(t, []int64{fixtures.ContactLacunaBenID, fixtures.ContactLacunaEveID, fixtures.ContactLacunaFayID},
		lo.Map(recipients, func(r *ent.BroadcastRecipient, _ int) int64 { return r.ContactID }),
		"the Segment's Contacts bound on the bot")
	assert.ElementsMatch(t, []string{benChat, eveChat, fayChat}, chatsSentTo(env))
}

// A Binding owned by a Visitor reaches no Contact, not even the one the Visitor belongs to (ADR 0171).
func TestATelegramBroadcastDoesNotReachAContactThroughItsVisitorsBinding(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.AcmeID)
	b := env.Unscoped.Broadcast.GetX(ctx, fixtures.BroadcastTelegramDraftID)
	// The version the Broadcast pins once armed: its Segment's latest, all contacts here.
	b.SegmentVersion = &env.Unscoped.Segment.GetX(ctx, lo.FromPtr(b.SegmentID)).Version

	size, err := testhelper.Module[*broadcasts.Module](env).AudienceSize(ctx, s, b)

	require.NoError(t, err)
	assert.Equal(t, 1, size, "Liam by his own Binding; not Emma, whose only chat is her phone Visitor's")
}

// A Telegram Broadcast has the Message content of a step and goes through the same send path: an
// image sends a photo with the text as its caption, link buttons and the unsubscribe button make the
// keyboard, the link preview switch sets the option.
func TestATelegramBroadcastSendsItsImageButtonsAndUnsubscribeButton(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	env.LacunaTelegram(t)
	id := int64(fixtures.BroadcastLacunaTelegramRichID)
	textOnly := int64(fixtures.BroadcastLacunaTelegramNoPreviewID)

	// test writes: the send of the rich draft is the operation under test: the test asserts the photo, its caption, the link buttons and the preview option
	err := env.SendBroadcastThrough(t, testhelper.Module[*outboundmessages.Module](env), id)
	require.NoError(t, err)
	// test writes: the send of the text-only draft is the operation under test: the test asserts it sends no photo and keeps the preview option
	err = env.SendBroadcastThrough(t, testhelper.Module[*outboundmessages.Module](env), textOnly)
	require.NoError(t, err)

	photos := requestsTo(env.Telegram.RequestsOf(telegramtest.SendPhoto), benChat)
	photoURLs := lo.Map(photos, func(r telegramtest.Request, _ int) string { return r.String("photo") })
	require.Equal(t, []string{"https://cdn.example.com/a.png"}, photoURLs)
	assert.Equal(t, "https://cdn.example.com/a.png", photos[0].String("photo"))
	assert.Equal(t, "Look <b>here</b>", photos[0].String("caption"))
	assert.Regexp(t,
		`^\{"inline_keyboard":\[\[\{"text":"Open","url":"https?://[^"/]+/c/[A-Za-z0-9_-]+"\}\],\[\{"callback_data":"unsubscribe","text":"Stop news"\}\]\]\}$`,
		photos[0].String("reply_markup"), "the link button is a short link (ADR 0083)")
	textChats := chatsSentTo(env)
	require.ElementsMatch(t, []string{tiaChat, tiaOtherChat, benChat, eveChat, fayChat}, textChats, "the text-only Broadcast's message per Binding")
	sends := requestsTo(env.Telegram.RequestsOf(telegramtest.SendMessage), benChat)
	assert.JSONEq(t, `{"is_disabled":true}`, sends[0].String("link_preview_options"))
	assert.Equal(t, sendstate.Sent, env.Unscoped.Broadcast.GetX(ctx, id).SendState)
}

// A caption over 1024 once rendered fails that message alone, as it does in a step: Lacuna's draft
// is 950 zeros and the first name, Ben's made 100 characters long.
func TestATelegramBroadcastCaptionOverTheCaptionLimitFailsThatMessage(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	env.Telegram.AddBotToken(fixtures.IntegrationPacerFreeTelegramID, "pacer_free_fixture_bot", "910302:AAfixturetokenpacerfree000000000000")
	id := int64(fixtures.BroadcastPacerFreeLongCaptionID)

	// test writes: the send of the long-caption draft is the operation under test: a caption over 1024 once rendered must fail that message alone
	err := env.SendBroadcastThrough(t, testhelper.Module[*outboundmessages.Module](env), id)
	require.NoError(t, err)

	assert.Empty(t, requestsTo(env.Telegram.RequestsOf(telegramtest.SendPhoto), "91036"))
	msg := env.Unscoped.OutboundMessage.Query().Where(outboundmessage.BroadcastID(id), outboundmessage.ContactID(fixtures.ContactPacerBenID)).OnlyX(ctx)
	assert.Equal(t, deliverystate.Failed, msg.DeliveryState)
	assert.Equal(t, outboundmessages.ReasonContentTooLong, *msg.Failure)
}

// {{ unsubscribe_url }} in a Broadcast's text opts the chat out of the "broadcasts" source on
// Telegram only, and a press on the button is attributed to the Broadcast.
func TestATelegramBroadcastsUnsubscribeLinkAndButtonOptTheChatOutOfBroadcasts(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	env.LacunaTelegram(t)
	id := int64(fixtures.BroadcastLacunaTelegramUnsubscribeID)
	// test writes: the send is under test here as well as the link: one message goes to each Binding, and Ben's text must carry the unsubscribe link, which the test asserts on the sent text before it follows that link
	err := env.SendBroadcastThrough(t, testhelper.Module[*outboundmessages.Module](env), id)
	require.NoError(t, err)
	textChats := chatsSentTo(env)
	require.ElementsMatch(t, []string{tiaChat, tiaOtherChat, benChat, eveChat, fayChat}, textChats, "one message per Binding")
	sends := requestsTo(env.Telegram.RequestsOf(telegramtest.SendMessage), benChat)
	text := sends[0].String("text")
	unsubscribeLink := regexp.MustCompile(`/e/u/([^"]+)"`)
	require.Regexp(t, unsubscribeLink, text, "the text carries the unsubscribe link")
	token := unsubscribeLink.FindStringSubmatch(text)[1]

	// test writes: following the link in the sent text is the operation under test: it must opt the chat out of broadcasts on Telegram only
	_, err = env.SiteAnonymous(t).SitePublicPreferencesCreateOptOut(ctx, &siteapi.SitePreferenceOptOutInput{}, siteapi.SitePublicPreferencesCreateOptOutParams{Token: token})
	require.NoError(t, err)

	optOut := env.Unscoped.Unsubscribe.Query().Where(unsubscribe.DestinationEQ(benChat)).OnlyX(ctx)
	assert.Equal(t, channels.Telegram, optOut.Channel)
	assert.Equal(t, sendingsource.KindBroadcasts, optOut.SendingSource)
	unsubscribed := env.QueuedOne(t, systemevent.TelegramUnsubscribed, map[string]any{"broadcastId": id, "via": events.UnsubscribedByLink})
	assert.Equal(t, strconv.Itoa(fixtures.ContactLacunaBenID), fmt.Sprint(unsubscribed.Data["contactId"]))
	env.PerformEnqueuedJobs(t, jobs.BroadcastUnsubscribeEventArgs{})
	counted := figuresOf(t, env, id)
	assert.Equal(t, 1, counted.Unsubscribed)

	// test writes: returning to Broadcasts from the message must leave its recorded statistic intact.
	_, err = env.SiteAnonymous(t).SitePublicPreferencesCreateReturn(ctx, &siteapi.SitePreferenceReturnInput{
		Source: siteapi.SendingSourceInput{Kind: siteapi.SendingSourceKindBroadcasts},
	}, siteapi.SitePublicPreferencesCreateReturnParams{Token: token})
	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, jobs.BroadcastUnsubscribeEventArgs{})
	after := figuresOf(t, env, id)
	assert.Equal(t, counted.Unsubscribed, after.Unsubscribed)

	consent, err := testhelper.Module[*contactconsent.Module](env).Read(ctx, env.DB.Scoped(fixtures.LacunaID), fixtures.ContactLacunaBenID)
	require.NoError(t, err)
	channel, ok := lo.Find(consent.Channels, func(c contactconsent.Channel) bool { return c.Channel == channels.Telegram })
	require.True(t, ok)
	history, ok := lo.Find(channel.History, func(h contactconsent.DestinationHistory) bool { return lo.FromPtr(h.Destination) == benChat })
	require.True(t, ok)
	assert.ElementsMatch(t, []string{"opted_out:broadcasts", "returned:broadcasts"}, lo.Map(history.Entries, func(entry contactconsent.HistoryEntry, _ int) string {
		return string(entry.Kind) + ":" + lo.FromPtr(entry.SendingSource).String()
	}))
}

// A bot whose token Telegram refuses holds the Broadcast with provider_refused: the recipient waits
// pending, the Broadcast shows the reason, and saving a token Telegram accepts lets it send and
// lifts the hold.
func TestATelegramBroadcastIsHeldWhileItsBotIsRefusedAndResumesWhenTheTokenIsSavedAgain(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	bot := env.LacunaTelegram(t)
	id := int64(fixtures.BroadcastLacunaTelegramChathamID)
	mod := testhelper.Module[*outboundmessages.Module](env)
	ids, err := planAudience(ctx, env, mod, id)
	require.NoError(t, err)
	frozen := recipientContacts(t, env, ids)
	require.ElementsMatch(t, []int64{fixtures.ContactLacunaBenID, fixtures.ContactLacunaEveID, fixtures.ContactLacunaFayID}, frozen, "Chatham's Ben, Eve and Fay, one chat each")
	rotated := env.Telegram.Rotate(bot.ID) // the owner revoked the token in @BotFather

	err = deliverRecipient(ctx, env, mod, ids[0])

	var held *broadcasts.HeldError
	require.ErrorAs(t, err, &held)
	assert.Equal(t, holdreason.ProviderRefused, held.Reason)
	assert.True(t, env.Unscoped.BroadcastRecipient.Query().Where(broadcastrecipient.ID(ids[0]), broadcasts.Pending()).ExistX(ctx))
	assert.Equal(t, holdreason.ProviderRefused, *env.Unscoped.Broadcast.GetX(ctx, id).HoldReason)
	c := env.SiteActor(t, fixtures.LacunaOwnerLenaEmail)
	got, err := c.SiteBroadcastsGet(ctx, siteapi.SiteBroadcastsGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.LacunaID), BroadcastID: testhelper.EID[siteapi.EntityID](id)})
	require.NoError(t, err)
	shown := got
	assert.Equal(t, siteapi.NewNilHoldReason(siteapi.HoldReasonProviderRefused), shown.HoldReason, "the Broadcast shows why it waits")

	// test writes: the Owner saving the bot again is the change under test: it lifts the Hold the provider refusal put on it.
	_, err = testhelper.SaveTelegramToken(t, c, testhelper.EID[siteapi.EntityID](fixtures.LacunaID), bot.Integration.ID, rotated)
	require.NoError(t, err)

	require.NoError(t, deliverRecipient(ctx, env, mod, ids[0]))

	assert.False(t, env.Unscoped.BroadcastRecipient.Query().Where(broadcastrecipient.ID(ids[0]), broadcasts.Pending()).ExistX(ctx))
	assert.Nil(t, env.Unscoped.Broadcast.GetX(ctx, id).HoldReason, "the hold clears when a send goes through")
	accepted := lo.Filter(env.Telegram.RequestsOf(telegramtest.SendMessage), func(r telegramtest.Request, _ int) bool { return r.Token == rotated })
	acceptedChats := lo.Map(accepted, func(r telegramtest.Request, _ int) string { return r.String("chat_id") })
	chatOf := map[int64]string{fixtures.ContactLacunaBenID: benChat, fixtures.ContactLacunaEveID: eveChat, fixtures.ContactLacunaFayID: fayChat}
	assert.Equal(t, []string{chatOf[frozen[0]]}, acceptedChats, "the one send the new token made, to the first recipient's chat")
}

// The Provider limit counts bot calls, not messages: a Contact with two chats spends two tokens,
// so at two a second the next Contact's send waits. The Instance clock stands still, so no token
// refills while the sends run, however long they take.
func TestATelegramContactWithSeveralChatsSpendsTheProviderLimitPerChat(t *testing.T) {
	still := time.Now()
	env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return still }))
	ctx := t.Context()
	pacerBot(env)
	id := int64(fixtures.BroadcastPacerTelegramHelloID)
	mod := testhelper.Module[*outboundmessages.Module](env)
	ids, err := planAudience(ctx, env, mod, id)
	require.NoError(t, err)
	frozen := recipientContacts(t, env, ids)
	require.ElementsMatch(t, []int64{fixtures.ContactPacerTiaID, fixtures.ContactPacerBenID, fixtures.ContactPacerEveID, fixtures.ContactPacerFayID}, frozen, "Tia, Ben, Eve and Fay")

	// Plan returns the recipients in no set order: Tia's send goes first here, the others after it.
	recipientOf := lo.SliceToMap(lo.Zip2(frozen, ids), func(p lo.Tuple2[int64, int64]) (int64, int64) { return p.A, p.B })
	others := []int64{fixtures.ContactPacerBenID, fixtures.ContactPacerEveID, fixtures.ContactPacerFayID}

	tia := deliverRecipient(ctx, env, mod, recipientOf[fixtures.ContactPacerTiaID])
	errs := lo.Map(others, func(contactID int64, _ int) error { return deliverRecipient(ctx, env, mod, recipientOf[contactID]) })

	require.NoError(t, tia, "Tia goes first")
	deferred := lo.Filter(others, func(_ int64, i int) bool { return errs[i] != nil })
	assert.Equal(t, others, deferred, "the ones after Tia are deferred: the error is the retry")
	assert.ElementsMatch(t, []string{pacerTiaChat, pacerTiaOtherChat}, chatsSentTo(env), "the others wait: Tia's two chats took the two tokens")
}
