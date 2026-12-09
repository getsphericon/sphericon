// Package webhook delivers domain events to customer-configured HTTP endpoints.
// It composes maintained libraries rather than hand-rolling the security-critical
// parts: doyensec/safeurl for the SSRF-hardened HTTP client and the
// standard-webhooks library for interoperable HMAC signatures.
package webhook

import (
	"bytes"
	"context"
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

// EventHeader carries the event name for receiver-side routing; the signed
// payload also carries "type". Identity/timestamp/signature use the Standard
// Webhooks headers (webhook-id, webhook-timestamp, webhook-signature).
const EventHeader = "X-sphericon-Event"

// Doer is the subset of *http.Client used for delivery; both *http.Client and
// safeurl's wrapped client satisfy it (the latter is not an *http.Client).
type Doer interface {
	Do(req *http.Request) (*http.Response, error)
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
		SetCheckRedirect(func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse // surface the 3xx; never follow it
		}).
		Build()
	client := safeurl.Client(cfg)
	client.Client.Transport = httptelemetry.NewPrivateDestinationTransport(client.Client.Transport)
	return client
}

// Send signs the body with the endpoint secret (Standard Webhooks scheme) and
// POSTs it via client. It errors on transport failure or a non-2xx response so
// the caller can retry. Use a client from NewClient so the SSRF guard applies. at dates the
// signature.
func Send(ctx context.Context, client Doer, url, secret, eventName, deliveryID string, body []byte, at time.Time) error {
	return Post(ctx, client, Call{
		URL: url, Secret: secret, ID: deliveryID, Body: body, At: at,
		Headers: map[string]string{EventHeader: eventName},
	})
}

// Call is one outbound POST of a JSON body. A Secret signs it (Standard Webhooks, with ID
// as the message id); an empty Secret sends it unsigned. Headers are extra request
// headers, set after the standard ones. At is the moment the signature is dated, by the Instance
// clock.
type Call struct {
	URL     string
	Secret  string
	ID      string
	Headers map[string]string
	Body    []byte
	At      time.Time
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
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.URL, bytes.NewReader(c.Body))
	if err != nil {
		return Answer{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	if c.Secret != "" {
		wh, err := standardwebhooks.NewWebhook(c.Secret)
		if err != nil {
			return Answer{}, fmt.Errorf("webhook secret: %w", err)
		}
		ts := c.At
		sig, err := wh.Sign(c.ID, ts, c.Body)
		if err != nil {
			return Answer{}, fmt.Errorf("sign webhook: %w", err)
		}
		req.Header.Set(standardwebhooks.HeaderWebhookID, c.ID)
		req.Header.Set(standardwebhooks.HeaderWebhookTimestamp, strconv.FormatInt(ts.Unix(), 10))
		req.Header.Set(standardwebhooks.HeaderWebhookSignature, sig)
	}
	for name, value := range c.Headers {
		req.Header.Set(name, value)
	}

	resp, err := client.Do(req)
	if err != nil {
		return Answer{}, transportError(err)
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

// excerpt is the first ExcerptBytes of an answer, with a character cut by the limit dropped.
func excerpt(answer []byte) string {
	return strings.ToValidUTF8(string(answer[:min(len(answer), ExcerptBytes)]), "")
}
