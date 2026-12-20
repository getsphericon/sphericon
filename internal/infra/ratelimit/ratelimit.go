// Package ratelimit is the in-binary request limiter (ADR 0025). Flood limits are
// in-memory sliding windows (go-chi/httprate); a limit of 0 disables its policy.
//
// Seams for the other slices:
//   - NewPolicy builds one named limiter; Policy.Allow checks a key and, on a
//     rejection, answers the 429 itself (headers, problem body, metric, log);
//   - Rejected is the policy-named metric + warn log for callers that render the
//     429 their own way (e.g. a typed error from an ogen security handler);
//   - WriteProblem renders the 429 body;
//   - Exchange is the request's writer and request, carried in the context by
//     Middleware, for code that only receives a ctx (the ogen security handlers):
//     it charges the Workspace budget and the failed-authentication limit and
//     reports a *LimitedError that the error handler renders with WriteProblem.
package ratelimit

import (
	"context"
	"encoding/json"
	"log/slog"
	"math"
	"net/http"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/go-chi/httprate"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/internal/kernel/clientip"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// Policy names. They are the `policy` label of ratelimit_rejected_total, so they
// must stay a small bounded set.
const (
	PolicyHuman = "human"
	// PolicyTestSend is the cap on Test sends from the System sender (ADR 0041).
	PolicyTestSend = "test-send"
	// PolicyConfirmation is the cap on the confirmation emails of a Destination (ADR 0013).
	PolicyConfirmation = "confirmation"
	// PolicyVerificationAddress is the shared Sign-up and resend schedule (ADR 0223).
	PolicyVerificationAddress = "verification-address"
	PolicyAPIBurst            = "api-burst"
	PolicyAPI                 = "api"
	PolicyFailedAuth          = "failed-auth"
	// PolicyTracking is the recording guard of opens and clicks. It never refuses.
	PolicyTracking = "tracking"
	// PolicyLoginAccount is the per-account login delay, PolicyLoginIP the per-IP cap
	// on login requests.
	PolicyLoginAccount = "login-account"
	PolicyLoginIP      = "login-ip"
	// PolicyCollect is the /collect budget per Workspace, PolicyCollectIP the one per
	// client IP.
	PolicyCollect   = "collect"
	PolicyCollectIP = "collect-ip"
	// PolicyEventSource is the budget of the Event sources per Workspace (ADR 0236).
	PolicyEventSource = "event-source"
	// PolicyForgotIP is the per-IP cap on forgot-password requests.
	PolicyForgotIP = "forgot-password-ip"
	// PolicySignup is the per-IP cap on Sign-up requests (ADR 0237).
	PolicySignup = "signup"
	// PolicyService is the budget of the internal listener's service endpoints per
	// Service credential.
	PolicyService = "service"
)

const (
	window      = time.Minute
	burstWindow = time.Second
)

// Policy is one named limiter. The zero value and nil allow everything, which is
// what a disabled (0) limit builds.
type Policy struct {
	name   string
	limit  int
	window time.Duration
	rl     *httprate.RateLimiter
}

// LimitedError is a rejection by a Policy. The 429 headers are already on the
// response writer and the rejection is counted and logged; whoever receives it
// only has to render the body with WriteProblem.
type LimitedError struct{ Policy string }

func (e *LimitedError) Error() string { return "rate limit exceeded: " + e.Policy }

// NewPolicy builds a limiter of limit requests per window. It returns nil when
// limit is not positive (disabled).
func NewPolicy(name string, limit int, window time.Duration) *Policy {
	if limit <= 0 {
		return nil
	}
	return &Policy{name: name, limit: limit, window: window, rl: httprate.NewRateLimiter(limit, window)}
}

// Allow counts one request against key and reports whether it may proceed. On a
// rejection it has already answered 429 (RateLimit, RateLimit-Policy and Retry-After
// headers, problem body), counted and logged it, and the caller must stop.
func (p *Policy) Allow(w http.ResponseWriter, r *http.Request, key string) bool {
	if p.Reject(w, r, key) == nil {
		return true
	}
	WriteProblem(r.Context(), w)
	return false
}

// Reject counts one request against key like Allow but leaves the response to the
// caller: it returns a *LimitedError (headers set, rejection counted and logged)
// when the budget is spent and nil otherwise. The policy's RateLimit and
// RateLimit-Policy items are set on w either way, so they reach the successful
// response too.
func (p *Policy) Reject(w http.ResponseWriter, r *http.Request, key string) error {
	if p == nil {
		return nil
	}
	limited := p.rl.OnLimit(w, r, key)
	p.report(w.Header(), time.Now())
	if !limited {
		return nil
	}
	Rejected(r.Context(), p.name)
	return &LimitedError{Policy: p.name}
}

// report moves the count httprate wrote in its X-RateLimit-* headers into the policy's items
// of the IETF RateLimit and RateLimit-Policy headers (ADR 0222): the quota left and the seconds
// until the window resets. httprate cannot write that format itself, so its headers are read and
// removed here, and no X-RateLimit-* header leaves the server.
//
// Temporary (review rule 3, a workaround of a library): httprate can rename its headers but not
// write the draft's structured fields. It goes when go-chi/httprate writes them (to propose upstream,
// next to its ResponseHeaders option); until then the one place is here.
func (p *Policy) report(h http.Header, now time.Time) {
	available, err := strconv.Atoi(h.Get(httprateRemaining))
	if err != nil {
		available = 0
	}
	reset, err := strconv.ParseInt(h.Get(httprateReset), 10, 64)
	if err != nil {
		reset = now.Add(p.window).Unix()
	}
	for _, name := range []string{httprateLimit, httprateRemaining, httprateReset, httprateIncrement} {
		h.Del(name)
	}
	setItems(h, p.name, p.limit, p.window, max(available, 0), time.Duration(max(reset-now.Unix(), 0))*time.Second)
}

// The headers httprate writes, which report turns into RateLimit and RateLimit-Policy, in Go's
// canonical form.
const (
	httprateLimit     = "X-Ratelimit-Limit"
	httprateRemaining = "X-Ratelimit-Remaining"
	httprateReset     = "X-Ratelimit-Reset"
	httprateIncrement = "X-Ratelimit-Increment"
)

// setItems sets policy's items of the RateLimit-Policy header (its quota of limit per window, the
// window left out when it is 0) and of the RateLimit header (available left, resetting in reset),
// as draft-ietf-httpapi-ratelimit-headers writes them: `"api";q=600;w=60` and `"api";a=599;w=42`.
// A request several policies count (the Workspace's burst and steady windows) gets one item per
// policy in each header; an item of the same policy already there is replaced.
func setItems(h http.Header, policy string, limit int, window time.Duration, available int, reset time.Duration) {
	name := strconv.Quote(policy)
	quota := name + ";q=" + strconv.Itoa(limit)
	if window > 0 {
		quota += ";w=" + strconv.Itoa(seconds(window))
	}
	setItem(h, "RateLimit-Policy", name, quota)
	setItem(h, "RateLimit", name, name+";a="+strconv.Itoa(available)+";w="+strconv.Itoa(seconds(reset)))
}

// setItem puts item, the list member of the policy quoted as name, into the list header field,
// in place of a member of the same policy.
func setItem(h http.Header, field, name, item string) {
	var items []string
	if current := h.Get(field); current != "" {
		for member := range strings.SplitSeq(current, ", ") {
			if !strings.HasPrefix(member, name+";") {
				items = append(items, member)
			}
		}
	}
	h.Set(field, strings.Join(append(items, item), ", "))
}

// seconds is d in whole seconds, rounded up.
func seconds(d time.Duration) int {
	return int(math.Ceil(d.Seconds()))
}

// Blocked reports, without counting, whether key has already spent its budget. It
// answers like Reject (429 headers, counted, logged), for limits that count only
// some outcomes (failed authentications) and must refuse before the work is done.
func (p *Policy) Blocked(w http.ResponseWriter, r *http.Request, key string) error {
	if p == nil {
		return nil
	}
	ok, rate, err := p.rl.Status(key)
	if err == nil && ok && rate < float64(p.limit) {
		return nil
	}
	return refuse(r.Context(), w.Header(), p.name, p.limit, p.window, p.window)
}

// recordingPolicy is a limiter for a recording guard: the caller keeps serving the response and
// only skips a side effect once the budget is spent (tracking never refuses a recipient, ADR
// 0025). It never touches the response, so it has no Allow. The zero value and nil record
// everything, which is what a disabled (0) limit builds.
type recordingPolicy struct {
	name string
	rl   *httprate.RateLimiter
}

// newRecordingPolicy builds a recording guard of limit requests per window, nil when limit is not
// positive. Its limiter writes no header (httprate skips a header whose name is empty) and answers nothing on a counter error, which counts as exceeded.
func newRecordingPolicy(name string, limit int, window time.Duration) *recordingPolicy {
	if limit <= 0 {
		return nil
	}
	return &recordingPolicy{name: name, rl: httprate.NewRateLimiter(limit, window,
		httprate.WithResponseHeaders(httprate.ResponseHeaders{}),
		httprate.WithErrorHandler(func(http.ResponseWriter, *http.Request, error) {}),
	)}
}

// Exceeded counts one request against key and reports whether the budget is spent. An exceeded
// request is counted and logged.
func (p *recordingPolicy) Exceeded(r *http.Request, key string) bool {
	// The limiter writes no header and no error response, so it is handed no writer.
	if p == nil || !p.rl.OnLimit(nil, r, key) {
		return false
	}
	Rejected(r.Context(), p.name)
	return true
}

// Rejected records one rejection under policy: ratelimit_rejected_total{policy} and
// a warn log. It carries the policy and the client address only, never an email or
// a path (paths hold tokens).
func Rejected(ctx context.Context, policy string) {
	counter, err := otel.Meter("sphericon/ratelimit").Int64Counter("ratelimit_rejected",
		metric.WithDescription("Requests refused by a rate limit, by policy."))
	if err == nil {
		counter.Add(ctx, 1, metric.WithAttributes(attribute.String("policy", policy)))
	}
	slog.WarnContext(ctx, "rate limit exceeded", "policy", policy, "ip", clientip.FromContext(ctx))
}

// WriteProblem renders the RFC 9457 429 body, with the catalog's `rate_limited` as its code. Headers already on w (Retry-After,
// RateLimit, RateLimit-Policy, CORS) are kept; the Retry-After seconds are repeated in the body
// as retryAfter, so a client that only sees the body can show the wait.
func WriteProblem(ctx context.Context, w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(http.StatusTooManyRequests)
	body := map[string]any{
		"code":   validation.CodeRateLimited,
		"status": http.StatusTooManyRequests,
		"title":  http.StatusText(http.StatusTooManyRequests),
		"detail": "rate limit exceeded, retry later",
	}
	if secs, err := strconv.Atoi(w.Header().Get("Retry-After")); err == nil {
		body["retryAfter"] = secs
	}
	if err := json.NewEncoder(w).Encode(body); err != nil {
		slog.WarnContext(ctx, "write json response", "error", err)
	}
}

// Limiter holds every policy built from the configured limits.
type Limiter struct {
	human       *Policy
	apiBurst    *Policy
	api         *Policy
	failedAuth  *Policy
	tracking    *recordingPolicy
	loginIP     *Policy
	collect     *Policy
	collectIP   *Policy
	eventSource *Policy
	service     *Policy
	forgotIP    *Policy
	signupIP    *Policy
}

// New builds the policies from limits.
func New(limits config.RateLimits) *Limiter {
	return &Limiter{
		human:       NewPolicy(PolicyHuman, limits.Human, window),
		apiBurst:    NewPolicy(PolicyAPIBurst, limits.APIBurst, burstWindow),
		api:         NewPolicy(PolicyAPI, limits.APIPerMinute, window),
		failedAuth:  NewPolicy(PolicyFailedAuth, limits.FailedAuth, window),
		tracking:    newRecordingPolicy(PolicyTracking, limits.Tracking, window),
		loginIP:     NewPolicy(PolicyLoginIP, limits.LoginIP, window),
		collect:     NewPolicy(PolicyCollect, limits.Collect, window),
		collectIP:   NewPolicy(PolicyCollectIP, limits.CollectIP, window),
		eventSource: NewPolicy(PolicyEventSource, limits.EventSource, window),
		service:     NewPolicy(PolicyService, limits.ServicePerMinute, window),
		forgotIP:    NewPolicy(PolicyForgotIP, limits.ForgotIP, time.Hour),
		signupIP:    NewPolicy(PolicySignup, limits.SignupIP, time.Hour),
	}
}

// Exchange is one HTTP request's writer and request, carried in the context by
// Middleware so that code which receives only a ctx (the ogen security handlers,
// where the Workspace first becomes known) can apply the limiter. Its methods are
// safe on a nil Exchange (a ctx without Middleware), where they allow everything.
type Exchange struct {
	w       http.ResponseWriter
	r       *http.Request
	limiter *Limiter
	charged atomic.Bool
}

type exchangeKey struct{}

// FromContext returns the request's Exchange, nil outside Middleware.
func FromContext(ctx context.Context) *Exchange {
	e, _ := ctx.Value(exchangeKey{}).(*Exchange)
	return e
}

// ChargeWorkspace counts the request against the Workspace budget, the burst and
// steady windows stacked. It charges at most once per HTTP request however many
// times the request is authenticated (/mcp authenticates its call again when it
// dispatches in-process to /api), so /api and /mcp draw one budget at one request
// each. Its RateLimit headers land on the shared writer and so on the
// successful response.
func (e *Exchange) ChargeWorkspace(workspaceID int64) error {
	if !e.chargeOnce() {
		return nil
	}
	key := strconv.FormatInt(workspaceID, 10)
	if err := e.limiter.apiBurst.Reject(e.w, e.r, key); err != nil {
		return err
	}
	return e.limiter.api.Reject(e.w, e.r, key)
}

// ChargeCollect counts the request against the Workspace's /collect budget, a
// budget of its own apart from /api and /mcp. Like ChargeWorkspace it charges at
// most once per HTTP request.
func (e *Exchange) ChargeCollect(workspaceID int64) error {
	if !e.chargeOnce() {
		return nil
	}
	return e.limiter.collect.Reject(e.w, e.r, strconv.FormatInt(workspaceID, 10))
}

// ChargeEventSource counts the request against the Workspace's budget of the Event sources (ADR
// 0236), a budget of its own apart from /api, /mcp and /collect. Like the other charges it counts at
// most once per HTTP request.
func (e *Exchange) ChargeEventSource(workspaceID int64) error {
	if !e.chargeOnce() {
		return nil
	}
	return e.limiter.eventSource.Reject(e.w, e.r, strconv.FormatInt(workspaceID, 10))
}

// ChargeService counts the request against the Service credential's budget. Like the
// other charges it counts at most once per HTTP request.
func (e *Exchange) ChargeService(credentialID int64) error {
	if !e.chargeOnce() {
		return nil
	}
	return e.limiter.service.Reject(e.w, e.r, strconv.FormatInt(credentialID, 10))
}

// chargeOnce reports whether this is the request's first charge: an Exchange charges at most once
// per HTTP request, and a nil one never.
func (e *Exchange) chargeOnce() bool {
	return e != nil && e.charged.CompareAndSwap(false, true)
}

// AuthBlocked refuses before a credential is even checked when the client address
// has already spent its failed-authentication budget, so guessing cannot continue
// past the limit.
func (e *Exchange) AuthBlocked(ctx context.Context) error {
	if e == nil {
		return nil
	}
	return e.limiter.failedAuth.Blocked(e.w, e.r, ipOf(ctx))
}

// AuthFailed counts one failed authentication against the client address. Only
// failures are counted, so legitimate traffic never spends this budget.
func (e *Exchange) AuthFailed(ctx context.Context) error {
	if e == nil {
		return nil
	}
	return e.limiter.failedAuth.Reject(e.w, e.r, ipOf(ctx))
}

// Refusal is a request a budget turned away: how long until a slot frees and the size of
// the budget that was spent. The zero Refusal means nothing was refused.
type Refusal struct {
	Wait  time.Duration
	Limit int
}

// WaitError is a request a budget of a module turned away (the Test sends from the System sender,
// ADR 0041): the module decides it and returns it as its refusal, and the server's error handler
// answers it as any rate limit, 429 with Retry-After, RateLimit and RateLimit-Policy, counted
// under Policy (Exchange.Delay). At is when it was refused, on the module's clock.
type WaitError struct {
	Refusal

	Policy string
	At     time.Time
}

func (e *WaitError) Error() string {
	return "rate limit exceeded: " + e.Policy + ", retry in " + e.Wait.String()
}

// Delay refuses a request that must wait out a delay rather than a window budget
// (the per-account login delay, ADR 0025): the caller may retry `wait` from now.
// limit is the quota reported in RateLimit-Policy; the quota available is always 0. Like
// the other rejections it sets the 429 headers on the shared writer, counts and logs
// the rejection under policy, and returns the *LimitedError the error handler
// renders.
func (e *Exchange) Delay(ctx context.Context, policy string, limit int, wait time.Duration) error {
	h := http.Header{}
	if e != nil {
		h = e.w.Header()
	}
	return refuse(ctx, h, policy, limit, 0, wait)
}

// refuse answers a request refused under policy: the 429 headers on h (the client may retry wait
// from now, of a quota of limit per window, 0 when the policy has no fixed window), the rejection
// counted and logged, and the *LimitedError the error handler renders.
func refuse(ctx context.Context, h http.Header, policy string, limit int, window, wait time.Duration) error {
	h.Set("Retry-After", strconv.Itoa(seconds(wait)))
	setItems(h, policy, limit, window, 0, wait)
	Rejected(ctx, policy)
	return &LimitedError{Policy: policy}
}

func ipOf(ctx context.Context) string {
	return httprate.CanonicalizeIP(clientip.FromContext(ctx))
}

// RecordsTracking reports whether the engagement of this request may be recorded:
// false once the client IP spent the tracking guard. The caller must still serve the
// pixel or the redirect; only the recording is skipped.
func (l *Limiter) RecordsTracking(r *http.Request) bool {
	return !l.tracking.Exceeded(r, ipOf(r.Context()))
}

// Middleware applies the policy of the request's route. It sits after the client
// address middleware (the key is clientip, never a raw header) and before timeout.
// No policy matches the operational endpoints (probes, metrics, provider hooks).
func (l *Limiter) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := context.WithValue(r.Context(), exchangeKey{}, &Exchange{w: w, r: r, limiter: l})
		r = r.WithContext(ctx)
		ip := ipOf(ctx)
		limit, route := limitedRoute(r)
		switch limit {
		case RouteLimitForgotPassword:
			if !l.forgotIP.Allow(w, r, ip) {
				return
			}
		case RouteLimitSignup:
			if !l.signupIP.Allow(w, r, ip) {
				return
			}
		case RouteLimitLogin:
			// The per-IP login cap spans accounts (password spraying) and every login step; the
			// per-account delay follows in the operations, which know the address.
			if !l.loginIP.Allow(w, r, "login|"+ip) {
				return
			}
		case RouteLimitHuman:
			// One bucket per IP and route.
			if !l.human.Allow(w, r, ip+"|"+route) {
				return
			}
		}
		// The per-IP /collect budget needs no credential, so it is applied up front (CORS has
		// already answered preflights); the Workspace budget follows the collect key in the
		// security handler.
		if collectBudgetPath(r.URL.Path) && !l.collectIP.Allow(w, r, ip) {
			return
		}
		next.ServeHTTP(w, r)
	})
}

func collectBudgetPath(path string) bool {
	return strings.HasPrefix(path, paths.Collect+"/") || path == "/forms/challenge" || path == "/forms/submissions"
}

// RouteLimit is how the server limits an operation per client address, as the contract's
// `@rateLimited` names it.
type RouteLimit string

// The policies of `@rateLimited`.
const (
	// RouteLimitLogin is one budget every step of a login shares, on /site and /staff.
	RouteLimitLogin RouteLimit = "login"
	// RouteLimitForgotPassword is the budget of the password reset requests.
	RouteLimitForgotPassword RouteLimit = "forgot_password"
	// RouteLimitSignup is the per-IP hourly budget of Sign-up.
	RouteLimitSignup RouteLimit = "signup"
	// RouteLimitHuman is a budget of its own for each public form a person submits.
	RouteLimitHuman RouteLimit = "human"
)

// limits routes a request to the policy of its operation: the patterns of siteLimits and
// staffLimits, generated from the contract.
var limits = func() *http.ServeMux {
	mux := http.NewServeMux()
	for _, table := range []map[string]RouteLimit{siteLimits, staffLimits} {
		for pattern := range table {
			mux.Handle(pattern, http.NotFoundHandler())
		}
	}
	return mux
}()

// limitedRoute is the limit of the request's operation and the pattern that names it, or "" when
// the contract limits none.
func limitedRoute(r *http.Request) (limit RouteLimit, pattern string) {
	_, pattern = limits.Handler(r)
	limit, ok := siteLimits[pattern]
	if !ok {
		limit = staffLimits[pattern]
	}
	return limit, pattern
}
