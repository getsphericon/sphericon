package telemetry_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
	metricspb "go.opentelemetry.io/proto/otlp/collector/metrics/v1"
	tracepb "go.opentelemetry.io/proto/otlp/collector/trace/v1"
	"google.golang.org/protobuf/proto"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/internal/infra/telemetry"
	"github.com/getsphericon/sphericon/internal/kernel/applink"
	"github.com/getsphericon/sphericon/internal/kernel/buildinfo"
	"github.com/getsphericon/sphericon/internal/kernel/origin"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func setup(build buildinfo.Info) func(context.Context) (func(context.Context) error, error) {
	return func(ctx context.Context) (func(context.Context) error, error) {
		return telemetry.Setup(ctx, &config.Config{OtelServiceName: "sphericon-test"}, "test", build)
	}
}

func scrape(t *testing.T) (status int, body string) {
	t.Helper()
	rec := httptest.NewRecorder()
	telemetry.MetricsHandler().ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/metrics", nil))
	raw, err := io.ReadAll(rec.Result().Body)
	require.NoError(t, err)
	return rec.Code, string(raw)
}

// Once telemetry is shut down, /metrics answers 503 again instead of a stale exposition.
func TestMetricsHandlerIsA503StubAfterShutdown(t *testing.T) {
	testhelper.IsolateOtel(t)
	stop, err := setup(buildinfo.Info{})(t.Context())
	require.NoError(t, err)
	require.NoError(t, stop(t.Context()))

	code, body := scrape(t)
	assert.Equal(t, http.StatusServiceUnavailable, code)
	assert.Contains(t, body, "telemetry not configured")
}

// Without a config file Setup serves Prometheus metrics, tags the resource
// and leaves the tracer provider a no-op.
func TestSetupPullOnly(t *testing.T) {
	testhelper.InstallOtel(t, setup(buildinfo.Info{Version: "v1", Commit: "abc"}))

	code, body := scrape(t)
	assert.Equal(t, http.StatusOK, code)
	assert.Contains(t, body, "go_goroutine_count", "runtime metrics are exported on /metrics")
	assert.Contains(t, body, "target_info")
	assert.Contains(t, body, `service_name="sphericon-test"`)
	assert.Contains(t, body, `service_version="v1"`)
	assert.Contains(t, body, `service_commit="abc"`)
	assert.Regexp(t, `sphericon_build_info\{[^}]*commit="abc"[^}]*\} 1`, body)
	assert.Regexp(t, `sphericon_build_info\{[^}]*version="v1"[^}]*\} 1`, body)

	_, span := otel.Tracer("test").Start(t.Context(), "work")
	defer span.End()
	assert.False(t, span.SpanContext().IsValid(), "the tracer provider is a no-op without a config file")
	assert.Contains(t, otel.GetTextMapPropagator().Fields(), "traceparent")
}

// The SDK's own diagnostics write a line for every meter and tracer at info: a start stays quiet,
// without a config file and with the documented one.
func TestSetupKeepsTheSDKQuiet(t *testing.T) {
	collector := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	t.Cleanup(collector.Close)
	for name, file := range map[string]string{
		"without a config file":      "",
		"with the documented config": filepath.Join("..", "..", "..", "docs", "otel.example.yaml"),
	} {
		t.Run(name, func(t *testing.T) {
			testhelper.IsolateOtel(t)
			t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", collector.URL)
			t.Setenv("OTEL_CONFIG_FILE", file)
			out, err := os.Create(filepath.Join(t.TempDir(), "stderr"))
			require.NoError(t, err)
			stderr := os.Stderr
			os.Stderr = out
			t.Cleanup(func() {
				os.Stderr = stderr
				require.NoError(t, out.Close())
			})

			stop, err := setup(buildinfo.Info{})(t.Context())
			require.NoError(t, err)
			require.NoError(t, stop(t.Context()))

			written, err := os.ReadFile(out.Name())
			require.NoError(t, err)
			assert.Empty(t, string(written))
		})
	}
}

// sphericon_license_expired is 1 while the license key has lapsed and 0 otherwise (ADR 0035).
func TestLicenseExpiredGaugeFollowsTheLapse(t *testing.T) {
	testhelper.InstallOtel(t, setup(buildinfo.Info{Version: "0.1.0", Commit: "abc"}))
	var lapsed atomic.Bool
	unregister, err := telemetry.ObserveLicenseExpired(lapsed.Load)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, unregister()) })

	_, body := scrape(t)
	assert.Regexp(t, `sphericon_license_expired(\{[^}]*\})? 0`, body)

	lapsed.Store(true)
	_, body = scrape(t)
	assert.Regexp(t, `sphericon_license_expired(\{[^}]*\})? 1`, body)
}

// The newer release the Release check cached shows next to sphericon_build_info, and the
// gauge disappears once there is none.
func TestReleaseAvailableGaugeFollowsTheCachedResult(t *testing.T) {
	testhelper.InstallOtel(t, setup(buildinfo.Info{Version: "0.1.0", Commit: "abc"}))
	var latest atomic.Value
	latest.Store("0.2.0")
	unregister, err := telemetry.ObserveReleaseAvailable(func(context.Context) (string, error) { return latest.Load().(string), nil })
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, unregister()) })

	_, body := scrape(t)
	assert.Regexp(t, `sphericon_release_available\{[^}]*latest="0.2.0"[^}]*\} 1`, body)
	assert.Contains(t, body, "sphericon_build_info")

	latest.Store("")
	_, body = scrape(t)
	assert.NotContains(t, body, "sphericon_release_available{")
}

func TestDocumentedOTelConfigExportsTracesAndMetrics(t *testing.T) {
	testhelper.IsolateOtel(t)

	var receivedTraces atomic.Pointer[tracepb.ExportTraceServiceRequest]
	var receivedMetrics atomic.Pointer[metricspb.ExportMetricsServiceRequest]
	mux := http.NewServeMux()
	mux.HandleFunc("POST /v1/traces", func(w http.ResponseWriter, r *http.Request) {
		payload := new(tracepb.ExportTraceServiceRequest)
		if decodeOTLP(w, r, payload) {
			receivedTraces.Store(payload)
		}
	})
	mux.HandleFunc("POST /v1/metrics", func(w http.ResponseWriter, r *http.Request) {
		payload := new(metricspb.ExportMetricsServiceRequest)
		if decodeOTLP(w, r, payload) {
			receivedMetrics.Store(payload)
		}
	})
	collector := httptest.NewServer(mux)
	t.Cleanup(collector.Close)
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", collector.URL)
	t.Setenv("OTEL_CONFIG_FILE", filepath.Join("..", "..", "..", "docs", "otel.example.yaml"))

	ctx := t.Context()
	stop, err := setup(buildinfo.Info{})(ctx)
	require.NoError(t, err)

	tracer := otel.Tracer("test")
	_, span := tracer.Start(ctx, "work")
	span.End()
	parent := otel.GetTextMapPropagator().Extract(ctx, propagation.MapCarrier{
		"traceparent": "00-1234567890abcdef1234567890abcdef-1234567890abcdef-00",
	})
	_, child := tracer.Start(parent, "unsampled child")
	child.End()
	childSampled := child.SpanContext().IsSampled()
	assert.False(t, childSampled, "the sampler follows an unsampled remote parent")

	t.Run("Prometheus scrape", func(t *testing.T) {
		base := serveMetrics(t)
		code, body := testhelper.HTTPGet(t, applink.At(paths.Metrics).On(origin.Origin(base)))
		assert.Equal(t, http.StatusOK, code)
		assert.Contains(t, body, "sphericon_build_info")
	})

	require.NoError(t, stop(ctx))
	traceID := span.SpanContext().TraceID()
	spans := exportedTraces(receivedTraces.Load())
	assert.Equal(t, traceID[:], spans["work"])
	assert.NotContains(t, spans, "unsampled child")
	gauges := exportedGauges(receivedMetrics.Load())
	assert.Equal(t, int64(1), gauges["sphericon_build_info"])
}

func decodeOTLP(w http.ResponseWriter, r *http.Request, payload proto.Message) bool {
	const contentType = "application/x-protobuf"
	if r.Header.Get("Content-Type") != contentType {
		http.Error(w, "expected an OTLP protobuf payload", http.StatusUnsupportedMediaType)
		return false
	}
	raw, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return false
	}
	if err := proto.Unmarshal(raw, payload); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return false
	}
	w.Header().Set("Content-Type", contentType)
	w.WriteHeader(http.StatusOK)
	return true
}

func exportedTraces(payload *tracepb.ExportTraceServiceRequest) map[string][]byte {
	spans := make(map[string][]byte)
	for _, resource := range payload.GetResourceSpans() {
		for _, scope := range resource.GetScopeSpans() {
			for _, span := range scope.GetSpans() {
				spans[span.GetName()] = span.GetTraceId()
			}
		}
	}
	return spans
}

func exportedGauges(payload *metricspb.ExportMetricsServiceRequest) map[string]int64 {
	gauges := make(map[string]int64)
	for _, resource := range payload.GetResourceMetrics() {
		for _, scope := range resource.GetScopeMetrics() {
			for _, metric := range scope.GetMetrics() {
				for _, point := range metric.GetGauge().GetDataPoints() {
					gauges[metric.GetName()] = point.GetAsInt()
				}
			}
		}
	}
	return gauges
}
