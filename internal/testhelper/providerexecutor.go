package testhelper

import (
	"context"
	"net"
	"testing"
	"time"

	providerexec "github.com/getsphericon/integrations"
	"github.com/getsphericon/integrations/catalog"
	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
	sharedses "github.com/getsphericon/integrations/providers/ses"
	"github.com/getsphericon/integrations/providers/smtp"
	"github.com/getsphericon/integrations/providers/twilio"
	"github.com/getsphericon/integrations/providers/vonage"
	"github.com/samber/do/v2"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/test/bufconn"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/internal/app"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/infra/messaging/registry"
	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
)

// offlineChecks is the embedded registry of a test that gives none of its own. The Providers whose
// connection check would reach the Provider's network (and be answered, for the fixture credentials
// a test saves, by a real refusal) answer that they offer no check, as an unsupported one does.
// Telegram and Twilio are checked against their fakes.
type offlineChecks struct {
	offlineCallbacks

	ses   *FakeSES
	holds *providerHolds
}

type offlineCallbacks struct {
	*providerexec.Registry

	certs sharedses.Certificates
}

// VerifyCallback reads SES's notifications against the test certificates, so a test posts one
// signed offline; every other callback goes to the registry.
func (o offlineCallbacks) VerifyCallback(ctx context.Context, req *integrationv1.VerifyCallbackRequest) (*integrationv1.VerifyCallbackResponse, error) {
	if req.GetProviderId() == sharedses.ID {
		return sharedses.New(nil).WithCertificates(o.certs).VerifyCallback(ctx, req)
	}
	return o.Registry.VerifyCallback(ctx, req)
}

func (o offlineChecks) CheckConnection(ctx context.Context, req *integrationv1.CheckConnectionRequest) (*integrationv1.CheckConnectionResponse, error) {
	if _, held := req.GetCredentials()[occupant]; held {
		o.holds.wait()
		return &integrationv1.CheckConnectionResponse{Access: integrationv1.CheckState_CHECK_STATE_AVAILABLE}, nil
	}
	switch req.GetProviderId() {
	case sharedses.ID:
		return o.ses.Check(req)
	case vonage.ID, smtp.ID, smtp.MailgunID, smtp.PostmarkID:
		return &integrationv1.CheckConnectionResponse{Issue: integrationv1.CheckIssue_CHECK_ISSUE_UNSUPPORTED}, nil
	}
	return o.Registry.CheckConnection(ctx, req)
}

// WorkspaceMailThroughExecutor uses the production workspace dispatch path. The
// test supplies offline Provider adapters for the accounts it sends through.
func WorkspaceMailThroughExecutor() Option {
	return func(s *setup) { s.workspaceMailThroughExecutor = true }
}

// RemoteProviderExecution runs the provider registry behind an in-memory gRPC connection.
func RemoteProviderExecution() Option {
	return func(s *setup) { s.remoteProviderExecution = true }
}

// WithEmbeddedProvider simulates an adapter registered by the pinned catalog; given twice, two.
func WithEmbeddedProvider(provider providerexec.Provider) Option {
	return func(s *setup) { s.embeddedProviders = append(s.embeddedProviders, provider) }
}

func (s *setup) wireProviderCatalog(t *testing.T, injector do.Injector, cfg *config.Config, fakeSES *FakeSES, certs sharedses.Certificates) {
	t.Helper()
	switch {
	case s.remoteProviderExecution:
		do.OverrideValue(injector, remoteProviderFixture(t, cfg.ProviderOptions, certs))
	case s.providerExecutor != nil:
		do.OverrideValue(injector, s.providerExecutor)
	default:
		do.OverrideValue(injector, app.EmbeddedProviders(func(r *providerexec.Registry) providerexec.Executor {
			for _, provider := range s.embeddedProviders {
				require.NoError(t, r.Register(provider))
			}
			return offlineChecks{Registry: r, certs: certs, ses: fakeSES, holds: s.holds}
		}))
	}
	do.Override(injector, fakeSES.providerCatalog)
	do.MustInvoke[*messaging.Catalog](injector)
}

func (f *FakeSES) providerCatalog(i do.Injector) (*messaging.Catalog, error) {
	executor := do.MustInvoke[providerexec.Executor](i)
	// Match app startup. A lazy first discovery during bot registration would
	// open compatibility transactions while the test database is already in use.
	if router, ok := executor.(*providerexecutor.Router); ok {
		if _, err := router.ListProviders(context.Background()); err != nil {
			return nil, err
		}
	}
	telegramExecutor, _ := executor.(providerexec.TelegramExecutor)
	emailExecutor, _ := executor.(providerexec.EmailExecutor)
	return registry.New(telegramExecutor, emailExecutor), nil
}

const fixtureService = "fixture"

func remoteProviderFixture(t *testing.T, options string, certs sharedses.Certificates) providerexec.Executor {
	t.Helper()
	executors, err := catalog.New(catalog.Options{ProviderOptions: options})
	require.NoError(t, err)

	listener := bufconn.Listen(64 << 10)
	server := grpc.NewServer()
	providerexec.RegisterServer(server, offlineCallbacks{Registry: executors, certs: certs})
	done := make(chan error, 1)
	go func() { done <- server.Serve(listener) }()
	t.Cleanup(func() {
		server.Stop()
		require.NoError(t, <-done)
	})

	conn, err := grpc.NewClient("passthrough:///fixture",
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) {
			return listener.DialContext(ctx)
		}))
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, conn.Close()) })
	router, err := providerexecutor.New(providerexec.NewRegistry(),
		map[string]providerexec.Executor{fixtureService: providerexec.NewRemote(conn)},
		providerexecutor.Policy{Now: time.Now, Routes: map[string]string{"telegram": fixtureService, "vonage": fixtureService, twilio.ID: fixtureService, sharedses.ID: fixtureService, smtp.ID: fixtureService, smtp.MailgunID: fixtureService, smtp.PostmarkID: fixtureService}})
	require.NoError(t, err)
	return router
}
