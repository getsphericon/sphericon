package app_test

import (
	"context"
	"encoding/json"
	"testing"

	providerexec "github.com/getsphericon/integrations"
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
	_, err := do.Invoke[app.SystemSender](systemSenderContainer(t, cfg, new(testhelper.SystemMailFixture)))
	require.ErrorIs(t, err, messaging.ErrSenderConfiguration)
	assert.Contains(t, err.Error(), "SPHERICON_SYSTEM_EMAIL_CREDENTIALS")
	assert.NotContains(t, err.Error(), "private-value")
}

func TestSystemSenderRejectsNonEmailProvider(t *testing.T) {
	cfg := &config.Config{SystemEmailProvider: "telegram", SystemEmailFrom: "notice@example.test"}
	_, err := app.NewSystemSender(t.Context(), cfg)
	require.ErrorIs(t, err, messaging.ErrSenderConfiguration)
	assert.Contains(t, err.Error(), "telegram")
}

func TestSystemSenderReportsProviderCredentialRefusal(t *testing.T) {
	cfg := new(config.Config)
	testhelper.ConfigureSystemMailFixture(cfg)
	cfg.SystemEmailCredentials = `{"permit":"wrong-secret"}`
	fixture := new(testhelper.SystemMailFixture)
	sender, err := do.Invoke[app.SystemSender](systemSenderContainer(t, cfg, fixture))
	require.NoError(t, err)
	_, err = sender.Send(t.Context(), messaging.EmailMessage{To: "user@example.test", Text: "Notice"})
	require.ErrorIs(t, err, messaging.ErrRefused)
	assert.NotContains(t, err.Error(), "wrong-secret")
	assert.Empty(t, fixture.Messages())
}

func TestSystemSenderUsesOnlyItsExplicitRemoteExecutor(t *testing.T) {
	remote := new(testhelper.SystemMailFixture)
	service, stop := testhelper.ProviderExecutorServer(t, remote)
	execution, err := json.Marshal(map[string]any{"services": map[string]config.RemoteExecutor{"notices": service}})
	require.NoError(t, err)
	cfg := &config.Config{SystemEmailExecutor: "notices", ProviderExecution: string(execution)}
	testhelper.ConfigureSystemMailFixture(cfg)
	embedded := new(testhelper.SystemMailFixture)
	sender, err := do.Invoke[app.SystemSender](systemSenderContainer(t, cfg, embedded))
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
	_, err = sender.Send(t.Context(), msg)
	require.Error(t, err)
	assert.Empty(t, embedded.Messages())

	_, err = app.NewSystemSender(t.Context(), cfg)
	require.ErrorContains(t, err, `cannot discover Provider "example-courier" at executor "notices"`)
}

func TestSystemSenderRejectsIncompatibleRemoteProtocol(t *testing.T) {
	remote := new(testhelper.SystemMailFixture)
	service, _ := testhelper.ProviderExecutorServer(t, remote, grpc.UnaryInterceptor(
		func(context.Context, any, *grpc.UnaryServerInfo, grpc.UnaryHandler) (any, error) {
			return nil, status.Error(codes.Unimplemented, "previous executor protocol")
		}))
	execution, err := json.Marshal(map[string]any{"services": map[string]config.RemoteExecutor{"notices": service}})
	require.NoError(t, err)
	cfg := &config.Config{SystemEmailExecutor: "notices", ProviderExecution: string(execution)}
	testhelper.ConfigureSystemMailFixture(cfg)

	embedded := new(testhelper.SystemMailFixture)
	_, err = do.Invoke[app.SystemSender](systemSenderContainer(t, cfg, embedded))
	require.ErrorIs(t, err, messaging.ErrSenderConfiguration)
	assert.Contains(t, err.Error(), "incompatible executor RPC protocol")
	assert.Empty(t, remote.Messages())
	assert.Empty(t, embedded.Messages())
}

func systemSenderContainer(t *testing.T, cfg *config.Config, fixture providerexec.Provider) *do.RootScope {
	t.Helper()
	injector := app.Container(cfg)
	t.Cleanup(func() { app.ReportShutdown(injector.ShutdownWithContext(context.WithoutCancel(t.Context()))) })
	do.OverrideValue(injector, app.EmbeddedProviders(func(registry *providerexec.Registry) providerexec.Executor {
		require.NoError(t, registry.Register(fixture))
		return registry
	}))
	return injector
}
