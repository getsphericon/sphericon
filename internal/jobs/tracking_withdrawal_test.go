package jobs_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A default turned to dont_track withdraws the tracking of the messages already sent on every
// Channel (ADR 0120): an SMS to a number without a granted and the Telegram messages to the chats
// without one leave the tracked count, a granted chat's message stays.

// lumenReport is the report of a Lumen Broadcast, as the customer reads it through /api.
func lumenReport(t *testing.T, env *testhelper.TestEnv, broadcastID int64) *externalapi.BroadcastReport {
	t.Helper()
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.LumenID, apitokens.ScopeBroadcastsRead))
	report, err := c.BroadcastsReport(t.Context(), externalapi.BroadcastsReportParams{ID: testhelper.EID[externalapi.EntityId](broadcastID)})
	require.NoError(t, err)
	return report
}

// turnLumenDefaultOff turns Lumen's Engagement tracking default to dont_track on /site, as its Owner
// does, and works the withdrawal it queues.
func turnLumenDefaultOff(t *testing.T, env *testhelper.TestEnv) {
	t.Helper()
	lux := env.SiteActor(t, fixtures.LumenOwnerLuxEmail)
	// test writes: turning the Workspace default to dont_track is the operation under test: it must withdraw the messages without a grant and leave the granted ones tracked
	_, err := lux.SiteWorkspacesSetEngagementTrackingDefault(t.Context(), &siteapi.SiteSetEngagementTrackingDefaultInput{
		EngagementTrackingDefault: siteapi.EngagementTrackingDecisionDontTrack,
	}, siteapi.SiteWorkspacesSetEngagementTrackingDefaultParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.LumenID)})
	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, outboundmessages.WithdrawUngrantedArgs{})
}

func TestADefaultTurnedToDontTrackWithdrawsSMSAndTelegramMessagesWithoutAGrant(t *testing.T) {
	env := testhelper.Setup(t)
	trackingIn(t, env, fixtures.LumenID, externalapi.EngagementTrackingChannelTelegram, fayChat, externalapi.EngagementTrackingStateGranted)
	telegramBefore := lumenReport(t, env, fixtures.BroadcastLumenTelegramFreshID)
	require.Zero(t, telegramBefore.UntrackedCount, "every Telegram message went out tracked")
	require.Greater(t, telegramBefore.SentCount, int32(1), "the chat that granted is not the only one")

	turnLumenDefaultOff(t, env)

	sms := lumenReport(t, env, fixtures.BroadcastLumenSmsFreshID)
	telegram := lumenReport(t, env, fixtures.BroadcastLumenTelegramFreshID)
	assert.Equal(t, int32(1), sms.SentCount)
	assert.Equal(t, int32(1), sms.UntrackedCount, "the SMS to a number without a granted is withdrawn")
	assert.Equal(t, telegramBefore.SentCount-1, telegram.UntrackedCount, "every chat's message but the granted one is withdrawn")
}

// stopTrackingLumensChats has each of granted grant tracking, turns Lumen's default to dont_track
// and works the withdrawal, and reads its Telegram Broadcast's report.
func stopTrackingLumensChats(t *testing.T, env *testhelper.TestEnv, granted ...string) *externalapi.BroadcastReport {
	t.Helper()
	for _, chat := range granted {
		trackingIn(t, env, fixtures.LumenID, externalapi.EngagementTrackingChannelTelegram, chat, externalapi.EngagementTrackingStateGranted)
	}
	before := lumenReport(t, env, fixtures.BroadcastLumenTelegramFreshID)
	require.Zero(t, before.UntrackedCount, "every message went out tracked")
	turnLumenDefaultOff(t, env)
	return lumenReport(t, env, fixtures.BroadcastLumenTelegramFreshID)
}

// Tia's message is rendered once for her two chats; the chat it names first granted, the other did
// not: the default's withdrawal reaches the message all the same, as it does every other chat's
// message without a granted.
func TestADefaultTurnedToDontTrackWithdrawsAMessageToTwoChatsWhenOneHasNoGrant(t *testing.T) {
	env := testhelper.Setup(t)

	report := stopTrackingLumensChats(t, env, tiaChat, benChat, eveChat, fayChat)

	assert.Equal(t, int32(1), report.UntrackedCount, "Tia's message is withdrawn, the granted chats' stay tracked")
}

// Both of Tia's chats granted: her message stays tracked with the others.
func TestADefaultTurnedToDontTrackKeepsAMessageToTwoGrantedChatsTracked(t *testing.T) {
	env := testhelper.Setup(t)

	report := stopTrackingLumensChats(t, env, tiaChat, tiaOtherChat, benChat, eveChat, fayChat)

	assert.Zero(t, report.UntrackedCount, "every message stays tracked")
}
