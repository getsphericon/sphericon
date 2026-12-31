package providerexecutor

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"

	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
)

const (
	// waitedReadTimeout bounds the two reads a request waits for whose limit in the executor is no shorter than the
	// request's own (30 seconds, server.requestTimeout): one that the request ended would tell the breakers nothing
	// of a service that hangs. A send that reads its template has a minute for all of it.
	waitedReadTimeout = 25 * time.Second
	// maxRequestsPerProvider is how many calls to a Provider the requests of a replica make at once.
	// Its workers are held to their share instead, so that background work never takes a request's room.
	maxRequestsPerProvider = 16
	maxCallsPerAccount     = 2
	// DefaultSharePercent is the share of a queue's workers one Provider takes (ADR 0351).
	DefaultSharePercent = 50
	// busyWait is how long work that found no room waits, and the least that a busy service is given.
	busyWait = 30 * time.Second
	// maxWait is the longest that work waits because a service asked for it, as long as an outbound
	// webhook does (webhook.HookSnoozeMax).
	maxWait = 6 * time.Hour
	// placeWait is the longest a send of a worker waits in it for a place at its account.
	placeWait = time.Second
	// answeringWindow is how long after the last answer to a send of it an account counts as
	// answering, the only kind whose sends wait (ADR 0351). It is twice the longest a job client goes without
	// looking for a due job (its 5 second poll), so that an account does not count as silent for the
	// gap between two looks.
	answeringWindow = 10 * time.Second
)

// ErrSaturated is a call that found no place among those made at once: a place frees when one ends. A
// provider throttle carries its own, longer backoff.
var ErrSaturated = errors.New("provider executor is busy")

// ThrottledError is the Provider's service limiting how often it is asked: it says nothing else, so
// what waits for the answer is put off for Wait and spends no attempt (ADR 0351).
type ThrottledError struct{ Wait time.Duration }

func (*ThrottledError) Error() string { return "the provider limits how often it is asked" }

// Wait is how long to leave alone a busy service that asked for the wait asked, 0 when it named none.
func Wait(asked time.Duration) time.Duration {
	return min(max(asked, busyWait), maxWait)
}

// Busy is whether an issue says the service cannot answer now, unavailable or throttling.
func Busy(issue *integrationv1.Issue) bool {
	kind := issue.GetKind()
	return kind == integrationv1.IssueKind_ISSUE_KIND_TEMPORARILY_UNAVAILABLE || kind == integrationv1.IssueKind_ISSUE_KIND_THROTTLED
}

// Throttle is failure, the caller's word for an answer it did not get, marked as a ThrottledError
// when the issue of the answer says so.
func Throttle(issue *integrationv1.Issue, failure error) error {
	if issue.GetKind() == integrationv1.IssueKind_ISSUE_KIND_THROTTLED {
		return errors.Join(failure, &ThrottledError{Wait: Wait(issue.GetRetryAfter().AsDuration())})
	}
	return failure
}

// NotHandedOver is whether a call reached no executor: the selected one cannot run the Provider now,
// is busy or is of another contract, its calls are paused, or no copy of it was there to take them. It says nothing about what was asked.
func NotHandedOver(err error) bool {
	_, paused := errors.AsType[*PausedError](err)
	return paused || errors.Is(err, errUnavailable) || errors.Is(err, ErrSaturated) || errors.Is(err, errNeverRan)
}

// Postponed is how long work waits whose call was held back for now, by a pause, for want of room or
// by a throttle of the service: it is put off, and no attempt of it counts as failed (ADR 0351).
func Postponed(err error) (time.Duration, bool) {
	if paused, ok := errors.AsType[*PausedError](err); ok {
		return paused.Wait, true
	}
	if throttled, ok := errors.AsType[*ThrottledError](err); ok {
		return throttled.Wait, true
	}
	if errors.Is(err, ErrSaturated) {
		return busyWait, true
	}
	return 0, false
}

// pool is the workers of one queue, the zero pool what no worker makes: a request.
type pool struct {
	queue   string
	workers int
}

type poolKey struct{}

// InWorkers marks ctx as the work of one of the workers of queue, of which there are workers.
func InWorkers(ctx context.Context, queue string, workers int) context.Context {
	return context.WithValue(ctx, poolKey{}, pool{queue: queue, workers: workers})
}

type providerPool struct{ provider, queue string }

type accountKey struct {
	provider string
	identity [sha256.Size]byte
}

type admission struct {
	// share is the percent of a queue's workers one Provider takes.
	share int
	// perAccount is how many calls one account takes at once.
	perAccount int
	now        func() time.Time

	mu sync.Mutex
	// providers counts the calls of a pool to a Provider, which its share limits.
	providers map[providerPool]int
	accounts  map[accountKey]*account
	// swept is when the accounts with nothing left to remember were last dropped.
	swept time.Time
}

type account struct {
	calls, waiting int
	// answeredAt is when a send of the account was last answered, zero when none was. A timeout, an
	// unavailable service and a send with an unknown outcome are no answer, and neither is what
	// another operation hears: a service may answer a check and take every send without a word.
	answeredAt time.Time
	// freed is closed, and made again, when a call ends. Nil while no send waits for it.
	freed chan struct{}
}

func (c *account) answering(now time.Time) bool {
	return !c.answeredAt.IsZero() && now.Sub(c.answeredAt) < answeringWindow
}

// limit is how many calls to one Provider the pool makes at once.
func (a *admission) limit(of pool) int {
	if of == (pool{}) {
		return maxRequestsPerProvider
	}
	return max(1, of.workers*a.share/100)
}

// account is the state of key, made when there is none. a.mu is held.
func (a *admission) account(key accountKey) *account {
	if a.accounts == nil {
		a.providers = make(map[providerPool]int)
		a.accounts = make(map[accountKey]*account)
	}
	c := a.accounts[key]
	if c == nil {
		c = &account{}
		a.accounts[key] = c
	}
	return c
}

// place is what one call asks of the admission, and what it holds while it waits for it.
type place struct {
	admission *admission
	key       accountKey
	of        pool
	// whole says the pool works for nothing but such calls, so that no share of it is kept for others.
	whole bool
}

// full is whether the Provider's calls take all of the pool they may. a.mu is held.
func (p *place) full() bool {
	limit := p.admission.limit(p.of)
	if p.whole && p.of != (pool{}) {
		limit = p.of.workers
	}
	return p.admission.providers[providerPool{provider: p.key.provider, queue: p.of.queue}] >= limit
}

// take takes the place when the account has one free and the Provider's share has room. release
// gives it back, saying whether the service answered a send.
func (p *place) take() (release func(answered bool), ok bool) {
	a := p.admission
	a.mu.Lock()
	defer a.mu.Unlock()
	c := a.account(p.key)
	taken := providerPool{provider: p.key.provider, queue: p.of.queue}
	if c.calls >= a.perAccount || p.full() {
		return nil, false
	}
	a.providers[taken]++
	c.calls++
	return func(answered bool) { a.release(p.key, taken, answered) }, true
}

func (a *admission) release(key accountKey, taken providerPool, answered bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.uncount(taken)
	now := a.now()
	c := a.accounts[key]
	c.calls--
	if answered {
		c.answeredAt = now
	}
	if c.freed != nil {
		close(c.freed)
		c.freed = nil
	}
	if now.Sub(a.swept) >= answeringWindow {
		a.swept = now
		for other, of := range a.accounts {
			a.drop(other, of, now)
		}
	}
}

// drop forgets an account that holds no call and no waiting send, and is not answering.
func (a *admission) drop(key accountKey, c *account, now time.Time) {
	if c.calls == 0 && c.waiting == 0 && !c.answering(now) {
		delete(a.accounts, key)
	}
}

func (a *admission) uncount(of providerPool) {
	a.providers[of]--
	if a.providers[of] == 0 {
		delete(a.providers, of)
	}
}

// wait waits until the place may be free and says to ask for it again. It gives up when done is
// closed or expired fires, and when the send may not wait: the account is not answering, or has a
// call free and the share is full (ADR 0351).
func (p *place) wait(done <-chan struct{}, expired <-chan time.Time) bool {
	a := p.admission
	a.mu.Lock()
	c := a.account(p.key)
	now := a.now()
	if c.calls < a.perAccount {
		// A call ended since take, or the share is what refused it.
		full := p.full()
		a.mu.Unlock()
		return !full
	}
	if !c.answering(now) {
		a.mu.Unlock()
		return false
	}
	// The wait ends with the account's window, to be judged again.
	window := time.NewTimer(c.answeredAt.Add(answeringWindow).Sub(now))
	defer window.Stop()
	if c.freed == nil {
		c.freed = make(chan struct{})
	}
	freed := c.freed
	c.waiting++
	a.mu.Unlock()
	defer func() {
		a.mu.Lock()
		defer a.mu.Unlock()
		c.waiting--
	}()
	select {
	case <-freed:
	case <-window.C:
	case <-done:
		return false
	case <-expired:
		return false
	}
	return true
}

// call is one operation of a Provider handed to an executor. account is what the limit of calls at
// once counts by, and identity what the account's breaker does (identityOf), so that every operation of one
// account meets the same breaker.
type call struct {
	provider          string
	account, identity any
	// judge reads what the reply says about the service; nil is of an operation that reaches no
	// service, which no breaker holds back or counts.
	judge func(response any, err error) verdict
	// check is the check of an account, which the app makes before other operations.
	check bool
	// waits says a worker whose call finds no place at the account waits for one: a send.
	waits bool
	// timeout ends the call before the limit of its operation, 0 when that limit serves.
	timeout time.Duration
	// long says the operation may run far longer than any other, so it is no breaker's test call: every
	// other call of the Provider would wait for it.
	long bool
	// ownServer says each account of the Provider is a server of its customer's own, so that one that does
	// not answer says nothing of the others.
	ownServer bool
	// ownQueue says the queue of the call's worker holds nothing but such calls.
	ownQueue bool
}

// keyOf retains only the digest of an account, never logs it, and omits sender and message settings
// shared by the same account.
func keyOf(provider string, account any) (accountKey, error) {
	identity, err := json.Marshal(account)
	if err != nil {
		return accountKey{}, err
	}
	return accountKey{provider: provider, identity: sha256.Sum256(identity)}, nil
}

// guard is what every operation passes on its way to an executor.
type guard struct {
	admission admission
	breakers  breakers
}

func newGuard(now func() time.Time, share, perAccount int) guard {
	return guard{
		admission: admission{share: share, perAccount: perAccount, now: now},
		breakers:  breakers{now: now, circuits: make(map[accountKey]*circuit), openings: make(map[accountKey]uint64)},
	}
}

// execute is the one place an operation reaches an executor: past the breakers, then admitted. The
// executor's result after admission still determines whether a send was accepted, refused or
// unconfirmed.
func execute[Request, Response any](ctx context.Context, g *guard, c call, operation func(context.Context, *Request) (*Response, error), req *Request) (*Response, error) {
	admitted, release, err := g.admit(ctx, c)
	if err != nil {
		if paused, ok := errors.AsType[*PausedError](err); ok {
			if paused.Silent {
				heardOf(ctx).pause()
			} else {
				heardOf(ctx).miss()
			}
		}
		return nil, err
	}
	said := unknown
	// Deferred, so that a test call and the place are given back whatever ends the operation. The
	// breakers hear of the call first: a send that waited for the place then finds them as this call
	// left them.
	defer func() {
		if c.judge != nil {
			paused := g.breakers.done(context.WithoutCancel(ctx), admitted, said)
			heardOf(ctx).call(said, paused)
		}
		release(c.waits && said == answered)
	}()
	sent := &handover{}
	// The executor ends the call after the limit of its operation (integrations.SendTimeout and the others).
	callCtx := context.WithValue(ctx, handoverKey{}, sent)
	if c.timeout != 0 {
		var cancel context.CancelFunc
		callCtx, cancel = context.WithTimeout(callCtx, c.timeout)
		defer cancel()
	}
	response, err := operation(callCtx, req)
	// A caller's own cancellation or deadline says nothing about the service.
	if c.judge != nil && ctx.Err() == nil {
		said = c.judge(response, err)
		if said == failed && unreachedExecutor(response, err, sent) {
			said = unreached
		}
	}
	if neverRan(err, sent) {
		err = fmt.Errorf("%w: %w", errNeverRan, err)
	}
	return response, err
}

// admit passes c through the breakers and takes its place. A send of a worker that finds no place
// waits for one, placeWait at most, and passes the breakers again each time it asks: one that opened
// while it waited refuses it.
func (g *guard) admit(ctx context.Context, c call) (pass, func(bool), error) {
	var identity accountKey
	if c.judge != nil {
		var err error
		if identity, err = keyOf(c.provider, c.identity); err != nil {
			return pass{}, nil, err
		}
	}
	key, err := keyOf(c.provider, c.account)
	if err != nil {
		return pass{}, nil, err
	}
	// A call that reaches no service cannot hang a worker on it, and takes no share.
	var workers pool
	if c.judge != nil {
		workers, _ = ctx.Value(poolKey{}).(pool)
	}
	asked := &place{admission: &g.admission, key: key, of: workers, whole: c.ownQueue}
	var expired <-chan time.Time
	for {
		var admitted pass
		if c.judge != nil {
			if admitted, err = g.breakers.admit(ctx, identity, c.long); err != nil {
				return pass{}, nil, err
			}
			admitted.check, admitted.ownServer = c.check, c.ownServer
		}
		if release, ok := asked.take(); ok {
			return admitted, release, nil
		}
		if c.judge != nil {
			g.breakers.done(context.WithoutCancel(ctx), admitted, unknown)
		}
		// A request of a person or of the API is answered at once.
		if !c.waits || workers == (pool{}) {
			return pass{}, nil, ErrSaturated
		}
		if expired == nil {
			expired = time.After(placeWait)
		}
		if !asked.wait(ctx.Done(), expired) {
			return pass{}, nil, ErrSaturated
		}
	}
}
