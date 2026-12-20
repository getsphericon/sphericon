package app_test

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"net"
	"os"
	"path/filepath"
	"testing"

	providerexec "github.com/getsphericon/integrations"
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
	"google.golang.org/grpc/credentials"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/internal/app"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestRemoteProviderExecutorForwardsSenderOptions(t *testing.T) {
	recorder := testhelper.RecordSpans(t)
	transport, stop := providerExecutorServer(t, senderOptionFixture{}, grpc.WaitForHandlers(true),
		grpc.StatsHandler(otelgrpc.NewServerHandler(otelgrpc.WithPropagators(propagation.TraceContext{}))))

	cfg, err := config.Load(config.EnvTest)
	require.NoError(t, err)
	cfg.DatabaseURL = testhelper.RealDBURL(t)
	execution, err := json.Marshal(map[string]any{
		"services": map[string]config.RemoteExecutor{"sms": transport}, "routes": map[string]string{"vonage": "sms"},
	})
	require.NoError(t, err)
	cfg.ProviderExecution = string(execution)
	cfg.ProviderCatalogCache = filepath.Join(t.TempDir(), "providers.json")
	injector := app.Container(cfg)
	t.Cleanup(func() { app.ReportShutdown(injector.ShutdownWithContext(context.WithoutCancel(t.Context()))) })
	executor, err := do.Invoke[providerexec.Executor](injector)
	require.NoError(t, err)
	lister, ok := executor.(providerexec.OptionLister)
	require.True(t, ok)

	ctx, caller := testhelper.TracedParent(t, "read sender options")
	response, err := lister.ListOptions(ctx, &integrationv1.ListOptionsRequest{
		ProviderId: "vonage", SettingsVersion: 1, Source: "senders",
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

func providerExecutorServer(t *testing.T, provider providerexec.Provider, options ...grpc.ServerOption) (clientConfig config.RemoteExecutor, stop func()) {
	t.Helper()
	listener := listen(t)
	host, _, err := net.SplitHostPort(listener.Addr().String())
	require.NoError(t, err)
	cert, _ := testhelper.SelfSignedCert(t, host)
	dir := t.TempDir()
	certFile, keyFile := filepath.Join(dir, "cert.pem"), filepath.Join(dir, "key.pem")
	key, err := x509.MarshalPKCS8PrivateKey(cert.PrivateKey)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(certFile, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: cert.Certificate[0]}), 0o600))
	require.NoError(t, os.WriteFile(keyFile, pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: key}), 0o600))

	registry := providerexec.NewRegistry()
	require.NoError(t, registry.Register(provider))
	server := grpc.NewServer(append(options, grpc.Creds(credentials.NewTLS(&tls.Config{Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS12})))...)
	providerexec.RegisterServer(server, registry)
	done := make(chan error, 1)
	go func() { done <- server.Serve(listener) }()
	t.Cleanup(func() {
		server.Stop()
		require.NoError(t, <-done)
	})

	return config.RemoteExecutor{Address: listener.Addr().String(), CAFile: certFile, CertFile: certFile, KeyFile: keyFile}, server.Stop
}

type senderOptionFixture struct{}

func (senderOptionFixture) Manifest() *integrationv1.ProviderManifest {
	return vonage.New(nil, "").Manifest()
}

func (senderOptionFixture) ListOptions(context.Context, *integrationv1.ListOptionsRequest) (*integrationv1.ListOptionsResponse, error) {
	return &integrationv1.ListOptionsResponse{
		Options: []*integrationv1.ResourceOption{{Value: "sender-42", Label: "Sender 42"}},
	}, nil
}
