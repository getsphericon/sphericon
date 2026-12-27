package site_test

import (
	"bytes"
	"encoding/json"
	"net/mail"
	"path/filepath"
	"testing"

	"github.com/samber/lo"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/config"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func assertSystemSenderMail(t *testing.T, messages []*integrationv1.SendEmailRequest, to, subject string) {
	t.Helper()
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

func TestSystemSenderDeliversVerificationBeforeAWorkspaceExists(t *testing.T) {
	fixture := new(testhelper.SystemMailFixture)
	env := testhelper.Setup(t, testhelper.WithFirstRun(),
		testhelper.WithConfig(testhelper.ConfigureSystemMailFixture), testhelper.WithSystemMailProvider(fixture.Provider()))

	const recipient = "first-account@example.test"
	// test writes: signing up queues the bootstrap notice this test observes.
	err := trySignUpAnswering(t, env, "First Account", recipient, formPassword, nil)
	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, jobs.NoticeEventArgs{}, jobs.SendNoticeArgs{})

	messages := fixture.Messages()
	assertSystemSenderMail(t, messages, recipient, "Verify your Sphericon email")
}

func TestSystemSenderDeliversPasswordResetThroughCatalogProvider(t *testing.T) {
	fixture := new(testhelper.SystemMailFixture)
	env := testhelper.Setup(t, testhelper.WithConfig(testhelper.ConfigureSystemMailFixture), testhelper.WithSystemMailProvider(fixture.Provider()))

	client := env.SiteAnonymous(t)
	// test writes: the password reset request queues the notice this test observes.
	err := client.SiteAuthPasswordResetsCreate(t.Context(), &siteapi.SiteForgotPasswordInput{Email: fixtures.OwnerJohnEmail})
	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, jobs.NoticeEventArgs{}, jobs.SendNoticeArgs{})

	messages := fixture.Messages()
	assertSystemSenderMail(t, messages, fixtures.OwnerJohnEmail, "Reset")
}

func TestSystemSenderDeliversTestSendThroughCatalogProvider(t *testing.T) {
	t.Run("embedded", func(t *testing.T) {
		fixture := new(testhelper.SystemMailFixture)
		env := testhelper.Setup(t, testhelper.WithConfig(testhelper.ConfigureSystemMailFixture), testhelper.WithSystemMailProvider(fixture.Provider()))
		// test writes: the Test send delivers the message this test observes.
		assertSystemTestSend(t, env, fixture)
	})
	t.Run("remote", func(t *testing.T) {
		fixture := new(testhelper.SystemMailFixture)
		embedded := new(testhelper.SystemMailFixture)
		service, _ := testhelper.ProviderExecutorServer(t, fixture.Provider())
		execution, err := json.Marshal(map[string]any{"services": map[string]config.RemoteExecutor{"notices": service}})
		require.NoError(t, err)
		env := testhelper.Setup(t, testhelper.WithConfig(func(cfg *config.Config) {
			testhelper.ConfigureSystemMailFixture(cfg)
			cfg.ProviderExecution = string(execution)
			cfg.ProviderCatalogCache = filepath.Join(t.TempDir(), "providers.json")
			cfg.SystemEmailExecutor = "notices"
		}), testhelper.WithSystemMailProvider(embedded.Provider()))
		// test writes: the Test send delivers the message this test observes.
		assertSystemTestSend(t, env, fixture)
		assert.Empty(t, embedded.Messages())
	})
}

// test writes: the Test send delivers the message this test observes.
func assertSystemTestSend(t *testing.T, env *testhelper.TestEnv, fixture *testhelper.SystemMailFixture) {
	t.Helper()
	got, err := testSendAsJane(env, env.SiteActor(t, fixtures.OwnerJaneEmail), fixtures.OwnerJaneEmail)
	require.NoError(t, err)
	assert.Equal(t, siteapi.TestSendSenderSystem, got.Sender)
	assert.Equal(t, siteapi.EmailAddress(testhelper.SystemFixtureFrom), got.From)

	messages := fixture.Messages()
	assertSystemSenderMail(t, messages, fixtures.OwnerJaneEmail, "[Test]")
}
