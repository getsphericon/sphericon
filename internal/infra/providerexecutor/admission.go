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
	operationTimeout = 15 * time.Second
	// maxRequestsPerProvider is how many calls to a Provider the requests of a replica make at once.
	// Its workers are held to their share instead, so that background work never takes a request's room.
	maxRequestsPerProvider = 16
	maxCallsPerAccount     = 2
	// DefaultSharePercent is the share of a queue's workers one Provider takes (ADR 0351).
	DefaultSharePercent = 50
	// busyWait is how long work that found no room waits.
	busyWait = 30 * time.Second
)

// errSaturated is a local refusal before handoff, answered with DIAGNOSTIC_EXECUTOR_SATURATED. A provider
// throttle carries its own, longer backoff.
var errSaturated = errors.New("provider executor is busy")

// ErrThrottled is the Provider's service limiting how often it is asked: it says nothing else, so
// what waits for the answer is put off and spends no attempt (ADR 0351).
var ErrThrottled = errors.New("the provider limits how often it is asked")

// Busy is whether an issue says the service cannot answer now, unavailable or throttling.
func Busy(issue integrationv1.CheckIssue) bool {
	return issue == integrationv1.CheckIssue_CHECK_ISSUE_TEMPORARILY_UNAVAILABLE || issue == integrationv1.CheckIssue_CHECK_ISSUE_THROTTLED
}

// Throttle is failure, the caller's word for an answer it did not get, marked as ErrThrottled when
// the issue of the answer says so.
func Throttle(issue integrationv1.CheckIssue, failure error) error {
	if issue == integrationv1.CheckIssue_CHECK_ISSUE_THROTTLED {
		return errors.Join(failure, ErrThrottled)
	}
	return failure
}

// NotHandedOver is whether a call reached no executor: the selected one cannot run the Provider now,
// is busy, its calls are paused, or no copy of it was there to take them. It says nothing about what was asked.
func NotHandedOver(err error) bool {
	_, paused := errors.AsType[*PausedError](err)
	return paused || errors.Is(err, errUnavailable) || errors.Is(err, errSaturated) || errors.Is(err, errNeverSent)
}

// Postponed is how long work waits whose call was held back for now, by a pause, for want of room or
// by a throttle of the service: it is put off, and no attempt of it counts as failed (ADR 0351).
func Postponed(err error) (time.Duration, bool) {
	if paused, ok := errors.AsType[*PausedError](err); ok {
		return paused.Wait, true
	}
	if errors.Is(err, errSaturated) || errors.Is(err, ErrThrottled) {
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

	mu        sync.Mutex
	providers map[providerPool]int
	accounts  map[accountKey]int
}

// limit is how many calls to one Provider the pool makes at once.
func (a *admission) limit(of pool) int {
	if of == (pool{}) {
		return maxRequestsPerProvider
	}
	return max(1, of.workers*a.share/100)
}

func (a *admission) acquire(key accountKey, of pool) (func(), bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	taken := providerPool{provider: key.provider, queue: of.queue}
	if a.providers[taken] >= a.limit(of) || a.accounts[key] >= a.perAccount {
		return nil, false
	}
	if a.providers == nil {
		a.providers = make(map[providerPool]int)
		a.accounts = make(map[accountKey]int)
	}
	a.providers[taken]++
	a.accounts[key]++
	return func() {
		a.mu.Lock()
		defer a.mu.Unlock()
		a.providers[taken]--
		if a.providers[taken] == 0 {
			delete(a.providers, taken)
		}
		a.accounts[key]--
		if a.accounts[key] == 0 {
			delete(a.accounts, key)
		}
	}, true
}

// call is one operation of a Provider handed to an executor. account is what the limit of calls at
// once counts by, and identity what the account's breaker does: its credentials where the request
// carries them, so that every operation of one account meets the same breaker.
type call struct {
	provider          string
	account, identity any
	// judge reads what the reply says about the service; nil is of an operation that reaches no
	// service, which no breaker holds back or counts.
	judge func(response any, err error) verdict
	// check is the check of an account, which the app makes before other operations.
	check bool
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
		admission: admission{share: share, perAccount: perAccount},
		breakers:  breakers{now: now, circuits: make(map[accountKey]*circuit), openings: make(map[accountKey]uint64)},
	}
}

// execute is the one place an operation reaches an executor: past the breakers, then admitted without
// waiting in a worker. The executor's result after admission still determines whether a send was
// accepted, refused or unconfirmed.
func execute[Request, Response any](ctx context.Context, g *guard, c call, operation func(context.Context, *Request) (*Response, error), req *Request) (*Response, error) {
	var admitted pass
	said := unknown
	if c.judge != nil {
		key, err := keyOf(c.provider, c.identity)
		if err != nil {
			return nil, err
		}
		if admitted, err = g.breakers.admit(ctx, key); err != nil {
			return nil, err
		}
		admitted.check = c.check
		// Deferred, so that a test call is given back whatever ends the operation.
		defer func() { g.breakers.done(context.WithoutCancel(ctx), admitted, said) }()
	}
	key, err := keyOf(c.provider, c.account)
	if err != nil {
		return nil, err
	}
	// A call that reaches no service cannot hang a worker on it, and takes no share.
	var workers pool
	if c.judge != nil {
		workers, _ = ctx.Value(poolKey{}).(pool)
	}
	release, ok := g.admission.acquire(key, workers)
	if !ok {
		return nil, errSaturated
	}
	defer release()
	sent := &handover{}
	callCtx, cancel := context.WithTimeout(context.WithValue(ctx, handoverKey{}, sent), operationTimeout)
	defer cancel()
	response, err := operation(callCtx, req)
	// A caller's own cancellation or deadline says nothing about the service.
	if c.judge != nil && ctx.Err() == nil {
		said = c.judge(response, err)
	}
	if err != nil && sent.neverSent() {
		err = fmt.Errorf("%w: %w", errNeverSent, err)
	}
	return response, err
}
