package providerexecutor_test

import (
	"context"
	"strconv"
	"sync"
	"testing"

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
	router, err := providerexecutor.New(providerexec.Executor(executor), nil, providerexecutor.Policy{SharePercent: share})
	require.NoError(t, err)
	_, err = router.Refresh(t.Context())
	require.NoError(t, err)
	h := &hanging{paused: paused{Router: router, executor: executor}, arrived: make(chan struct{}), release: make(chan struct{})}
	wait := func() {
		h.arrived <- struct{}{}
		<-h.release
	}
	executor.set(func(context.Context, string) (*integrationv1.SendSMSResponse, error) {
		wait()
		return &integrationv1.SendSMSResponse{Outcome: accepted}, nil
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
	return &integrationv1.SendSMSRequest{ProviderId: "vonage", SettingsVersion: 1, ApiKey: account, To: "+15550100", Body: "hi"}
}

// held is whether a send of the account under ctx reaches the service and hangs there, rather than
// being turned away for want of a free worker's share.
func (h *hanging) held(t *testing.T, ctx context.Context, account string) bool {
	t.Helper()
	answered := make(chan *integrationv1.SendSMSResponse, 1)
	h.calls.Add(1)
	go func() {
		defer h.calls.Done()
		response, err := h.SendSMS(ctx, h.request(account))
		assert.NoError(t, err)
		answered <- response
	}()
	select {
	case <-h.arrived:
		return true
	case response := <-answered:
		assert.Equal(t, refusedSend, response.GetOutcome())
		assert.Equal(t, integrationv1.Diagnostic_DIAGNOSTIC_EXECUTOR_SATURATED, response.GetDiagnostic())
		return false
	}
}

// taken is how many sends of different accounts a queue of workers holds at the service at once.
func (h *hanging) taken(t *testing.T, ctx context.Context) int {
	t.Helper()
	n := 0
	for ; n < 40; n++ {
		if !h.held(t, ctx, ctxAccount(ctx, n)) {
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
			taken := h.taken(t, workers(t, "sends", tc.workers))
			assert.Equal(t, tc.taken, taken)
		})
	}
}

func TestEachQueueHasAShareOfItsOwn(t *testing.T) {
	h := hangingRouter(t, 0)
	broadcasts := h.taken(t, workers(t, "broadcasts", 10))
	imports := h.taken(t, workers(t, "imports", 5))
	assert.Equal(t, 5, broadcasts)
	assert.Equal(t, 2, imports)
}

func TestARequestIsNotStarvedByTheWorkersOfItsProvider(t *testing.T) {
	h := hangingRouter(t, 100)
	h.taken(t, workers(t, "broadcasts", 10))
	h.taken(t, workers(t, "default", 5))
	h.taken(t, workers(t, "imports", 5))

	reached := h.checked(t)
	assert.True(t, reached, "the check reaches the service")
}

// checked is whether a Member's connection check reaches the service.
func (h *hanging) checked(t *testing.T) bool {
	t.Helper()
	answered := make(chan error, 1)
	h.calls.Add(1)
	go func() {
		defer h.calls.Done()
		_, err := h.CheckConnection(t.Context(), &integrationv1.CheckConnectionRequest{ProviderId: "vonage", SettingsVersion: 1, Credentials: map[string]string{"key": "member"}})
		answered <- err
	}()
	select {
	case <-h.arrived:
		return true
	case <-answered:
		return false
	}
}

func TestOneAccountStillTakesTwoCalls(t *testing.T) {
	h := hangingRouter(t, 100)
	ctx := workers(t, "broadcasts", 10)
	first := h.held(t, ctx, "one")
	second := h.held(t, ctx, "one")
	third := h.held(t, ctx, "one")
	request := h.held(t, t.Context(), "one")
	assert.Equal(t, []bool{true, true, false}, []bool{first, second, third})
	assert.False(t, request, "a request shares the account's limit")
}

func TestWorkTurnedAwayByTheShareIsPostponed(t *testing.T) {
	h := hangingRouter(t, 0)
	ctx := workers(t, "imports", 2)
	first := h.held(t, ctx, "first")
	require.True(t, first)

	_, err := h.CheckConnection(ctx, &integrationv1.CheckConnectionRequest{ProviderId: "vonage", SettingsVersion: 1})

	wait, ok := providerexecutor.Postponed(err)
	assert.True(t, ok)
	assert.Positive(t, wait)
}
