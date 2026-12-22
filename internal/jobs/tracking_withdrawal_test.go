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

// The Granting Workspace holds three groups of Contacts, each messaged on its Telegram Broadcast, with
// the chats that granted tracking recorded: FayOnly (Fay's chat alone; Bea is texted without a grant),
// AllButTiaOther (every chat but Tia's second) and All.

// grantingClient is the external API client of the Granting Workspace, as the customer reads it through /api.
func grantingClient(t *testing.T, env *testhelper.TestEnv) *externalapi.Client {
	t.Helper()
	return env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.GrantingID, apitokens.ScopeBroadcastsRead))
}

// grantingReport is the report of a Granting Telegram Broadcast, as the customer reads it through /api.
func grantingReport(t *testing.T, env *testhelper.TestEnv, broadcastID int64) *externalapi.BroadcastReport {
	t.Helper()
	report, err := grantingClient(t, env).TelegramBroadcastsReport(t.Context(), externalapi.TelegramBroadcastsReportParams{BroadcastID: testhelper.EID[externalapi.EntityID](broadcastID)})
	require.NoError(t, err)
	return report
}

// grantingSMSReport is the report of a Granting SMS Broadcast, as the customer reads it through /api.
func grantingSMSReport(t *testing.T, env *testhelper.TestEnv, broadcastID int64) *externalapi.BroadcastReport {
	t.Helper()
	report, err := grantingClient(t, env).SMSBroadcastsReport(t.Context(), externalapi.SMSBroadcastsReportParams{BroadcastID: testhelper.EID[externalapi.EntityID](broadcastID)})
	require.NoError(t, err)
	return report
}

// turnGrantingDefaultOff turns Granting's Engagement tracking default to dont_track on /site, as its
// Owner does, and works the withdrawal it queues.
func turnGrantingDefaultOff(t *testing.T, env *testhelper.TestEnv) {
	t.Helper()
	grace := env.SiteActor(t, fixtures.GrantingOwnerGraceEmail)
	// test writes: turning the Workspace default to dont_track is the operation under test: it must withdraw the messages without a grant and leave the granted ones tracked
	_, err := grace.SiteWorkspacesSetEngagementTrackingDefault(t.Context(), &siteapi.SiteSetEngagementTrackingDefaultInput{
		EngagementTrackingDefault: siteapi.EngagementTrackingDecisionDontTrack,
	}, siteapi.SiteWorkspacesSetEngagementTrackingDefaultParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.GrantingID)})
	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, outboundmessages.WithdrawUngrantedArgs{})
}

func TestADefaultTurnedToDontTrackWithdrawsSMSAndTelegramMessagesWithoutAGrant(t *testing.T) {
	env := testhelper.Setup(t)
	telegramBefore := grantingReport(t, env, fixtures.BroadcastGrantingFayOnlyTelegramID)
	require.Zero(t, telegramBefore.UntrackedCount, "every Telegram message went out tracked")
	require.Equal(t, int32(4), telegramBefore.SentCount, "four chats, the one that granted among them")

	turnGrantingDefaultOff(t, env)

	sms := grantingSMSReport(t, env, fixtures.BroadcastGrantingFayOnlySmsID)
	telegram := grantingReport(t, env, fixtures.BroadcastGrantingFayOnlyTelegramID)
	assert.Equal(t, int32(1), sms.SentCount)
	assert.Equal(t, int32(1), sms.UntrackedCount, "the SMS to a number without a granted is withdrawn")
	assert.Equal(t, int32(3), telegram.UntrackedCount, "every chat's message but the granted one is withdrawn")
}

// stopTrackingGrantingsChats turns Granting's default to dont_track, works the withdrawal, and reads
// the report of its Telegram Broadcast broadcastID, which went out tracked.
func stopTrackingGrantingsChats(t *testing.T, env *testhelper.TestEnv, broadcastID int64) *externalapi.BroadcastReport {
	t.Helper()
	before := grantingReport(t, env, broadcastID)
	require.Zero(t, before.UntrackedCount, "every message went out tracked")
	turnGrantingDefaultOff(t, env)
	return grantingReport(t, env, broadcastID)
}

// Tia's message is rendered once for her two chats; the chat it names first granted, the other did
// not: the default's withdrawal reaches the message all the same, as it does every other chat's
// message without a granted.
func TestADefaultTurnedToDontTrackWithdrawsAMessageToTwoChatsWhenOneHasNoGrant(t *testing.T) {
	env := testhelper.Setup(t)

	report := stopTrackingGrantingsChats(t, env, fixtures.BroadcastGrantingAllButTiaOtherTelegramID)

	assert.Equal(t, int32(1), report.UntrackedCount, "Tia's message is withdrawn, the granted chats' stay tracked")
}

// Both of Tia's chats granted: her message stays tracked with the others.
func TestADefaultTurnedToDontTrackKeepsAMessageToTwoGrantedChatsTracked(t *testing.T) {
	env := testhelper.Setup(t)

	report := stopTrackingGrantingsChats(t, env, fixtures.BroadcastGrantingAllTelegramID)

	assert.Zero(t, report.UntrackedCount, "every message stays tracked")
}
