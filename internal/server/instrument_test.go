package server_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.opentelemetry.io/otel/trace"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/origin"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/testhelper/metricstest"
)

func TestTheEdgeRecordsARecoveredPanic(t *testing.T) {
	testhelper.IsolateOtel(t)
	spans := tracetest.NewSpanRecorder()
	otel.SetTracerProvider(sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(spans)))
	h := internalServer(t, http.HandlerFunc(panickingHandler))

	rec := serveRequest(t, h, http.MethodGet, "/service/explode", nil)

	require.Equal(t, http.StatusInternalServerError, rec.Code)
	span, found := lo.Find(spans.Ended(), func(s sdktrace.ReadOnlySpan) bool {
		return !s.Parent().IsValid() && s.SpanKind() == trace.SpanKindServer
	})
	require.True(t, found, "edge server span")
	status := span.Status()
	assert.Equal(t, codes.Error, status.Code)
	exception, found := lo.Find(span.Events(), func(event sdktrace.Event) bool { return event.Name == "exception" })
	require.True(t, found, "exception event on edge server span")
	attrs := lo.Associate(exception.Attributes, func(attr attribute.KeyValue) (string, string) {
		return string(attr.Key), attr.Value.AsString()
	})
	assert.Equal(t, "boom", attrs["exception.message"])
	assert.Contains(t, attrs["exception.stacktrace"], "server_test.panickingHandler")
}

func panickingHandler(http.ResponseWriter, *http.Request) { panic("boom") }

// A request refused before any API (the body limit's 413) is measured at the edge with the status
// the client got, under the Instance's own address and port whatever Host it was sent to; a probe is
// not measured (ADR 0204).
func TestTheEdgeMeasuresARefusalUnderTheInstancesAddressAndSkipsTheProbes(t *testing.T) {
	metricstest.StartMetrics(t)
	env := testhelper.Setup(t, testhelper.WithConfig(func(c *config.Config) { c.BodyLimits.CollectEvent = 64 }))

	probe := env.Serve(httptest.NewRequestWithContext(t.Context(), http.MethodGet, paths.Healthz, nil))
	require.Equal(t, http.StatusOK, probe.Code)
	afterProbe := metricstest.ScrapeMetrics(t)
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, collectIdentify,
		strings.NewReader(`{"visitorId":"`+strings.Repeat("x", 100)+`"}`))
	req.Host = "links.tenant.example:8443"
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Collect-Key", fixtures.AcmeCollectKey)
	big := env.Serve(req)
	require.Equal(t, http.StatusRequestEntityTooLarge, big.Code)
	scrape := metricstest.ScrapeMetrics(t)

	assert.NotContains(t, string(afterProbe), "http_server_request_duration")
	refused := scrape.Value(t, "http_server_request_duration_seconds", map[string]string{
		"http_request_method":       http.MethodPost,
		"http_response_status_code": "413",
		"server_address":            origin.Origin(env.AppURL).Host(),
	})
	assert.InDelta(t, 1, refused, 0)
	assert.NotContains(t, string(scrape), "tenant.example")
	// The port is read from the label: a duration in the body may hold the same digits.
	ports := scrape.LabelValues(t, "server_port")
	require.NotEmpty(t, ports)
	assert.NotContains(t, ports, "8443")
}
