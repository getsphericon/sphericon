package testhelper

import (
	"context"
	"net"
	"testing"

	providerexec "github.com/getsphericon/integrations"
	sharedses "github.com/getsphericon/integrations/ses"
	"github.com/getsphericon/integrations/smtp"
	"github.com/getsphericon/integrations/twilio"
	"github.com/getsphericon/integrations/vonage"
	"github.com/samber/do/v2"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/test/bufconn"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/internal/domain/sending/inbound"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/infra/messaging/telegram"
	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
)

// RemoteProviderExecution runs the provider registry behind an in-memory gRPC connection.
func RemoteProviderExecution() Option {
	return func(s *setup) { s.remoteProviderExecution = true }
}

func (s *setup) wireProviderCatalog(t *testing.T, injector do.Injector, cfg *config.Config, fakeSES *FakeSES, certs inbound.Certificates) {
	t.Helper()
	if s.remoteProviderExecution {
		do.OverrideValue(injector, remoteProviderFixture(t, cfg.TelegramBotAPIURL, cfg.TwilioAPIURL, certs))
	} else if s.providerExecutor != nil {
		do.OverrideValue(injector, s.providerExecutor)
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
	// SES's quota lookup is answered by the fake instead of the AWS API.
	return catalogWith(f, telegramExecutor, executor), nil
}

const fixtureService = "fixture"

func remoteProviderFixture(t *testing.T, telegramURL, twilioURL string, certs inbound.Certificates) providerexec.Executor {
	t.Helper()
	registry := providerexec.NewRegistry()
	require.NoError(t, registry.Register(telegram.Embedded(telegramURL, nil)))
	require.NoError(t, registry.Register(vonage.New(nil, "")))
	require.NoError(t, registry.Register(twilio.New(nil, twilioURL)))
	require.NoError(t, registry.Register(sharedses.New(nil).WithCertificates(certs)))
	require.NoError(t, registry.Register(smtp.New(smtp.Connection{}, true)))
	require.NoError(t, registry.Register(smtp.NewMailgun(smtp.Connection{}, true)))
	require.NoError(t, registry.Register(smtp.NewPostmark(smtp.Connection{}, true)))

	listener := bufconn.Listen(64 << 10)
	server := grpc.NewServer()
	providerexec.RegisterServer(server, registry)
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
