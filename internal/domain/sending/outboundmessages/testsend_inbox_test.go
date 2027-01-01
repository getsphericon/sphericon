package outboundmessages_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/domain/sending/frequencycap"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/domain/sending/messagetoken"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/domain/sending/providerlimit"
	"github.com/getsphericon/sphericon/internal/domain/sending/sendingdomains"
	"github.com/getsphericon/sphericon/internal/domain/sending/trackingdomains"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/infra/ratelimit"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// Globex has no verified Sending domain and no default email Integration; Jane is its owner. A
// Test send names the Integration it goes through, or none (integrationID nil).
func globexTestSend(env *testhelper.TestEnv, via senders, to string, integrationID *int64) (outboundmessages.Result, error) {
	m := outboundmessages.New(
		outboundmessages.NewRouting(via, nil, nil, testhelper.Module[*integrations.Module](env), testhelper.Module[*sendingdomains.Module](env), testhelper.Module[*integrations.Standing](env)),
		outboundmessages.NewLinks(messagetoken.New(env.Cipher, "test-secret", "http://local", time.Now), testhelper.Module[*trackingdomains.Module](env), testhelper.Module[*integrations.StartLinks](env)),
		outboundmessages.NewClaims(env.Bus, testhelper.Module[*frequencycap.Module](env), testhelper.Module[*providerlimit.Module](env), outboundmessages.Config{}, time.Now),
		testhelper.Module[*outboundmessages.Recipients](env),
		outboundmessages.NewTestDelivery(env.SystemMail, nil, testhelper.Module[*users.Module](env), time.Now),
		testhelper.Module[*outboundmessages.WorkspacePolicy](env),
	)
	// test writes: SendTest is the operation under test: the caller asserts where the test send goes
	return m.SendTest(context.Background(), asJane(env, fixtures.GlobexID), outboundmessages.TestRequest{
		To:            to,
		Content:       outboundmessages.EmailContent{Subject: "[Test] Hi", Body: htmlBody},
		IntegrationID: integrationID,
	})
}

func TestTestSendThroughASenderThatDeliversNowhereIsCapturedNotRoutedToTheSystemSender(t *testing.T) {
	env := testhelper.Setup(t)
	kept := &keepingSender{}

	res, err := globexTestSend(env, senders{sender: kept}, "someone-else@example.com", new(int64(fixtures.IntegrationGlobexInboxID)))
	require.NoError(t, err)

	assert.Equal(t, outboundmessages.Sent, res.Outcome)
	assert.True(t, res.Captured)
	require.Equal(t, []string{"someone-else@example.com"}, testhelper.MailRecipients(kept.sent), "the message goes through the Integration, to the address named, not only the asker's")
	assert.Empty(t, env.SystemMail.Messages())
}

func TestTestSendWithoutVerifiedDomainKeepsTheSystemSenderForASenderThatDeliversOutside(t *testing.T) {
	cases := map[string]struct {
		via           func(*testhelper.TestEnv) senders
		integrationID *int64
	}{
		"an Integration that delivers outside (SMTP, SES)": {
			via:           func(env *testhelper.TestEnv) senders { return senders{sender: env.CustomerMail} },
			integrationID: new(int64(fixtures.IntegrationGlobexID)),
		},
		"no Integration": {via: func(*testhelper.TestEnv) senders { return senders{err: messaging.ErrNoProvider} }},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)

			res, err := globexTestSend(env, c.via(env), fixtures.OwnerJaneEmail, c.integrationID)
			require.NoError(t, err)

			assert.Equal(t, outboundmessages.Sent, res.Outcome)
			assert.False(t, res.Captured)
			notices := env.SystemMail.Messages()
			require.Equal(t, []string{fixtures.OwnerJaneEmail}, testhelper.MailRecipients(notices))
			assert.Equal(t, notices[0].From.String(), res.From)
			assert.Empty(t, env.CustomerMail.Messages())

			other, err := globexTestSend(env, c.via(env), "stranger@example.com", c.integrationID)
			require.NoError(t, err)
			assert.Equal(t, outboundmessages.Refused, other.Outcome, "only the asker's own address")
			assert.Equal(t, outboundmessages.RefuseOtherRecipient, other.Refusal)
		})
	}
}

// spentBudget is a Test send budget with no slot left for a minute, of a cap of five.
type spentBudget struct{}

func (spentBudget) TakeTestSend(context.Context, int64, int64) (ratelimit.Refusal, error) {
	return ratelimit.Refusal{Wait: time.Minute, Limit: 5}, nil
}

// The System sender's cap is a refusal with a wait, which every surface answers as a rate limit:
// the Test send is not made.
func TestTestSendFromTheSystemSenderPastItsCapIsRefusedWithAWait(t *testing.T) {
	env := testhelper.Setup(t)
	m := outboundmessages.New(
		outboundmessages.NewRouting(senders{err: messaging.ErrNoProvider}, nil, nil, testhelper.Module[*integrations.Module](env), testhelper.Module[*sendingdomains.Module](env), testhelper.Module[*integrations.Standing](env)),
		outboundmessages.NewLinks(messagetoken.New(env.Cipher, "test-secret", "http://local", time.Now), testhelper.Module[*trackingdomains.Module](env), testhelper.Module[*integrations.StartLinks](env)),
		outboundmessages.NewClaims(env.Bus, testhelper.Module[*frequencycap.Module](env), testhelper.Module[*providerlimit.Module](env), outboundmessages.Config{}, time.Now),
		testhelper.Module[*outboundmessages.Recipients](env),
		outboundmessages.NewTestDelivery(env.SystemMail, spentBudget{}, testhelper.Module[*users.Module](env), time.Now),
		testhelper.Module[*outboundmessages.WorkspacePolicy](env),
	)

	_, err := m.SendTest(t.Context(), asJane(env, fixtures.GlobexID), outboundmessages.TestRequest{
		To: fixtures.OwnerJaneEmail, Content: outboundmessages.EmailContent{Subject: "[Test] Hi", Body: htmlBody},
	})

	wait, ok := errors.AsType[*ratelimit.WaitError](err)
	require.True(t, ok, "a refusal with a wait, not %v", err)
	assert.Equal(t, ratelimit.PolicyTestSend, wait.Policy)
	assert.Equal(t, time.Minute, wait.Wait)
	assert.Equal(t, 5, wait.Limit)
	assert.Empty(t, env.SystemMail.Messages())
}

// A Test send asked for through a token (the scope's actor is no User) never goes from the System
// sender: the Workspace's Sending-domain gate holds it.
func TestTestSendOfATokenNeverGoesFromTheSystemSender(t *testing.T) {
	env := testhelper.Setup(t)
	m := outboundmessages.New(
		outboundmessages.NewRouting(senders{err: messaging.ErrNoProvider}, nil, nil, testhelper.Module[*integrations.Module](env), testhelper.Module[*sendingdomains.Module](env), testhelper.Module[*integrations.Standing](env)),
		outboundmessages.NewLinks(messagetoken.New(env.Cipher, "test-secret", "http://local", time.Now), testhelper.Module[*trackingdomains.Module](env), testhelper.Module[*integrations.StartLinks](env)),
		outboundmessages.NewClaims(env.Bus, testhelper.Module[*frequencycap.Module](env), testhelper.Module[*providerlimit.Module](env), outboundmessages.Config{}, time.Now),
		testhelper.Module[*outboundmessages.Recipients](env),
		outboundmessages.NewTestDelivery(env.SystemMail, nil, testhelper.Module[*users.Module](env), time.Now),
		testhelper.Module[*outboundmessages.WorkspacePolicy](env),
	)
	token := env.Bus.Act(scoped.New(env.DB, fixtures.GlobexID), events.Actor{Kind: events.ActorAPIToken, ID: "1"})

	res, err := m.SendTest(t.Context(), token, outboundmessages.TestRequest{
		To: fixtures.OwnerJaneEmail, Content: outboundmessages.EmailContent{Subject: "[Test] Hi", Body: htmlBody},
	})

	require.NoError(t, err)
	assert.Equal(t, outboundmessages.Held, res.Outcome)
	assert.Empty(t, env.SystemMail.Messages())
}

// The rendering for show is the mail a Test send of the same content sends, apart from the subject
// prefix: the Preview asks for it without sending (ADR 0256).
func TestRenderForShowIsWhatATestSendSendsAndSendsNothing(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*outboundmessages.Module](env)
	content := outboundmessages.EmailContent{Subject: "Hi", Body: "<p>Hello <a href=\"https://dest.test/a\">there</a></p>"}
	s := scoped.New(env.DB, fixtures.AcmeID)

	shown, err := m.RenderForShow(t.Context(), s, content)
	require.NoError(t, err)
	_, err = m.SendTest(t.Context(), s, outboundmessages.TestRequest{To: "alex@example.com", Content: content})
	require.NoError(t, err)

	sent := env.CustomerMail.Messages()
	require.Equal(t, []string{"alex@example.com"}, testhelper.MailRecipients(sent))
	assert.Equal(t, "Hi", shown.Subject)
	assert.Contains(t, shown.ListUnsubscribeURL, "/e/u/")
	assert.Contains(t, shown.HTML, "/e/o/", "the pixel")
	assert.Contains(t, shown.HTML, "nsubscribe", "the footer")
	assert.Equal(t, sent[0].HTML, shown.HTML)
	assert.Equal(t, sent[0].Text, shown.Text)
	assert.Equal(t, sent[0].ListUnsubscribeURL, shown.ListUnsubscribeURL)
}
