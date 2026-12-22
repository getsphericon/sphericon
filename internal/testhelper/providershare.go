package testhelper

import (
	"context"
	"crypto/rand"
	"sync"
	"testing"

	providerexec "github.com/getsphericon/integrations"
	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/riverqueue/river"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
	"github.com/getsphericon/sphericon/internal/jobs"
)

// occupant is the credential of a check that offlineChecks holds (OccupyProvider).
const occupant = "testhelper-occupant"

// providerHolds is where the checks of OccupyProvider wait: each says it arrived and takes the
// channel whose close lets it go.
type providerHolds struct {
	arrived chan struct{}
	next    chan (<-chan struct{})
}

func newProviderHolds() *providerHolds {
	return &providerHolds{arrived: make(chan struct{}), next: make(chan (<-chan struct{}), 1)}
}

func (h *providerHolds) wait() {
	release := <-h.next
	h.arrived <- struct{}{}
	<-release
}

// OccupyProvider takes the whole share of the workers of args's queue for the Provider with calls
// that hang until free is called, as jobs of a hanging service would. It needs the embedded catalog
// of the harness, which is what holds the calls.
func (env *TestEnv) OccupyProvider(t *testing.T, providerID string, args river.JobArgs) (free func()) {
	t.Helper()
	queue := river.QueueDefault
	if withOpts, ok := args.(river.JobArgsWithInsertOpts); ok && withOpts.InsertOpts().Queue != "" {
		queue = withOpts.InsertOpts().Queue
	}
	checker, ok := Module[providerexec.Executor](env).(providerexec.ConnectionChecker)
	require.True(t, ok)
	workers := jobs.Queues()[queue].MaxWorkers
	ctx := providerexecutor.InWorkers(context.WithoutCancel(t.Context()), queue, workers)
	release := make(chan struct{})
	var calls sync.WaitGroup
	for range max(1, workers*providerexecutor.DefaultSharePercent/100) {
		env.holds.next <- release
		calls.Go(func() {
			// Each call is of an account of its own, so that the limit of one account plays no part.
			_, err := checker.CheckConnection(ctx, &integrationv1.CheckConnectionRequest{
				ProviderId: providerID, Credentials: map[string]string{occupant: rand.Text()},
			})
			assert.NoError(t, err)
		})
		<-env.holds.arrived
	}
	free = sync.OnceFunc(func() {
		close(release)
		calls.Wait()
	})
	t.Cleanup(free)
	return free
}
