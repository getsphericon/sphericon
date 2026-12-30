package app_test

import (
	"context"
	"slices"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	providerexec "github.com/getsphericon/integrations"
	integrationexecutor "github.com/getsphericon/integrations/executor"
	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/samber/do/v2"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/internal/app"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestSystemSenderRejectsInvalidCredentialsWithoutEchoingValues(t *testing.T) {
	cfg := new(config.Config)
	testhelper.ConfigureSystemMailFixture(cfg)
	cfg.SystemEmailCredentials = `{"unrecognized":"private-value"}`
	_, err := do.Invoke[app.SystemSender](systemSenderContainer(t, cfg, new(testhelper.SystemMailFixture).Provider()))
	require.ErrorIs(t, err, messaging.ErrSenderConfiguration)
	assert.Contains(t, err.Error(), "SPHERICON_SYSTEM_EMAIL_CREDENTIALS")
	assert.NotContains(t, err.Error(), "private-value")
}

func TestSystemSenderRejectsNonEmailProvider(t *testing.T) {
	cfg := &config.Config{SystemEmailProvider: "telegram", SystemEmailFrom: "notice@example.test"}
	_, err := app.NewSystemSender(t.Context(), cfg, time.Now)
	require.ErrorIs(t, err, messaging.ErrSenderConfiguration)
	assert.Contains(t, err.Error(), "telegram")
}

func TestSystemSenderReportsProviderCredentialRefusal(t *testing.T) {
	cfg := new(config.Config)
	testhelper.ConfigureSystemMailFixture(cfg)
	cfg.SystemEmailCredentials = `{"permit":"wrong-secret"}`
	fixture := new(testhelper.SystemMailFixture)
	sender, err := do.Invoke[app.SystemSender](systemSenderContainer(t, cfg, fixture.Provider()))
	require.NoError(t, err)
	_, err = sender.Send(t.Context(), messaging.EmailMessage{To: "user@example.test", Text: "Notice"})
	require.ErrorIs(t, err, messaging.ErrRefused)
	assert.NotContains(t, err.Error(), "wrong-secret")
	assert.Empty(t, fixture.Messages())
}

func TestSystemSenderUsesOnlyItsExplicitRemoteExecutor(t *testing.T) {
	remote := new(testhelper.SystemMailFixture)
	service, stop := testhelper.ProviderExecutorServer(t, remote.Provider())
	execution := config.ProviderExecution{Services: map[string]config.RemoteExecutor{"notices": service}}
	cfg := &config.Config{SystemEmailExecutor: "notices", ProviderExecution: execution}
	testhelper.ConfigureSystemMailFixture(cfg)
	embedded := new(testhelper.SystemMailFixture)
	sender, err := do.Invoke[app.SystemSender](systemSenderContainer(t, cfg, embedded.Provider()))
	require.NoError(t, err)

	msg := messaging.EmailMessage{To: "user@example.test", Text: "Notice"}
	receipt, err := sender.Send(t.Context(), msg)
	require.NoError(t, err)
	assert.Equal(t, "courier-accepted", receipt.MessageID)
	recipients := lo.Map(remote.Messages(), func(message *integrationv1.SendEmailRequest, _ int) []string {
		return message.GetEnvelopeTo()
	})
	assert.Equal(t, [][]string{{"user@example.test"}}, recipients)

	stop()
	// No copy of the executor took the message, so it waits and is not lost as an unconfirmed one.
	require.EventuallyWithT(t, func(collect *assert.CollectT) {
		_, err := sender.Send(t.Context(), msg)
		assert.ErrorIs(collect, err, messaging.ErrNotAnswering)
	}, 5*time.Second, 10*time.Millisecond)
	assert.Empty(t, embedded.Messages())

	_, err = app.NewSystemSender(t.Context(), cfg, time.Now)
	require.ErrorContains(t, err, `cannot discover Provider "example-courier" at executor "notices"`)
}

// hangingMail never answers a send, and keeps the address of each. The time of the test is its own
// (testing/synctest).
type hangingMail struct {
	testhelper.SystemMailFixture

	mu    sync.Mutex
	asked []string
}

func (h *hangingMail) Provider() providerexec.Provider {
	provider := h.SystemMailFixture.Provider()
	provider.Email = h
	return provider
}

func (h *hangingMail) SendEmail(ctx context.Context, req *integrationv1.SendEmailRequest) (*integrationv1.SendEmailResponse, error) {
	h.mu.Lock()
	h.asked = append(h.asked, req.GetEnvelopeTo()...)
	h.mu.Unlock()
	<-ctx.Done()
	return nil, ctx.Err()
}

func (h *hangingMail) addresses() []string {
	h.mu.Lock()
	defer h.mu.Unlock()
	return slices.Clone(h.asked)
}

func TestSystemMailPausesWhileItsProviderHangs(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		cfg := new(config.Config)
		testhelper.ConfigureSystemMailFixture(cfg)
		fixture := new(hangingMail)
		injector := systemSenderContainer(t, cfg, fixture.Provider())
		do.OverrideValue(injector, app.Clock(time.Now))
		sender, err := do.Invoke[app.SystemSender](injector)
		require.NoError(t, err)

		notice := func(to string) messaging.EmailMessage { return messaging.EmailMessage{To: to, Text: "Notice"} }
		people := []string{"ann@example.test", "bob@example.test", "cid@example.test", "dan@example.test", "eve@example.test"}
		// A burst of Notices goes out at once: the operator's one account has no smaller limit.
		started := time.Now()
		var burst sync.WaitGroup
		for _, to := range people {
			burst.Go(func() {
				_, err := sender.Send(t.Context(), notice(to))
				assert.ErrorIs(t, err, messaging.ErrAmbiguous)
			})
		}
		burst.Wait()
		assert.Equal(t, 15*time.Second, time.Since(started))
		asked := fixture.addresses()
		assert.ElementsMatch(t, people, asked)

		_, err = sender.Send(t.Context(), notice("refused@example.test"))
		require.ErrorIs(t, err, messaging.ErrNotAnswering)
		asked = fixture.addresses()
		assert.ElementsMatch(t, people, asked, "a paused Provider is not asked")

		synctest.Sleep(30 * time.Second)
		_, err = sender.Send(t.Context(), notice("later@example.test"))
		require.ErrorIs(t, err, messaging.ErrAmbiguous)
		asked = fixture.addresses()
		assert.ElementsMatch(t, slices.Concat(people, []string{"later@example.test"}), asked)
	})
}

func TestSystemSenderRejectsIncompatibleRemoteProtocol(t *testing.T) {
	remote := new(testhelper.SystemMailFixture)
	service, _ := testhelper.ProviderExecutorServer(t, remote.Provider(), grpc.UnaryInterceptor(
		func(context.Context, any, *grpc.UnaryServerInfo, grpc.UnaryHandler) (any, error) {
			return nil, status.Error(codes.Unimplemented, "previous executor protocol")
		}))
	execution := config.ProviderExecution{Services: map[string]config.RemoteExecutor{"notices": service}}
	cfg := &config.Config{SystemEmailExecutor: "notices", ProviderExecution: execution}
	testhelper.ConfigureSystemMailFixture(cfg)

	embedded := new(testhelper.SystemMailFixture)
	_, err := do.Invoke[app.SystemSender](systemSenderContainer(t, cfg, embedded.Provider()))
	require.ErrorIs(t, err, messaging.ErrSenderConfiguration)
	assert.Contains(t, err.Error(), "incompatible executor RPC protocol")
	assert.Empty(t, remote.Messages())
	assert.Empty(t, embedded.Messages())
}

func TestSystemSenderSaysWhyItsProviderIsRefused(t *testing.T) {
	experimental := new(testhelper.SystemMailFixture).Provider()
	experimental.Manifest.Maturity = integrationv1.Maturity_MATURITY_EXPERIMENTAL
	cases := map[string]struct {
		execution config.ProviderExecution
		reason    string
	}{
		"outside the catalog": {config.ProviderExecution{Allowed: []string{}}, "is outside the allowed catalog"},
		"without the opt-in":  {config.ProviderExecution{}, "requires opt-in"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			cfg := &config.Config{ProviderExecution: tc.execution}
			testhelper.ConfigureSystemMailFixture(cfg)
			_, err := do.Invoke[app.SystemSender](systemSenderContainer(t, cfg, experimental))
			require.ErrorIs(t, err, messaging.ErrSenderConfiguration)
			assert.Contains(t, err.Error(), tc.reason)
		})
	}
}

func systemSenderContainer(t *testing.T, cfg *config.Config, fixture providerexec.Provider) *do.RootScope {
	t.Helper()
	injector := app.Container(cfg)
	t.Cleanup(func() { app.ReportShutdown(injector.ShutdownWithContext(context.WithoutCancel(t.Context()))) })
	do.OverrideValue(injector, app.EmbeddedProviders(func(registry *integrationexecutor.Registry) providerexec.Executor {
		require.NoError(t, registry.Register(fixture))
		return registry
	}))
	return injector
}
