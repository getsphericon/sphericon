package analyticsclient

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"

	"github.com/getsphericon/sphericon/internal/domain/contacts/condition"
)

// Config is how the app reaches the store.
type Config struct {
	// URL is the store's address; Token its shared token.
	URL, Token string
	// Lag is how far behind the Events an answer may be; Timeout how long the app waits for one.
	Lag, Timeout time.Duration
}

// Client is the condition.EventSets port filled with the store (ADR 0347). It answers none, which
// leaves the read on Postgres, whenever the store cannot answer all the tests in time: it errs or
// times out, is still loading the Workspace, is behind by more than the lag, or does not answer a
// test yet. Each of these is logged with its reason; none is an error, since Postgres answers
// exactly.
type Client struct {
	cfg  Config
	now  func() time.Time
	http *http.Client

	answers   metric.Int64Counter
	fallbacks metric.Int64Counter
}

// The reasons of a fallback beside the State a store refuses with: the label of the fallbacks
// counter, a closed set that names no Workspace (ADR 0018).
const (
	// reasonUnreachable: the connection failed.
	reasonUnreachable = "unreachable"
	// reasonTimeout: the store did not answer within the timeout.
	reasonTimeout = "timeout"
	// reasonBehind: the store answered as of a watermark older than the lag.
	reasonBehind = "behind"
	// reasonError: any other failure: a status, a malformed answer, a request that did not build.
	reasonError = "error"
)

// fallback is why a store gave no answer: a bounded reason for the metric and a detail for the log.
type fallback struct{ reason, detail string }

// New builds the client over the Instance clock, which the lag is judged by, and the wiring's
// outbound HTTP client.
func New(cfg Config, now func() time.Time, hc *http.Client) *Client {
	meter := otel.Meter(otelScope)
	// A counter that fails to build is a no-op instrument: the error goes to OpenTelemetry's handler.
	answers, err := meter.Int64Counter("analytics_store.answers",
		metric.WithDescription("Asks the Analytics store answered."))
	otel.Handle(err)
	fallbacks, err := meter.Int64Counter("analytics_store.fallbacks",
		metric.WithDescription("Asks the Analytics store did not answer, read from Postgres instead, by reason."))
	otel.Handle(err)
	return &Client{cfg: cfg, now: now, http: hc, answers: answers, fallbacks: fallbacks}
}

const otelScope = "github.com/getsphericon/sphericon/ee/domain/insights/analyticsclient"

var _ condition.EventSets = (*Client)(nil)

// Sets asks the store for the tests of a Workspace.
func (c *Client) Sets(ctx context.Context, workspace int64, tests []condition.SetTest) (condition.SetAnswer, error) {
	answer, why := c.ask(ctx, workspace, tests)
	if ctx.Err() != nil {
		return condition.SetAnswer{}, ctx.Err()
	}
	if why != nil {
		c.fallbacks.Add(ctx, 1, metric.WithAttributes(attribute.String("reason", why.reason)))
		slog.WarnContext(ctx, "the Analytics store did not answer: reading from Postgres", "workspace", workspace, "reason", why.reason, "detail", why.detail)
		return condition.SetAnswer{}, nil
	}
	c.answers.Add(ctx, 1)
	return condition.SetAnswer{Sets: answer.Sets, Watermark: answer.ReadAt}, nil
}

// ask is the store's answer, or why it gave none.
func (c *Client) ask(ctx context.Context, workspace int64, tests []condition.SetTest) (Answer, *fallback) {
	ctx, cancel := context.WithTimeout(ctx, c.cfg.Timeout)
	defer cancel()
	body, err := json.Marshal(tests)
	if err != nil {
		return Answer{}, &fallback{reasonError, "encode: " + err.Error()}
	}
	url := strings.TrimRight(c.cfg.URL, "/") + SetsPath + strconv.FormatInt(workspace, 10) + SetsSuffix
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return Answer{}, &fallback{reasonError, "request: " + err.Error()}
	}
	req.Header.Set("Authorization", "Bearer "+c.cfg.Token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return Answer{}, &fallback{reasonTimeout, err.Error()}
		}
		return Answer{}, &fallback{reasonUnreachable, err.Error()}
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		var refusal struct {
			State State `json:"state"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&refusal); err == nil && refusal.State != "" {
			return Answer{}, &fallback{string(refusal.State), "refused"}
		}
		return Answer{}, &fallback{reasonError, fmt.Sprintf("status %d", resp.StatusCode)}
	}
	a, err := ReadAnswer(resp.Body)
	if err != nil {
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return Answer{}, &fallback{reasonTimeout, err.Error()}
		}
		return Answer{}, &fallback{reasonError, "answer: " + err.Error()}
	}
	if len(a.Sets) != len(tests) {
		return Answer{}, &fallback{reasonError, fmt.Sprintf("answered %d sets of %d tests", len(a.Sets), len(tests))}
	}
	if behind := c.now().Sub(a.ReadAt); behind > c.cfg.Lag {
		return Answer{}, &fallback{reasonBehind, fmt.Sprintf("behind by %s", behind.Round(time.Second))}
	}
	return a, nil
}
