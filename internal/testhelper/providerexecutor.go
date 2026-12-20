package testhelper

import (
	"context"
	"net"
	"testing"

	providerexec "github.com/getsphericon/integrations"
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
	"github.com/getsphericon/sphericon/internal/domain/sending/inbound"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/infra/messaging/registry"
	"github.com/getsphericon/sphericon/internal/infra/messaging/telegram"
	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
)

// offlineChecks is the embedded registry of a test that gives none of its own. The Providers whose
// connection check would reach the Provider's network (and be answered, for the fixture credentials
// a test saves, by a real refusal) answer that they offer no check, as an unsupported one does.
// Telegram and Twilio are checked against their fakes.
type offlineChecks struct {
	*providerexec.Registry

	// certs are where the `ses` adapter gets an SNS signing certificate: the offline fixtures'.
	certs inbound.Certificates

	ses *FakeSES
}

// VerifyCallback reads SES's notifications against the test certificates, so a test posts one
// signed offline; every other callback goes to the registry.
func (o offlineChecks) VerifyCallback(ctx context.Context, req *integrationv1.VerifyCallbackRequest) (*integrationv1.VerifyCallbackResponse, error) {
	if req.GetProviderId() == sharedses.ID {
		return sharedses.New(nil).WithCertificates(o.certs).VerifyCallback(ctx, req)
	}
	return o.Registry.VerifyCallback(ctx, req)
}

func (o offlineChecks) CheckConnection(ctx context.Context, req *integrationv1.CheckConnectionRequest) (*integrationv1.CheckConnectionResponse, error) {
	switch req.GetProviderId() {
	case sharedses.ID:
		return o.ses.Check(req)
	case vonage.ID, smtp.ID, smtp.MailgunID, smtp.PostmarkID:
		return &integrationv1.CheckConnectionResponse{Issue: integrationv1.CheckIssue_CHECK_ISSUE_UNSUPPORTED}, nil
	}
	return o.Registry.CheckConnection(ctx, req)
}

// RemoteProviderExecution runs the provider registry behind an in-memory gRPC connection.
func RemoteProviderExecution() Option {
	return func(s *setup) { s.remoteProviderExecution = true }
}

func (s *setup) wireProviderCatalog(t *testing.T, injector do.Injector, cfg *config.Config, fakeSES *FakeSES, certs inbound.Certificates) {
	t.Helper()
	switch {
	case s.remoteProviderExecution:
		do.OverrideValue(injector, remoteProviderFixture(t, cfg.TelegramBotAPIURL, cfg.TwilioAPIURL, certs))
	case s.providerExecutor != nil:
		do.OverrideValue(injector, s.providerExecutor)
	default:
		do.OverrideValue(injector, app.EmbeddedProviders(func(r *providerexec.Registry) providerexec.Executor {
			return offlineChecks{Registry: r, certs: certs, ses: fakeSES}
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
	return registry.New(true, telegramExecutor, emailExecutor), nil
}

const fixtureService = "fixture"

func remoteProviderFixture(t *testing.T, telegramURL, twilioURL string, certs inbound.Certificates) providerexec.Executor {
	t.Helper()
	executors := providerexec.NewRegistry()
	require.NoError(t, executors.Register(telegram.Embedded(telegramURL, nil)))
	require.NoError(t, executors.Register(vonage.New(nil, "")))
	require.NoError(t, executors.Register(twilio.New(nil, twilioURL)))
	require.NoError(t, executors.Register(sharedses.New(nil).WithCertificates(certs)))
	require.NoError(t, executors.Register(smtp.New(smtp.Connection{}, true)))
	require.NoError(t, executors.Register(smtp.NewMailgun(smtp.Connection{}, true)))
	require.NoError(t, executors.Register(smtp.NewPostmark(smtp.Connection{}, true)))

	listener := bufconn.Listen(64 << 10)
	server := grpc.NewServer()
	providerexec.RegisterServer(server, executors)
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
		providerexecutor.Policy{Routes: map[string]string{"telegram": fixtureService, "vonage": fixtureService, twilio.ID: fixtureService, sharedses.ID: fixtureService, smtp.ID: fixtureService, smtp.MailgunID: fixtureService, smtp.PostmarkID: fixtureService}})
	require.NoError(t, err)
	return router
}
