package testhelper

import (
	"crypto/rand"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/internal/app"
	"github.com/getsphericon/sphericon/internal/kernel/cleanup"
)

const (
	keySuccess    = "success"
	keyErrorCodes = "error-codes"
)

// TurnstileQuestion is one request the Instance made to the fake `siteverify`.
type TurnstileQuestion struct {
	Secret, Response, RemoteIP, IdempotencyKey string
}

// FakeTurnstile is an httptest Cloudflare `siteverify` the bot check is pointed at (WithTurnstile).
// A token it issued (Pass, PassOnHost) is accepted once, for the action and host it was made for;
// any other token is refused like Cloudflare refuses a forged or spent one. Down makes it answer
// nothing and Failing makes it answer a status, for the fail-closed cases.
type FakeTurnstile struct {
	Server *httptest.Server
	// SiteKey and SecretKey are what the Instance is configured with.
	SiteKey, SecretKey string

	mu       sync.Mutex
	hostname string
	tokens   map[string]issued
	asked    []TurnstileQuestion
	down     bool
	status   int
}

type issued struct{ action, hostname string }

// NewFakeTurnstile starts the fake and stops it when the test ends.
func NewFakeTurnstile(t *testing.T) *FakeTurnstile {
	t.Helper()
	f := &FakeTurnstile{SiteKey: "fake-site-key", SecretKey: "fake-secret-key", tokens: map[string]issued{}}
	f.Server = httptest.NewServer(http.HandlerFunc(f.siteverify))
	t.Cleanup(f.Server.Close)
	return f
}

// Pass is a token the widget would hand the page for action on the Instance's own host name.
func (f *FakeTurnstile) Pass(action string) string {
	f.mu.Lock()
	host := f.hostname
	f.mu.Unlock()
	return f.PassOnHost(action, host)
}

// PassOnHost is a token solved for action on hostname, another site's widget when hostname is not
// the Instance's.
func (f *FakeTurnstile) PassOnHost(action, hostname string) string {
	token := rand.Text()
	f.mu.Lock()
	f.tokens[token] = issued{action: action, hostname: hostname}
	f.mu.Unlock()
	return token
}

// Down makes the fake answer nothing: it drops the connection.
func (f *FakeTurnstile) Down() {
	f.mu.Lock()
	f.down = true
	f.mu.Unlock()
}

// Failing makes the fake answer every call with status.
func (f *FakeTurnstile) Failing(status int) {
	f.mu.Lock()
	f.status = status
	f.mu.Unlock()
}

// Asked is what the Instance asked the vendor, in order.
func (f *FakeTurnstile) Asked() []TurnstileQuestion {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]TurnstileQuestion(nil), f.asked...)
}

func (f *FakeTurnstile) siteverify(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil || r.Method != http.MethodPost {
		writeJSON(w, http.StatusBadRequest, map[string]any{keySuccess: false, keyErrorCodes: []string{"bad-request"}})
		return
	}
	call := TurnstileQuestion{Secret: r.PostForm.Get("secret"), Response: r.PostForm.Get("response"), RemoteIP: r.PostForm.Get("remoteip"), IdempotencyKey: r.PostForm.Get("idempotency_key")}
	f.mu.Lock()
	f.asked = append(f.asked, call)
	down, status := f.down, f.status
	grant, ok := f.tokens[call.Response]
	delete(f.tokens, call.Response)
	f.mu.Unlock()
	switch {
	case down:
		if hj, can := w.(http.Hijacker); can {
			if conn, _, err := hj.Hijack(); err == nil {
				cleanup.Report("close the dropped connection", conn.Close())
			}
		}
	case status != 0:
		writeJSON(w, status, map[string]any{keySuccess: false, keyErrorCodes: []string{"internal-error"}})
	case call.Secret != f.SecretKey:
		writeJSON(w, http.StatusOK, map[string]any{keySuccess: false, keyErrorCodes: []string{"invalid-input-secret"}})
	case !ok:
		writeJSON(w, http.StatusOK, map[string]any{keySuccess: false, keyErrorCodes: []string{"invalid-input-response"}})
	default:
		writeJSON(w, http.StatusOK, map[string]any{keySuccess: true, "hostname": grant.hostname, "action": grant.action, "challenge_ts": "2026-01-01T00:00:00Z"})
	}
}

// WithTurnstile turns the bot check on for the test Instance with the fake's keys, pointed at the
// fake. Without it the check is off and no call leaves the Instance.
func WithTurnstile(f *FakeTurnstile) Option {
	return func(s *setup) {
		s.cfg.Turnstile = config.Turnstile{SiteKey: f.SiteKey, SecretKey: f.SecretKey}
		s.turnstileURL = app.TurnstileVerifyURL(f.Server.URL)
		f.mu.Lock()
		f.hostname = s.cfg.AppURL.Host()
		f.mu.Unlock()
	}
}
