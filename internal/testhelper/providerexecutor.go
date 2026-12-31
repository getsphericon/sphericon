package testhelper

import (
	"context"
	"net"
	"testing"
	"time"

	providerexec "github.com/getsphericon/integrations"
	"github.com/getsphericon/integrations/catalog"
	integrationexecutor "github.com/getsphericon/integrations/executor"
	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
	sharedses "github.com/getsphericon/integrations/providers/ses"
	"github.com/getsphericon/integrations/providers/smtp"
	"github.com/getsphericon/integrations/providers/vonage"
	"github.com/samber/do/v2"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/test/bufconn"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/internal/app"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
)

// offlineChecks is the embedded registry of a test that gives none of its own. The Providers whose
// connection check would reach the Provider's network (and be answered, for the fixture credentials
// a test saves, by a real refusal) answer that they offer no check, as an unsupported one does.
// Telegram is checked against its fake.
type offlineChecks struct {
	offlineCallbacks

	ses   *FakeSES
	holds *providerHolds
}

// offlineCallbacks is the registry with FakeSMS in place of the adapter of SMSProviderID.
type offlineCallbacks struct {
	*integrationexecutor.Registry

	certs sharedses.Certificates
	sms   *FakeSMS
}

// VerifyCallback reads SES's notifications against the test certificates, so a test posts one
// signed offline; every other callback goes to the registry.
func (o offlineCallbacks) VerifyCallback(ctx context.Context, req *integrationv1.VerifyCallbackRequest) (*integrationv1.VerifyCallbackResponse, error) {
	switch req.GetAccount().GetProviderId() {
	case sharedses.ID:
		return sharedses.NewWithCertificates(o.certs).Callbacks.VerifyCallback(ctx, req)
	case SMSProviderID:
		return o.sms.verifyCallback(req), nil
	}
	return o.Registry.VerifyCallback(ctx, req)
}

func (o offlineCallbacks) SendSMS(ctx context.Context, req *integrationv1.SendSMSRequest) (*integrationv1.SendSMSResponse, error) {
	if req.GetAccount().GetProviderId() == SMSProviderID {
		return o.sms.sendSMS(req), nil
	}
	return o.Registry.SendSMS(ctx, req)
}

func (o offlineCallbacks) CheckConnection(ctx context.Context, req *integrationv1.CheckConnectionRequest) (*integrationv1.CheckConnectionResponse, error) {
	if req.GetAccount().GetProviderId() == SMSProviderID {
		return o.sms.checkConnection(ctx, req)
	}
	return o.Registry.CheckConnection(ctx, req)
}

func (o offlineCallbacks) ListOptions(ctx context.Context, req *integrationv1.ListOptionsRequest) (*integrationv1.ListOptionsResponse, error) {
	if req.GetAccount().GetProviderId() == SMSProviderID {
		return o.sms.hooks.ListOptions(ctx, req)
	}
	return o.Registry.ListOptions(ctx, req)
}

func (o offlineCallbacks) ConfigureHook(ctx context.Context, req *integrationv1.ConfigureHookRequest) (*integrationv1.ConfigureHookResponse, error) {
	if req.GetAccount().GetProviderId() == SMSProviderID {
		return o.sms.configureHook(ctx, req)
	}
	return o.Registry.ConfigureHook(ctx, req)
}

func (o offlineCallbacks) InspectHook(ctx context.Context, req *integrationv1.InspectHookRequest) (*integrationv1.InspectHookResponse, error) {
	if req.GetAccount().GetProviderId() == SMSProviderID {
		return o.sms.hooks.InspectHook(ctx, req)
	}
	return o.Registry.InspectHook(ctx, req)
}

func (o offlineChecks) CheckConnection(ctx context.Context, req *integrationv1.CheckConnectionRequest) (*integrationv1.CheckConnectionResponse, error) {
	if _, held := req.GetAccount().GetCredentials().GetValues()[occupant]; held {
		o.holds.wait()
		return &integrationv1.CheckConnectionResponse{Access: integrationv1.CheckState_CHECK_STATE_AVAILABLE}, nil
	}
	switch req.GetAccount().GetProviderId() {
	case sharedses.ID:
		return o.ses.Check(req)
	case vonage.ID, smtp.ID, smtp.MailgunID, smtp.PostmarkID:
		return &integrationv1.CheckConnectionResponse{Issue: &integrationv1.Issue{Kind: integrationv1.IssueKind_ISSUE_KIND_UNSUPPORTED}}, nil
	}
	return o.offlineCallbacks.CheckConnection(ctx, req)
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

func (s *setup) wireProviderCatalog(t *testing.T, injector do.Injector, cfg *config.Config, fakeSES *FakeSES, fakeSMS *FakeSMS, certs sharedses.Certificates) {
	t.Helper()
	switch {
	case s.remoteProviderExecution:
		do.OverrideValue(injector, remoteProviderFixture(t, cfg.ProviderOptions, fakeSMS, certs))
	case s.providerExecutor != nil:
		do.Override(injector, providersOver(s.providerExecutor))
	default:
		do.OverrideValue(injector, app.EmbeddedProviders(func(r *integrationexecutor.Registry) providerexec.Executor {
			for i := range s.embeddedProviders {
				require.NoError(t, r.Register(s.embeddedProviders[i]))
			}
			return offlineChecks{Registry: r, certs: certs, sms: fakeSMS, ses: fakeSES, holds: s.holds}
		}))
	}
	do.Provide(injector, discoverProviders)
	do.MustInvoke[discovered](injector)
}

// discovered marks an Instance whose Providers were listed.
type discovered struct{}

// discoverProviders lists the Providers as app startup does. A lazy first discovery during bot
// registration would open compatibility transactions while the test database is already in use.
// Like fixtureStorage it takes no context (contextcheck).
func discoverProviders(i do.Injector) (discovered, error) {
	_, err := do.MustInvoke[providerexecutor.Providers](i).ListProviders(context.Background())
	return discovered{}, err
}

// providersOver are the Providers of an Instance whose embedded catalog is executor, or executor when
// it is a Router or stands in for one.
func providersOver(executor providerexec.Executor) do.Provider[providerexecutor.Providers] {
	return func(i do.Injector) (providerexecutor.Providers, error) {
		if providers, ok := executor.(providerexecutor.Providers); ok {
			return providers, nil
		}
		return providerexecutor.New(executor, nil, providerexecutor.Policy{Now: do.MustInvoke[app.Clock](i), CheckCompatibility: connections.CheckManifest})
	}
}

const fixtureService = "fixture"

func remoteProviderFixture(t *testing.T, options string, fakeSMS *FakeSMS, certs sharedses.Certificates) providerexecutor.Providers {
	t.Helper()
	executors, err := catalog.New(catalog.Options{ProviderOptions: options})
	require.NoError(t, err)

	listener := bufconn.Listen(64 << 10)
	server := grpc.NewServer()
	integrationexecutor.RegisterServer(server, offlineCallbacks{Registry: executors, certs: certs, sms: fakeSMS})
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
	router, err := providerexecutor.New(integrationexecutor.NewRegistry(),
		map[string]providerexec.Executor{fixtureService: integrationexecutor.NewRemote(conn)},
		providerexecutor.Policy{Now: time.Now, Routes: map[string]string{"telegram": fixtureService, "vonage": fixtureService, MetaProviderID: fixtureService, SMSProviderID: fixtureService, sharedses.ID: fixtureService, smtp.ID: fixtureService, smtp.MailgunID: fixtureService, smtp.PostmarkID: fixtureService}})
	require.NoError(t, err)
	return router
}
