package analyticsclient

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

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
}

// New builds the client over the Instance clock, which the lag is judged by, and the wiring's
// outbound HTTP client.
func New(cfg Config, now func() time.Time, hc *http.Client) *Client {
	return &Client{cfg: cfg, now: now, http: hc}
}

var _ condition.EventSets = (*Client)(nil)

// Sets asks the store for the tests of a Workspace.
func (c *Client) Sets(ctx context.Context, workspace int64, tests []condition.SetTest) (condition.SetAnswer, error) {
	answer, reason := c.ask(ctx, workspace, tests)
	if ctx.Err() != nil {
		return condition.SetAnswer{}, ctx.Err()
	}
	if reason != "" {
		slog.WarnContext(ctx, "the Analytics store did not answer: reading from Postgres", "workspace", workspace, "reason", reason)
		return condition.SetAnswer{}, nil
	}
	return condition.SetAnswer{Sets: answer.Sets, Watermark: answer.ReadAt}, nil
}

// ask is the store's answer, or the reason it gave none.
func (c *Client) ask(ctx context.Context, workspace int64, tests []condition.SetTest) (answer Answer, reason string) {
	ctx, cancel := context.WithTimeout(ctx, c.cfg.Timeout)
	defer cancel()
	body, err := json.Marshal(tests)
	if err != nil {
		return Answer{}, "encode: " + err.Error()
	}
	url := strings.TrimRight(c.cfg.URL, "/") + SetsPath + strconv.FormatInt(workspace, 10) + SetsSuffix
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return Answer{}, "request: " + err.Error()
	}
	req.Header.Set("Authorization", "Bearer "+c.cfg.Token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return Answer{}, "unreachable: " + err.Error()
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		var refusal struct {
			State State `json:"state"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&refusal); err == nil && refusal.State != "" {
			return Answer{}, string(refusal.State)
		}
		return Answer{}, fmt.Sprintf("status %d", resp.StatusCode)
	}
	a, err := ReadAnswer(resp.Body)
	if err != nil {
		return Answer{}, "answer: " + err.Error()
	}
	if len(a.Sets) != len(tests) {
		return Answer{}, fmt.Sprintf("answered %d sets of %d tests", len(a.Sets), len(tests))
	}
	if behind := c.now().Sub(a.ReadAt); behind > c.cfg.Lag {
		return Answer{}, fmt.Sprintf("behind by %s", behind.Round(time.Second))
	}
	return a, ""
}
