package providerexecutor_test

import (
	"context"
	"strconv"
	"testing"
	"time"

	providerexec "github.com/getsphericon/integrations"
	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
)

// databases is a Provider whose accounts are databases of its customers' own.
type databases struct {
	fixtureExecutor

	// load answers for a database; it runs in the goroutine of the call.
	load func(ctx context.Context, database string) error
}

func (d *databases) LoadWarehouseTable(ctx context.Context, target *integrationv1.WarehouseTableTarget, _ providerexec.WarehouseRemovalList, _ providerexec.WarehouseRowList) (*integrationv1.LoadWarehouseTableResponse, error) {
	if err := d.load(ctx, target.GetAccount().GetCredentials().GetValues()["database"]); err != nil {
		return nil, err
	}
	return &integrationv1.LoadWarehouseTableResponse{}, nil
}

func databasesRouter(t *testing.T, load func(ctx context.Context, database string) error) *providerexecutor.Router {
	t.Helper()
	executor := &databases{load: load}
	executor.manifest = manifest("Warehouse", 1, integrationv1.Maturity_MATURITY_STABLE)
	executor.manifest.Capabilities = []integrationv1.Capability{integrationv1.Capability_CAPABILITY_WAREHOUSE_FEED}
	clock := &testClock{at: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
	router, err := providerexecutor.New(executor, nil, providerexecutor.Policy{Now: clock.now})
	require.NoError(t, err)
	_, err = router.Refresh(t.Context())
	require.NoError(t, err)
	return router
}

func loadInto(ctx context.Context, router *providerexecutor.Router, database string) error {
	_, err := router.LoadWarehouseTable(ctx, &integrationv1.WarehouseTableTarget{
		Account: &integrationv1.Account{ProviderId: "vonage", SettingsVersion: 1, Access: providerexec.ByCredentials(map[string]string{"database": database})},
		Feed:    "x",
	}, nil, nil)
	return err
}

// failLoads makes loads into the database that reach it and fail for the reason.
func failLoads(t *testing.T, router *providerexecutor.Router, database string, times int, reason string) {
	t.Helper()
	for range times {
		err := loadInto(t.Context(), router, database)
		require.ErrorContains(t, err, reason)
	}
}

func TestADeadDatabaseHoldsOnlyItsOwnLoads(t *testing.T) {
	router := databasesRouter(t, func(_ context.Context, database string) error {
		return map[string]error{"one": context.DeadlineExceeded, "two": context.DeadlineExceeded}[database]
	})
	// Five failures in a row pause an account, and two such accounts a Provider with one service behind it.
	failLoads(t, router, "one", 5, "deadline exceeded")
	failLoads(t, router, "two", 5, "deadline exceeded")

	err := loadInto(t.Context(), router, "one")
	_, held := providerexecutor.Postponed(err)
	assert.True(t, held, "the dead one is paused: %v", err)

	err = loadInto(t.Context(), router, "healthy")
	assert.NoError(t, err)
}

func TestAnUnreachableExecutorHoldsEveryLoad(t *testing.T) {
	router := databasesRouter(t, func(context.Context, string) error {
		return status.Error(codes.Unavailable, "connection refused")
	})
	// Too few to pause either account, and together enough to pause the Provider.
	failLoads(t, router, "one", 3, "connection refused")
	failLoads(t, router, "two", 2, "connection refused")

	err := loadInto(t.Context(), router, "healthy")
	_, held := providerexecutor.Postponed(err)
	assert.True(t, held, "%v", err)
}

// reached waits for a load to arrive at its database, and answers the error of one that ended before.
func reached(arrived <-chan struct{}, ended <-chan error) error {
	select {
	case <-arrived:
		return nil
	case err := <-ended:
		return err
	}
}

func TestLoadsTakeTheWholeOfTheirQueue(t *testing.T) {
	const queue = 4
	arrived, release := make(chan struct{}), make(chan struct{})
	router := databasesRouter(t, func(context.Context, string) error {
		arrived <- struct{}{}
		<-release
		return nil
	})
	ctx := workers(t, "feeds", queue)
	ended := make(chan error, queue)
	for n := range queue {
		go func() { ended <- loadInto(ctx, router, strconv.Itoa(n)) }()
	}
	for range queue {
		err := reached(arrived, ended)
		require.NoError(t, err, "a load was turned away")
	}
	close(release)
	for range queue {
		err := <-ended
		require.NoError(t, err)
	}
}
