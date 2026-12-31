package providerexecutor_test

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"

	providerexec "github.com/getsphericon/integrations"
	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
)

// What refusal says of a send.
const (
	waits       = "waits"
	answeredBy  = "answered by the service"
	saturated   = "no place"
	heldByPause = "held by a pause"
)

// slowService keeps every send until the test ends one of them with what the service answers.
type slowService struct {
	paused

	arrived chan struct{}
	ends    chan *integrationv1.SendSMSResponse
}

// newSlowService is the service of a Provider whose share of each queue is share. It is built in a
// synctest bubble, on whose clock no wait takes any time.
func newSlowService(t *testing.T, share int) *slowService {
	t.Helper()
	executor := &flakyExecutor{}
	executor.manifest = manifest("SMS", 1, integrationv1.Maturity_MATURITY_STABLE)
	router, err := providerexecutor.New(providerexec.Executor(executor), nil, providerexecutor.Policy{Now: time.Now, SharePercent: share})
	require.NoError(t, err)
	_, err = router.Refresh(t.Context())
	require.NoError(t, err)
	s := &slowService{Router: router, executor: executor, arrived: make(chan struct{}, 40), ends: make(chan *integrationv1.SendSMSResponse)}
	executor.set(func(context.Context, string) (*integrationv1.SendSMSResponse, error) {
		s.arrived <- struct{}{}
		if response := <-s.ends; response != nil {
			return response, nil
		}
		return &integrationv1.SendSMSResponse{Result: &integrationv1.SendResult{Outcome: accepted}, MessageId: "1"}, nil
	})
	// The sends the service still keeps are answered, and those that waited for them.
	t.Cleanup(func() {
		close(s.ends)
		synctest.Wait()
	})
	return s
}

// start sends for the account and returns once the send reached the service, waits or was answered.
func (s *slowService) start(ctx context.Context, t *testing.T, account string) <-chan error {
	t.Helper()
	answer := make(chan error, 1)
	go func() {
		_, err := s.SendSMS(ctx, &integrationv1.SendSMSRequest{Account: &integrationv1.Account{ProviderId: "vonage", SettingsVersion: 1, Access: providerexec.ByCredentials(map[string]string{"key": account})}, To: "+15550100", Body: "hi"})
		answer <- err
	}()
	synctest.Wait()
	return answer
}

// end answers one of the sends the service keeps: nil accepts it.
func (s *slowService) end(response *integrationv1.SendSMSResponse) {
	s.ends <- response
	synctest.Wait()
}

// atService is how many sends reached the service since it was last asked.
func (s *slowService) atService() int {
	n := len(s.arrived)
	for range n {
		<-s.arrived
	}
	return n
}

// refusal is why a send was held back, or waits while it has no answer.
func refusal(answer <-chan error) string {
	select {
	case err := <-answer:
		if errors.Is(err, providerexecutor.ErrSaturated) {
			return saturated
		}
		if _, paused := errors.AsType[*providerexecutor.PausedError](err); paused {
			return heldByPause
		}
		return answeredBy
	default:
		return waits
	}
}

// answering makes the account one whose service answers, with both of its calls taken.
func (s *slowService) answering(ctx context.Context, t *testing.T, account string) {
	t.Helper()
	s.start(ctx, t, account)
	s.end(nil)
	s.start(ctx, t, account)
	s.start(ctx, t, account)
	require.Equal(t, 3, s.atService())
}

func TestASendThatFindsNoPlaceTakesTheNextOneFreed(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := newSlowService(t, 100)
		ctx := workers(t, "broadcasts", 10)
		s.answering(ctx, t, "one")
		third := s.start(ctx, t, "one")
		require.Equal(t, waits, refusal(third))

		s.end(nil)

		assert.Equal(t, 1, s.atService())
	})
}

func TestASendWaitsForAPlaceASecondAtMost(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := newSlowService(t, 100)
		ctx := workers(t, "broadcasts", 10)
		s.answering(ctx, t, "one")
		third := s.start(ctx, t, "one")

		synctest.Sleep(time.Second)

		assert.Equal(t, saturated, refusal(third))
	})
}

func TestARequestDoesNotWaitForAPlace(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := newSlowService(t, 100)
		s.start(t.Context(), t, "one")
		s.start(t.Context(), t, "one")

		third := s.start(t.Context(), t, "one")

		assert.Equal(t, saturated, refusal(third))
	})
}

func TestNoSendWaitsForAnAccountThatHasAnsweredNone(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := newSlowService(t, 100)
		ctx := workers(t, "broadcasts", 10)
		s.start(ctx, t, "one")
		s.start(ctx, t, "one")

		third := s.start(ctx, t, "one")

		assert.Equal(t, saturated, refusal(third))
	})
}

func TestASendWaitsBeyondTheShareForAnAccountThatAnswers(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := newSlowService(t, 20)
		ctx := workers(t, "broadcasts", 10)
		s.answering(ctx, t, "one")
		third := s.start(ctx, t, "one")
		require.Equal(t, waits, refusal(third))

		s.end(nil)

		assert.Equal(t, 1, s.atService())
	})
}

func TestAnAccountThatStopsAnsweringLosesTheWaitBeyondTheShare(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := newSlowService(t, 20)
		ctx := workers(t, "broadcasts", 10)
		s.answering(ctx, t, "one")
		synctest.Sleep(10*time.Second - time.Millisecond)
		waiting := s.start(ctx, t, "one")
		require.Equal(t, waits, refusal(waiting))

		synctest.Sleep(time.Millisecond)

		assert.Equal(t, saturated, refusal(waiting), "the send that waited")
		later := s.start(ctx, t, "one")
		assert.Equal(t, saturated, refusal(later), "a send that comes after")
	})
}

func TestAWaitEndsWithItsContext(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := newSlowService(t, 100)
		ctx, cancel := context.WithCancel(workers(t, "broadcasts", 10))
		s.answering(ctx, t, "one")
		third := s.start(ctx, t, "one")
		require.Equal(t, waits, refusal(third))

		cancel()
		synctest.Wait()

		assert.Equal(t, saturated, refusal(third))
	})
}

func TestASendThatWaitedDoesNotGoToAnAccountPausedMeanwhile(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := newSlowService(t, 100)
		ctx := workers(t, "broadcasts", 10)
		failure := &integrationv1.SendSMSResponse{Result: &integrationv1.SendResult{Outcome: integrationv1.SendOutcome_SEND_OUTCOME_UNCONFIRMED}}
		// One answer, then four failures in a row: the fifth pauses the account.
		s.start(ctx, t, "one")
		s.end(nil)
		for range 4 {
			s.start(ctx, t, "one")
			s.end(failure)
		}
		s.start(ctx, t, "one")
		s.start(ctx, t, "one")
		third := s.start(ctx, t, "one")
		require.Equal(t, waits, refusal(third))
		s.atService()

		s.end(failure)

		assert.Equal(t, heldByPause, refusal(third))
		assert.Zero(t, s.atService())
	})
}

// The check of a connection answers seconds before a Broadcast goes through it: a service that takes
// its sends and answers none must not have them wait.
func TestAnAnsweredCheckDoesNotMakeAnAccountsSendsWait(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := newSlowService(t, 100)
		s.executor.check = func(context.Context) (*integrationv1.CheckConnectionResponse, error) {
			return &integrationv1.CheckConnectionResponse{Access: integrationv1.CheckState_CHECK_STATE_AVAILABLE}, nil
		}
		ctx := workers(t, "broadcasts", 10)
		_, err := s.CheckConnection(t.Context(), &integrationv1.CheckConnectionRequest{Account: &integrationv1.Account{ProviderId: "vonage", SettingsVersion: 1, Access: providerexec.ByCredentials(map[string]string{"key": "one"})}})
		require.NoError(t, err)
		s.start(ctx, t, "one")
		s.start(ctx, t, "one")

		third := s.start(ctx, t, "one")

		assert.Equal(t, saturated, refusal(third))
	})
}
