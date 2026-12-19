package telegram

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/getsphericon/sphericon/internal/infra/httptelemetry"
)

// Webhooks reads the exact assignment. The executor's CheckConnection reports
// the same status for an empty URL and a mismatched URL.
type Webhooks struct {
	apiURL string
	client *http.Client
}

func NewWebhooks(apiURL string) *Webhooks {
	return &Webhooks{
		apiURL: strings.TrimRight(apiURL, "/"),
		client: httptelemetry.New(httptelemetry.WithTimeout(10*time.Second), httptelemetry.WithoutDestination(),
			httptelemetry.WithCheckRedirect(func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse })),
	}
}

// ReadURL reports an empty URL only when the Bot API explicitly returns one.
func (w *Webhooks) ReadURL(ctx context.Context, token string) (string, bool) {
	if !ValidToken(token) {
		return "", false
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, w.apiURL+"/bot"+token+"/getWebhookInfo", http.NoBody)
	if err != nil {
		return "", false
	}
	res, err := w.client.Do(req)
	if err != nil {
		return "", false
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK {
		return "", false
	}
	var info struct {
		OK     bool `json:"ok"`
		Result struct {
			URL *string `json:"url"`
		} `json:"result"`
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&info); err != nil || !info.OK || info.Result.URL == nil {
		return "", false
	}
	return *info.Result.URL, true
}
