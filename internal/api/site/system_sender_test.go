package site_test

import (
	"bytes"
	"net/mail"
	"path/filepath"
	"testing"

	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// assertSystemSenderMail asserts that the System sender sent one message through the fixture's provider,
// from the configured sender, to the address, and that its subject holds the text.
func assertSystemSenderMail(t *testing.T, fixture *testhelper.SystemMailFixture, to, subject string) {
	t.Helper()
	messages := fixture.Messages()
	recipients := lo.Map(messages, func(message *integrationv1.SendEmailRequest, _ int) []string {
		return message.GetEnvelopeTo()
	})
	require.Equal(t, [][]string{{to}}, recipients)
	received := messages[0]
	assert.Equal(t, testhelper.SystemFixtureFrom, received.GetEnvelopeFrom())
	message, err := mail.ReadMessage(bytes.NewReader(received.GetMime()))
	require.NoError(t, err)
	from, err := mail.ParseAddress(message.Header.Get("From"))
	require.NoError(t, err)
	assert.Equal(t, mail.Address{Name: testhelper.SystemFixtureFromName, Address: testhelper.SystemFixtureFrom}, *from)
	reply, err := mail.ParseAddress(message.Header.Get("Reply-To"))
	require.NoError(t, err)
	assert.Equal(t, testhelper.SystemFixtureReplyTo, reply.Address)
	assert.Contains(t, message.Header.Get("Subject"), subject)
	assert.Empty(t, message.Header.Get("DKIM-Signature"))
}

// The System sender needs no Workspace: the first sign-up of an Instance is mailed through it.
func TestSystemSenderDeliversVerificationBeforeAWorkspaceExists(t *testing.T) {
	const recipient = "first-account@example.test"
	fixture := new(testhelper.SystemMailFixture)
	env := testhelper.Setup(t, testhelper.WithFirstRun(),
		testhelper.WithConfig(testhelper.ConfigureSystemMailFixture), testhelper.WithSystemMailProvider(fixture.Provider()))

	err := trySignUpAnswering(t, env, "First Account", recipient, formPassword, nil)

	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, jobs.NoticeEventArgs{}, jobs.SendNoticeArgs{})
	assertSystemSenderMail(t, fixture, recipient, "Verify your Sphericon email")
}

func TestSystemSenderDeliversPasswordResetThroughCatalogProvider(t *testing.T) {
	fixture := new(testhelper.SystemMailFixture)
	env := testhelper.Setup(t, testhelper.WithConfig(testhelper.ConfigureSystemMailFixture), testhelper.WithSystemMailProvider(fixture.Provider()))
	visitor := env.SiteAnonymous(t)
	form := &siteapi.SiteForgotPasswordInput{Email: fixtures.OwnerJohnEmail}

	err := visitor.SiteAuthPasswordResetsCreate(t.Context(), form)

	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, jobs.NoticeEventArgs{}, jobs.SendNoticeArgs{})
	assertSystemSenderMail(t, fixture, fixtures.OwnerJohnEmail, "Reset")
}

// A Test send falls back to the System sender in a Workspace with no verified Sending domain (ADR 0041).
func TestSystemSenderDeliversTestSendThroughCatalogProvider(t *testing.T) {
	fixture := new(testhelper.SystemMailFixture)
	env := testhelper.Setup(t, testhelper.WithConfig(testhelper.ConfigureSystemMailFixture), testhelper.WithSystemMailProvider(fixture.Provider()))
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
	form := &siteapi.SiteTestSendEmailBroadcastInput{Email: fixtures.OwnerJaneEmail}

	sent, err := jane.SiteEmailBroadcastsTestSend(t.Context(), form, globexTestSend)

	require.NoError(t, err)
	assert.Equal(t, siteapi.TestSendSenderSystem, sent.Sender)
	assert.Equal(t, siteapi.EmailAddress(testhelper.SystemFixtureFrom), sent.From)
	assertSystemSenderMail(t, fixture, fixtures.OwnerJaneEmail, "[Test]")
}

// An Instance may name a remote executor for the System sender: the message goes through it, and the
// embedded provider of the same id sends nothing.
func TestSystemSenderDeliversTestSendThroughARemoteExecutor(t *testing.T) {
	remote, embedded := new(testhelper.SystemMailFixture), new(testhelper.SystemMailFixture)
	service, _ := testhelper.ProviderExecutorServer(t, remote.Provider())
	env := testhelper.Setup(t, testhelper.WithConfig(func(cfg *config.Config) {
		testhelper.ConfigureSystemMailFixture(cfg)
		cfg.ProviderExecution = config.ProviderExecution{Services: map[string]config.RemoteExecutor{"notices": service}}
		cfg.ProviderCatalogCache = filepath.Join(t.TempDir(), "providers.json")
		cfg.SystemEmailExecutor = "notices"
	}), testhelper.WithSystemMailProvider(embedded.Provider()))
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
	form := &siteapi.SiteTestSendEmailBroadcastInput{Email: fixtures.OwnerJaneEmail}

	sent, err := jane.SiteEmailBroadcastsTestSend(t.Context(), form, globexTestSend)

	require.NoError(t, err)
	assert.Equal(t, siteapi.TestSendSenderSystem, sent.Sender)
	assert.Equal(t, siteapi.EmailAddress(testhelper.SystemFixtureFrom), sent.From)
	assertSystemSenderMail(t, remote, fixtures.OwnerJaneEmail, "[Test]")
	throughEmbedded := embedded.Messages()
	assert.Empty(t, throughEmbedded)
}
