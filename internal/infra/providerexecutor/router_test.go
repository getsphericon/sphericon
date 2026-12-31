package providerexecutor_test

import (
	"context"
	"errors"
	"path/filepath"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"go.uber.org/goleak"

	providerexec "github.com/getsphericon/integrations"
	integrationexecutor "github.com/getsphericon/integrations/executor"
	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
)

func TestMain(m *testing.M) { goleak.VerifyTestMain(m) }

func TestRouterKeepsTheSelectedExecutorAcrossCatalogChangesAndRestarts(t *testing.T) {
	embedded := &fixtureExecutor{manifest: manifest("Embedded", 1, integrationv1.Maturity_MATURITY_STABLE)}
	remote := &fixtureExecutor{manifest: manifest("Remote", 1, integrationv1.Maturity_MATURITY_STABLE)}
	policy := providerexecutor.Policy{
		Now:       time.Now,
		Routes:    map[string]string{"vonage": "fixture"},
		CachePath: filepath.Join(t.TempDir(), "catalog.json"),
	}
	newRouter := func() *providerexecutor.Router {
		router, err := providerexecutor.New(embedded, map[string]providerexec.Executor{"fixture": remote}, policy)
		require.NoError(t, err)
		return router
	}
	router := newRouter()
	catalog, err := router.ListProviders(t.Context())
	require.NoError(t, err)
	assert.Equal(t, []string{"vonage:Remote"}, catalogNames(catalog))

	request := &integrationv1.SendSMSRequest{Account: &integrationv1.Account{ProviderId: "vonage", Access: providerexec.ByCredentials(nil)}}
	response, err := router.SendSMS(t.Context(), request)
	require.NoError(t, err)
	assert.Equal(t, integrationv1.SendOutcome_SEND_OUTCOME_ACCEPTED, response.GetResult().GetOutcome())
	callback, err := router.VerifyCallback(t.Context(), &integrationv1.VerifyCallbackRequest{Account: &integrationv1.Account{ProviderId: "vonage", Access: providerexec.ByCredentials(nil)}})
	require.NoError(t, err)
	assert.Equal(t, "Remote", response.GetMessageId())
	assert.Equal(t, "Remote", callback.GetConfirmationUrl())

	remote.manifest = manifest("Remote updated", 2, integrationv1.Maturity_MATURITY_STABLE)
	catalog, err = router.Refresh(t.Context())
	require.NoError(t, err)
	require.Equal(t, []string{"vonage:Remote updated"}, catalogNames(catalog))
	assert.EqualValues(t, 2, catalog[0].GetSettingsVersion())

	remote.offline = true
	router = newRouter()
	catalog, err = router.ListProviders(t.Context())
	require.NoError(t, err)
	assert.Equal(t, []string{"vonage:Remote updated"}, catalogNames(catalog))
	assert.Equal(t, providerexecutor.Unavailable, router.Availability("vonage"))
	_, err = router.SendSMS(t.Context(), request)
	assert.True(t, providerexecutor.NotHandedOver(err))
	require.NotErrorIs(t, err, providerexecutor.ErrNotOffered, "an executor that is down comes back")

	remote.offline = false
	remote.catalogError = integrationexecutor.ErrIncompatibleProtocol
	router = newRouter()
	catalog, err = router.ListProviders(t.Context())
	require.NoError(t, err)
	assert.Equal(t, []string{"vonage:Remote updated"}, catalogNames(catalog))
	assert.Equal(t, providerexecutor.UpgradeRequired, router.Availability("vonage"))
	_, err = router.SendSMS(t.Context(), request)
	require.ErrorIs(t, err, providerexecutor.ErrNotOffered)

	remote.catalogError = nil
	remote.manifest = nil
	catalog, err = router.Refresh(t.Context())
	require.NoError(t, err)
	assert.Equal(t, []string{"vonage:Remote updated"}, catalogNames(catalog))
	assert.Equal(t, providerexecutor.Retired, router.Availability("vonage"))
}

func catalogNames(entries []*integrationv1.ProviderManifest) []string {
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		names = append(names, entry.GetProviderId()+":"+entry.GetDisplayName())
	}
	return names
}

func manifest(name string, version uint32, maturity integrationv1.Maturity) *integrationv1.ProviderManifest {
	return &integrationv1.ProviderManifest{
		ProviderId: "vonage", DisplayName: name, SettingsVersion: version, SettingsVersionsRead: []uint32{version}, Maturity: maturity,
		Capabilities: []integrationv1.Capability{integrationv1.Capability_CAPABILITY_SMS_SEND},
	}
}

type fixtureExecutor struct {
	integrationexecutor.Registry

	manifest     *integrationv1.ProviderManifest
	offline      bool
	catalogError error
}

func (e *fixtureExecutor) ListProviders(context.Context) ([]*integrationv1.ProviderManifest, error) {
	if e.offline {
		return nil, errors.New("executor offline")
	}
	if e.catalogError != nil {
		return nil, e.catalogError
	}
	if e.manifest == nil {
		return nil, nil
	}
	return []*integrationv1.ProviderManifest{e.manifest}, nil
}

func (e *fixtureExecutor) SendSMS(context.Context, *integrationv1.SendSMSRequest) (*integrationv1.SendSMSResponse, error) {
	return &integrationv1.SendSMSResponse{Result: &integrationv1.SendResult{Outcome: integrationv1.SendOutcome_SEND_OUTCOME_ACCEPTED}, MessageId: e.manifest.GetDisplayName()}, nil
}

func (e *fixtureExecutor) VerifyCallback(context.Context, *integrationv1.VerifyCallbackRequest) (*integrationv1.VerifyCallbackResponse, error) {
	return &integrationv1.VerifyCallbackResponse{Result: &integrationv1.VerifyCallbackResponse_ConfirmationUrl{ConfirmationUrl: e.manifest.GetDisplayName()}}, nil
}

func TestRouterRequiresBothProviderAndExperimentalApproval(t *testing.T) {
	embedded := &fixtureExecutor{manifest: manifest("Experimental", 1, integrationv1.Maturity_MATURITY_EXPERIMENTAL)}
	testCases := []struct {
		name         string
		allowed      []string
		experimental []string
		want         error
	}{
		{name: "experiment requires approval", want: providerexecutor.ErrNotOffered},
		{name: "empty allowlist permits none", allowed: []string{}, experimental: []string{"vonage"}, want: providerexecutor.ErrNotOffered},
		{name: "both approvals", allowed: []string{"vonage"}, experimental: []string{"vonage"}},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			router, err := providerexecutor.New(embedded, nil, providerexecutor.Policy{Now: time.Now, Allowed: tc.allowed, Experimental: tc.experimental})
			require.NoError(t, err)
			_, err = router.SendSMS(t.Context(), &integrationv1.SendSMSRequest{Account: &integrationv1.Account{ProviderId: "vonage", Access: providerexec.ByCredentials(nil)}})
			require.ErrorIs(t, err, tc.want)
		})
	}
}

func TestRouterRemovingRemoteRouteDoesNotSelectEmbedded(t *testing.T) {
	embedded := &fixtureExecutor{manifest: manifest("Embedded", 1, integrationv1.Maturity_MATURITY_STABLE)}
	remote := &fixtureExecutor{manifest: manifest("Remote", 1, integrationv1.Maturity_MATURITY_STABLE)}
	path := filepath.Join(t.TempDir(), "catalog.json")
	router, err := providerexecutor.New(embedded, map[string]providerexec.Executor{"fixture": remote}, providerexecutor.Policy{
		Now:    time.Now,
		Routes: map[string]string{"vonage": "fixture"}, CachePath: path,
	})
	require.NoError(t, err)
	_, err = router.Refresh(t.Context())
	require.NoError(t, err)

	router, err = providerexecutor.New(embedded, nil, providerexecutor.Policy{Now: time.Now, CachePath: path})
	require.NoError(t, err)
	catalog, err := router.ListProviders(t.Context())
	require.NoError(t, err)
	assert.Equal(t, []string{"vonage:Remote"}, catalogNames(catalog))
	_, err = router.SendSMS(t.Context(), &integrationv1.SendSMSRequest{Account: &integrationv1.Account{ProviderId: "vonage", Access: providerexec.ByCredentials(nil)}})
	require.ErrorIs(t, err, providerexecutor.ErrNotOffered)
}

type pushExecutor struct{ fixtureExecutor }

func (*pushExecutor) SendMobilePush(context.Context, *integrationv1.SendMobilePushRequest) (*integrationv1.SendMobilePushResponse, error) {
	return &integrationv1.SendMobilePushResponse{Result: &integrationv1.SendResult{Outcome: accepted}, MessageId: "1"}, nil
}

func TestRouterSendsAMobilePushOnlyThroughAnAvailableExecutor(t *testing.T) {
	executor := &pushExecutor{fixtureExecutor{manifest: manifest("Push", 1, integrationv1.Maturity_MATURITY_STABLE)}}
	request := &integrationv1.SendMobilePushRequest{Account: &integrationv1.Account{ProviderId: "vonage", SettingsVersion: 1, Access: providerexec.ByCredentials(nil)}}

	router, err := providerexecutor.New(executor, nil, providerexecutor.Policy{Now: time.Now})
	require.NoError(t, err)
	response, err := router.SendMobilePush(t.Context(), request)
	require.NoError(t, err)
	assert.Equal(t, accepted, response.GetResult().GetOutcome())

	executor.offline = true
	router, err = providerexecutor.New(integrationexecutor.NewRegistry(), map[string]providerexec.Executor{"push": executor}, providerexecutor.Policy{
		Now: time.Now, Routes: map[string]string{"vonage": "push"},
	})
	require.NoError(t, err)
	_, err = router.SendMobilePush(t.Context(), request)
	assert.True(t, providerexecutor.NotHandedOver(err))
	require.NotErrorIs(t, err, providerexecutor.ErrNotOffered)
}

// A read has no outcome to carry the refusal, so the caller gets an error rather than an empty answer.
func TestRouterFailsAReadWithoutAnExecutor(t *testing.T) {
	router, err := providerexecutor.New(integrationexecutor.NewRegistry(), nil, providerexecutor.Policy{Now: time.Now})
	require.NoError(t, err)
	options, err := router.ListOptions(t.Context(), &integrationv1.ListOptionsRequest{Account: &integrationv1.Account{ProviderId: "vonage", Access: providerexec.ByCredentials(nil)}})
	require.ErrorContains(t, err, "provider executor unavailable")
	assert.Nil(t, options)
	page, err := router.ReadImportPage(t.Context(), &integrationv1.ReadImportPageRequest{Account: &integrationv1.Account{ProviderId: "vonage", Access: providerexec.ByCredentials(nil)}})
	require.ErrorContains(t, err, "provider executor unavailable")
	assert.Nil(t, page)
}

func TestRouterRefusesAnIncompatibleExecutorBeforeSending(t *testing.T) {
	embedded := &fixtureExecutor{manifest: manifest("Embedded", 1, integrationv1.Maturity_MATURITY_STABLE)}
	remote := &fixtureExecutor{manifest: manifest("Remote", 2, integrationv1.Maturity_MATURITY_STABLE)}
	router, err := providerexecutor.New(embedded, map[string]providerexec.Executor{"fixture": remote}, providerexecutor.Policy{
		Now:    time.Now,
		Routes: map[string]string{"vonage": "fixture"},
		CheckCompatibility: func(*integrationv1.ProviderManifest) providerexecutor.Status {
			return providerexecutor.UpgradeRequired
		},
	})
	require.NoError(t, err)
	_, err = router.SendSMS(t.Context(), &integrationv1.SendSMSRequest{Account: &integrationv1.Account{ProviderId: "vonage", Access: providerexec.ByCredentials(nil)}})
	require.ErrorIs(t, err, providerexecutor.ErrNotOffered)
	assert.Equal(t, providerexecutor.UpgradeRequired, router.Availability("vonage"))
}

func TestBusyAccountLeavesCapacityForAnotherAccount(t *testing.T) {
	executor := &isolatedExecutor{
		started: make(chan struct{}, 4),
		release: make(chan struct{}),
	}
	executor.manifest = manifest("SMS", 1, integrationv1.Maturity_MATURITY_STABLE)
	router, err := providerexecutor.New(executor, nil, providerexecutor.Policy{Now: time.Now})
	require.NoError(t, err)
	_, err = router.Refresh(t.Context())
	require.NoError(t, err)

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	done := make(chan error, 2)
	for range 2 {
		go func() {
			_, err := router.SendSMS(ctx, &integrationv1.SendSMSRequest{Account: &integrationv1.Account{ProviderId: "vonage", Access: providerexec.ByCredentials(map[string]string{"key": "slow"})}})
			done <- err
		}()
		require.NoError(t, awaitProviderCall(ctx, executor.started))
	}

	// A busy account is refused before hand-over. The call cannot have delivered a message.
	for range 3 {
		callCtx, stop := context.WithTimeout(ctx, time.Second)
		_, err := router.SendSMS(callCtx, &integrationv1.SendSMSRequest{Account: &integrationv1.Account{ProviderId: "vonage", Access: providerexec.ByCredentials(map[string]string{"key": "slow"})}})
		stop()
		require.ErrorIs(t, err, providerexecutor.ErrSaturated)
	}
	res, err := router.SendSMS(ctx, &integrationv1.SendSMSRequest{Account: &integrationv1.Account{ProviderId: "vonage", Access: providerexec.ByCredentials(map[string]string{"key": "healthy"})}})
	require.NoError(t, err)
	require.Equal(t, integrationv1.SendOutcome_SEND_OUTCOME_ACCEPTED, res.GetResult().GetOutcome())
	close(executor.release)
	for range 2 {
		require.NoError(t, <-done)
	}
}

// releasedExecutor runs the manifest it was last given, and is down with none.
type releasedExecutor struct {
	fixtureExecutor

	runs atomic.Pointer[integrationv1.ProviderManifest]
}

func (e *releasedExecutor) release(name string, version uint32) {
	e.runs.Store(manifest(name, version, integrationv1.Maturity_MATURITY_STABLE))
}

func (e *releasedExecutor) ListProviders(context.Context) ([]*integrationv1.ProviderManifest, error) {
	if running := e.runs.Load(); running != nil {
		return []*integrationv1.ProviderManifest{running}, nil
	}
	return nil, errors.New("executor offline")
}

// A new manifest judges the stored settings anew (ADR 0349), whoever's refresh found it, and one
// that was not taken up is announced again.
func TestPollAnnouncesWhatTheExecutorsNowRun(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		remote := &releasedExecutor{}
		remote.release("First", 1)
		router, err := providerexecutor.New(&fixtureExecutor{}, map[string]providerexec.Executor{"remote": remote},
			providerexecutor.Policy{Now: time.Now, Routes: map[string]string{"vonage": "remote"}})
		require.NoError(t, err)
		_, err = router.Refresh(t.Context())
		require.NoError(t, err)

		ctx, stop := context.WithCancel(t.Context())
		defer stop()
		var announced, refusing atomic.Int64
		go router.Poll(ctx, func(context.Context) bool {
			announced.Add(1)
			return refusing.Load() == 0
		})
		after := func(d time.Duration) int {
			synctest.Sleep(d)
			return int(announced.Swap(0))
		}
		atStart := after(time.Second)
		assert.Equal(t, 1, atStart, "a replica that starts brings manifests of its own")
		unchanged := after(10 * time.Minute)
		assert.Zero(t, unchanged)

		remote.release("Second", 2)
		_, err = router.Refresh(t.Context())
		require.NoError(t, err)
		atOnce := after(time.Second)
		assert.Equal(t, 1, atOnce)

		refusing.Store(1)
		remote.release("Third", 3)
		refused := after(3 * time.Minute)
		assert.GreaterOrEqual(t, refused, 2)
		refusing.Store(0)
		_ = after(time.Minute)
		settled := after(10 * time.Minute)
		assert.Zero(t, settled)

		remote.runs.Store(nil)
		down := after(5 * time.Minute)
		assert.Zero(t, down)
		remote.release("Third", 3)
		back := after(time.Minute)
		assert.Equal(t, 1, back, "a Provider out of reach was not judged meanwhile")
	})
}

func awaitProviderCall(ctx context.Context, started <-chan struct{}) error {
	select {
	case <-started:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

type isolatedExecutor struct {
	fixtureExecutor

	started chan struct{}
	release chan struct{}
}

func (e *isolatedExecutor) SendSMS(ctx context.Context, r *integrationv1.SendSMSRequest) (*integrationv1.SendSMSResponse, error) {
	if r.GetAccount().GetCredentials().GetValues()["key"] == "slow" {
		e.started <- struct{}{}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-e.release:
		}
	}
	return &integrationv1.SendSMSResponse{Result: &integrationv1.SendResult{Outcome: integrationv1.SendOutcome_SEND_OUTCOME_ACCEPTED}, MessageId: "1"}, nil
}
