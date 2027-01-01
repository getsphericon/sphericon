package outboundmessages_test

import (
	"cmp"
	"context"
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
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/messagekind"
)

// setDefaultReplyTo sets the default Reply-To of the Acme domain codebasics.dev, which has none
// in the fixtures; a blank clears it. Only the test of a change uses it: the others read the fixtures'
// domains.
func setDefaultReplyTo(t *testing.T, env *testhelper.TestEnv, address string) {
	t.Helper()
	change := patch.Set(address)
	if address == "" {
		change = patch.Clear[string]()
	}
	// test writes: the domain's setting is the input of the send under test
	_, err := testhelper.Module[*sendingdomains.Module](env).Update(t.Context(), scoped.New(env.DB, fixtures.AcmeID),
		fixtures.SendingDomainCodebasicsID, sendingdomains.UpdateInput{DefaultReplyTo: change})
	require.NoError(t, err)
}

// withDefault and withoutDefault are the From of the fixtures' domains of Acme: mail.acme.com has a default Reply-To
// (help@mail.acme.com), codebasics.dev has none.
const (
	withDefault    = "hello@mail.acme.com"
	withoutDefault = "hello@codebasics.dev"
)

// fromAddress is the request sent from address.
func fromAddress(t *testing.T, req outboundmessages.Request, address string) outboundmessages.Request {
	t.Helper()
	from, err := emailaddress.Parse(address)
	require.NoError(t, err)
	content, ok := req.Content.(outboundmessages.EmailContent)
	require.True(t, ok)
	content.FromEmail = from
	req.Content = content
	return req
}

// throughInbox is the Outbound send module over a Test inbox, which keeps what it is sent.
func throughInbox(env *testhelper.TestEnv) (*outboundmessages.Module, *keepingSender) {
	inbox := &keepingSender{}
	return moduleThrough(env, inbox), inbox
}

// replyTos is the Reply-To of each mail the Test inbox captured, in order.
func replyTos(inbox *keepingSender) []string {
	got := make([]string, 0, len(inbox.sent))
	for i := range inbox.sent {
		got = append(got, inbox.sent[i].ReplyTo)
	}
	return got
}

// The default Reply-To of the Sending domain a mail is from (ADR 0257) is the Reply-To the mail
// carries: Broadcast, Automation and Transactional alike.
func TestMailFromADomainCarriesItsDefaultReplyTo(t *testing.T) {
	env := testhelper.Setup(t)
	m, inbox := throughInbox(env)
	s := scoped.New(env.DB, fixtures.AcmeID)
	requests := map[messagekind.Kind]outboundmessages.Request{
		messagekind.Transactional: transactional("tx:replyto", "a@example.com"),
		messagekind.Broadcast:     marketing(t, env, "bc:replyto", fixtures.ContactAliceID),
		messagekind.Automation:    automationRequest(t, env, "auto:replyto"),
	}

	for kind, req := range requests {
		res, err := m.Send(t.Context(), s, fromAddress(t, req, withDefault))
		require.NoError(t, err, kind)
		require.Equal(t, outboundmessages.Sent, res.Outcome, kind)
	}

	assert.Equal(t, []string{"help@mail.acme.com", "help@mail.acme.com", "help@mail.acme.com"}, replyTos(inbox))
}

func TestMailFromADomainWithoutADefaultCarriesNoReplyTo(t *testing.T) {
	env := testhelper.Setup(t)
	m, inbox := throughInbox(env)

	res, err := m.Send(t.Context(), scoped.New(env.DB, fixtures.AcmeID), fromAddress(t, transactional("tx:noreplyto", "a@example.com"), withoutDefault))

	require.NoError(t, err)
	require.Equal(t, outboundmessages.Sent, res.Outcome)
	assert.Equal(t, []string{""}, replyTos(inbox))
}

// A domain's default does not appear on the mail of another domain of the Workspace.
func TestADomainsDefaultReplyToIsNotOnTheMailOfAnotherDomainOfTheWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	m, inbox := throughInbox(env)
	s := scoped.New(env.DB, fixtures.AcmeID)

	for key, from := range map[string]string{"tx:with": withDefault, "tx:without": withoutDefault} {
		_, err := m.Send(t.Context(), s, fromAddress(t, transactional(key, "a@example.com"), from))
		require.NoError(t, err)
	}

	assert.ElementsMatch(t, []string{"help@mail.acme.com", ""}, replyTos(inbox))
}

// Changing the default changes the next mail; clearing it removes the header.
func TestChangingTheDefaultReplyToChangesTheNextMail(t *testing.T) {
	env := testhelper.Setup(t)
	m, inbox := throughInbox(env)
	s := scoped.New(env.DB, fixtures.AcmeID)

	setDefaultReplyTo(t, env, "one@codebasics.dev")
	_, err := m.Send(t.Context(), s, fromAddress(t, transactional("tx:one", "a@example.com"), withoutDefault))
	require.NoError(t, err)
	setDefaultReplyTo(t, env, "two@codebasics.dev")
	_, err = m.Send(t.Context(), s, fromAddress(t, transactional("tx:two", "a@example.com"), withoutDefault))
	require.NoError(t, err)
	setDefaultReplyTo(t, env, "")
	_, err = m.Send(t.Context(), s, fromAddress(t, transactional("tx:none", "a@example.com"), withoutDefault))
	require.NoError(t, err)

	assert.Equal(t, []string{"one@codebasics.dev", "two@codebasics.dev", ""}, replyTos(inbox))
}

// Two Integrations that send from one domain carry the same Reply-To; a Test send through a Test
// inbox from an address on a Sending domain carries that domain's default.
func TestTwoIntegrationsSendingFromOneDomainCarryTheSameReplyTo(t *testing.T) {
	env := testhelper.Setup(t)
	first, second := &keepingSender{}, &keepingSender{}
	via := perIntegration{fixtures.IntegrationAcmePostmarkID: first, fixtures.IntegrationAcmeDefaultID: second}

	for _, id := range []int64{fixtures.IntegrationAcmePostmarkID, fixtures.IntegrationAcmeDefaultID} {
		res, err := broadcastTestTo(env, fixtures.AcmeID, withDefault, fixtures.OwnerJaneEmail, via, &id)
		require.NoError(t, err)
		require.True(t, res.Captured)
	}

	assert.Equal(t, []string{"help@mail.acme.com"}, replyTos(first))
	assert.Equal(t, []string{"help@mail.acme.com"}, replyTos(second))
}

// ownReplyTo is the System sender with a Reply-To of its own, set on a message that names none, as
// the Instance's sender does.
type ownReplyTo struct{ *testhelper.CapturingSender }

func (s ownReplyTo) Send(ctx context.Context, msg messaging.EmailMessage) (messaging.Receipt, error) {
	msg.ReplyTo = cmp.Or(msg.ReplyTo, "instance@example.com")
	return s.CapturingSender.Send(ctx, msg)
}

// A Test send of a Workspace with no verified Sending domain goes through the System sender: it
// carries the System sender's own Reply-To, never the default of a domain of the Workspace.
func TestTestSendThroughTheSystemSenderCarriesItsOwnReplyToNotADomains(t *testing.T) {
	cases := map[string]struct {
		system func(*testhelper.TestEnv) messaging.EmailSender
		want   string
	}{
		"a System sender with a Reply-To":    {system: func(env *testhelper.TestEnv) messaging.EmailSender { return ownReplyTo{env.SystemMail} }, want: "instance@example.com"},
		"a System sender without a Reply-To": {system: func(env *testhelper.TestEnv) messaging.EmailSender { return env.SystemMail }, want: ""},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			m := outboundmessages.New(
				outboundmessages.NewRouting(senders{err: messaging.ErrNoProvider}, nil, nil, testhelper.Module[*integrations.Module](env), testhelper.Module[*sendingdomains.Module](env), testhelper.Module[*integrations.Standing](env)),
				outboundmessages.NewLinks(messagetoken.New(env.Cipher, "test-secret", "http://local", time.Now), testhelper.Module[*trackingdomains.Module](env), testhelper.Module[*integrations.StartLinks](env)),
				outboundmessages.NewClaims(env.Bus, testhelper.Module[*frequencycap.Module](env), testhelper.Module[*providerlimit.Module](env), outboundmessages.Config{}, time.Now),
				testhelper.Module[*outboundmessages.Recipients](env),
				outboundmessages.NewTestDelivery(c.system(env), nil, testhelper.Module[*users.Module](env), time.Now),
				testhelper.Module[*outboundmessages.WorkspacePolicy](env),
			)

			// test writes: SendTest is the operation under test
			res, err := m.SendTest(t.Context(), asJane(env, fixtures.GlobexID), outboundmessages.TestRequest{
				To:      fixtures.OwnerJaneEmail,
				Content: outboundmessages.EmailContent{Subject: "[Test] Hi", Body: htmlBody},
			})

			require.NoError(t, err)
			require.Equal(t, outboundmessages.Sent, res.Outcome)
			assert.Equal(t, []string{c.want}, replyTos(&keepingSender{sent: env.SystemMail.Messages()}), "Globex's domain sets help@mail.globex.test, which the mail does not carry")
		})
	}
}
