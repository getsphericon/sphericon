package botcheck

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"
)

// TurnstileVerifyURL is Cloudflare's `siteverify` endpoint. It is a dependency of the adapter, so a
// test points it at a fake.
const TurnstileVerifyURL = "https://challenges.cloudflare.com/turnstile/v0/siteverify"

// TurnstileTimeout bounds a call to `siteverify`: the person waits on it.
const TurnstileTimeout = 5 * time.Second

// maxAnswer bounds what is read of the vendor's answer.
const maxAnswer = 64 << 10

// Turnstile is the Verifier of Cloudflare Turnstile
// (https://developers.cloudflare.com/turnstile/get-started/server-side-validation/): it sends the
// secret, the token, the caller's address and an idempotency key, and accepts only `success` with
// the action asked and the Instance's own host name.
type Turnstile struct {
	url      string
	secret   string
	hostname string
	http     *http.Client
}

// NewTurnstile is the adapter for the `siteverify` endpoint verifyURL, with the operator's secret key.
// Answers must carry hostname, the Instance's host name. client is built by the shared outbound
// constructor (ADR 0224) with a short timeout (TurnstileTimeout).
func NewTurnstile(verifyURL, secret, hostname string, client *http.Client) *Turnstile {
	return &Turnstile{url: verifyURL, secret: secret, hostname: hostname, http: client}
}

type turnstileAnswer struct {
	Success    bool     `json:"success"`
	Hostname   string   `json:"hostname"`
	Action     string   `json:"action"`
	ErrorCodes []string `json:"error-codes"`
}

// Verify implements Verifier.
func (t *Turnstile) Verify(ctx context.Context, c Challenge) error {
	form := url.Values{
		"secret":          {t.secret},
		"response":        {c.Token},
		"idempotency_key": {idempotencyKey()},
	}
	if c.RemoteIP != "" {
		form.Set("remoteip", c.RemoteIP)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, t.url, strings.NewReader(form.Encode()))
	if err != nil {
		return t.unavailable(ctx, c, err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := t.http.Do(req)
	if err != nil {
		return t.unavailable(ctx, c, err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		// A 5xx is the vendor failing; any other status is not an answer this adapter knows.
		return t.unavailable(ctx, c, fmt.Errorf("siteverify answered %d", resp.StatusCode))
	}
	var answer turnstileAnswer
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxAnswer)).Decode(&answer); err != nil {
		return t.unavailable(ctx, c, fmt.Errorf("decode the answer: %w", err))
	}
	if !answer.Success {
		// The operator's own secret refused, or the vendor failing, is not the visitor's fault.
		if slices.ContainsFunc(answer.ErrorCodes, func(code string) bool {
			return code == "internal-error" || code == "missing-input-secret" || code == "invalid-input-secret"
		}) {
			return t.unavailable(ctx, c, fmt.Errorf("siteverify refused with %v", answer.ErrorCodes))
		}
		return ErrFailed
	}
	if answer.Action != string(c.Action) || !strings.EqualFold(answer.Hostname, t.hostname) {
		return ErrFailed
	}
	return nil
}

func (t *Turnstile) unavailable(ctx context.Context, c Challenge, err error) error {
	slog.WarnContext(ctx, "botcheck: turnstile could not be asked", "action", c.Action, "error", err)
	return ErrUnavailable
}

// idempotencyKey is a random version 4 UUID: one per call, as the vendor asks.
func idempotencyKey() string {
	var u [16]byte
	_, _ = rand.Read(u[:])
	u[6] = u[6]&0x0f | 0x40
	u[8] = u[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", u[0:4], u[4:6], u[6:8], u[8:10], u[10:])
}
