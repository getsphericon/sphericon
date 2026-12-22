package providerexecutor

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"sync"
	"time"
)

const (
	operationTimeout    = 15 * time.Second
	maxCallsPerProvider = 16
	maxCallsPerAccount  = 2
)

// errSaturated is a local refusal before handoff, answered with DIAGNOSTIC_EXECUTOR_SATURATED. A provider
// throttle carries its own, longer backoff.
var errSaturated = errors.New("provider executor is busy")

// NotHandedOver is whether a call reached no executor: the selected one cannot run the Provider now,
// is busy, or its calls are paused. It says nothing about what was asked.
func NotHandedOver(err error) bool {
	_, paused := errors.AsType[*PausedError](err)
	return paused || errors.Is(err, errUnavailable) || errors.Is(err, errSaturated)
}

type accountKey struct {
	provider string
	identity [sha256.Size]byte
}

type admission struct {
	mu        sync.Mutex
	providers map[string]int
	accounts  map[accountKey]int
}

func (a *admission) acquire(key accountKey) (func(), bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.providers[key.provider] >= maxCallsPerProvider || a.accounts[key] >= maxCallsPerAccount {
		return nil, false
	}
	if a.providers == nil {
		a.providers = make(map[string]int)
		a.accounts = make(map[accountKey]int)
	}
	a.providers[key.provider]++
	a.accounts[key]++
	return func() {
		a.mu.Lock()
		defer a.mu.Unlock()
		a.providers[key.provider]--
		if a.providers[key.provider] == 0 {
			delete(a.providers, key.provider)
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

// execute is the one place an operation reaches an executor: past the breakers, then admitted without
// waiting in a worker. The executor's result after admission still determines whether a send was
// accepted, refused or unconfirmed.
func execute[Request, Response any](ctx context.Context, r *Router, c call, operation func(context.Context, *Request) (*Response, error), req *Request) (*Response, error) {
	var admitted pass
	said := unknown
	if c.judge != nil {
		key, err := keyOf(c.provider, c.identity)
		if err != nil {
			return nil, err
		}
		if admitted, err = r.breakers.admit(ctx, key); err != nil {
			return nil, err
		}
		// Deferred, so that a test call is given back whatever ends the operation.
		defer func() { r.breakers.done(context.WithoutCancel(ctx), admitted, said) }()
	}
	key, err := keyOf(c.provider, c.account)
	if err != nil {
		return nil, err
	}
	release, ok := r.admission.acquire(key)
	if !ok {
		return nil, errSaturated
	}
	defer release()
	callCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	response, err := operation(callCtx, req)
	// A caller's own cancellation or deadline says nothing about the service.
	if c.judge != nil && ctx.Err() == nil {
		said = c.judge(response, err)
	}
	return response, err
}
