package providerexecutor

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
)

// The circuit breakers are the app's own code (ADR 0351). No maintained library meets all of:
// sony/gobreaker has a pause of one length and no clock to set; failsafe-go has no clock to set and
// cannot give back a test call whose caller cancelled; the others are unmaintained.

const (
	// seriesLimit is how many failures in a row pause the calls.
	seriesLimit = 5
	// accountShare is how many failures of one account the series of its Provider counts, so that one
	// account cannot pause its Provider.
	accountShare = 3
	// firstPause doubles with every failed test call, up to longestPause.
	firstPause   = 30 * time.Second
	longestPause = 5 * time.Minute
	// testWait is how long a call refused behind a running test call is told to wait.
	testWait = 10 * time.Second
)

// PausedError refuses a call a breaker holds back: it reached no executor, and Wait is how long
// until a call is tried again.
type PausedError struct {
	Wait time.Duration
	// Silent says the pause is for a service that did not answer, not for an executor that could not
	// be reached.
	Silent bool
}

func (*PausedError) Error() string { return "calls to the provider are paused" }

// verdict is what a call said about the service.
type verdict int

const (
	// unknown says nothing: the caller cancelled, or the answer never came from the service.
	unknown verdict = iota
	answered
	// failed is a service that did not answer.
	failed
	// unreached is an executor that could not be reached: a failure to a breaker, and no silence of
	// the service.
	unreached
)

// circuit is one breaker with a series of failures or a pause; one with neither is not kept.
type circuit struct {
	// byAccount is what each account added to the series, at most share.
	byAccount map[accountKey]int
	failures  int
	// beyondChecks says the series holds a failure of an operation other than a check.
	beyondChecks bool
	// pause is the length of the running pause, zero while calls pass.
	pause   time.Duration
	until   time.Time
	testing bool
	// silent says the failure that last opened the breaker was the service's own silence.
	silent bool
}

// scope is which breaker: the Provider's, whose key names no account, or an account's.
type scope string

const (
	providerScope scope = "provider"
	accountScope  scope = "account"
)

type breakers struct {
	now func() time.Time

	mu       sync.Mutex
	circuits map[accountKey]*circuit
	// openings counts how often each circuit has paused: a call admitted before a pause says nothing
	// about what followed it.
	openings map[accountKey]uint64
}

// ticket is one breaker's admission of a call.
type ticket struct {
	key      accountKey
	test     bool
	openings uint64
}

// pass is what admitted a call holds until it says how it went.
type pass struct {
	account, provider ticket
	// check is a check of the account.
	check bool
	// ownServer is a call to a server of the account's own (call.ownServer).
	ownServer bool
}

// admit lets a call through both breakers, the account's first: an account that is paused takes
// no test call of its Provider. A long call is no test call.
func (b *breakers) admit(ctx context.Context, key accountKey, long bool) (pass, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	account, wait := b.enter(key, long)
	paused := key
	if wait == 0 {
		var provider ticket
		paused = accountKey{provider: key.provider}
		if provider, wait = b.enter(paused, long); wait == 0 {
			return pass{account: account, provider: provider}, nil
		}
		b.leave(account)
	}
	count(ctx, "provider.breaker.deferred", "Calls to a Provider held back by a breaker.", attribute.String("provider", key.provider))
	return pass{}, &PausedError{Wait: wait, Silent: b.circuits[paused].silent}
}

// enter admits a call past one breaker, or answers how long it waits.
func (b *breakers) enter(key accountKey, long bool) (ticket, time.Duration) {
	t := ticket{key: key, openings: b.openings[key]}
	c := b.circuits[key]
	if c == nil || c.pause == 0 {
		return t, 0
	}
	if wait := c.until.Sub(b.now()); wait > 0 {
		return t, wait
	}
	if c.testing || long {
		return t, testWait
	}
	c.testing, t.test = true, true
	return t, 0
}

// leave gives back a test call that said nothing, so that the next call is the test.
func (b *breakers) leave(t ticket) {
	if c := b.circuits[t.key]; t.test && c != nil {
		c.testing = false
	}
}

// done records how an admitted call went, and says whether the account's calls are now paused for a
// service that did not answer.
func (b *breakers) done(ctx context.Context, p pass, v verdict) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.record(ctx, p.account, p, accountScope, v)
	of := v
	if p.ownServer && v == failed {
		// The silence is of the customer's server. An executor that cannot be reached is still everybody's.
		of = unknown
	}
	b.record(ctx, p.provider, p, providerScope, of)
	return b.silenced(p.account.key) || b.silenced(p.provider.key)
}

func (b *breakers) silenced(key accountKey) bool {
	c := b.circuits[key]
	return c != nil && c.pause != 0 && c.silent
}

func (b *breakers) record(ctx context.Context, t ticket, p pass, of scope, v verdict) {
	account, c := p.account.key, b.circuits[t.key]
	// A call admitted before the latest pause, and one that was let through before it but
	// is not its test, say nothing about the service now.
	if t.openings != b.openings[t.key] || c != nil && c.pause != 0 && !t.test {
		return
	}
	switch v {
	case unknown:
		b.leave(t)
	case answered:
		// A check comes before the reads of a stream: one that answers says nothing of reads that
		// fail. An answered test call still ends the pause.
		if c != nil && c.pause == 0 && p.check && c.beyondChecks {
			return
		}
		if c != nil && c.pause != 0 {
			slog.InfoContext(ctx, "calls to the provider resumed", "provider", t.key.provider, "scope", of)
		}
		delete(b.circuits, t.key)
	case failed, unreached:
		if c == nil {
			c = &circuit{byAccount: make(map[accountKey]int)}
			b.circuits[t.key] = c
		}
		if c.pause != 0 {
			c.testing = false
			c.silent = v == failed
			b.open(t.key, c, min(2*c.pause, longestPause))
			return
		}
		share := seriesLimit
		if of == providerScope {
			share = accountShare
		}
		c.beyondChecks = c.beyondChecks || !p.check
		if c.byAccount[account] < share {
			c.byAccount[account]++
			c.failures++
		}
		if c.failures >= seriesLimit {
			c.silent = v == failed
			b.open(t.key, c, firstPause)
			slog.WarnContext(ctx, "calls to the provider are paused after repeated failures", "provider", t.key.provider, "scope", of)
			count(ctx, "provider.breaker.openings", "Times a breaker paused the calls to a Provider.",
				attribute.String("provider", t.key.provider), attribute.String("scope", string(of)))
		}
	}
}

func (b *breakers) open(key accountKey, c *circuit, pause time.Duration) {
	c.pause, c.until = pause, b.now().Add(pause)
	b.openings[key]++
}

// count adds one to a counter whose labels name no account (ADR 0018).
func count(ctx context.Context, name, description string, labels ...attribute.KeyValue) {
	counter, err := otel.Meter("github.com/getsphericon/sphericon/internal/providerexecutor").Int64Counter(name, metric.WithDescription(description))
	if err != nil {
		otel.Handle(err)
		return
	}
	counter.Add(ctx, 1, metric.WithAttributes(labels...))
}
