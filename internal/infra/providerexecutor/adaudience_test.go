package providerexecutor_test

import (
	"context"
	"testing"
	"time"

	providerexec "github.com/getsphericon/integrations"
	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
)

// adExecutor is an advertising platform that records how long each call was given.
type adExecutor struct {
	*flakyExecutor

	lists int
	given map[string]time.Duration
}

func (e *adExecutor) record(ctx context.Context, operation string) {
	deadline, _ := ctx.Deadline()
	e.given[operation] = time.Until(deadline)
}

func (e *adExecutor) ReplaceAdAudience(ctx context.Context, _ *integrationv1.AdAudienceTarget, _ providerexec.AdAudienceList) (*integrationv1.ReplaceAdAudienceResponse, error) {
	e.lists++
	e.record(ctx, "replace")
	return &integrationv1.ReplaceAdAudienceResponse{ExternalId: "1", State: integrationv1.AdAudienceState_AD_AUDIENCE_STATE_READY}, nil
}

func (e *adExecutor) ReadAdAudience(ctx context.Context, _ *integrationv1.ReadAdAudienceRequest) (*integrationv1.ReadAdAudienceResponse, error) {
	e.record(ctx, "read")
	return &integrationv1.ReadAdAudienceResponse{}, nil
}

func (e *adExecutor) DeleteAdAudience(ctx context.Context, _ *integrationv1.DeleteAdAudienceRequest) (*integrationv1.DeleteAdAudienceResponse, error) {
	e.record(ctx, "delete")
	return &integrationv1.DeleteAdAudienceResponse{}, nil
}

func (e *adExecutor) LoadWarehouseTable(ctx context.Context, _ *integrationv1.WarehouseTableTarget, _ providerexec.WarehouseRemovalList, _ providerexec.WarehouseRowList) (*integrationv1.LoadWarehouseTableResponse, error) {
	e.lists++
	e.record(ctx, "load")
	return &integrationv1.LoadWarehouseTableResponse{}, nil
}

func (e *adExecutor) SwapWarehouseTable(ctx context.Context, _ *integrationv1.WarehouseTableTarget) (*integrationv1.SwapWarehouseTableResponse, error) {
	e.lists++
	e.record(ctx, "swap")
	return &integrationv1.SwapWarehouseTableResponse{}, nil
}

func adRouter(t *testing.T) (*providerexecutor.Router, *adExecutor, *testClock) {
	t.Helper()
	executor := &adExecutor{flakyExecutor: &flakyExecutor{}, given: map[string]time.Duration{}}
	executor.manifest = manifest("Ads", 1, integrationv1.Maturity_MATURITY_STABLE)
	clock := &testClock{at: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
	router, err := providerexecutor.New(executor, nil, providerexecutor.Policy{Now: clock.now})
	require.NoError(t, err)
	_, err = router.Refresh(t.Context())
	require.NoError(t, err)
	return router, executor, clock
}

func replaceList(t *testing.T, router *providerexecutor.Router) error {
	t.Helper()
	_, err := router.ReplaceAdAudience(t.Context(), &integrationv1.AdAudienceTarget{ProviderId: "vonage", SettingsVersion: 1, AccountId: "a", Name: "x"}, nil)
	return err
}

func loadTable(t *testing.T, router *providerexecutor.Router) error {
	t.Helper()
	_, err := router.LoadWarehouseTable(t.Context(), &integrationv1.WarehouseTableTarget{ProviderId: "vonage", SettingsVersion: 1, Feed: "x"}, nil, nil)
	return err
}

func swapTable(t *testing.T, router *providerexecutor.Router) error {
	t.Helper()
	_, err := router.SwapWarehouseTable(t.Context(), &integrationv1.WarehouseTableTarget{ProviderId: "vonage", SettingsVersion: 1, Feed: "x"})
	return err
}

func TestOnlyAListAndAWarehouseTableHaveTheLongTimeout(t *testing.T) {
	router, executor, _ := adRouter(t)
	err := replaceList(t, router)
	require.NoError(t, err)
	err = loadTable(t, router)
	require.NoError(t, err)
	err = swapTable(t, router)
	require.NoError(t, err)
	_, err = router.ReadAdAudience(t.Context(), &integrationv1.ReadAdAudienceRequest{ProviderId: "vonage", AccountId: "a", ExternalId: "1"})
	require.NoError(t, err)
	_, err = router.DeleteAdAudience(t.Context(), &integrationv1.DeleteAdAudienceRequest{ProviderId: "vonage", AccountId: "a", ExternalId: "1"})
	require.NoError(t, err)

	assert.InDelta(t, providerexec.MaxCallDuration, executor.given["replace"], float64(time.Second))
	assert.InDelta(t, providerexec.MaxCallDuration, executor.given["load"], float64(time.Second))
	assert.InDelta(t, providerexec.MaxCallDuration, executor.given["swap"], float64(time.Second))
	assert.InDelta(t, 15*time.Second, executor.given["read"], float64(time.Second))
	assert.InDelta(t, 15*time.Second, executor.given["delete"], float64(time.Second))
}

// A list may take a quarter of an hour, in which a test call holds every other call of the Provider
// back: a check tests instead, and a platform that only takes lists still leaves the pause.
func TestAListIsNeverTheTestCall(t *testing.T) {
	for name, send := range map[string]func(*testing.T, *providerexecutor.Router) error{
		"an Ad audience":                replaceList,
		"a table of a Warehouse":        loadTable,
		"a Warehouse table loaded anew": swapTable,
	} {
		t.Run(name, func(t *testing.T) { assertNeverTheTestCall(t, send) })
	}
}

func assertNeverTheTestCall(t *testing.T, send func(*testing.T, *providerexecutor.Router) error) {
	t.Helper()
	router, executor, clock := adRouter(t)
	executor.set(timesOut)
	p := paused{Router: router, executor: executor.flakyExecutor, clock: clock}
	for range 3 {
		p.send(t, "a")
	}
	// The account "a" of the sends is not the list's: the Provider's breaker opens with a second one.
	for range 3 {
		p.send(t, "b")
	}
	executor.set(nil)
	clock.advance(30 * time.Second)

	err := send(t, router)
	_, held := providerexecutor.Postponed(err)
	require.True(t, held, "the list waits for the test: %v", err)
	assert.Zero(t, executor.lists)
	assert.Equal(t, 1, executor.reached("check"))

	err = send(t, router)
	require.NoError(t, err)
	assert.Equal(t, 1, executor.lists)
}

func (e *adExecutor) CheckConnection(ctx context.Context, req *integrationv1.CheckConnectionRequest) (*integrationv1.CheckConnectionResponse, error) {
	e.record(ctx, "check of "+req.GetWarehouseFeed())
	return e.flakyExecutor.CheckConnection(ctx, req)
}

// A warehouse takes up to 25 seconds for what the check of a feed tries, and the request that waits for it runs for 30.
func TestACheckThatAsksAboutAWarehouseFeedHasMoreTime(t *testing.T) {
	router, executor, _ := adRouter(t)
	for _, feed := range []string{"", "a feed"} {
		_, err := router.CheckConnection(t.Context(), &integrationv1.CheckConnectionRequest{ProviderId: "vonage", SettingsVersion: 1, WarehouseFeed: feed})
		require.NoError(t, err)
	}

	assert.InDelta(t, 15*time.Second, executor.given["check of "], float64(time.Second))
	assert.InDelta(t, 27*time.Second, executor.given["check of a feed"], float64(time.Second))
}
