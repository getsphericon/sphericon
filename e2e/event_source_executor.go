//go:build e2e

package e2e

import (
	"context"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"

	"github.com/getsphericon/integrations/examples/examplecdp"
	integrationexecutor "github.com/getsphericon/integrations/executor"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/internal/kernel/cleanup"
)

type eventSourceExecutor struct {
	offline atomic.Bool
}

func (f *eventSourceExecutor) call(ctx context.Context, req any, _ *grpc.UnaryServerInfo, next grpc.UnaryHandler) (any, error) {
	if f.offline.Load() {
		return nil, status.Error(codes.Unavailable, "Event source executor is offline")
	}
	return next(ctx, req)
}

func startEventSourceExecutor() (_ *eventSourceExecutor, execution, cache string, _ func(), err error) {
	dir, err := os.MkdirTemp("", "sphericon-e2e-cdp-*")
	if err != nil {
		return nil, "", "", nil, err
	}
	fixture := new(eventSourceExecutor)
	registry := integrationexecutor.NewRegistry()
	removeDir := func() { cleanup.Report("remove the Event source executor files", os.RemoveAll(dir)) }
	stop := removeDir
	defer func() {
		if err != nil {
			stop()
		}
	}()
	if err := registry.Register(examplecdp.New()); err != nil {
		return nil, "", "", nil, err
	}
	primary, stopPrimary := serveEventSourceExecutor(registry, grpc.UnaryInterceptor(fixture.call))
	alternative, stopAlternative := serveEventSourceExecutor(registry)
	stop = func() {
		stopPrimary()
		stopAlternative()
		removeDir()
	}

	certFile := filepath.Join(dir, "cert.pem")
	keyFile := filepath.Join(dir, "key.pem")
	cert := primary.TLS.Certificates[0]
	key, err := x509.MarshalPKCS8PrivateKey(cert.PrivateKey)
	if err != nil {
		return nil, "", "", nil, err
	}
	if err := os.WriteFile(certFile, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: cert.Certificate[0]}), 0o600); err != nil {
		return nil, "", "", nil, err
	}
	if err := os.WriteFile(keyFile, pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: key}), 0o600); err != nil {
		return nil, "", "", nil, err
	}
	service := func(transport *httptest.Server) config.RemoteExecutor {
		return config.RemoteExecutor{
			Address: strings.TrimPrefix(transport.URL, "https://"),
			CAFile:  certFile, CertFile: certFile, KeyFile: keyFile,
		}
	}
	policy, err := json.Marshal(map[string]any{
		"services": map[string]config.RemoteExecutor{
			"primary": service(primary), "alternative": service(alternative),
		},
		"routes": map[string]string{examplecdp.ID: "primary"},
	})
	if err != nil {
		return nil, "", "", nil, err
	}
	return fixture, string(policy), filepath.Join(dir, "catalog.json"), stop, nil
}

// Each service offers the same Provider. Taking the selected service offline
// leaves the other available, so an outage can reveal unintended fallback.
func serveEventSourceExecutor(registry *integrationexecutor.Registry, options ...grpc.ServerOption) (transport *httptest.Server, stop func()) {
	server := grpc.NewServer(options...)
	integrationexecutor.RegisterServer(server, registry)
	transport = httptest.NewUnstartedServer(server)
	transport.EnableHTTP2 = true
	transport.StartTLS()
	return transport, func() {
		server.Stop()
		transport.Close()
	}
}
