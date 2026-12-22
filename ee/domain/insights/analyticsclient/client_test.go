package analyticsclient_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ee/domain/insights/analyticsclient"
	"github.com/getsphericon/sphericon/internal/domain/contacts/condition"
	"github.com/getsphericon/sphericon/internal/testhelper/metricstest"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
)

var now = time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC)

func tests() []condition.SetTest {
	return []condition.SetTest{{Event: &condition.EventSetTest{Action: "page_view", Operator: conditiontree.AtLeast, Times: 1}}}
}

func serve(t *testing.T, h http.HandlerFunc) *analyticsclient.Client {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	return analyticsclient.New(analyticsclient.Config{URL: srv.URL, Token: "secret", Lag: 15 * time.Minute, Timeout: time.Second}, func() time.Time { return now }, http.DefaultClient)
}

func answering(readAt time.Time, sets ...[]int64) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer secret" || r.URL.Path != "/v1/workspaces/7/sets" {
			http.Error(w, "no", http.StatusUnauthorized)
			return
		}
		var got []condition.SetTest
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil || len(got) != 1 {
			http.Error(w, "bad", http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", analyticsclient.AnswerType)
		body, err := analyticsclient.EncodeAnswer(analyticsclient.Answer{Sets: sets, Horizon: 9, ReadAt: readAt})
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		_, _ = w.Write(body)
	}
}

func TestAnAnswerCarriesTheSetsAndTheWatermark(t *testing.T) {
	c := serve(t, answering(now.Add(-time.Minute), []int64{3, 5, 1000}))

	got, err := c.Sets(t.Context(), 7, tests())

	require.NoError(t, err)
	assert.Equal(t, [][]int64{{3, 5, 1000}}, got.Sets)
	assert.True(t, got.Watermark.Equal(now.Add(-time.Minute)))
}

func TestWhateverStopsTheStoreAnsweringFallsBackToPostgres(t *testing.T) {
	refuse := func(code int, state analyticsclient.State) http.HandlerFunc {
		return func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(code)
			assert.NoError(t, json.NewEncoder(w).Encode(map[string]string{"state": string(state)}))
		}
	}
	cases := map[string]http.HandlerFunc{
		"still loading": refuse(http.StatusConflict, analyticsclient.Loading),
		"unsupported":   refuse(http.StatusUnprocessableEntity, analyticsclient.Unsupported),
		"standby":       refuse(http.StatusServiceUnavailable, analyticsclient.Standby),
		"erring":        func(w http.ResponseWriter, _ *http.Request) { http.Error(w, "boom", http.StatusInternalServerError) },
		"behind":        answering(now.Add(-time.Hour), []int64{1}),
		"timing out": func(_ http.ResponseWriter, r *http.Request) {
			select {
			case <-r.Context().Done():
			case <-time.After(5 * time.Second):
			}
		},
	}
	for name, h := range cases {
		t.Run(name, func(t *testing.T) {
			c := serve(t, h)
			got, err := c.Sets(t.Context(), 7, tests())
			require.NoError(t, err, "a fallback is not an error: Postgres answers")
			assert.Nil(t, got.Sets)
		})
	}
}

func TestAStoppedStoreFallsBackToPostgres(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	url := srv.URL
	srv.Close()
	c := analyticsclient.New(analyticsclient.Config{URL: url, Token: "secret", Lag: time.Minute, Timeout: time.Second}, func() time.Time { return now }, http.DefaultClient)

	got, err := c.Sets(t.Context(), 7, tests())

	require.NoError(t, err)
	assert.Nil(t, got.Sets)
}

func TestTheAnswerRoundTrips(t *testing.T) {
	in := analyticsclient.Answer{Sets: [][]int64{{}, {1, 2, 9000000000}}, Horizon: 1 << 40, ReadAt: now}
	body, err := analyticsclient.EncodeAnswer(in)
	require.NoError(t, err)
	out, err := analyticsclient.ReadAnswer(bytes.NewReader(body))
	require.NoError(t, err)
	assert.Equal(t, in, out)
}

// Every ask is counted by what answered it, and a fallback by its reason, a bounded set that names
// no Workspace (ADR 0018).
func TestAsksAreCountedByAnswerAndByFallbackReason(t *testing.T) {
	metricstest.StartMetrics(t)
	refuse := func(code int, state analyticsclient.State) http.HandlerFunc {
		return func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(code)
			assert.NoError(t, json.NewEncoder(w).Encode(map[string]string{"state": string(state)}))
		}
	}
	timingOut := func(_ http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-time.After(time.Second):
		}
	}
	ask := func(h http.HandlerFunc, timeout time.Duration) {
		srv := httptest.NewServer(h)
		defer srv.Close()
		c := analyticsclient.New(analyticsclient.Config{URL: srv.URL, Token: "secret", Lag: 15 * time.Minute, Timeout: timeout}, func() time.Time { return now }, http.DefaultClient)
		_, err := c.Sets(t.Context(), 7, tests())
		require.NoError(t, err)
	}
	ask(answering(now.Add(-time.Minute), []int64{1}), time.Second)
	ask(answering(now.Add(-time.Minute), []int64{1}), time.Second)
	ask(refuse(http.StatusConflict, analyticsclient.Loading), time.Second)
	ask(refuse(http.StatusServiceUnavailable, analyticsclient.Standby), time.Second)
	ask(refuse(http.StatusUnprocessableEntity, analyticsclient.Unsupported), time.Second)
	ask(answering(now.Add(-time.Hour), []int64{1}), time.Second)
	ask(func(w http.ResponseWriter, _ *http.Request) { http.Error(w, "boom", http.StatusInternalServerError) }, time.Second)
	ask(timingOut, 50*time.Millisecond)
	stopped := httptest.NewServer(http.NotFoundHandler())
	url := stopped.URL
	stopped.Close()
	_, err := analyticsclient.New(analyticsclient.Config{URL: url, Token: "secret", Lag: time.Minute, Timeout: time.Second}, func() time.Time { return now }, http.DefaultClient).Sets(t.Context(), 7, tests())
	require.NoError(t, err)

	scrape := metricstest.ScrapeMetrics(t)
	value := scrape.Reader(t)
	assert.InDelta(t, 2, value("analytics_store_answers_total", nil), 0)
	for reason, want := range map[string]float64{"loading": 1, "standby": 1, "unsupported": 1, "behind": 1, "error": 1, "timeout": 1, "unreachable": 1} {
		assert.InDelta(t, want, value("analytics_store_fallbacks_total", map[string]string{"reason": reason}), 0, reason)
	}
	workspaceLabels := scrape.LabelValues(t, "workspace")
	assert.Empty(t, workspaceLabels)
}
