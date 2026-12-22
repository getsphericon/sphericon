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
// or is busy. It says nothing about what was asked.
func NotHandedOver(err error) bool {
	return errors.Is(err, errUnavailable) || errors.Is(err, errSaturated)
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

// execute admits operations without waiting in a worker. The executor's result after admission
// still determines whether a send was accepted, refused or unconfirmed.
func execute[Request, Response any](ctx context.Context, a *admission, provider string, account any, operation func(context.Context, *Request) (*Response, error), req *Request) (*Response, error) {
	// Current callers provide only account ID strings or credential maps. Retain only their
	// digest, never log it, and omit sender and message settings shared by the same account.
	identity, err := json.Marshal(account)
	if err != nil {
		return nil, err
	}
	release, ok := a.acquire(accountKey{provider: provider, identity: sha256.Sum256(identity)})
	if !ok {
		return nil, errSaturated
	}
	defer release()
	callCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	return operation(callCtx, req)
}
