package jobs_test

import (
	"testing"

	"github.com/go-faster/jx"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/order"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/channels"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A refusal reaches back on SMS and Telegram as on email (ADR 0120): the clicks recorded of the
// Destination's earlier messages leave the Broadcast's figures, the messages count as untracked,
// and an Order credited through one of the clicks has no credit.

// lacunaOwner is Lacuna's Owner, reading a Broadcast's figures once the stamps' projection ran.
func lacunaOwner(t *testing.T, env *testhelper.TestEnv) *siteapi.Client {
	t.Helper()
	env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})
	return env.SiteActor(t, fixtures.LacunaOwnerLenaEmail)
}

// lacunaSMSStats is a Lacuna SMS Broadcast's figures as its Owner reads them on SMS's own read.
func lacunaSMSStats(t *testing.T, env *testhelper.TestEnv, id int64) siteapi.SiteSmsBroadcastFigures {
	t.Helper()
	b, err := lacunaOwner(t, env).SiteSmsBroadcastsGet(t.Context(), siteapi.SiteSmsBroadcastsGetParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.LacunaID), ID: testhelper.EID[siteapi.EntityId](id)})
	require.NoError(t, err)
	return b.Stats
}

// lacunaTelegramStats is a Lacuna Telegram Broadcast's figures as its Owner reads them on
// Telegram's own read.
func lacunaTelegramStats(t *testing.T, env *testhelper.TestEnv, id int64) siteapi.SiteTelegramBroadcastFigures {
	t.Helper()
	b, err := lacunaOwner(t, env).SiteTelegramBroadcastsGet(t.Context(), siteapi.SiteTelegramBroadcastsGetParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.LacunaID), ID: testhelper.EID[siteapi.EntityId](id)})
	require.NoError(t, err)
	return b.Stats
}

// lacunaOrder places an Order Completed of the Contact with the phone number through /api, as a
// shop does, and works it into its Order.
func lacunaOrder(t *testing.T, env *testhelper.TestEnv, phone, orderID string) {
	t.Helper()
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.LacunaID, apitokens.ScopeEventsWrite))
	// test writes: the order Event recorded through the API is the step the scenario walks through: the test asserts the credit and its withdrawal
	err := testhelper.RecordEvents(t.Context(), c, &externalapi.RecordEventsInput{Events: []externalapi.EventInput{{
		SubjectId: "shopper-" + orderID,
		Phone:     externalapi.NewOptNilString(phone),
		Action:    "Order Completed",
		Properties: externalapi.NewOptNilJsonObject(externalapi.JsonObject{
			"order_id": jx.Raw(`"` + orderID + `"`), "total": jx.Raw(`20`), "currency": jx.Raw(`"USD"`),
		}),
	}}})
	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})
}

// lacunaOrderNamed is the Lacuna Order the shop sent under orderID, where its credit is kept.
func lacunaOrderNamed(t *testing.T, env *testhelper.TestEnv, orderID string) *ent.Order {
	t.Helper()
	o, err := env.DB.Scoped(fixtures.LacunaID).Order().Query().Where(order.OrderID(orderID)).Only(t.Context())
	require.NoError(t, err)
	return o
}

// refuseInLacuna records a refusal of the Lacuna Destination through /api and works the reach-back
// it starts.
func refuseInLacuna(t *testing.T, env *testhelper.TestEnv, channel externalapi.EngagementTrackingChannel, destination string) {
	t.Helper()
	lacunaTracking(t, env, channel, destination, externalapi.EngagementTrackingStateDenied)
	env.PerformEnqueuedJobs(t, jobs.TrackingWithdrawalArgs{})
}

// An SMS clicked, and an Order credited through the click, then a refusal of its number: the click
// leaves the Broadcast's figures, the message counts as untracked and the Order has no credit, its
// Channel included.
func TestARefusalDeletesTheClicksAndCreditOfTheNumbersEarlierSMS(t *testing.T) {
	env := testhelper.Setup(t)
	env.LacunaTwilio(t)
	// test writes: the send of the Broadcast through the delivery job is the step the scenario walks through: the test then asserts what the click, refusal or erasure does to the messages this send leaves
	sendErr := env.SendBroadcastThrough(t, testhelper.Module[*outboundmessages.Module](env), fixtures.BroadcastLacunaSmsLinksID)
	require.NoError(t, sendErr)
	paths := smsShortPaths(t, env)
	tracked := lacunaTrackedLinks(t, env, fixtures.BroadcastLacunaSmsLinksID, outboundmessage.Destination(fixtures.ContactLacunaBeaPhone))
	requireTrackedAs(t, tracked, paths, []string{smsOffer, smsCart})
	follow(t, env, paths[1], browserUA)
	lacunaOrder(t, env, fixtures.ContactLacunaBeaPhone, "S-1")
	before := lacunaSMSStats(t, env, fixtures.BroadcastLacunaSmsLinksID)
	require.Equal(t, int32(1), before.ClickedCount, "the click was counted")
	require.Equal(t, int32(1), before.Revenue.Orders, "the Order was credited through the click")
	credited := lacunaOrderNamed(t, env, "S-1")
	require.Equal(t, new(channels.SMS), credited.CreditedChannel, "the credit names the Channel of the click")

	refuseInLacuna(t, env, externalapi.EngagementTrackingChannelSMS, fixtures.ContactLacunaBeaPhone)

	after := lacunaSMSStats(t, env, fixtures.BroadcastLacunaSmsLinksID)
	uncredited := lacunaOrderNamed(t, env, "S-1")
	assert.Zero(t, after.ClickedCount, "the click is gone")
	assert.Equal(t, before.UntrackedCount+1, after.UntrackedCount, "the message counts as untracked")
	assert.Zero(t, after.Revenue.Orders, "the Order has no credit")
	assert.Nil(t, uncredited.CreditedChannel, "the Channel goes with the credit")
}

// benPhone is the number Lacuna's Owner gives Ben, so a shop's Order names him.
const benPhone = "+16175557751"

// A Telegram message clicked, and an Order credited through the click, then a refusal of its
// chat: the click leaves the Broadcast's figures, the message counts as untracked and the Order has
// no credit, its Channel included; another chat's click stays.
func TestARefusalDeletesTheClicksAndCreditOfTheChatsEarlierTelegramMessage(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	env.LacunaTelegram(t)
	lena := env.SiteActor(t, fixtures.LacunaOwnerLenaEmail)
	body := testhelper.SiteContactEdit(ctx, t, lena, fixtures.LacunaID, fixtures.ContactLacunaBenID, func(in *siteapi.SiteUpdateContactInput) {
		in.Phone = benPhone
	})
	// test writes: changing the Contact's number is the operation under test: the test asserts what the refusal then reaches by the number
	_, err := lena.SiteContactsUpdate(ctx, body, siteapi.SiteContactsUpdateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.LacunaID), ID: testhelper.EID[siteapi.EntityId](fixtures.ContactLacunaBenID)})
	require.NoError(t, err)
	// test writes: the send of the Broadcast through the delivery job is the step the scenario walks through: the test then asserts what the click, refusal or erasure does to the messages this send leaves
	sendErr := env.SendBroadcastThrough(t, testhelper.Module[*outboundmessages.Module](env), fixtures.BroadcastLacunaTelegramClicksID)
	require.NoError(t, sendErr)
	bens, benButtons := shortPaths(t, env, benChat)
	fays, fayButtons := shortPaths(t, env, fayChat)
	benTracked := lacunaTrackedLinks(t, env, fixtures.BroadcastLacunaTelegramClicksID, outboundmessage.Destination(benChat))
	requireTrackedAs(t, benTracked, append(bens, benButtons...), []string{textLink, buttonLink})
	fayTracked := lacunaTrackedLinks(t, env, fixtures.BroadcastLacunaTelegramClicksID, outboundmessage.Destination(fayChat))
	requireTrackedAs(t, fayTracked, append(fays, fayButtons...), []string{textLink, buttonLink})
	follow(t, env, bens[0], browserUA)
	follow(t, env, fays[0], browserUA)
	lacunaOrder(t, env, benPhone, "T-1")
	before := lacunaTelegramStats(t, env, fixtures.BroadcastLacunaTelegramClicksID)
	require.Equal(t, int32(2), before.ClickedCount, "both clicks were counted")
	require.Equal(t, int32(1), before.Revenue.Orders, "the Order was credited through Ben's click")
	credited := lacunaOrderNamed(t, env, "T-1")
	require.Equal(t, new(channels.Telegram), credited.CreditedChannel, "the credit names the Channel of the click")

	refuseInLacuna(t, env, externalapi.EngagementTrackingChannelTelegram, benChat)

	after := lacunaTelegramStats(t, env, fixtures.BroadcastLacunaTelegramClicksID)
	uncredited := lacunaOrderNamed(t, env, "T-1")
	assert.Equal(t, int32(1), after.ClickedCount, "the refusing chat's click is gone, the other stays")
	assert.Equal(t, before.UntrackedCount+1, after.UntrackedCount, "the refusing chat's message counts as untracked")
	assert.Zero(t, after.Revenue.Orders, "the Order has no credit")
	assert.Nil(t, uncredited.CreditedChannel, "the Channel goes with the credit")
}

// A Telegram message to a Contact's two chats, clicked, then a refusal of the chat it reached
// second: the refusal reaches the message all the same (ADR 0120), so the click leaves the
// Broadcast's figures, the message counts as untracked and a later click records nothing.
func TestARefusalOfEitherChatReachesATelegramMessageToTwo(t *testing.T) {
	env := testhelper.Setup(t)
	env.LacunaTelegram(t)
	// test writes: the send of the Broadcast through the delivery job is the step the scenario walks through: the test then asserts what the click, refusal or erasure does to the messages this send leaves
	sendErr := env.SendBroadcastThrough(t, testhelper.Module[*outboundmessages.Module](env), fixtures.BroadcastLacunaTelegramClicksID)
	require.NoError(t, sendErr)
	tias, tiaButtons := shortPaths(t, env, tiaOtherChat)
	// The message to Tia's two chats is one, stored under the chat it reached first.
	tiaTracked := lacunaTrackedLinks(t, env, fixtures.BroadcastLacunaTelegramClicksID, outboundmessage.ContactID(fixtures.ContactLacunaTwoChatsID))
	requireTrackedAs(t, tiaTracked, append(tias, tiaButtons...), []string{textLink, buttonLink})
	follow(t, env, tias[0], browserUA)
	before := lacunaTelegramStats(t, env, fixtures.BroadcastLacunaTelegramClicksID)
	require.Equal(t, int32(1), before.ClickedCount, "Tia's click was counted")

	refuseInLacuna(t, env, externalapi.EngagementTrackingChannelTelegram, tiaOtherChat)
	follow(t, env, tias[0], browserUA)

	after := lacunaTelegramStats(t, env, fixtures.BroadcastLacunaTelegramClicksID)
	assert.Zero(t, after.ClickedCount, "the click is gone and the later one recorded nothing")
	assert.Equal(t, before.UntrackedCount+1, after.UntrackedCount, "the message counts as untracked")
}

// A refusal, then an Erasure of the Contact before its reach-back has run: what the refusal
// deletes is gone all the same (ADR 0113: the outcome does not depend on the order), though the
// Erasure blanked the Destination the reach-back finds the messages by. The click leaves the
// Broadcast's figures, the message counts as untracked and the Order has no credit.
func TestAnErasureBeforeTheReachBackLeavesNothingTheRefusalDeletes(t *testing.T) {
	env := testhelper.Setup(t)
	env.LacunaTwilio(t)
	// test writes: the send of the Broadcast through the delivery job is the step the scenario walks through: the test then asserts what the click, refusal or erasure does to the messages this send leaves
	sendErr := env.SendBroadcastThrough(t, testhelper.Module[*outboundmessages.Module](env), fixtures.BroadcastLacunaSmsLinksID)
	require.NoError(t, sendErr)
	paths := smsShortPaths(t, env)
	tracked := lacunaTrackedLinks(t, env, fixtures.BroadcastLacunaSmsLinksID, outboundmessage.Destination(fixtures.ContactLacunaBeaPhone))
	requireTrackedAs(t, tracked, paths, []string{smsOffer, smsCart})
	follow(t, env, paths[1], browserUA)
	lacunaOrder(t, env, fixtures.ContactLacunaBeaPhone, "S-2")
	before := lacunaSMSStats(t, env, fixtures.BroadcastLacunaSmsLinksID)
	require.Equal(t, int32(1), before.ClickedCount, "the click was counted")
	require.Equal(t, int32(1), before.Revenue.Orders, "the Order was credited through the click")

	lacunaTracking(t, env, externalapi.EngagementTrackingChannelSMS, fixtures.ContactLacunaBeaPhone, externalapi.EngagementTrackingStateDenied)
	eraser := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.LacunaID, apitokens.ScopeContactsErase))
	// test writes: the Erasure of the Contact is the operation under test: the test asserts what it removes and what stays
	require.NoError(t, eraser.ContactsDelete(t.Context(), externalapi.ContactsDeleteParams{ID: testhelper.EID[externalapi.EntityId](fixtures.ContactLacunaBeaID)}))
	env.PerformEnqueuedJobs(t, jobs.TrackingWithdrawalArgs{})

	after := lacunaSMSStats(t, env, fixtures.BroadcastLacunaSmsLinksID)
	assert.Zero(t, after.ClickedCount, "the click is gone")
	assert.Equal(t, before.UntrackedCount+1, after.UntrackedCount, "the message counts as untracked")
	assert.Zero(t, after.Revenue.Orders, "the Order has no credit")
}
