package app_test

import (
	"context"
	"path/filepath"
	"testing"

	providerexec "github.com/getsphericon/integrations"
	integrationexecutor "github.com/getsphericon/integrations/executor"
	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/providers/vonage"
	"github.com/samber/do/v2"
	"github.com/samber/lo"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"go.opentelemetry.io/otel/propagation"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/trace"
	"google.golang.org/grpc"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/internal/app"
	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestInvalidEmbeddedProviderOptionsPreventExecutorStartup(t *testing.T) {
	noDatabase(t)
	t.Setenv("SPHERICON_PROVIDER_OPTIONS", `{"twilio":{"endpoint":"https://user:private-value@example.com"}}`)
	cfg, err := config.Load(config.EnvTest)
	require.NoError(t, err)
	injector := app.Container(cfg)
	t.Cleanup(func() { app.ReportShutdown(injector.ShutdownWithContext(context.WithoutCancel(t.Context()))) })

	_, err = do.Invoke[providerexecutor.Providers](injector)
	require.ErrorContains(t, err, "SPHERICON_PROVIDER_OPTIONS")
	require.ErrorContains(t, err, "twilio.endpoint")
	require.NotContains(t, err.Error(), "private-value")
}

func TestRemoteProviderExecutorForwardsSenderOptions(t *testing.T) {
	recorder := testhelper.RecordSpans(t)
	transport, stop := testhelper.ProviderExecutorServer(t, senderOptionFixture{}.Provider(), grpc.WaitForHandlers(true),
		grpc.StatsHandler(otelgrpc.NewServerHandler(otelgrpc.WithPropagators(propagation.TraceContext{}))))

	cfg, err := config.Load(config.EnvTest)
	require.NoError(t, err)
	cfg.DatabaseURL = testhelper.RealDBURL(t)
	cfg.ProviderExecution = config.ProviderExecution{
		Services: map[string]config.RemoteExecutor{"sms": transport}, Routes: map[string]string{"vonage": "sms"},
	}
	cfg.ProviderCatalogCache = filepath.Join(t.TempDir(), "providers.json")
	injector := app.Container(cfg)
	t.Cleanup(func() { app.ReportShutdown(injector.ShutdownWithContext(context.WithoutCancel(t.Context()))) })
	executor, err := do.Invoke[providerexecutor.Providers](injector)
	require.NoError(t, err)

	ctx, caller := testhelper.TracedParent(t, "read sender options")
	response, err := executor.ListOptions(ctx, &integrationv1.ListOptionsRequest{
		Account: &integrationv1.Account{ProviderId: "vonage", SettingsVersion: 1, Access: providerexec.ByCredentials(nil)},
		Source:  "senders",
	})
	require.NoError(t, err)
	values := lo.Map(response.GetOptions(), func(option *integrationv1.ResourceOption, _ int) string {
		return option.GetValue()
	})
	require.Equal(t, []string{"sender-42"}, values)

	// gRPC can deliver the response before the server finishes recording its span.
	stop()
	provider, exists := lo.Find(recorder.Ended(), func(span sdktrace.ReadOnlySpan) bool {
		return span.Name() == "provider.ListOptions"
	})
	require.True(t, exists, "the provider adapter call has a span")
	require.Equal(t, caller.SpanContext().TraceID(), provider.SpanContext().TraceID())
	rpcServer, exists := lo.Find(recorder.Ended(), func(span sdktrace.ReadOnlySpan) bool {
		return span.SpanContext().SpanID() == provider.Parent().SpanID()
	})
	require.True(t, exists, "the provider span has an RPC parent")
	require.Equal(t, trace.SpanKindServer, rpcServer.SpanKind())
	rpcClient := testhelper.RequireClientSpan(t, recorder, rpcServer.Parent(), caller.SpanContext())
	require.Equal(t, caller.SpanContext().TraceID(), rpcClient.SpanContext().TraceID())
}

type senderOptionFixture struct{}

func (p senderOptionFixture) Provider() providerexec.Provider {
	// An empty Registry answers what no test asks of it as unsupported.
	return providerexec.Provider{Manifest: p.Manifest(), Options: p, SMS: integrationexecutor.NewRegistry(), Callbacks: integrationexecutor.NewRegistry()}
}

func (senderOptionFixture) Manifest() *integrationv1.ProviderManifest {
	return vonage.New(nil, "").Manifest
}

func (senderOptionFixture) ListOptions(context.Context, *integrationv1.ListOptionsRequest) (*integrationv1.ListOptionsResponse, error) {
	return &integrationv1.ListOptionsResponse{
		Options: []*integrationv1.ResourceOption{{Value: "sender-42", Label: "Sender 42"}},
	}, nil
}
