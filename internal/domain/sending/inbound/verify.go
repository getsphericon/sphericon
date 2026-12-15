package inbound

import (
	"crypto/subtle"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	standardwebhooks "github.com/standard-webhooks/standard-webhooks/libraries/go"
)

// The verification the adapters share: plain Go functions an adapter calls for the scheme its
// provider signs with (a scheme only one adapter uses is its own: Twilio's, Mailgun's, Telegram's).
// A scheme that signs over a header is checked on the raw bytes before anything is parsed; one that
// carries its signature in the body parses it under the body limit, verifies, and only then reads
// the rest. A secret may rotate: every helper takes the secrets accepted today (Secret.Accepted),
// and accepts a request that matches any.

// ErrNoSecret is returned when the Integration holds no secret to verify with, so nothing can be authentic.
var ErrNoSecret = errors.New("the Integration has no secret to verify with")

// AnyEqual compares got in constant time against every candidate.
func AnyEqual(candidates []string, got string) bool {
	ok := 0
	for _, c := range candidates {
		ok |= subtle.ConstantTimeCompare([]byte(c), []byte(got))
	}
	return ok == 1
}

// BasicAuth is the user and password of the request's HTTP basic auth.
func (r Request) BasicAuth() (user, pass string, ok bool) {
	return (&http.Request{Header: r.Header}).BasicAuth()
}

// VerifyBasicAuth checks the request's HTTP basic auth against the user name and the passwords the
// Integration holds, both in constant time and both required: a request that matches only one is
// refused. No user or no password is ErrNoSecret.
func VerifyBasicAuth(req Request, user string, passwords []string) error {
	if user == "" || len(passwords) == 0 {
		return ErrNoSecret
	}
	gotUser, gotPass, ok := req.BasicAuth()
	if !ok {
		return errors.New("basic auth is missing")
	}
	// Both comparisons run, so the time taken does not say which one failed.
	userOK, passOK := AnyEqual([]string{user}, gotUser), AnyEqual(passwords, gotPass)
	if !userOK || !passOK {
		return errors.New("basic auth does not match")
	}
	return nil
}

// WithinTolerance checks a unix-seconds timestamp against the clock, both ways.
func WithinTolerance(raw string, tolerance time.Duration, now time.Time) error {
	secs, err := strconv.ParseInt(strings.TrimSpace(raw), 10, 64)
	if err != nil {
		return fmt.Errorf("timestamp is not a unix time: %w", err)
	}
	if now.Sub(time.Unix(secs, 0)).Abs() > tolerance {
		return errors.New("timestamp is outside the tolerance")
	}
	return nil
}

// StandardWebhooksTolerance is the specification's.
const StandardWebhooksTolerance = 5 * time.Minute

// VerifyStandardWebhooks checks a Standard Webhooks signature over the raw body with any of the
// secrets. The library reads the wall clock, so it verifies the signature only and the timestamp is
// checked here against now.
func VerifyStandardWebhooks(req Request, secrets []string, now time.Time) error {
	if len(secrets) == 0 {
		return ErrNoSecret
	}
	if err := WithinTolerance(req.Header.Get(standardwebhooks.HeaderWebhookTimestamp), StandardWebhooksTolerance, now); err != nil {
		return err
	}
	var last error
	for _, secret := range secrets {
		wh, err := standardwebhooks.NewWebhook(secret)
		if err != nil {
			last = err
			continue
		}
		if last = wh.VerifyIgnoringTimestamp(req.Body, req.Header); last == nil {
			return nil
		}
	}
	return last
}
