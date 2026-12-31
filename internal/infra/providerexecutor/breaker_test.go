package providerexecutor_test

import (
	"bytes"
	"context"
	"log/slog"
	"net"
	"sync"
	"testing"
	"time"

	providerexec "github.com/getsphericon/integrations"
	integrationexecutor "github.com/getsphericon/integrations/executor"
	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/test/bufconn"

	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
)

const (
	accepted    = integrationv1.SendOutcome_SEND_OUTCOME_ACCEPTED
	refusedSend = integrationv1.SendOutcome_SEND_OUTCOME_REFUSED
	unconfirmed = integrationv1.SendOutcome_SEND_OUTCOME_UNCONFIRMED
)

// flakyExecutor answers each account as the test last told it to.
type flakyExecutor struct {
	fixtureExecutor

	mu    sync.Mutex
	calls map[string]int
	// answer is the reply to a send of the account; nil accepts it.
	answer func(ctx context.Context, account string) (*integrationv1.SendSMSResponse, error)
	check  func(ctx context.Context) (*integrationv1.CheckConnectionResponse, error)
}

func (e *flakyExecutor) SendSMS(ctx context.Context, r *integrationv1.SendSMSRequest) (*integrationv1.SendSMSResponse, error) {
	e.mu.Lock()
	if e.calls == nil {
		e.calls = map[string]int{}
	}
	e.calls[r.GetAccount().GetCredentials().GetValues()["key"]]++
	answer := e.answer
	e.mu.Unlock()
	if answer == nil {
		return &integrationv1.SendSMSResponse{Result: &integrationv1.SendResult{Outcome: accepted}, MessageId: "1"}, nil
	}
	return answer(ctx, r.GetAccount().GetCredentials().GetValues()["key"])
}

func (e *flakyExecutor) CheckConnection(ctx context.Context, _ *integrationv1.CheckConnectionRequest) (*integrationv1.CheckConnectionResponse, error) {
	e.mu.Lock()
	if e.calls == nil {
		e.calls = map[string]int{}
	}
	e.calls["check"]++
	check := e.check
	e.mu.Unlock()
	if check == nil {
		return &integrationv1.CheckConnectionResponse{Access: integrationv1.CheckState_CHECK_STATE_AVAILABLE}, nil
	}
	return check(ctx)
}

func (e *flakyExecutor) set(answer func(context.Context, string) (*integrationv1.SendSMSResponse, error)) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.answer = answer
}

func (e *flakyExecutor) reached(account string) int {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.calls[account]
}

func timesOut(context.Context, string) (*integrationv1.SendSMSResponse, error) {
	return nil, context.DeadlineExceeded
}

func replies(outcome integrationv1.SendOutcome, diagnostic integrationv1.Diagnostic, kind integrationv1.FailureKind) func(context.Context, string) (*integrationv1.SendSMSResponse, error) {
	return func(context.Context, string) (*integrationv1.SendSMSResponse, error) {
		return &integrationv1.SendSMSResponse{Result: &integrationv1.SendResult{Outcome: outcome, Diagnostic: diagnostic, FailureKind: kind}}, nil
	}
}

type testClock struct {
	mu sync.Mutex
	at time.Time
}

func (c *testClock) now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.at
}

func (c *testClock) advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.at = c.at.Add(d)
}

// overGRPC serves executor in memory and answers the client of it.
func overGRPC(t *testing.T, executor providerexec.Executor) providerexec.Executor {
	t.Helper()
	listener := bufconn.Listen(1 << 16)
	server := grpc.NewServer()
	integrationexecutor.RegisterServer(server, executor)
	done := make(chan error, 1)
	go func() { done <- server.Serve(listener) }()
	t.Cleanup(func() {
		server.Stop()
		require.NoError(t, <-done)
	})
	conn, err := grpc.NewClient("passthrough:///fixture", grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) { return listener.DialContext(ctx) }))
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, conn.Close()) })
	return integrationexecutor.NewRemote(conn)
}

type paused struct {
	*providerexecutor.Router

	executor *flakyExecutor
	clock    *testClock
}

// breakerRouter is a router over a flaky SMS executor, embedded or behind gRPC, on a clock the test
// moves.
func breakerRouter(t *testing.T, mode string) paused {
	t.Helper()
	executor := &flakyExecutor{}
	executor.manifest = manifest("SMS", 1, integrationv1.Maturity_MATURITY_STABLE)
	clock := &testClock{at: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
	local, remotes, policy := providerexec.Executor(executor), map[string]providerexec.Executor{}, providerexecutor.Policy{Now: clock.now}
	if mode == "grpc" {
		remotes["remote"] = overGRPC(t, executor)
		policy.Routes = map[string]string{"vonage": "remote"}
	}
	router, err := providerexecutor.New(local, remotes, policy)
	require.NoError(t, err)
	_, err = router.Refresh(t.Context())
	require.NoError(t, err)
	return paused{Router: router, executor: executor, clock: clock}
}

func (p paused) sendSMS(t *testing.T, account string) (*integrationv1.SendSMSResponse, error) {
	t.Helper()
	return p.SendSMS(t.Context(), &integrationv1.SendSMSRequest{Account: &integrationv1.Account{ProviderId: "vonage", SettingsVersion: 1, Access: providerexec.ByCredentials(map[string]string{"key": account})}, To: "+15550100", Body: "hi"})
}

func (p paused) send(t *testing.T, account string) *integrationv1.SendSMSResponse {
	t.Helper()
	response, err := p.sendSMS(t, account)
	if err != nil {
		return &integrationv1.SendSMSResponse{Result: &integrationv1.SendResult{Outcome: unconfirmed}}
	}
	return response
}

// deferred is whether the router held the send back, so that it reached no executor.
func (p paused) deferred(t *testing.T, account string) bool {
	t.Helper()
	before := p.executor.reached(account)
	_, err := p.sendSMS(t, account)
	if p.executor.reached(account) != before {
		return false
	}
	wait, held := providerexecutor.Postponed(err)
	assert.True(t, held)
	assert.Positive(t, wait, "a held send says how long the pause lasts")
	return true
}

func (p paused) requireHeld(t *testing.T, account string, msg ...any) {
	t.Helper()
	held := p.deferred(t, account)
	require.True(t, held, msg...)
}

func (p paused) requireCalled(t *testing.T, account string, msg ...any) {
	t.Helper()
	held := p.deferred(t, account)
	require.False(t, held, msg...)
}

func (p paused) requireAccepted(t *testing.T, account string, msg ...any) {
	t.Helper()
	outcome := p.send(t, account).GetResult().GetOutcome()
	require.Equal(t, accepted, outcome, msg...)
}

// opens sends through the account until it is paused and answers how many sends reached the service.
func (p paused) opens(t *testing.T, account string) int {
	t.Helper()
	for range 20 {
		if p.deferred(t, account) {
			return p.executor.reached(account)
		}
	}
	require.FailNow(t, "the account was never paused")
	return 0
}

func TestASeriesOfTimeoutsPausesTheAccountUntilATestCallSucceeds(t *testing.T) {
	for _, mode := range []string{providerexecutor.Embedded, "grpc"} {
		t.Run(mode, func(t *testing.T) {
			p := breakerRouter(t, mode)
			p.executor.set(timesOut)
			before := p.opens(t, "a")
			require.Equal(t, 5, before, "the pause starts after a series of failures")

			// Each test call is one; a failed one makes the pause twice as long, up to its limit.
			reached := 5
			for _, pause := range []time.Duration{30 * time.Second, time.Minute, 2 * time.Minute, 4 * time.Minute, 5 * time.Minute, 5 * time.Minute} {
				p.clock.advance(pause - time.Second)
				p.requireHeld(t, "a", "still paused just before %s", pause)
				p.clock.advance(time.Second)
				p.requireCalled(t, "a", "a test call goes through after %s", pause)
				p.requireHeld(t, "a", "only one test call")
				reached++
				require.Equal(t, reached, p.executor.reached("a"))
			}

			p.executor.set(nil)
			p.clock.advance(5 * time.Minute)
			p.requireAccepted(t, "a")
			for range 3 {
				p.requireAccepted(t, "a", "one success closes it")
			}
			// And a later outage starts from the shortest pause again.
			p.executor.set(timesOut)
			p.opens(t, "a")
			p.clock.advance(30 * time.Second)
			p.requireCalled(t, "a")
		})
	}
}

func TestOneTestCallAtATimeWhileManyWait(t *testing.T) {
	p := breakerRouter(t, providerexecutor.Embedded)
	p.executor.set(timesOut)
	p.opens(t, "a")
	p.clock.advance(30 * time.Second)

	started, release := make(chan struct{}), make(chan struct{})
	p.executor.set(func(context.Context, string) (*integrationv1.SendSMSResponse, error) {
		started <- struct{}{}
		<-release
		return &integrationv1.SendSMSResponse{Result: &integrationv1.SendResult{Outcome: accepted}, MessageId: "1"}, nil
	})
	done := make(chan *integrationv1.SendSMSResponse)
	go func() { done <- p.send(t, "a") }()
	<-started
	for range 10 {
		p.requireHeld(t, "a")
	}
	close(release)
	require.Equal(t, accepted, (<-done).GetResult().GetOutcome())
}

func TestAnswersOfTheServiceLeaveItCalled(t *testing.T) {
	cases := map[string]func(context.Context, string) (*integrationv1.SendSMSResponse, error){
		"a refused recipient": replies(refusedSend, integrationv1.Diagnostic_DIAGNOSTIC_RECIPIENT_REJECTED, integrationv1.FailureKind_FAILURE_KIND_DESTINATION),
		"a refused message":   replies(refusedSend, integrationv1.Diagnostic_DIAGNOSTIC_MESSAGE_REJECTED, integrationv1.FailureKind_FAILURE_KIND_CONTENT),
		"refused credentials": replies(refusedSend, integrationv1.Diagnostic_DIAGNOSTIC_UNAUTHORIZED, integrationv1.FailureKind_FAILURE_KIND_AUTHENTICATION),
		"a throttle":          replies(refusedSend, integrationv1.Diagnostic_DIAGNOSTIC_THROTTLED, integrationv1.FailureKind_FAILURE_KIND_THROTTLED),
		"a spent quota":       replies(refusedSend, integrationv1.Diagnostic_DIAGNOSTIC_QUOTA_EXCEEDED, integrationv1.FailureKind_FAILURE_KIND_QUOTA),
		"invalid settings":    replies(refusedSend, integrationv1.Diagnostic_DIAGNOSTIC_INVALID_SETTINGS, integrationv1.FailureKind_FAILURE_KIND_VALIDATION),
		"an accepted message": nil,
	}
	for name, answer := range cases {
		t.Run(name, func(t *testing.T) {
			p := breakerRouter(t, providerexecutor.Embedded)
			p.executor.set(answer)
			for range 12 {
				p.requireCalled(t, "a")
			}
		})
	}
}

func TestAnUnavailableServiceAndAnUnknownOutcomePauseIt(t *testing.T) {
	cases := map[string]func(context.Context, string) (*integrationv1.SendSMSResponse, error){
		"unreachable":        replies(refusedSend, integrationv1.Diagnostic_DIAGNOSTIC_TRANSPORT_FAILURE, integrationv1.FailureKind_FAILURE_KIND_UNSPECIFIED),
		"acceptance unknown": replies(unconfirmed, integrationv1.Diagnostic_DIAGNOSTIC_ACCEPTANCE_UNKNOWN, integrationv1.FailureKind_FAILURE_KIND_AMBIGUOUS),
		"a failed operation": func(context.Context, string) (*integrationv1.SendSMSResponse, error) { return nil, assert.AnError },
	}
	for name, answer := range cases {
		t.Run(name, func(t *testing.T) {
			p := breakerRouter(t, providerexecutor.Embedded)
			p.executor.set(answer)
			p.opens(t, "a")
		})
	}
}

func TestACallersOwnCancellationSaysNothingAboutTheService(t *testing.T) {
	p := breakerRouter(t, providerexecutor.Embedded)
	cancelled := func() {
		ctx, cancel := context.WithCancel(t.Context())
		p.executor.set(func(callCtx context.Context, _ string) (*integrationv1.SendSMSResponse, error) {
			cancel()
			return nil, callCtx.Err()
		})
		_, err := p.SendSMS(ctx, &integrationv1.SendSMSRequest{Account: &integrationv1.Account{ProviderId: "vonage", Access: providerexec.ByCredentials(map[string]string{"key": "a"})}})
		require.ErrorIs(t, err, context.Canceled)
	}
	for range 12 {
		cancelled()
	}
	p.executor.set(timesOut)
	p.opens(t, "a")

	// A cancelled test call leaves the next one to be the test.
	p.clock.advance(30 * time.Second)
	cancelled()
	p.executor.set(nil)
	p.requireAccepted(t, "a")
}

func TestOneAccountsTimeoutsLeaveTheOtherAccountsSending(t *testing.T) {
	p := breakerRouter(t, providerexecutor.Embedded)
	p.executor.set(func(_ context.Context, account string) (*integrationv1.SendSMSResponse, error) {
		if account == "slow" {
			return nil, context.DeadlineExceeded
		}
		return &integrationv1.SendSMSResponse{Result: &integrationv1.SendResult{Outcome: accepted}, MessageId: "1"}, nil
	})
	p.opens(t, "slow")
	for range 8 {
		p.requireAccepted(t, "healthy")
		p.clock.advance(5 * time.Minute)
		p.send(t, "slow")
	}

	// Not even with no other account sending, and then one stumbling once.
	p = breakerRouter(t, providerexecutor.Embedded)
	p.executor.set(timesOut)
	p.opens(t, "slow")
	p.send(t, "other")
	p.executor.set(nil)
	p.requireAccepted(t, "third")
}

func TestAnOutageOfTheWholeProviderPausesEveryAccountOfIt(t *testing.T) {
	p := breakerRouter(t, providerexecutor.Embedded)
	p.executor.set(timesOut)
	for _, account := range []string{"a", "b", "a", "b", "a"} {
		p.requireCalled(t, account)
	}
	p.requireHeld(t, "c", "an account that has not called is paused too")

	// One test call for the Provider, and its success lets every account go.
	p.clock.advance(30 * time.Second)
	p.requireCalled(t, "c")
	p.requireHeld(t, "d")
	p.clock.advance(time.Minute)
	p.executor.set(nil)
	p.requireAccepted(t, "d")
	p.requireAccepted(t, "a")
}

func TestAPausedCallAMemberWaitsForIsRefusedAtOnce(t *testing.T) {
	for _, mode := range []string{providerexecutor.Embedded, "grpc"} {
		t.Run(mode, func(t *testing.T) {
			p := breakerRouter(t, mode)
			check := &integrationv1.CheckConnectionRequest{Account: &integrationv1.Account{ProviderId: "vonage", SettingsVersion: 1, Access: providerexec.ByCredentials(map[string]string{"key": "a"})}}
			p.executor.check = func(context.Context) (*integrationv1.CheckConnectionResponse, error) {
				return &integrationv1.CheckConnectionResponse{Issue: &integrationv1.Issue{Kind: integrationv1.IssueKind_ISSUE_KIND_TEMPORARILY_UNAVAILABLE}}, nil
			}
			for range 5 {
				_, err := p.CheckConnection(t.Context(), check)
				require.NoError(t, err)
			}
			_, err := p.CheckConnection(t.Context(), check)
			var refusal *providerexecutor.PausedError
			require.ErrorAs(t, err, &refusal)
			assert.Equal(t, 30*time.Second, refusal.Wait)
			assert.True(t, providerexecutor.NotHandedOver(err))
			assert.Equal(t, 5, p.executor.reached("check"))

			// What reaches no service goes on: a delivery report is still verified.
			_, err = p.VerifyCallback(t.Context(), &integrationv1.VerifyCallbackRequest{Account: &integrationv1.Account{ProviderId: "vonage", Access: providerexec.ByCredentials(map[string]string{"key": "a"})}})
			assert.NotErrorAs(t, err, &refusal)
		})
	}
}

// sums is every counter reader has, by name and labels.
func sums(t *testing.T, reader *sdkmetric.ManualReader) map[string]int64 {
	t.Helper()
	var collected metricdata.ResourceMetrics
	require.NoError(t, reader.Collect(t.Context(), &collected))
	counts := map[string]int64{}
	for _, scope := range collected.ScopeMetrics {
		for _, metric := range scope.Metrics {
			sum, ok := metric.Data.(metricdata.Sum[int64])
			if !ok {
				continue
			}
			for _, point := range sum.DataPoints {
				counts[metric.Name+" "+point.Attributes.Encoded(attribute.DefaultEncoder())] += point.Value
			}
		}
	}
	return counts
}

func TestPausesAreCountedAndLoggedByProviderAndNothingElse(t *testing.T) {
	reader := sdkmetric.NewManualReader()
	previous := otel.GetMeterProvider()
	provider := sdkmetric.NewMeterProvider(sdkmetric.WithReader(reader))
	otel.SetMeterProvider(provider)
	var logs bytes.Buffer
	logger := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logs, nil)))
	t.Cleanup(func() {
		otel.SetMeterProvider(previous)
		slog.SetDefault(logger)
		require.NoError(t, provider.Shutdown(context.WithoutCancel(t.Context())))
	})

	p := breakerRouter(t, providerexecutor.Embedded)
	p.executor.set(timesOut)
	p.opens(t, "very-secret-key")
	p.requireHeld(t, "very-secret-key")

	counts := sums(t, reader)
	assert.Equal(t, map[string]int64{
		"provider.breaker.openings provider=vonage,scope=account": 1,
		"provider.breaker.deferred provider=vonage":               2,
	}, counts)
	assert.Contains(t, logs.String(), "provider=vonage")
	assert.NotContains(t, logs.String(), "very-secret-key")
}

func TestRefusedRequestsLeaveTheServiceCalled(t *testing.T) {
	p := breakerRouter(t, providerexecutor.Embedded)
	p.executor.check = func(context.Context) (*integrationv1.CheckConnectionResponse, error) {
		return &integrationv1.CheckConnectionResponse{Issue: &integrationv1.Issue{Kind: integrationv1.IssueKind_ISSUE_KIND_REQUEST_REFUSED}}, nil
	}
	for range 12 {
		_, err := p.CheckConnection(t.Context(), &integrationv1.CheckConnectionRequest{Account: &integrationv1.Account{ProviderId: "vonage", SettingsVersion: 1, Access: providerexec.ByCredentials(map[string]string{"key": "a"})}})
		require.NoError(t, err)
	}
	assert.Equal(t, 12, p.executor.reached("check"))
}

// A stream's job checks the account before every page it reads. An answered check says nothing of
// reads that hang, so it does not start their series anew.
func TestAnAnsweredCheckLeavesTheFailuresOfOtherOperations(t *testing.T) {
	for _, mode := range []string{providerexecutor.Embedded, "grpc"} {
		t.Run(mode, func(t *testing.T) {
			p := breakerRouter(t, mode)
			p.executor.set(timesOut)
			check := &integrationv1.CheckConnectionRequest{Account: &integrationv1.Account{ProviderId: "vonage", SettingsVersion: 1, Access: providerexec.ByCredentials(map[string]string{"key": "a"})}}
			operation := func() *integrationv1.SendSMSResponse {
				_, err := p.CheckConnection(t.Context(), check)
				require.NoError(t, err)
				return p.send(t, "a")
			}
			for range 5 {
				operation()
			}

			_, err := p.CheckConnection(t.Context(), check)

			var held *providerexecutor.PausedError
			require.ErrorAs(t, err, &held, "the failures between the checks paused the account")
		})
	}
}

// An account pauses as one: what a send heard of it holds back every other operation on it, whatever token it is
// reached by at the time.
func TestAPausedAccountIsPausedForEveryOperation(t *testing.T) {
	granted := func(id, token string) *integrationv1.Account {
		return &integrationv1.Account{
			ProviderId: "vonage", SettingsVersion: 1, Id: id,
			Access: &integrationv1.Account_Oauth{Oauth: &integrationv1.OAuthAccess{AccessToken: token}},
		}
	}
	entered := func(id, key string) *integrationv1.Account {
		return &integrationv1.Account{ProviderId: "vonage", SettingsVersion: 1, Id: id, Access: providerexec.ByCredentials(map[string]string{"key": key})}
	}
	for name, tc := range map[string]struct{ silent, same, other *integrationv1.Account }{
		"by its grant, refreshed since": {granted("a", "first token"), granted("a", "second token"), granted("b", "second token")},
		// Its first check brings the id the account is saved with.
		"by its credentials, named since": {entered("", "one"), entered("a", "one"), entered("a", "two")},
	} {
		t.Run(name, func(t *testing.T) {
			p := breakerRouter(t, providerexecutor.Embedded)
			p.executor.set(timesOut)
			for range 5 {
				_, err := p.SendSMS(t.Context(), &integrationv1.SendSMSRequest{Account: tc.silent})
				require.ErrorIs(t, err, context.DeadlineExceeded)
			}

			for operation, call := range map[string]func() error{
				"a send": func() error {
					_, err := p.SendSMS(t.Context(), &integrationv1.SendSMSRequest{Account: tc.same})
					return err
				},
				"a check": func() error {
					_, err := p.CheckConnection(t.Context(), &integrationv1.CheckConnectionRequest{Account: tc.same})
					return err
				},
				"a page of an import": func() error {
					_, err := p.ReadImportPage(t.Context(), &integrationv1.ReadImportPageRequest{Account: tc.same})
					return err
				},
				"a topic subscription": func() error {
					_, err := p.SetTopicSubscription(t.Context(), &integrationv1.TopicSubscriptionRequest{Account: tc.same})
					return err
				},
				"a table of a Warehouse": func() error {
					_, err := p.SwapWarehouseTable(t.Context(), &integrationv1.WarehouseTableTarget{Account: tc.same})
					return err
				},
			} {
				var held *providerexecutor.PausedError
				err := call()
				require.ErrorAs(t, err, &held, operation)
			}
			_, err := p.CheckConnection(t.Context(), &integrationv1.CheckConnectionRequest{Account: tc.other})
			require.NoError(t, err, "another account goes on")
		})
	}
}
