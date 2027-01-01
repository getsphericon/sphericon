package jobs_test

import (
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/sending/confirmationrequests"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/domain/sending/preferencerequests"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/infra/messaging/telegramtest"
	"github.com/getsphericon/sphericon/internal/kernel/jobrun"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/kernel/messagefailure"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/deliverystate"
	"github.com/getsphericon/sphericon/internal/vocabulary/messagekind"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
)

func TestPreferenceAndConfirmationMessagesShareTheSameDailyBudget(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := scoped.New(env.DB, fixtures.SqConfirmerID)
	confirm := testhelper.Module[*confirmationrequests.Module](env)
	preference := testhelper.Module[*preferencerequests.Module](env)

	for range 2 {
		read, err := confirm.AskByWorkspace(ctx, s, fixtures.ContactSqConfirmerAliceID)
		require.NoError(t, err)
		assert.Equal(t, confirmationrequests.Accepted, read)
	}
	target := linktarget.Preference{
		WorkspaceID: fixtures.SqConfirmerID, Channel: channels.Email, Destination: fixtures.ContactSqConfirmerAliceEmail,
	}
	require.NoError(t, preference.Ask(ctx, s, preferencerequests.PageRequest{Target: target}))
	require.NoError(t, preference.Ask(ctx, s, preferencerequests.PageRequest{Target: target}))
	env.PerformEnqueuedJobs(t, confirmationrequests.SendArgs{}, preferencerequests.SendArgs{})

	mail := env.CustomerMail.Messages()
	recipients := testhelper.MailRecipients(mail)
	assert.Equal(t, []string{
		fixtures.ContactSqConfirmerAliceEmail, fixtures.ContactSqConfirmerAliceEmail, fixtures.ContactSqConfirmerAliceEmail,
	}, recipients)
	preferences := lo.FilterMap(mail, func(message messaging.EmailMessage, _ int) (string, bool) {
		return message.To, strings.Contains(message.HTML, "/e/u/")
	})
	assert.Equal(t, []string{fixtures.ContactSqConfirmerAliceEmail}, preferences)
}

func TestPreferenceMailReachesAContactWhoLeftEverythingAndSkipsSuppression(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := scoped.New(env.DB, fixtures.SqConfirmerID)
	requests := testhelper.Module[*preferencerequests.Module](env)
	for _, email := range []string{fixtures.ContactSqConfirmerLeftEmail, fixtures.ContactSqConfirmerBouncedEmail} {
		require.NoError(t, requests.Ask(ctx, s, preferencerequests.PageRequest{Target: linktarget.Preference{
			WorkspaceID: fixtures.SqConfirmerID, Channel: channels.Email, Destination: email,
		}}))
	}
	env.PerformEnqueuedJobs(t, preferencerequests.SendArgs{})
	mail := env.CustomerMail.Messages()
	recipients := testhelper.MailRecipients(mail)
	require.Equal(t, []string{fixtures.ContactSqConfirmerLeftEmail}, recipients)
	assert.Equal(t, "hello@codebasics.dev", mail[0].From.String())
	assert.Equal(t, "A link from SqConfirmer", mail[0].Subject)
	assert.Contains(t, mail[0].Text, "Here is the link you asked for.")
	assert.Empty(t, mail[0].ListUnsubscribeURL)
	assert.Contains(t, mail[0].HTML, "#0a7d5a", "the live Brand kit")
	assert.Contains(t, mail[0].HTML, "/e/u/")
	assert.NotContains(t, mail[0].HTML, "/e/o/")
	assert.NotContains(t, mail[0].HTML, "/e/c/")
	assert.NotContains(t, mail[0].HTML, "100 Market Street", "no postal footer")
}

// A Preference page link the provider defers comes back by the one retry policy, as a confirmation
// email does.
func TestADeferredPreferenceLinkWaitsByTheRetryPolicy(t *testing.T) {
	env := testhelper.Setup(t)
	sender := refusingMailbox(messaging.ErrQuotaExceeded)
	requests := preferencerequests.New(env.Bus, nil, newMod(env, resolvingTo(sender.sender)))

	// test writes: delivering the link over the provider's spent quota is the operation under test: the job must wait by the retry policy
	out := requests.Deliver(t.Context(), scoped.New(env.DB, fixtures.SqConfirmerID), preferencerequests.SendArgs{
		WorkspaceID: fixtures.SqConfirmerID, ContactID: fixtures.ContactSqConfirmerAliceID, Request: "first",
		Channel: channels.Email, Destination: fixtures.ContactSqConfirmerAliceEmail,
	}, jobrun.Attempt{Number: 1, Limit: 10})

	require.NoError(t, out.Err)
	assertDeferredWithJitter(t, out.Wait, outboundmessages.QuotaBackoff)
}

// The last attempt of a Preference page link waits out a claim another attempt holds, as a
// confirmation email's does.
func TestTheLastAttemptOfAPreferenceLinkWaitsOutALiveClaim(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	ctx := t.Context()
	sender := takenOverMailbox(env, clock.Now)
	requests := preferencerequests.New(env.Bus, nil, newMod(env, resolvingTo(sender.sender)))
	args := preferencerequests.SendArgs{
		WorkspaceID: fixtures.SqConfirmerID, ContactID: fixtures.ContactSqConfirmerAliceID, Request: "first",
		Channel: channels.Email, Destination: fixtures.ContactSqConfirmerAliceEmail,
	}
	last := jobrun.Attempt{Number: 10, Limit: 10}

	// test writes: delivering the link on its last attempt is the operation under test: it must wait while another attempt holds the message
	out := requests.Deliver(ctx, scoped.New(env.DB, fixtures.SqConfirmerID), args, last)

	assert.Positive(t, out.Wait, "the job waits out the lease")
	assertSettlesOnceTheLeaseIsOut(t, env, clock, sender, messagekind.Preference, func() jobrun.Outcome {
		// test writes: the attempt after the lease is out is the operation under test: it must settle the message
		return requests.Deliver(ctx, scoped.New(env.DB, fixtures.SqConfirmerID), args, last)
	})
}

func TestARetryOfAPreferenceLinkWithNoSenderSettlesTheMessage(t *testing.T) {
	env := testhelper.Setup(t)
	mailbox := newMailbox()
	requests := preferencerequests.New(env.Bus, nil, newMod(env, resolvingTo(mailbox.sender)))

	// test writes: the retry that no longer has an email to send by is the operation under test: it must settle the message
	out := requests.Deliver(t.Context(), scoped.New(env.DB, fixtures.DispatchID), preferencerequests.SendArgs{
		WorkspaceID: fixtures.DispatchID, ContactID: fixtures.ContactDispatchDanID, Request: "not-set-up",
		Channel: channels.Email, Destination: fixtures.ContactDispatchDanEmail,
	}, jobrun.Attempt{Number: 2, Limit: 10})

	assert.Equal(t, jobrun.Outcome{}, out)
	assert.Empty(t, mailbox.sent())
	message := env.Unscoped.OutboundMessage.GetX(t.Context(), fixtures.OutboundMessageDispatchPreferenceID)
	assert.Equal(t, deliverystate.Failed, message.DeliveryState)
	assert.Equal(t, messagefailure.NotSetUp, lo.FromPtr(message.Failure))
}

func TestPreferenceSourcesRequireSentMessages(t *testing.T) {
	env := testhelper.Setup(t)
	scope := scoped.New(env.DB, fixtures.BrightpathID)
	welcome := sendingsource.Automation(fixtures.AutomationBrightpathWelcomeSeriesID)
	for _, scenario := range []struct {
		name, destination string
		received          bool
	}{
		{name: "skipped", destination: fixtures.BrightpathContactSofiaEmail},
		{name: "failed", destination: fixtures.BrightpathContactLucasEmail},
		{name: "sent", destination: fixtures.BrightpathContactAmaraEmail, received: true},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			history, err := outboundmessages.NewMessages().DestinationHistory(t.Context(), scope, channels.Email, scenario.destination)
			require.NoError(t, err)
			assert.Equal(t, scenario.received, lo.Contains(history.Sources, welcome))
		})
	}
}

var telegramPreferenceLink = regexp.MustCompile(`/e/u/([A-Za-z0-9_-]+)`)

func TestTelegramPreferenceFollowsTheOriginalBotThenTheOldestBinding(t *testing.T) {
	const chatID = "555900" // BindingJtTelegramBothBotsOnA and BindingJtTelegramBothBotsOnB.
	clock := testhelper.NewClock(time.Now())
	var token string
	require.True(t, t.Run("original message is present", func(t *testing.T) {
		env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
		ctx := t.Context()
		env.JtTelegram(t)
		bot := env.JtTelegramB(t)
		scope := scoped.New(env.DB, fixtures.JtTelegramID)
		out := testhelper.Module[*outboundmessages.Module](env)
		botID := int64(fixtures.IntegrationJtTelegramBotBID)
		// test writes: send the real message whose link identifies the original bot.
		sent, err := out.Send(ctx, scope, outboundmessages.Request{
			Key: "preference-link-bot-test", Destination: chatID, ContactID: fixtures.ContactJtTelegramBothBotsID, IntegrationID: &botID,
			Ref:     outboundmessages.BroadcastRef{BroadcastID: fixtures.BroadcastJtTelegramSentID},
			Content: outboundmessages.TelegramContent{Text: `<a href="{{ unsubscribe_url }}">Manage preferences</a>`},
		})
		require.NoError(t, err)
		require.Equal(t, outboundmessages.Sent, sent.Outcome)
		calls := requestsTo(env.Telegram.RequestsOf(telegramtest.SendMessage), chatID)
		require.Equal(t, []string{bot.Token}, lo.Map(calls, func(call telegramtest.Request, _ int) string { return call.Token }))
		match := telegramPreferenceLink.FindStringSubmatch(calls[0].String("text"))
		token, err = lo.Nth(match, 1)
		require.NoError(t, err, "the original message carries the Preference page link")
		clock.Advance(8 * 24 * time.Hour)

		// test writes: request a real fresh link and deliver it through the original bot.
		requestTelegramPreference(t, env, token, "en")
		calls = requestsTo(env.Telegram.RequestsOf(telegramtest.SendMessage), chatID)
		require.Equal(t, []string{bot.Token, bot.Token}, lo.Map(calls, func(call telegramtest.Request, _ int) string { return call.Token }))
		assert.Regexp(t, telegramPreferenceLink, calls[1].String("reply_markup"))
		assert.NotContains(t, calls[1].String("reply_markup"), "callback_data")
	}))
	t.Run("original message is gone", func(t *testing.T) {
		// The earlier transaction rolled back its message. Both fixture Bindings remain.
		env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
		bot := env.JtTelegram(t)
		env.JtTelegramB(t)
		// test writes: request a fresh link from the real message after its row is gone.
		requestTelegramPreference(t, env, token, "es-MX")
		calls := requestsTo(env.Telegram.RequestsOf(telegramtest.SendMessage), chatID)
		require.Equal(t, []string{bot.Token}, lo.Map(calls, func(call telegramtest.Request, _ int) string { return call.Token }))
		assert.Regexp(t, telegramPreferenceLink, calls[0].String("reply_markup"))
		assert.Contains(t, calls[0].String("reply_markup"), "Gestionar mis preferencias")
		assert.NotContains(t, calls[0].String("reply_markup"), "callback_data")
	})
}

func requestTelegramPreference(t *testing.T, env *testhelper.TestEnv, token, acceptLanguage string) {
	t.Helper()
	// test writes: enqueue and deliver the fresh link the recipient asked for.
	res, err := env.SiteRecipient(t, acceptLanguage).SitePublicPreferencesCreateFreshLink(t.Context(), siteapi.SitePublicPreferencesCreateFreshLinkParams{Token: token})
	require.NoError(t, err)
	require.False(t, res.Test)
	env.PerformEnqueuedJobs(t, preferencerequests.SendArgs{})
}

func TestTelegramPreferenceIsUnavailableAfterTheRecipientStoppedTheChannel(t *testing.T) {
	env := testhelper.Setup(t)
	requests := testhelper.Module[*preferencerequests.Module](env)
	scope := scoped.New(env.DB, fixtures.LacunaID)
	target := linktarget.Preference{
		WorkspaceID: fixtures.LacunaID, Channel: channels.Telegram, Destination: "77409", IntegrationID: fixtures.IntegrationLacunaOtherTelegramID, // Dee on the second Lacuna bot.
	}
	availability, err := requests.AvailableFor(t.Context(), scope, target)
	require.NoError(t, err)
	assert.Equal(t, preferencerequests.Unavailable, availability)
	// test writes: the recipient's blocked request must not produce a fresh link.
	require.NoError(t, requests.Ask(t.Context(), scope, preferencerequests.PageRequest{Target: target}))
	jobs := env.JobRowsOf(t, preferencerequests.SendArgs{}.Kind())
	assert.Empty(t, jobs)
}
