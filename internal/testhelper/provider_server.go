package testhelper

import (
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"net"
	"os"
	"path/filepath"
	"testing"

	providerexec "github.com/getsphericon/integrations"
	integrationexecutor "github.com/getsphericon/integrations/executor"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"

	"github.com/getsphericon/sphericon/config"
)

// ProviderExecutorServer serves an offline Provider over the production TLS transport.
func ProviderExecutorServer(t *testing.T, provider providerexec.Provider, options ...grpc.ServerOption) (clientConfig config.RemoteExecutor, stop func()) {
	t.Helper()
	var lc net.ListenConfig
	listener, err := lc.Listen(t.Context(), "tcp", "127.0.0.1:0")
	require.NoError(t, err)
	host, _, err := net.SplitHostPort(listener.Addr().String())
	require.NoError(t, err)
	cert, _ := SelfSignedCert(t, host)
	dir := t.TempDir()
	certFile, keyFile := filepath.Join(dir, "cert.pem"), filepath.Join(dir, "key.pem")
	key, err := x509.MarshalPKCS8PrivateKey(cert.PrivateKey)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(certFile, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: cert.Certificate[0]}), 0o600))
	require.NoError(t, os.WriteFile(keyFile, pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: key}), 0o600))

	registry := integrationexecutor.NewRegistry()
	require.NoError(t, registry.Register(provider))
	server := grpc.NewServer(append(options, grpc.Creds(credentials.NewTLS(&tls.Config{Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS12})))...)
	integrationexecutor.RegisterServer(server, registry)
	done := make(chan error, 1)
	go func() { done <- server.Serve(listener) }()
	t.Cleanup(func() {
		server.Stop()
		err := <-done
		if !errors.Is(err, grpc.ErrServerStopped) {
			require.NoError(t, err)
		}
	})

	return config.RemoteExecutor{Address: listener.Addr().String(), CAFile: certFile, CertFile: certFile, KeyFile: keyFile}, server.Stop
}

// ConfiguredProviderExecution is the Instance configured to run adapter in a service of its own.
func ConfiguredProviderExecution(t *testing.T, adapter providerexec.Provider, options ...grpc.ServerOption) Option {
	t.Helper()
	service, _ := ProviderExecutorServer(t, adapter, options...)
	execution := config.ProviderExecution{
		Services: map[string]config.RemoteExecutor{"fixture-service": service},
		Routes:   map[string]string{adapter.Manifest.GetProviderId(): "fixture-service"},
	}
	cache := filepath.Join(t.TempDir(), "providers.json")
	return WithConfig(func(cfg *config.Config) {
		cfg.ProviderExecution = execution
		cfg.ProviderCatalogCache = cache
	})
}
