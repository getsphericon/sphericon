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
				_, lastErr = router.SendSMS(ctx, &integrationv1.SendSMSRequest{ProviderId: "heard", Credentials: map[string]string{"key": "a"}})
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
			ProviderId: "heard", SettingsVersion: 1, To: "+15550000001", Body: "hi", Credentials: map[string]string{"key": "a"},
		})

		silent, answered := heard.Silent(), heard.Answered()
		assert.True(t, providerexecutor.NotHandedOver(err), "nothing of the call was written: %v", err)
		assert.False(t, silent)
		assert.False(t, answered)
	})
}
