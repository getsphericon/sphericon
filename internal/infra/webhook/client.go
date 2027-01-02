// Package webhook delivers domain events to customer-configured HTTP endpoints.
// It composes maintained libraries rather than hand-rolling the security-critical
// parts: doyensec/safeurl for the SSRF-hardened HTTP client and the
// standard-webhooks library for interoperable HMAC signatures.
package webhook

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/doyensec/safeurl"
	standardwebhooks "github.com/standard-webhooks/standard-webhooks/libraries/go"

	"github.com/getsphericon/sphericon/internal/infra/httptelemetry"
	"github.com/getsphericon/sphericon/internal/kernel/cleanup"
)

// maxResponseBytes caps how much of a receiver's response body we read.
const maxResponseBytes = 64 << 10

// DeliveryTimeout bounds a single outbound call: a Webhook delivery or test delivery, an HTTP step
// or an HTTP Action.
const DeliveryTimeout = 15 * time.Second

// ExcerptBytes is how much of a receiver's answer a failed call keeps.
const ExcerptBytes = 1 << 10

// Doer is the subset of *http.Client used for delivery; both *http.Client and
// safeurl's wrapped client satisfy it (the latter is not an *http.Client).
type Doer interface {
	Do(req *http.Request) (*http.Response, error)
}

// noRedirect surfaces a 3xx and never follows it.
func noRedirect(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }

// Transport is the transport under NewClient, for safeurl to clone and guard the dials of. Workspaces
// and strangers choose the hosts, each of which could hold an idle connection open, so a connection
// serves one request. HTTP/2 is asked for by name: a transport with a dialer of its own, as safeurl's
// clone has, leaves it off yet still offers it in the TLS handshake, and then writes HTTP/1.1 to a
// receiver that agreed on HTTP/2.
func Transport() *http.Transport {
	return &http.Transport{DisableKeepAlives: true, ForceAttemptHTTP2: true}
}

// NewClient builds an SSRF-hardened HTTP client via doyensec/safeurl: it blocks
// dialing private/loopback/link-local/CGNAT/metadata addresses on the *resolved*
// IP (defeating DNS rebinding), restricts schemes to http(s), and does not follow
// redirects.
func NewClient(timeout time.Duration) Doer {
	cfg := safeurl.GetConfigBuilder().
		SetTimeout(timeout).
		SetAllowedSchemes("http", "https").
		EnableIPv6(true).
		SetCheckRedirect(noRedirect).
		SetTransport(Transport()).
		Build()
	client := safeurl.Client(cfg)
	client.Client = httptelemetry.New(
		httptelemetry.WithTransport(client.Client.Transport), httptelemetry.WithTimeout(timeout),
		httptelemetry.WithCheckRedirect(client.Client.CheckRedirect), httptelemetry.WithoutDestination(),
	)
	return client
}

// Call is one outbound POST of a JSON body. A Secret signs it (Standard Webhooks, with ID
// as the message id); an empty Secret sends it unsigned. Headers are extra request
// headers, set after the standard ones. At is the moment the signature is dated, by the Instance
// clock.
type Call struct {
	URL    string
	Secret string
	// PreviousSecret, when set, signs beside Secret: the header then holds both signatures, so a
	// receiver verifies with either while it moves to the new one (a Key rotation's overlap).
	PreviousSecret string
	ID             string
	Headers        map[string]string
	Body           []byte
	At             time.Time
}

// Post makes the call through client, which should come from NewClient or
// NewClientAllowing. It returns a *DeliveryError for a transport failure or a non-2xx
// answer; the latter carries the first ExcerptBytes of the receiver's response.
func Post(ctx context.Context, client Doer, c Call) error {
	_, err := Exchange(ctx, client, c)
	return err
}

// Answer is what a receiver answered a call with a 2xx: the status code and the body, read up to
// maxResponseBytes. Cut is set when the body went on past that, so Body holds only its start.
type Answer struct {
	Status int
	Body   []byte
	Cut    bool
}

// Exchange makes the call as Post does and returns the answer of a 2xx: an HTTP step keeps it for
// later Steps (ADR 0161). A body that could not be read to its end is returned as far as it was
// read, as it was before the limit.
func Exchange(ctx context.Context, client Doer, c Call) (Answer, error) {
	seen := &progress{}
	req, err := http.NewRequestWithContext(seen.trace(ctx), http.MethodPost, c.URL, bytes.NewReader(c.Body))
	if err != nil {
		return Answer{}, fmt.Errorf("webhook URL: %w", WithoutURL(err))
	}
	req.Header.Set("Content-Type", "application/json")
	if c.Secret != "" {
		sig, err := sign("webhook secret", c.Secret, c)
		if err != nil {
			return Answer{}, err
		}
		if c.PreviousSecret != "" {
			old, err := sign("webhook previous secret", c.PreviousSecret, c)
			if err != nil {
				return Answer{}, err
			}
			sig += " " + old
		}
		req.Header.Set(standardwebhooks.HeaderWebhookID, c.ID)
		req.Header.Set(standardwebhooks.HeaderWebhookTimestamp, strconv.FormatInt(c.At.Unix(), 10))
		req.Header.Set(standardwebhooks.HeaderWebhookSignature, sig)
	}
	for name, value := range c.Headers {
		req.Header.Set(name, value)
	}

	resp, err := client.Do(req)
	if err != nil {
		return Answer{}, transportError(err, seen)
	}
	defer func() { _ = resp.Body.Close() }()
	// Read the answer, up to the limit and one byte past it, whatever its status: the byte past
	// tells a body cut by the limit from one that ends there, and a connection whose body was not
	// read to the end is not reused.
	answer, readErr := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes+1))
	cut := len(answer) > maxResponseBytes
	answer = answer[:min(len(answer), maxResponseBytes)]
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		failure := statusError(resp.StatusCode, resp.Header.Get("Retry-After"))
		failure.Excerpt = excerpt(answer)
		if readErr != nil {
			// The status already says what the endpoint answered; the excerpt only says it stopped early.
			failure.Excerpt += " [the answer was cut short]"
		}
		return Answer{}, failure
	}
	cleanup.Report("read the endpoint's answer", readErr)
	return Answer{Status: resp.StatusCode, Body: answer, Cut: cut}, nil
}

// sign is the Standard Webhooks signature of the call under secret, which an error names as name.
func sign(name, secret string, c Call) (string, error) {
	wh, err := standardwebhooks.NewWebhook(secret)
	if err != nil {
		return "", fmt.Errorf("%s: %w", name, err)
	}
	sig, err := wh.Sign(c.ID, c.At, c.Body)
	if err != nil {
		return "", fmt.Errorf("sign webhook: %w", err)
	}
	return sig, nil
}

// excerpt is the first ExcerptBytes of an answer, with a character cut by the limit dropped.
func excerpt(answer []byte) string {
	return strings.ToValidUTF8(string(answer[:min(len(answer), ExcerptBytes)]), "")
}

// ErrTooLarge is an answer longer than the caller takes.
var ErrTooLarge = errors.New("webhook: the answer is too large")

// Get reads the document at url through client, which should come from NewClient or
// NewClientAllowing, whole or not at all: an answer over limit bytes is ErrTooLarge. Any other failure,
// a redirect included, is a *DeliveryError.
func Get(ctx context.Context, client Doer, url string, headers map[string]string, limit int64) ([]byte, error) {
	seen := &progress{}
	req, err := http.NewRequestWithContext(seen.trace(ctx), http.MethodGet, url, http.NoBody)
	if err != nil {
		return nil, fmt.Errorf("webhook URL: %w", WithoutURL(err))
	}
	for name, value := range headers {
		req.Header.Set(name, value)
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, transportError(err, seen)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, statusError(resp.StatusCode, resp.Header.Get("Retry-After"))
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return nil, transportError(err, seen)
	}
	if int64(len(body)) > limit {
		return nil, ErrTooLarge
	}
	return body, nil
}
