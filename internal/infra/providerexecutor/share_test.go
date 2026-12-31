package providerexecutor_test

import (
	"context"
	"strconv"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	providerexec "github.com/getsphericon/integrations"

	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
)

// hanging holds the calls of a flaky executor until the test ends.
type hanging struct {
	paused

	arrived chan struct{}
	release chan struct{}
	calls   sync.WaitGroup
}

func hangingRouter(t *testing.T, share int) *hanging {
	t.Helper()
	executor := &flakyExecutor{}
	executor.manifest = manifest("SMS", 1, integrationv1.Maturity_MATURITY_STABLE)
	router, err := providerexecutor.New(providerexec.Executor(executor), nil, providerexecutor.Policy{Now: time.Now, SharePercent: share})
	require.NoError(t, err)
	_, err = router.Refresh(t.Context())
	require.NoError(t, err)
	h := &hanging{Router: router, executor: executor, arrived: make(chan struct{}), release: make(chan struct{})}
	wait := func() {
		h.arrived <- struct{}{}
		<-h.release
	}
	executor.set(func(context.Context, string) (*integrationv1.SendSMSResponse, error) {
		wait()
		return &integrationv1.SendSMSResponse{Result: &integrationv1.SendResult{Outcome: accepted}, MessageId: "1"}, nil
	})
	executor.check = func(context.Context) (*integrationv1.CheckConnectionResponse, error) {
		wait()
		return &integrationv1.CheckConnectionResponse{Access: integrationv1.CheckState_CHECK_STATE_AVAILABLE}, nil
	}
	t.Cleanup(func() {
		close(h.release)
		h.calls.Wait()
	})
	return h
}

func (h *hanging) request(account string) *integrationv1.SendSMSRequest {
	return &integrationv1.SendSMSRequest{Account: &integrationv1.Account{ProviderId: "vonage", SettingsVersion: 1, Access: providerexec.ByCredentials(map[string]string{"key": account})}, To: "+15550100", Body: "hi"}
}

// held is whether a send of the account under ctx reaches the service and hangs there, rather than
// being turned away for want of a free worker's share.
func (h *hanging) held(ctx context.Context, t *testing.T, account string) bool {
	t.Helper()
	answered := make(chan error, 1)
	h.calls.Go(func() {
		_, err := h.SendSMS(ctx, h.request(account))
		answered <- err
	})
	select {
	case <-h.arrived:
		return true
	case err := <-answered:
		assert.ErrorIs(t, err, providerexecutor.ErrSaturated)
		return false
	}
}

// taken is how many sends of different accounts a queue of workers holds at the service at once.
func (h *hanging) taken(ctx context.Context, t *testing.T) int {
	t.Helper()
	n := 0
	for ; n < 40; n++ {
		if !h.held(ctx, t, ctxAccount(ctx, n)) {
			break
		}
	}
	return n
}

type queueName struct{}

// ctxAccount gives every send of a test an account of its own, so that only the share limits them.
func ctxAccount(ctx context.Context, n int) string {
	queue, _ := ctx.Value(queueName{}).(string)
	return queue + strconv.Itoa(n)
}

func workers(t *testing.T, queue string, count int) context.Context {
	t.Helper()
	return providerexecutor.InWorkers(context.WithValue(t.Context(), queueName{}, queue), queue, count)
}

func TestAProviderTakesItsShareOfEachQueueOfWorkers(t *testing.T) {
	for _, tc := range []struct {
		name                  string
		share, workers, taken int
	}{
		{"half by default", 0, 10, 5},
		{"rounded down", 0, 5, 2},
		{"at least one", 0, 1, 1},
		{"a share the operator set", 30, 10, 3},
		{"all of them", 100, 10, 10},
		{"more than a replica takes at once for requests", 100, 20, 20},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := hangingRouter(t, tc.share)
			taken := h.taken(workers(t, "sends", tc.workers), t)
			assert.Equal(t, tc.taken, taken)
		})
	}
}

func TestEachQueueHasAShareOfItsOwn(t *testing.T) {
	h := hangingRouter(t, 0)
	broadcasts := h.taken(workers(t, "broadcasts", 10), t)
	imports := h.taken(workers(t, "imports", 5), t)
	assert.Equal(t, 5, broadcasts)
	assert.Equal(t, 2, imports)
}

func TestARequestIsNotStarvedByTheWorkersOfItsProvider(t *testing.T) {
	h := hangingRouter(t, 100)
	h.taken(workers(t, "broadcasts", 10), t)
	h.taken(workers(t, "default", 5), t)
	h.taken(workers(t, "imports", 5), t)

	reached := h.checked(t)
	assert.True(t, reached, "the check reaches the service")
}

// checked is whether a Member's connection check reaches the service.
func (h *hanging) checked(t *testing.T) bool {
	t.Helper()
	answered := make(chan error, 1)
	h.calls.Go(func() {
		_, err := h.CheckConnection(t.Context(), &integrationv1.CheckConnectionRequest{Account: &integrationv1.Account{ProviderId: "vonage", SettingsVersion: 1, Access: providerexec.ByCredentials(map[string]string{"key": "member"})}})
		answered <- err
	})
	select {
	case <-h.arrived:
		return true
	case err := <-answered:
		assert.NoError(t, err)
		return false
	}
}

func TestOneAccountStillTakesTwoCalls(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := newSlowService(t, 100)
		ctx := workers(t, "broadcasts", 10)
		s.start(ctx, t, "one")
		s.start(ctx, t, "one")

		third := s.start(ctx, t, "one")
		request := s.start(t.Context(), t, "one")
		synctest.Sleep(time.Second)

		calls := s.atService()
		assert.Equal(t, 2, calls)
		assert.Equal(t, saturated, refusal(third))
		assert.Equal(t, saturated, refusal(request), "a request shares the account's limit")
	})
}

func TestWorkTurnedAwayByTheShareIsPostponed(t *testing.T) {
	h := hangingRouter(t, 0)
	ctx := workers(t, "imports", 2)
	first := h.held(ctx, t, "first")
	require.True(t, first)

	_, err := h.CheckConnection(ctx, &integrationv1.CheckConnectionRequest{Account: &integrationv1.Account{ProviderId: "vonage", SettingsVersion: 1, Access: providerexec.ByCredentials(nil)}})

	wait, ok := providerexecutor.Postponed(err)
	assert.True(t, ok)
	assert.Positive(t, wait)
}
