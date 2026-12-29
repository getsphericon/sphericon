package httpcall_test

import (
	"container/heap"
	"context"
	"errors"
	"net/http"
	"slices"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/infra/httpcall"
	"github.com/getsphericon/sphericon/internal/infra/webhook"
	"github.com/getsphericon/sphericon/internal/kernel/jobrun"
	"github.com/getsphericon/sphericon/internal/vocabulary/webhookerror"
)

var shop = httpcall.Receiver{WorkspaceID: 1, URL: "https://shop.example.com/hook"}

// gate is the receivers on a clock in the test's hand.
type gate struct {
	*httpcall.Receivers

	t   *testing.T
	now time.Time
}

func newGate(t *testing.T) *gate {
	t.Helper()
	g := &gate{t: t, now: queuedAt}
	g.Receivers = httpcall.NewReceivers(func() time.Time { return g.now })
	return g
}

// made is whether a call to the receiver, which would answer with err, goes out.
func (g *gate) made(to httpcall.Receiver, err error) bool {
	g.t.Helper()
	made := false
	got := g.Call(g.t.Context(), to, func(context.Context) error {
		made = true
		return err
	})
	if made {
		assert.Equal(g.t, err, got, "the answer comes back as it is")
	}
	return made
}

// held is the call to the receiver the gate holds back.
func (g *gate) held(to httpcall.Receiver) *httpcall.HeldError {
	g.t.Helper()
	err := g.Call(g.t.Context(), to, func(context.Context) error {
		assert.Fail(g.t, "a call was made to a receiver that is held")
		return nil
	})
	held, ok := errors.AsType[*httpcall.HeldError](err)
	require.True(g.t, ok, "the call is held")
	return held
}

func TestA429PausesEveryCallToItsReceiverAndNoOther(t *testing.T) {
	g := newGate(t)

	require.True(t, g.made(shop, status(http.StatusTooManyRequests, "120")))

	held := g.held(shop)
	assert.Equal(t, http.StatusTooManyRequests, held.Refusal.Status)
	assert.Greater(t, held.Wait, 2*time.Minute, "no held call comes back within the pause")
	assert.Less(t, held.Wait, 2*time.Minute+time.Second)
	assert.True(t, g.made(httpcall.Receiver{WorkspaceID: 1, URL: "https://shop.example.com/other"}, nil), "another receiver")
	assert.True(t, g.made(httpcall.Receiver{WorkspaceID: 2, URL: shop.URL}, nil), "another Workspace's calls to the same URL")

	g.now = g.now.Add(2 * time.Minute)
	assert.True(t, g.made(shop, nil), "the pause is over")
}

func TestAnyOtherAnswerPausesNothing(t *testing.T) {
	g := newGate(t)

	for _, answer := range []error{nil, status(http.StatusServiceUnavailable, "120"), errors.New("stopped on our side")} {
		assert.True(t, g.made(shop, answer))
	}

	assert.True(t, g.made(shop, nil))
}

// The held calls come back one after another. The line is no longer than an hour past the pause, however many calls it holds.
func TestHeldCallsComeBackOneByOneWithinAnHourOfThePause(t *testing.T) {
	g := newGate(t)
	g.now = g.now.Add(time.Minute)
	require.True(t, g.made(shop, status(http.StatusTooManyRequests, "60")))

	waits := make([]time.Duration, 0, 200_000)
	for range cap(waits) {
		waits = append(waits, g.held(shop).Wait)
	}

	assert.True(t, slices.IsSorted(waits[:1000]))
	assert.Less(t, waits[0], waits[999])
	assert.Greater(t, slices.Min(waits), time.Minute)
	assert.LessOrEqual(t, slices.Max(waits), time.Hour+time.Minute)
}

// A call held for want of a worker does not stand behind the backlog a pause left.
func TestACallHeldForAWorkerDoesNotWaitBehindThoseOfAPause(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		receivers := httpcall.NewReceivers(time.Now)
		webhooks := httpcall.InWorkers(t.Context(), "webhooks", 2)
		answer := func(context.Context) error { return nil }
		refusal := status(http.StatusTooManyRequests, "60")
		require.ErrorIs(t, receivers.Call(webhooks, shop, func(context.Context) error { return refusal }), refusal)
		var last *httpcall.HeldError
		for range 20_000 {
			require.ErrorAs(t, receivers.Call(webhooks, shop, answer), &last)
		}
		require.Greater(t, last.Wait, 5*time.Minute)
		synctest.Sleep(time.Minute)
		release := make(chan struct{})
		var call sync.WaitGroup
		call.Go(func() {
			assert.NoError(t, receivers.Call(webhooks, shop, func(context.Context) error {
				<-release
				return nil
			}))
		})
		synctest.Wait()

		held, ok := errors.AsType[*httpcall.HeldError](receivers.Call(webhooks, shop, answer))

		require.True(t, ok)
		assert.Less(t, held.Wait, time.Second)
		close(release)
		call.Wait()
	})
}

// The text of a refusal answered one call, and may name its Contact: no other call carries it.
func TestAHeldCallCarriesNoTextOfTheRefusal(t *testing.T) {
	g := newGate(t)
	refusal := &webhook.DeliveryError{Kind: webhookerror.HTTPStatus, Status: http.StatusTooManyRequests, RetryAfter: "60", Excerpt: "ann@example.com"}
	require.True(t, g.made(shop, refusal))

	held := g.held(shop)

	assert.Equal(t, &webhook.DeliveryError{Kind: webhookerror.HTTPStatus, Status: http.StatusTooManyRequests, RetryAfter: "60"}, held.Refusal)
}

func TestAReceiverTakesHalfOfAQueuesWorkers(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		receivers := httpcall.NewReceivers(time.Now)
		webhooks := httpcall.InWorkers(t.Context(), "webhooks", 5)
		release := make(chan struct{})
		hang := func(context.Context) error {
			<-release
			return nil
		}
		var calls sync.WaitGroup
		for range 3 {
			calls.Go(func() { assert.NoError(t, receivers.Call(webhooks, shop, hang)) })
		}
		synctest.Wait()
		answer := func(context.Context) error { return nil }

		held, ok := errors.AsType[*httpcall.HeldError](receivers.Call(webhooks, shop, answer))

		require.True(t, ok, "three of five workers are all it takes")
		assert.Nil(t, held.Refusal, "the receiver refused nothing")
		assert.Less(t, held.Wait, time.Second)
		require.NoError(t, receivers.Call(webhooks, httpcall.Receiver{WorkspaceID: 1, URL: "https://other.example.com"}, answer))
		require.NoError(t, receivers.Call(httpcall.InWorkers(t.Context(), "http_steps", 5), shop, answer), "each queue has its own workers")
		close(release)
		calls.Wait()
		require.NoError(t, receivers.Call(webhooks, shop, answer), "a worker is free again")
	})
}

// A call held while its receiver is paused is given up at the horizon of a refused one, for the
// refusal. One held for want of a worker was refused by nobody, and waits on.
func TestAHeldCallIsGivenUpAtTheHorizonOnlyWhenItWasRefused(t *testing.T) {
	refusal := webhook.RateLimited(status(http.StatusTooManyRequests, ""))
	paused := &httpcall.HeldError{Wait: 5 * time.Minute, Refusal: refusal}
	busy := &httpcall.HeldError{Wait: time.Second}
	last := jobrun.Attempt{Number: 3, Limit: 3, CreatedAt: queuedAt}
	before, after := queuedAt.Add(webhook.HookRetryHorizon-time.Second), queuedAt.Add(webhook.HookRetryHorizon)

	for _, policy := range []httpcall.Policy{httpcall.OneOff, httpcall.Subscription} {
		assert.Equal(t, wait(5*time.Minute), policy.Decide(paused, last, before))
		assert.Equal(t, pastHorizon, policy.Decide(paused, last, after))
		assert.Equal(t, wait(time.Second), policy.Decide(busy, last, after))
	}
	assert.Equal(t, http.StatusTooManyRequests, webhook.AsDeliveryError(paused).Status, "the failure recorded is the refusal")
}

// due is a job of the simulated queue: who it calls and from when it may run.
type due struct {
	to    httpcall.Receiver
	at    time.Time
	since time.Time
}

type dueJobs []due

func (q *dueJobs) Len() int           { return len(*q) }
func (q *dueJobs) Less(i, j int) bool { return (*q)[i].at.Before((*q)[j].at) }
func (q *dueJobs) Swap(i, j int)      { (*q)[i], (*q)[j] = (*q)[j], (*q)[i] }
func (q *dueJobs) Push(x any) {
	if job, ok := x.(due); ok {
		*q = append(*q, job)
	}
}
func (q *dueJobs) Pop() any {
	job := (*q)[len(*q)-1]
	*q = (*q)[:len(*q)-1]
	return job
}

var other = httpcall.Receiver{WorkspaceID: 2, URL: "https://other.example.com/hook"}

// allowance is how many calls a minute the shop takes in the simulation.
const allowance = 60

// simulation is a queue whose workers call through the gate, in a synctest bubble: the shop takes its
// allowance and refuses the rest, the other receiver takes everything, and each answers in 200 ms.
type simulation struct {
	receivers *httpcall.Receivers
	workers   int
	start     time.Time

	mu sync.Mutex
	// fetched tells the calls under way that the clock moved.
	fetched  *sync.Cond
	queue    dueJobs
	busy     int
	accepted map[int]int
	refused  int
	// waits is how long each call to the other receiver waited for a worker.
	waits   []time.Duration
	running sync.WaitGroup
}

func (s *simulation) answer(to httpcall.Receiver) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for called := time.Now(); time.Since(called) < 200*time.Millisecond; {
		s.fetched.Wait()
	}
	if to == other {
		return nil
	}
	minute := int(time.Since(s.start) / time.Minute)
	if s.accepted[minute] == allowance {
		s.refused++
		return status(http.StatusTooManyRequests, "")
	}
	s.accepted[minute]++
	return nil
}

func (s *simulation) work(ctx context.Context, job due) {
	err := s.receivers.Call(ctx, job.to, func(context.Context) error {
		s.reached(job)
		return s.answer(job.to)
	})
	s.mu.Lock()
	defer s.mu.Unlock()
	s.busy--
	if err != nil {
		attempt := jobrun.Attempt{Number: 1, Limit: 2, CreatedAt: job.since}
		job.at = time.Now().Add(httpcall.Subscription.Decide(err, attempt, time.Now()).Wait)
		heap.Push(&s.queue, job)
	}
}

func (s *simulation) reached(job due) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if job.to == other {
		s.waits = append(s.waits, time.Since(job.since))
	}
}

func (s *simulation) push(to httpcall.Receiver) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	heap.Push(&s.queue, due{to: to, at: now, since: now})
}

// run works the queue for d, looking for due jobs ten times a second, as river does.
func (s *simulation) run(ctx context.Context, d time.Duration) {
	for end := time.Now().Add(d); time.Now().Before(end); synctest.Sleep(100 * time.Millisecond) {
		s.fetch(ctx)
	}
}

func (s *simulation) fetch(ctx context.Context) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.fetched.Broadcast()
	for s.busy < s.workers && len(s.queue) > 0 && !s.queue[0].at.After(time.Now()) {
		if job, ok := heap.Pop(&s.queue).(due); ok {
			s.busy++
			s.running.Go(func() { s.work(ctx, job) })
		}
	}
}

// stop lets the calls under way end and starts no other.
func (s *simulation) stop(ctx context.Context) {
	s.workers = 0
	s.run(ctx, time.Second)
	s.running.Wait()
}

// queued is the calls to the receiver that were not made yet.
func (s *simulation) queued(to httpcall.Receiver) []due {
	return lo.Filter(s.queue, func(job due, _ int) bool { return job.to == to })
}

func (s *simulation) delivered() int {
	n := 0
	for _, accepted := range s.accepted {
		n += accepted
	}
	return n
}

// A backlog of 20,000 calls to a receiver that takes 60 a minute, in a queue of 20 workers. The allowance
// is used, and a call to another receiver runs within seconds.
func TestABacklogOfALimitedReceiverHoldsUpNoOther(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := &simulation{receivers: httpcall.NewReceivers(time.Now), workers: 20, start: time.Now(), accepted: map[int]int{}}
		s.fetched = sync.NewCond(&s.mu)
		ctx := httpcall.InWorkers(t.Context(), "webhooks", s.workers)
		for range 20_000 {
			s.push(shop)
		}
		s.run(ctx, 2*time.Minute) // the first pass, which looks at each call once

		for range 180 {
			s.push(other)
			s.run(ctx, 30*time.Second)
		}
		s.stop(ctx)

		require.Empty(t, s.queued(other), "every call to the other receiver was made")
		t.Logf("delivered %d, refused %d, another receiver's call waited %s at most", s.delivered(), s.refused, slices.Max(s.waits))
		assert.Greater(t, s.delivered(), 92*allowance*8/10, "the allowance is used")
		assert.Less(t, s.refused, s.delivered()/4, "few calls are made to be refused")
		assert.Less(t, slices.Max(s.waits), 5*time.Second)
	})
}
