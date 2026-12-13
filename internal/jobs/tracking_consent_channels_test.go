package jobs_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/predicate"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging/telegram/telegramtest"
	"github.com/getsphericon/sphericon/internal/kernel/systemevent"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// SMS and Telegram follow Engagement tracking consent as email does (ADR 0120): a message to a
// Destination that is not tracked keeps its links as written, and a click of a message whose
// Destination refused since redirects and records nothing.

// lacunaTracking records an Engagement tracking observation of a Lacuna Destination through /api,
// as the customer does.
func lacunaTracking(t *testing.T, env *testhelper.TestEnv, channel externalapi.EngagementTrackingChannel, destination string, state externalapi.EngagementTrackingState) {
	t.Helper()
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.LacunaID, apitokens.ScopeContactsWrite))
	// test writes: the tracking refusal is the operation under test: the test asserts what it withdraws and what a later send does
	_, err := c.EngagementTrackingCreate(t.Context(), &externalapi.RecordEngagementTrackingInput{Channel: channel, Destination: destination, State: state}, externalapi.EngagementTrackingCreateParams{})
	require.NoError(t, err)
}

// jsonParams are the parameter name of the requests decoded from its JSON, in their order.
func jsonParams(t *testing.T, reqs []telegramtest.Request, name string) []any {
	t.Helper()
	return lo.Map(reqs, func(r telegramtest.Request, _ int) any { return decodedJSON(t, r.String(name)) })
}

// decodedJSON is the JSON document decoded into plain values.
func decodedJSON(t *testing.T, document string) any {
	t.Helper()
	var v any
	require.NoError(t, json.Unmarshal([]byte(document), &v))
	return v
}

// lacunaTrackedLinks are the tracked links of the message of Lacuna's Broadcast that message
// selects, oldest first.
func lacunaTrackedLinks(t *testing.T, env *testhelper.TestEnv, broadcastID int64, message predicate.OutboundMessage) []*ent.TrackedLink {
	t.Helper()
	return trackedLinksOf(t, env, outboundmessage.And(outboundmessage.BroadcastID(broadcastID), message))
}

// requireTrackedAs checks that paths, the short links a message went out with, are its tracked
// links, and that these stand for urls, in order.
func requireTrackedAs(t *testing.T, links []*ent.TrackedLink, paths, urls []string, msgAndArgs ...any) {
	t.Helper()
	linkPaths := shortPathsOf(links)
	require.Equal(t, linkPaths, paths, msgAndArgs...)
	linkURLs := destinationsOf(links)
	require.Equal(t, urls, linkURLs, msgAndArgs...)
}

// An SMS Broadcast with link tracking on to a number that refused tracking goes out with its links
// as written, its opt-out link kept.
func TestAnSMSToANumberThatRefusedTrackingKeepsItsLinksAsWritten(t *testing.T) {
	env := testhelper.Setup(t)
	env.LacunaTwilio(t)
	lacunaTracking(t, env, externalapi.EngagementTrackingChannelSMS, fixtures.ContactLacunaBeaPhone, externalapi.EngagementTrackingStateDenied)

	// test writes: the send of the Broadcast through the delivery job is the step the scenario walks through: the test then asserts what the click, refusal or erasure does to the messages this send leaves
	sendErr := env.SendBroadcastThrough(t, testhelper.Module[*outboundmessages.Module](env), fixtures.BroadcastLacunaSmsLinksID)

	require.NoError(t, sendErr)
	recipients := textRecipients(env)
	require.Equal(t, []string{fixtures.ContactLacunaBeaPhone}, recipients)
	sent := env.Twilio.Messages()
	assert.Contains(t, sent[0].Body, "Sale: "+smsOffer+" or your cart "+smsCart+". Stop: ", "the links as written")
	assert.Contains(t, sent[0].Body, "/e/u/", "the opt-out link stays")
	assert.Empty(t, smsShortLink.FindAllString(sent[0].Body, -1), "no short tracked link")
}

// An SMS whose author kept the links as written goes out untracked whatever the consent: a grant
// of its number changes nothing of it.
func TestAnSMSWithLinkTrackingOffGoesOutAsWrittenWhateverTheConsent(t *testing.T) {
	env := testhelper.Setup(t)
	env.LacunaTwilio(t)
	lacunaTracking(t, env, externalapi.EngagementTrackingChannelSMS, fixtures.ContactLacunaBeaPhone, externalapi.EngagementTrackingStateGranted)

	// test writes: the send of the Broadcast through the delivery job is the step the scenario walks through: the test then asserts what the click, refusal or erasure does to the messages this send leaves
	sendErr := env.SendBroadcastThrough(t, testhelper.Module[*outboundmessages.Module](env), fixtures.BroadcastLacunaSmsUntrackedID)

	require.NoError(t, sendErr)
	recipients := textRecipients(env)
	require.Equal(t, []string{fixtures.ContactLacunaBeaPhone}, recipients)
	sent := env.Twilio.Messages()
	assert.Equal(t, "Sale: "+smsOffer+" or "+smsCart, sent[0].Body)
}

// A refusal recorded after an SMS went out reaches it: its Short tracked link still redirects and
// records nothing.
func TestARefusalAfterAnSMSWentOutRecordsNothingOfItsClick(t *testing.T) {
	env := testhelper.Setup(t)
	env.LacunaTwilio(t)
	// test writes: the send of the Broadcast through the delivery job is the step the scenario walks through: the test then asserts what the click, refusal or erasure does to the messages this send leaves
	sendErr := env.SendBroadcastThrough(t, testhelper.Module[*outboundmessages.Module](env), fixtures.BroadcastLacunaSmsLinksID)
	require.NoError(t, sendErr)
	paths := smsShortPaths(t, env)
	tracked := lacunaTrackedLinks(t, env, fixtures.BroadcastLacunaSmsLinksID, outboundmessage.Destination(fixtures.ContactLacunaBeaPhone))
	requireTrackedAs(t, tracked, paths, []string{smsOffer, smsCart}, "the message went out tracked")

	lacunaTracking(t, env, externalapi.EngagementTrackingChannelSMS, fixtures.ContactLacunaBeaPhone, externalapi.EngagementTrackingStateDenied)
	resp := follow(t, env, paths[1], browserUA)

	assert.Equal(t, http.StatusFound, resp.Code, "the link redirects")
	assert.Equal(t, smsCart, resp.Header().Get("Location"))
	clicks := env.QueuedMatching(t, systemevent.SmsClicked, nil)
	assert.Empty(t, clicks, "no click is recorded")
}

// A Telegram message to a chat that refused tracking keeps its text links, its button URLs and its
// unsubscribe button as written; a chat that did not refuse gets Short tracked links.
func TestATelegramMessageToAChatThatRefusedTrackingKeepsItsLinksAsWritten(t *testing.T) {
	env := testhelper.Setup(t)
	env.LacunaTelegram(t)
	lacunaTracking(t, env, externalapi.EngagementTrackingChannelTelegram, benChat, externalapi.EngagementTrackingStateDenied)

	// test writes: the send of the Broadcast through the delivery job is the step the scenario walks through: the test then asserts what the click, refusal or erasure does to the messages this send leaves
	clicksErr := env.SendBroadcastThrough(t, testhelper.Module[*outboundmessages.Module](env), fixtures.BroadcastLacunaTelegramClicksID)
	require.NoError(t, clicksErr)
	// test writes: the send of the Broadcast through the delivery job is the step the scenario walks through: the test then asserts what the click, refusal or erasure does to the messages this send leaves
	richErr := env.SendBroadcastThrough(t, testhelper.Module[*outboundmessages.Module](env), fixtures.BroadcastLacunaTelegramRichID)
	require.NoError(t, richErr)

	bens := requestsTo(env.Telegram.RequestsOf(telegramtest.SendMessage), benChat)
	benTexts := requestParams(bens, "text")
	require.Equal(t, []string{`<a href="https://shop.test/offer?a=1&amp;b=2">offer</a>`}, benTexts, "the text link as written")
	asWritten := decodedJSON(t, `{"inline_keyboard":[[{"text":"Open","url":"`+buttonLink+`"}]]}`)
	benMarkups := jsonParams(t, bens, "reply_markup")
	assert.Equal(t, []any{asWritten}, benMarkups, "the button URL as written")
	withUnsubscribe := decodedJSON(t, `{"inline_keyboard":[[{"text":"Open","url":"https://example.com/a"}],[{"callback_data":"unsubscribe","text":"Stop news"}]]}`)
	photos := requestsTo(env.Telegram.RequestsOf(telegramtest.SendPhoto), benChat)
	photoMarkups := jsonParams(t, photos, "reply_markup")
	assert.Equal(t, []any{withUnsubscribe}, photoMarkups, "the unsubscribe button stays")
	text, buttons := shortPaths(t, env, fayChat)
	tracked := lacunaTrackedLinks(t, env, fixtures.BroadcastLacunaTelegramClicksID, outboundmessage.Destination(fayChat))
	requireTrackedAs(t, tracked, append(text, buttons...), []string{textLink, buttonLink}, "a chat that did not refuse gets Short tracked links")
}

// A refusal recorded after a Telegram message went out reaches it: its Short tracked link still
// redirects and records nothing.
func TestARefusalAfterATelegramMessageWentOutRecordsNothingOfItsClick(t *testing.T) {
	env := testhelper.Setup(t)
	env.LacunaTelegram(t)
	// test writes: the send of the Broadcast through the delivery job is the step the scenario walks through: the test then asserts what the click, refusal or erasure does to the messages this send leaves
	sendErr := env.SendBroadcastThrough(t, testhelper.Module[*outboundmessages.Module](env), fixtures.BroadcastLacunaTelegramClicksID)
	require.NoError(t, sendErr)
	text, buttons := shortPaths(t, env, benChat)
	tracked := lacunaTrackedLinks(t, env, fixtures.BroadcastLacunaTelegramClicksID, outboundmessage.Destination(benChat))
	requireTrackedAs(t, tracked, append(text, buttons...), []string{textLink, buttonLink}, "the message went out tracked")

	lacunaTracking(t, env, externalapi.EngagementTrackingChannelTelegram, benChat, externalapi.EngagementTrackingStateDenied)
	resp := follow(t, env, text[0], browserUA)

	assert.Equal(t, http.StatusFound, resp.Code, "the link redirects")
	assert.Equal(t, textLink, resp.Header().Get("Location"))
	clicks := env.QueuedMatching(t, systemevent.TelegramClicked, nil)
	assert.Empty(t, clicks, "no click is recorded")
}
