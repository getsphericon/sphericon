package providerexecutor_test

import (
	"context"
	"errors"
	"net"
	"testing"
	"testing/synctest"
	"time"

	providerexec "github.com/getsphericon/integrations"
	integrationexecutor "github.com/getsphericon/integrations/executor"
	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"

	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
)

// What a call heard of its account is the caller's to keep (ADR 0327): an executor that cannot be
// reached is not a service that did not answer.
func TestAPauseSaysWhetherTheServiceWasSilent(t *testing.T) {
	lost := func(context.Context, string) (*integrationv1.SendSMSResponse, error) {
		return nil, status.Error(codes.Unavailable, "connection refused")
	}
	for name, tc := range map[string]struct {
		answer func(context.Context, string) (*integrationv1.SendSMSResponse, error)
		silent bool
	}{
		"the service times out":           {timesOut, true},
		"the service is not reached":      {replies(refusedSend, integrationv1.Diagnostic_DIAGNOSTIC_PROVIDER_TRANSPORT, 0), true},
		"the executor is lost":            {lost, false},
		"the executor is unavailable":     {replies(refusedSend, integrationv1.Diagnostic_DIAGNOSTIC_EXECUTOR_UNAVAILABLE, 0), false},
		"the service refuses the message": {replies(refusedSend, integrationv1.Diagnostic_DIAGNOSTIC_SENDER_REFUSED, 0), false},
	} {
		t.Run(name, func(t *testing.T) {
			executor := &flakyExecutor{}
			executor.manifest = &integrationv1.ProviderManifest{ProviderId: "heard", DisplayName: "Heard"}
			executor.set(tc.answer)
			router, err := providerexecutor.New(executor, map[string]providerexec.Executor{}, providerexecutor.Policy{Now: time.Now})
			require.NoError(t, err)
			var last *providerexecutor.Heard
			var lastErr error

			for range 6 {
				ctx, heard := providerexecutor.Listen(t.Context())
				_, lastErr = router.SendSMS(ctx, &integrationv1.SendSMSRequest{Account: &integrationv1.Account{ProviderId: "heard", Access: providerexec.ByCredentials(map[string]string{"key": "a"})}})
				last = heard
			}

			assert.Equal(t, tc.silent, last.Silent())
			assert.Equal(t, tc.silent, last.Paused())
			silentPause := pausedForSilence(lastErr)
			assert.Equal(t, tc.silent, silentPause)
		})
	}
}

// pausedForSilence says whether err refuses a call because the service was silent.
func pausedForSilence(err error) bool {
	paused, ok := errors.AsType[*providerexecutor.PausedError](err)
	return ok && paused.Silent
}

type farExecutor struct {
	providerexec.Executor

	manifest *integrationv1.ProviderManifest
}

func (e farExecutor) ListProviders(context.Context) ([]*integrationv1.ProviderManifest, error) {
	return []*integrationv1.ProviderManifest{e.manifest}, nil
}

// hangingExecutor is of a service that answers none of its reads.
type hangingExecutor struct{ farExecutor }

func (hangingExecutor) ListWhatsAppTemplates(ctx context.Context, _ *integrationv1.ListWhatsAppTemplatesRequest) (*integrationv1.ListWhatsAppTemplatesResponse, error) {
	<-ctx.Done()
	return nil, ctx.Err()
}

func (hangingExecutor) ReadImportPage(ctx context.Context, _ *integrationv1.ReadImportPageRequest) (*integrationv1.ReadImportPageResponse, error) {
	<-ctx.Done()
	return nil, ctx.Err()
}

// A request ends after 30 seconds, and what it ended itself says nothing of the service. A read whose limit in the
// executor is no shorter ends before the request, so that a service that hangs is heard as silent.
func TestAReadThatHangsIsHeardWithinTheRequest(t *testing.T) {
	account := &integrationv1.Account{ProviderId: "heard", SettingsVersion: 1, Id: "a"}
	for name, read := range map[string]func(context.Context, *providerexecutor.Router) error{
		"the templates": func(ctx context.Context, router *providerexecutor.Router) error {
			_, err := router.ListWhatsAppTemplates(ctx, &integrationv1.ListWhatsAppTemplatesRequest{Account: account})
			return err
		},
		"a page of an import": func(ctx context.Context, router *providerexecutor.Router) error {
			_, err := router.ReadImportPage(ctx, &integrationv1.ReadImportPageRequest{Account: account})
			return err
		},
	} {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				far := hangingExecutor{farExecutor{manifest: &integrationv1.ProviderManifest{ProviderId: "heard", DisplayName: "Heard"}}}
				router, err := providerexecutor.New(far, map[string]providerexec.Executor{}, providerexecutor.Policy{Now: time.Now})
				require.NoError(t, err)
				request, cancel := context.WithTimeout(t.Context(), 30*time.Second)
				defer cancel()
				ctx, heard := providerexecutor.Listen(request)

				err = read(ctx, router)

				require.ErrorIs(t, err, context.DeadlineExceeded)
				require.NoError(t, request.Err(), "the request still runs")
				silent := heard.Silent()
				assert.True(t, silent)
			})
		})
	}
}

// A call that ran out of time before anything of it was written never reached the service.
func TestACallThatNeverLeftSaysNothingOfTheService(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		conn, err := providerexecutor.NewConn("passthrough:///executor", grpc.WithTransportCredentials(insecure.NewCredentials()),
			grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) {
				<-ctx.Done()
				return nil, ctx.Err()
			}))
		require.NoError(t, err)
		defer func() { require.NoError(t, conn.Close()) }()
		far := farExecutor{Executor: integrationexecutor.NewRemote(conn), manifest: &integrationv1.ProviderManifest{ProviderId: "heard", DisplayName: "Heard"}}
		router, err := providerexecutor.New(far, map[string]providerexec.Executor{}, providerexecutor.Policy{Now: time.Now})
		require.NoError(t, err)
		ctx, heard := providerexecutor.Listen(t.Context())

		_, err = router.SendSMS(ctx, &integrationv1.SendSMSRequest{
			Account: &integrationv1.Account{ProviderId: "heard", SettingsVersion: 1, Access: providerexec.ByCredentials(map[string]string{"key": "a"})},
			To:      "+15550000001",
			Body:    "hi",
		})

		silent, answered := heard.Silent(), heard.Answered()
		assert.True(t, providerexecutor.NotHandedOver(err), "nothing of the call was written: %v", err)
		assert.False(t, silent)
		assert.False(t, answered)
	})
}

// An executor of another contract than the app's runs none of its calls, so a send that comes to one is held back,
// and its service is not taken for a silent one.
func TestASendToAnExecutorOfAnotherContractIsHeldBack(t *testing.T) {
	listener := bufconn.Listen(1 << 16)
	// It serves nothing under the name of the app's contract.
	other := grpc.NewServer()
	done := make(chan error, 1)
	go func() { done <- other.Serve(listener) }()
	t.Cleanup(func() {
		other.Stop()
		assert.NoError(t, <-done)
	})
	conn, err := providerexecutor.NewConn("passthrough:///executor", grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) { return listener.DialContext(ctx) }))
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, conn.Close()) })
	far := farExecutor{Executor: integrationexecutor.NewRemote(conn), manifest: &integrationv1.ProviderManifest{ProviderId: "heard", DisplayName: "Heard"}}
	router, err := providerexecutor.New(far, map[string]providerexec.Executor{}, providerexecutor.Policy{Now: time.Now})
	require.NoError(t, err)
	ctx, heard := providerexecutor.Listen(t.Context())

	_, err = router.SendSMS(ctx, &integrationv1.SendSMSRequest{
		Account: &integrationv1.Account{ProviderId: "heard", SettingsVersion: 1, Access: providerexec.ByCredentials(map[string]string{"key": "a"})},
		To:      "+15550000001",
		Body:    "hi",
	})

	silent, answered := heard.Silent(), heard.Answered()
	require.ErrorIs(t, err, integrationexecutor.ErrIncompatibleProtocol)
	assert.True(t, providerexecutor.NotHandedOver(err))
	assert.False(t, silent)
	assert.False(t, answered)
}
