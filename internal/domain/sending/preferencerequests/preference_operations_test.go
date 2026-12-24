package preferencerequests_test

import (
	"net/url"
	"path"
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/sending/messagetoken"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/domain/sending/preferencerequests"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging/telegram/telegramtest"
	"github.com/getsphericon/sphericon/internal/infra/throttle"
	"github.com/getsphericon/sphericon/internal/kernel/destinationproof"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
)

func TestPreferenceRequestFromLinkChecksProofAndDeliverability(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	scope := env.DB.Scoped(fixtures.SqConfirmerID)
	requests := testhelper.Module[*preferencerequests.Module](env)
	target := linktarget.Unsubscribe{WorkspaceID: fixtures.SqConfirmerID, Channel: channels.Email, Destination: fixtures.ContactSqConfirmerLeftEmail}
	link := preferencerequests.LinkInput{Target: target}

	available, err := requests.AvailableFor(ctx, scope, linktarget.Preference{WorkspaceID: target.WorkspaceID, Channel: target.Channel, Destination: target.Destination})
	require.NoError(t, err)
	assert.Equal(t, preferencerequests.Available, available)
	proof := env.PreferenceProof(t, scope, linktarget.Preference{WorkspaceID: target.WorkspaceID, Channel: target.Channel, Destination: target.Destination})
	require.NoError(t, requests.AskFromLink(ctx, scope, link, proof))

	blocked := preferencerequests.LinkInput{Target: linktarget.Unsubscribe{
		WorkspaceID: fixtures.SqConfirmerID, Channel: channels.Email, Destination: fixtures.ContactSqConfirmerBouncedEmail,
	}}
	available, err = requests.AvailableFor(ctx, scope, linktarget.Preference{WorkspaceID: blocked.Target.WorkspaceID, Channel: blocked.Target.Channel, Destination: blocked.Target.Destination})
	require.NoError(t, err)
	assert.Equal(t, preferencerequests.CannotDeliver, available)
	require.NoError(t, requests.AskFromLink(ctx, scope, blocked, destinationproof.Proof{}))

	// test writes: this request queues the only fresh link the test expects to send.
	require.NoError(t, requests.AskFromLink(ctx, scope, link, destinationproof.Proof{}))
	env.PerformEnqueuedJobs(t, preferencerequests.SendArgs{})
	assert.Equal(t, []string{fixtures.ContactSqConfirmerLeftEmail}, testhelper.MailRecipients(env.CustomerMail.Messages()))
}

func TestPreferenceRequestFromLinkPassesTheSpentInstanceCap(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	scope := env.DB.Scoped(fixtures.SqConfirmerID)
	requests := testhelper.Module[*preferencerequests.Module](env)
	budget := testhelper.Module[*throttle.Attempts](env)
	for _, workspaceID := range []int64{1, 1, 1, 2, 2, 2, 3, 3, 3, 4} {
		// test writes: other Workspaces spend the Instance-wide cap of the address under test.
		refusal, err := budget.TakeConfirmation(ctx, workspaceID, fixtures.ContactSqConfirmerLeftEmail)
		require.NoError(t, err)
		require.Zero(t, refusal)
	}
	link := preferencerequests.LinkInput{Target: linktarget.Unsubscribe{
		WorkspaceID: fixtures.SqConfirmerID, Channel: channels.Email, Destination: fixtures.ContactSqConfirmerLeftEmail,
	}}

	// test writes: this request queues the only fresh link the test expects to send.
	require.NoError(t, requests.AskFromLink(ctx, scope, link, destinationproof.Proof{}))

	env.PerformEnqueuedJobs(t, preferencerequests.SendArgs{})
	assert.Equal(t, []string{fixtures.ContactSqConfirmerLeftEmail}, testhelper.MailRecipients(env.CustomerMail.Messages()))
}

func TestPreferenceRequestFromLinkWithNoSenderSendsNothing(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	scope := env.DB.Scoped(fixtures.AcmeID)
	requests := testhelper.Module[*preferencerequests.Module](env)
	target := linktarget.Unsubscribe{WorkspaceID: fixtures.AcmeID, Channel: channels.Email, Destination: fixtures.ContactLiamEmail}

	availability, err := requests.AvailableFor(ctx, scope, linktarget.Preference{
		WorkspaceID: target.WorkspaceID, Channel: target.Channel, Destination: target.Destination,
	})
	require.NoError(t, err)
	assert.Equal(t, preferencerequests.NoSender, availability)
	// test writes: a request from the held Destination with no sender must produce no mail.
	require.NoError(t, requests.AskFromLink(ctx, scope, preferencerequests.LinkInput{Target: target}, destinationproof.Proof{}))
	env.PerformEnqueuedJobs(t, preferencerequests.SendArgs{})
	assert.Empty(t, testhelper.MailRecipients(env.CustomerMail.Messages()))
}

func TestTelegramPreferenceRequestFromLinkUsesTheOriginalBot(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	scope := env.DB.Scoped(fixtures.JtTelegramID)
	env.JtTelegram(t)
	bot := env.JtTelegramB(t)
	botID := int64(fixtures.IntegrationJtTelegramBotBID)
	const destination = fixtures.BindingJtTelegramBothBotsOnADestination
	out := testhelper.Module[*outboundmessages.Module](env)
	// test writes: the sent message identifies the bot that supplied its link.
	sent, err := out.Send(ctx, scope, outboundmessages.Request{
		Key: "preference-request-original-bot", Destination: destination,
		ContactID: fixtures.ContactJtTelegramBothBotsID, IntegrationID: &botID,
		Ref:     outboundmessages.BroadcastRef{BroadcastID: fixtures.BroadcastJtTelegramSentID},
		Content: outboundmessages.TelegramContent{Text: "Manage preferences"},
	})
	require.NoError(t, err)
	require.Equal(t, outboundmessages.Sent, sent.Outcome)

	// test writes: the fresh link must go through the original bot even with an older Binding.
	senders := preferenceTelegramBots(t, env, scope, sent.MessageID)
	assert.Equal(t, []string{bot.Token}, senders)
}

func TestTelegramPreferenceRequestFromLinkUsesTheOldestBindingWhenTheMessageIsGone(t *testing.T) {
	env := testhelper.Setup(t)
	scope := env.DB.Scoped(fixtures.JtTelegramID)
	bot := env.JtTelegram(t)
	env.JtTelegramB(t)
	const gone = 999999
	// test writes: the fresh link falls back to the oldest Binding when its original row is gone.
	senders := preferenceTelegramBots(t, env, scope, gone)
	assert.Equal(t, []string{bot.Token}, senders)
}

func preferenceTelegramBots(t *testing.T, env *testhelper.TestEnv, scope *ent.Scoped, messageID int64) []string {
	t.Helper()
	ctx := t.Context()
	const destination = fixtures.BindingJtTelegramBothBotsOnADestination
	target := linktarget.Unsubscribe{
		WorkspaceID: scope.WorkspaceID(), Channel: channels.Telegram, Destination: destination,
		ContactID: fixtures.ContactJtTelegramBothBotsID, Source: sendingsource.Broadcasts(),
		OutboundMessageID: messageID,
	}
	tracker := testhelper.Module[*messagetoken.Tracker](env)
	rawURL, err := tracker.UnsubscribeURL(target)
	require.NoError(t, err)
	linkURL, err := url.Parse(rawURL)
	require.NoError(t, err)
	link, err := tracker.ReadUnsub(path.Base(linkURL.Path))
	require.NoError(t, err)

	// test writes: ask for a fresh link and deliver it so the test can check which bot sent it.
	requests := testhelper.Module[*preferencerequests.Module](env)
	require.NoError(t, requests.AskFromLink(ctx, scope, preferencerequests.LinkInput{Link: link, Target: link.Target()}, destinationproof.Proof{}))
	env.PerformEnqueuedJobs(t, preferencerequests.SendArgs{})
	return lo.FilterMap(env.Telegram.RequestsOf(telegramtest.SendMessage), func(r telegramtest.Request, _ int) (string, bool) {
		return r.Token, r.String("chat_id") == destination && strings.Contains(r.String("reply_markup"), "/e/u/")
	})
}
