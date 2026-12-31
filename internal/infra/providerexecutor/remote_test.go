package providerexecutor_test

import (
	"context"
	"fmt"
	"maps"
	"net"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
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
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/keepalive"
	"google.golang.org/grpc/resolver"
	"google.golang.org/grpc/resolver/manual"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"

	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
)

// copiedExecutor is the in-memory copies of one remote executor, under one name. It records the
// recipient of every send a copy was asked for, and that copy.
type copiedExecutor struct {
	fixtureExecutor

	mu      sync.Mutex
	copies  map[string]*executorCopy
	asked   []string          // the recipients, once for each time a copy was asked
	by      map[string]string // the copy that was asked last for each recipient
	dials   atomic.Int64
	options []grpc.ServerOption
}

type executorCopy struct {
	providerexec.Executor

	name     string
	all      *copiedExecutor
	listener *bufconn.Listener
	server   *grpc.Server
	health   *health.Server
	// send answers a send in place of accepting it.
	send func(context.Context) error
	// cut is set once the copy vanished without closing its connections.
	cut atomic.Bool
}

func newCopies(options ...grpc.ServerOption) *copiedExecutor {
	all := &copiedExecutor{copies: map[string]*executorCopy{}, by: map[string]string{}, options: options}
	all.manifest = manifest("SMS", 1, integrationv1.Maturity_MATURITY_STABLE)
	return all
}

type oneCopy struct {
	fixtureExecutor

	copy *executorCopy
}

func (c *oneCopy) SendSMS(ctx context.Context, r *integrationv1.SendSMSRequest) (*integrationv1.SendSMSResponse, error) {
	all := c.copy.all
	all.mu.Lock()
	all.asked = append(all.asked, r.GetTo())
	all.by[r.GetTo()] = c.copy.name
	send := c.copy.send
	all.mu.Unlock()
	if send != nil {
		if err := send(ctx); err != nil {
			return nil, err
		}
	}
	return &integrationv1.SendSMSResponse{Result: &integrationv1.SendResult{Outcome: accepted}, MessageId: "1"}, nil
}

// start runs the copy called name, anew if it was stopped.
func (all *copiedExecutor) start(t *testing.T, name string) *executorCopy {
	t.Helper()
	c := &executorCopy{name: name, all: all, listener: bufconn.Listen(1 << 16), server: grpc.NewServer(all.options...), health: health.NewServer()}
	integrationexecutor.RegisterServer(c.server, &oneCopy{manifest: all.manifest, copy: c})
	healthpb.RegisterHealthServer(c.server, c.health)
	done := make(chan error, 1)
	go func() { done <- c.server.Serve(c.listener) }()
	all.mu.Lock()
	all.copies[name] = c
	all.mu.Unlock()
	t.Cleanup(func() {
		c.server.Stop()
		if err := <-done; err != nil {
			// A copy stopped before Serve began says so.
			assert.ErrorIs(t, err, grpc.ErrServerStopped)
		}
	})
	return c
}

// stop stops the copy as cmd/integrationsd does on a signal.
func (c *executorCopy) stop() {
	c.health.Shutdown()
	c.server.GracefulStop()
}

func (all *copiedExecutor) dial(ctx context.Context, name string) (net.Conn, error) {
	all.mu.Lock()
	c := all.copies[name]
	all.mu.Unlock()
	all.dials.Add(1)
	conn, err := c.listener.DialContext(ctx)
	if err != nil {
		return nil, err
	}
	return &wire{Conn: conn, cut: &c.cut}, nil
}

// wire is a connection to a copy whose machine can vanish: from then on nothing written arrives,
// and nobody says so.
type wire struct {
	net.Conn

	cut *atomic.Bool
}

func (w *wire) Write(p []byte) (int, error) {
	if w.cut.Load() {
		return len(p), nil
	}
	return w.Conn.Write(p)
}

// connect is the app's client of a name that resolves to names.
func (all *copiedExecutor) connect(t *testing.T, name *manual.Resolver, names ...string) providerexec.Executor {
	t.Helper()
	name.InitialState(resolvesTo(names...))
	conn, err := providerexecutor.NewConn(name.Scheme()+":///executor", grpc.WithResolvers(name),
		grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithContextDialer(all.dial))
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, conn.Close()) })
	return integrationexecutor.NewRemote(conn)
}

func resolvesTo(names ...string) resolver.State {
	state := resolver.State{}
	for _, name := range names {
		state.Endpoints = append(state.Endpoints, resolver.Endpoint{Addresses: []resolver.Address{{Addr: name}}})
	}
	return state
}

// askedFor is every time a copy was asked to send to a recipient with prefix, in order of the
// recipients.
func (all *copiedExecutor) askedFor(prefix string) []string {
	all.mu.Lock()
	defer all.mu.Unlock()
	asked := slices.DeleteFunc(slices.Clone(all.asked), func(to string) bool { return !strings.HasPrefix(to, prefix) })
	slices.Sort(asked)
	return asked
}

func (all *copiedExecutor) takerOf(to string) string {
	all.mu.Lock()
	defer all.mu.Unlock()
	return all.by[to]
}

var recipients struct {
	sync.Mutex

	n int
}

// sendOne sends to a recipient of its own and answers the copy that took it.
func (all *copiedExecutor) sendOne(t *testing.T, client providerexec.Executor) (string, error) {
	t.Helper()
	recipients.Lock()
	recipients.n++
	to := fmt.Sprintf("+1555%07d", recipients.n)
	recipients.Unlock()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	_, err := client.SendSMS(ctx, &integrationv1.SendSMSRequest{Account: &integrationv1.Account{ProviderId: "vonage", SettingsVersion: 1, Access: providerexec.ByCredentials(nil)}, To: to, Body: "hi"})
	if err != nil {
		return "", err
	}
	return all.takerOf(to), nil
}

// takenBy is how many of n sends each copy took; every send must be accepted.
func (all *copiedExecutor) takenBy(t *testing.T, client providerexec.Executor, n int) map[string]int {
	t.Helper()
	taken := map[string]int{}
	for range n {
		by, err := all.sendOne(t, client)
		require.NoError(t, err)
		taken[by]++
	}
	return taken
}

func (all *copiedExecutor) requireTakes(t *testing.T, client providerexec.Executor, names ...string) {
	t.Helper()
	require.EventuallyWithT(t, func(collect *assert.CollectT) {
		taken := all.takenBy(t, client, 4*len(names))
		for _, name := range names {
			assert.Positive(collect, taken[name], name)
		}
	}, 5*time.Second, 10*time.Millisecond)
}

func TestCallsReachEveryCopyOfAnExecutor(t *testing.T) {
	all := newCopies()
	all.start(t, "a")
	all.start(t, "b")
	client := all.connect(t, manual.NewBuilderWithScheme("copies"), "a", "b")
	all.requireTakes(t, client, "a", "b")
}

func TestACopyThatDoesNotServeGetsNoCallsUntilItRecovers(t *testing.T) {
	all := newCopies()
	all.start(t, "a")
	b := all.start(t, "b")
	client := all.connect(t, manual.NewBuilderWithScheme("copies"), "a", "b")
	all.requireTakes(t, client, "a", "b")

	b.health.SetServingStatus("", healthpb.HealthCheckResponse_NOT_SERVING)
	require.Eventually(t, func() bool { return all.takenBy(t, client, 4)["b"] == 0 }, 5*time.Second, 10*time.Millisecond)
	taken := all.takenBy(t, client, 20)
	assert.Equal(t, map[string]int{"a": 20}, taken)

	b.health.SetServingStatus("", healthpb.HealthCheckResponse_SERVING)
	all.requireTakes(t, client, "a", "b")
}

func TestWithNoServingCopyCallsFailAtOnceAndTheProviderIsUnavailable(t *testing.T) {
	all := newCopies()
	a, b := all.start(t, "a"), all.start(t, "b")
	a.health.SetServingStatus("", healthpb.HealthCheckResponse_NOT_SERVING)
	b.health.SetServingStatus("", healthpb.HealthCheckResponse_NOT_SERVING)
	client := all.connect(t, manual.NewBuilderWithScheme("copies"), "a", "b")
	router, err := providerexecutor.New(&fixtureExecutor{manifest: all.manifest},
		map[string]providerexec.Executor{"remote": client}, providerexecutor.Policy{Now: time.Now, Routes: map[string]string{"vonage": "remote"}})
	require.NoError(t, err)

	_, err = all.sendOne(t, client)
	require.Equal(t, codes.Unavailable, status.Code(err), err)
	_, err = router.Refresh(t.Context())
	require.NoError(t, err)
	assert.Equal(t, providerexecutor.Unavailable, router.ResolutionStatus(t.Context(), "vonage"))
}

func TestCopiesRestartedOneByOneLoseNoSendAndRepeatNone(t *testing.T) {
	all := newCopies()
	running := map[string]*executorCopy{"a": all.start(t, "a"), "b": all.start(t, "b")}
	client := all.connect(t, manual.NewBuilderWithScheme("copies"), "a", "b")
	all.requireTakes(t, client, "a", "b")

	stop := make(chan struct{})
	var senders sync.WaitGroup
	var sends struct {
		sync.Mutex

		to     []string
		failed []error
	}
	for worker := range 10 {
		senders.Go(func() {
			pace := time.NewTicker(time.Millisecond)
			defer pace.Stop()
			for i := 0; ; i++ {
				select {
				case <-stop:
					return
				case <-pace.C:
				}
				to := fmt.Sprintf("broadcast-%d-%d", worker, i)
				response, err := client.SendSMS(t.Context(), &integrationv1.SendSMSRequest{Account: &integrationv1.Account{ProviderId: "vonage", SettingsVersion: 1, Access: providerexec.ByCredentials(nil)}, To: to, Body: "hi"})
				sends.Lock()
				sends.to = append(sends.to, to)
				if err != nil || response.GetResult().GetOutcome() != accepted {
					sends.failed = append(sends.failed, fmt.Errorf("%s: %v: %w", to, response.GetResult().GetOutcome(), err))
				}
				sends.Unlock()
			}
		})
	}
	for range 3 {
		for _, name := range []string{"a", "b"} {
			running[name].stop()
			running[name] = all.start(t, name)
			// The next copy stops once this one serves again, as a rolling update waits.
			all.requireTakes(t, client, name)
		}
	}
	close(stop)
	senders.Wait()

	require.Empty(t, sends.failed)
	require.NotEmpty(t, sends.to)
	asked := all.askedFor("broadcast-")
	slices.Sort(sends.to)
	require.Equal(t, sends.to, asked)
}

func TestACallWithAnUnknownOutcomeIsNotRetried(t *testing.T) {
	all := newCopies()
	running := map[string]*executorCopy{"a": all.start(t, "a"), "b": all.start(t, "b")}
	client := all.connect(t, manual.NewBuilderWithScheme("copies"), "a", "b")
	all.requireTakes(t, client, "a", "b")

	// The copy that takes the send dies with the call in it.
	for _, c := range running {
		all.mu.Lock()
		c.send = func(ctx context.Context) error {
			go c.server.Stop()
			<-ctx.Done()
			return ctx.Err()
		}
		all.mu.Unlock()
	}
	_, err := client.SendSMS(t.Context(), &integrationv1.SendSMSRequest{Account: &integrationv1.Account{ProviderId: "vonage", SettingsVersion: 1, Access: providerexec.ByCredentials(nil)}, To: "once", Body: "hi"})
	require.ErrorContains(t, err, "executor RPC failed")
	asked := all.askedFor("once")
	assert.Equal(t, []string{"once"}, asked)
}

func TestOneCopyDownDoesNotPauseTheProvider(t *testing.T) {
	all := newCopies()
	all.start(t, "a")
	b := all.start(t, "b")
	client := all.connect(t, manual.NewBuilderWithScheme("copies"), "a", "b")
	router, err := providerexecutor.New(&fixtureExecutor{manifest: all.manifest},
		map[string]providerexec.Executor{"remote": client}, providerexecutor.Policy{Now: time.Now, Routes: map[string]string{"vonage": "remote"}})
	require.NoError(t, err)
	all.requireTakes(t, client, "a", "b")
	b.server.Stop()
	// Until the client notices that the connection closed, a call may still go to the stopped copy and
	// fail. The copies take turns, so sends in a row that all pass say that it has left.
	require.EventuallyWithT(t, func(collect *assert.CollectT) {
		for range 4 {
			_, err := all.sendOne(t, client)
			assert.NoError(collect, err)
		}
	}, 5*time.Second, 10*time.Millisecond)

	for i := range 40 {
		response, err := router.SendSMS(t.Context(), &integrationv1.SendSMSRequest{
			Account: &integrationv1.Account{ProviderId: "vonage", SettingsVersion: 1, Access: providerexec.ByCredentials(map[string]string{"key": strconv.Itoa(i % 4)})},
			To:      fmt.Sprintf("down-%d", i),
			Body:    "hi",
		})
		require.NoError(t, err)
		require.Equal(t, accepted, response.GetResult().GetOutcome(), response.GetResult().GetDiagnostic())
	}
}

// The health check keeps a stream open to every copy, so the client notices a vanished one also while
// no call is under way.
func TestACopyThatVanishedLosesItsCallsWithinSeconds(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		// As cmd/integrationsd allows.
		all := newCopies(grpc.KeepaliveEnforcementPolicy(keepalive.EnforcementPolicy{MinTime: 5 * time.Second}))
		all.start(t, "a")
		b := all.start(t, "b")
		client := all.connect(t, manual.NewBuilderWithScheme("copies"), "a", "b")
		// The first call makes the client connect to both.
		_ = all.takenBy(t, client, 1)
		synctest.Wait()
		taken := all.takenBy(t, client, 20)
		require.Equal(t, []string{"a", "b"}, slices.Sorted(maps.Keys(taken)))

		b.cut.Store(true)
		synctest.Sleep(15 * time.Second)
		taken = all.takenBy(t, client, 20)
		assert.Equal(t, map[string]int{"a": 20}, taken)
	})
}

// The pings of an idle client are no offence to an executor: it closes no connection for them.
func TestAnIdleClientKeepsItsConnections(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		all := newCopies(grpc.KeepaliveEnforcementPolicy(keepalive.EnforcementPolicy{MinTime: 5 * time.Second}))
		all.start(t, "a")
		client := all.connect(t, manual.NewBuilderWithScheme("copies"), "a")
		_ = all.takenBy(t, client, 1)
		synctest.Sleep(10 * time.Minute)
		assert.EqualValues(t, 1, all.dials.Load())
	})
}

func TestACopyBackAfterALongOutageIsReachedWithinSeconds(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		all := newCopies()
		all.start(t, "a")
		client := all.connect(t, manual.NewBuilderWithScheme("copies"), "a")
		_ = all.takenBy(t, client, 1)
		all.copies["a"].server.Stop()
		synctest.Sleep(10 * time.Minute)

		all.start(t, "a")
		// The 5 seconds of the cap, and the fifth gRPC adds to spread its clients.
		synctest.Sleep(6 * time.Second)
		taken := all.takenBy(t, client, 1)
		assert.Equal(t, map[string]int{"a": 1}, taken)
	})
}

// A name is resolved again when a connection closes, so a copy it gained is found once an
// executor closes connections by age, which cmd/integrationsd does.
func TestACopyTheNameGainsIsFoundWhenAConnectionCloses(t *testing.T) {
	all := newCopies(grpc.KeepaliveParams(keepalive.ServerParameters{MaxConnectionAge: 200 * time.Millisecond, MaxConnectionAgeGrace: time.Second}))
	all.start(t, "a")
	name := manual.NewBuilderWithScheme("copies")
	var mu sync.Mutex
	gained := false
	name.ResolveNowCallback = func(resolver.ResolveNowOptions) {
		mu.Lock()
		defer mu.Unlock()
		if gained {
			// ResolveNow is called with the connection's lock held.
			go name.UpdateState(resolvesTo("a", "b"))
		}
	}
	client := all.connect(t, name, "a")
	all.requireTakes(t, client, "a")

	all.start(t, "b")
	mu.Lock()
	gained = true
	mu.Unlock()
	all.requireTakes(t, client, "a", "b")
}

// A send no copy of the executor was there to take is refused as held back, and one whose copy was
// lost after it took it stays unknown.
func TestASendIsHeldBackOnlyWhenNoCopyTookIt(t *testing.T) {
	all := newCopies()
	first := all.start(t, "a")
	registry := integrationexecutor.NewRegistry()
	router, err := providerexecutor.New(registry, map[string]providerexec.Executor{
		"remote": all.connect(t, manual.NewBuilderWithScheme("copies"), "a"),
	}, providerexecutor.Policy{Now: time.Now, Routes: map[string]string{"vonage": "remote"}})
	require.NoError(t, err)
	all.manifest = manifest("SMS", 1, integrationv1.Maturity_MATURITY_STABLE)
	_, err = router.ListProviders(t.Context())
	require.NoError(t, err)
	send := func() (*integrationv1.SendSMSResponse, error) {
		return router.SendSMS(t.Context(), &integrationv1.SendSMSRequest{Account: &integrationv1.Account{ProviderId: "vonage", SettingsVersion: 1, Access: providerexec.ByCredentials(nil)}, To: "+15550000001", Body: "hi"})
	}

	first.send = func(context.Context) error {
		go first.server.Stop()
		<-t.Context().Done()
		return nil
	}
	_, err = send()
	require.ErrorContains(t, err, "executor RPC failed")
	require.False(t, providerexecutor.NotHandedOver(err), "a send a copy took has an unknown outcome")

	require.EventuallyWithT(t, func(collect *assert.CollectT) {
		_, err := send()
		assert.True(collect, providerexecutor.NotHandedOver(err))
	}, 5*time.Second, 10*time.Millisecond)
}

// A list goes over a stream, and one no copy was there to take is known not to have been handed over too.
func TestAListNoCopyTookIsNotHandedOver(t *testing.T) {
	all := newCopies()
	gone := all.start(t, "a")
	router, err := providerexecutor.New(all.connect(t, manual.NewBuilderWithScheme("copies"), "a"), nil, providerexecutor.Policy{Now: time.Now})
	require.NoError(t, err)
	_, err = router.Refresh(t.Context())
	require.NoError(t, err)
	gone.stop()

	_, err = router.ReplaceAdAudience(t.Context(), &integrationv1.AdAudienceTarget{Account: &integrationv1.Account{ProviderId: "vonage", SettingsVersion: 1, Id: "a", Access: providerexec.ByCredentials(nil)}, Name: "x"},
		func(func(*integrationv1.AdAudienceMember, error) bool) {})
	assert.True(t, providerexecutor.NotHandedOver(err), "%v", err)
}
