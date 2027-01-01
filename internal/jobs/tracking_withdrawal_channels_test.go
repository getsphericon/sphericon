package jobs_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/order"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/scoped"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// A refusal reaches back on SMS and Telegram as on email (ADR 0120): the clicks recorded of the
// Destination's earlier messages leave the Broadcast's figures, the messages count as untracked,
// and an Order credited through one of the clicks has no credit. The messages, the clicks and the
// Orders are fixture rows (the Lumen Broadcasts).

// lumenOwner is Lumen's Owner, reading a Broadcast's figures once the stamps' projection ran.
func lumenOwner(t *testing.T, env *testhelper.TestEnv) *siteapi.Client {
	t.Helper()
	env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})
	return env.SiteActor(t, fixtures.LumenOwnerLuxEmail)
}

// lumenSMSStats is a Lumen SMS Broadcast's figures as its Owner reads them on SMS's own read.
func lumenSMSStats(t *testing.T, env *testhelper.TestEnv, id int64) siteapi.SiteSMSBroadcastFigures {
	t.Helper()
	b, err := lumenOwner(t, env).SiteSMSBroadcastsGet(t.Context(), siteapi.SiteSMSBroadcastsGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.LumenID), BroadcastID: testhelper.EID[siteapi.EntityID](id)})
	require.NoError(t, err)
	return b.Stats
}

// lumenTelegramStats is a Lumen Telegram Broadcast's figures as its Owner reads them on
// Telegram's own read.
func lumenTelegramStats(t *testing.T, env *testhelper.TestEnv, id int64) siteapi.SiteTelegramBroadcastFigures {
	t.Helper()
	b, err := lumenOwner(t, env).SiteTelegramBroadcastsGet(t.Context(), siteapi.SiteTelegramBroadcastsGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.LumenID), BroadcastID: testhelper.EID[siteapi.EntityID](id)})
	require.NoError(t, err)
	return b.Stats
}

// lumenOrderNamed is the Lumen Order the shop sent under orderID, where its credit is kept.
func lumenOrderNamed(t *testing.T, env *testhelper.TestEnv, orderID string) *ent.Order {
	t.Helper()
	o, err := scoped.New(env.DB, fixtures.LumenID).Order().Query().Where(order.OrderID(orderID)).Only(t.Context())
	require.NoError(t, err)
	return o
}

// refuseInLumen records a refusal of the Lumen Destination through /api and works the reach-back
// it starts.
func refuseInLumen(t *testing.T, env *testhelper.TestEnv, channel externalapi.EngagementTrackingChannel, destination string) {
	t.Helper()
	trackingIn(t, env, fixtures.LumenID, channel, destination, externalapi.EngagementTrackingStateDenied)
	env.PerformEnqueuedJobs(t, jobs.TrackingWithdrawalArgs{})
}

// An SMS clicked, and an Order credited through the click, then a refusal of its number: the click
// leaves the Broadcast's figures, the message counts as untracked and the Order has no credit, its
// Channel included.
func TestARefusalDeletesTheClicksAndCreditOfTheNumbersEarlierSMS(t *testing.T) {
	env := testhelper.Setup(t)
	tracked := lacunaTrackedLinks(t, env, fixtures.BroadcastLumenSmsFollowedID, outboundmessage.Destination(fixtures.ContactLumenBeaPhone))
	require.Equal(t, []string{smsOffer, smsCart}, destinationsOf(tracked), "the message went out tracked")
	before := lumenSMSStats(t, env, fixtures.BroadcastLumenSmsFollowedID)
	require.Equal(t, int32(1), before.ClickedCount, "the click was counted")
	require.Equal(t, int32(1), before.Revenue.Orders, "the Order was credited through the click")
	credited := lumenOrderNamed(t, env, "S-1")
	require.Equal(t, new(channels.SMS), credited.CreditedChannel, "the credit names the Channel of the click")

	refuseInLumen(t, env, externalapi.EngagementTrackingChannelSMS, fixtures.ContactLumenBeaPhone)

	after := lumenSMSStats(t, env, fixtures.BroadcastLumenSmsFollowedID)
	uncredited := lumenOrderNamed(t, env, "S-1")
	assert.Zero(t, after.ClickedCount, "the click is gone")
	assert.Equal(t, before.UntrackedCount+1, after.UntrackedCount, "the message counts as untracked")
	assert.Zero(t, after.Revenue.Orders, "the Order has no credit")
	assert.Nil(t, uncredited.CreditedChannel, "the Channel goes with the credit")
}

// A Telegram message clicked, and an Order credited through the click, then a refusal of its
// chat: the click leaves the Broadcast's figures, the message counts as untracked and the Order has
// no credit, its Channel included; another chat's click stays.
func TestARefusalDeletesTheClicksAndCreditOfTheChatsEarlierTelegramMessage(t *testing.T) {
	env := testhelper.Setup(t)
	id := int64(fixtures.BroadcastLumenTelegramBenFayID)
	benTracked := lacunaTrackedLinks(t, env, id, outboundmessage.Destination(benChat))
	require.Equal(t, []string{textLink, buttonLink}, destinationsOf(benTracked), "Ben's message went out tracked")
	fayTracked := lacunaTrackedLinks(t, env, id, outboundmessage.Destination(fayChat))
	require.Equal(t, []string{textLink, buttonLink}, destinationsOf(fayTracked), "Fay's message went out tracked")
	before := lumenTelegramStats(t, env, id)
	require.Equal(t, int32(2), before.ClickedCount, "both clicks were counted")
	require.Equal(t, int32(1), before.Revenue.Orders, "the Order was credited through Ben's click")
	credited := lumenOrderNamed(t, env, "T-1")
	require.Equal(t, new(channels.Telegram), credited.CreditedChannel, "the credit names the Channel of the click")

	refuseInLumen(t, env, externalapi.EngagementTrackingChannelTelegram, benChat)

	after := lumenTelegramStats(t, env, id)
	uncredited := lumenOrderNamed(t, env, "T-1")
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
	id := int64(fixtures.BroadcastLumenTelegramTiaID)
	// The message to Tia's two chats is one, stored under the chat it reached first.
	tiaTracked := lacunaTrackedLinks(t, env, id, outboundmessage.ContactID(fixtures.ContactLumenTiaID))
	require.Equal(t, []string{textLink, buttonLink}, destinationsOf(tiaTracked), "Tia's message went out tracked")
	tias := shortPathsOf(tiaTracked)
	before := lumenTelegramStats(t, env, id)
	require.Equal(t, int32(1), before.ClickedCount, "Tia's click was counted")

	refuseInLumen(t, env, externalapi.EngagementTrackingChannelTelegram, tiaOtherChat)
	follow(t, env, tias[0], browserUA)

	after := lumenTelegramStats(t, env, id)
	assert.Zero(t, after.ClickedCount, "the click is gone and the later one recorded nothing")
	assert.Equal(t, before.UntrackedCount+1, after.UntrackedCount, "the message counts as untracked")
}

// A refusal, then an Erasure of the Contact before its reach-back has run: what the refusal
// deletes is gone all the same (ADR 0113: the outcome does not depend on the order), though the
// Erasure blanked the Destination the reach-back finds the messages by. The click leaves the
// Broadcast's figures, the message counts as untracked and the Order has no credit.
func TestAnErasureBeforeTheReachBackLeavesNothingTheRefusalDeletes(t *testing.T) {
	env := testhelper.Setup(t)
	tracked := lacunaTrackedLinks(t, env, fixtures.BroadcastLumenSmsFollowedID, outboundmessage.Destination(fixtures.ContactLumenBeaPhone))
	require.Equal(t, []string{smsOffer, smsCart}, destinationsOf(tracked), "the message went out tracked")
	before := lumenSMSStats(t, env, fixtures.BroadcastLumenSmsFollowedID)
	require.Equal(t, int32(1), before.ClickedCount, "the click was counted")
	require.Equal(t, int32(1), before.Revenue.Orders, "the Order was credited through the click")

	trackingIn(t, env, fixtures.LumenID, externalapi.EngagementTrackingChannelSMS, fixtures.ContactLumenBeaPhone, externalapi.EngagementTrackingStateDenied)
	eraser := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.LumenID, apitokens.ScopeContactsErase))
	// test writes: the Erasure before the reach-back ran is the operation under test: what the refusal deletes must be gone all the same (ADR 0113)
	require.NoError(t, eraser.ContactsDelete(t.Context(), externalapi.ContactsDeleteParams{ContactID: testhelper.EID[externalapi.EntityID](fixtures.ContactLumenBeaID)}))
	env.PerformEnqueuedJobs(t, jobs.TrackingWithdrawalArgs{})

	after := lumenSMSStats(t, env, fixtures.BroadcastLumenSmsFollowedID)
	assert.Zero(t, after.ClickedCount, "the click is gone")
	assert.Equal(t, before.UntrackedCount+1, after.UntrackedCount, "the message counts as untracked")
	assert.Zero(t, after.Revenue.Orders, "the Order has no credit")
}
