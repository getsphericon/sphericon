package httptelemetry_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.opentelemetry.io/otel/trace"

	"github.com/getsphericon/sphericon/internal/infra/httptelemetry"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func get(t *testing.T, client *http.Client, url string) (*http.Response, error) {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, url, http.NoBody)
	require.NoError(t, err)
	return client.Do(req)
}

func attrKeys(attrs []attribute.KeyValue) []attribute.Key {
	return lo.Map(attrs, func(a attribute.KeyValue, _ int) attribute.Key { return a.Key })
}

func TestNewClientTracesWithoutTheFullURL(t *testing.T) {
	testhelper.IsolateOtel(t)
	recorder := tracetest.NewSpanRecorder()
	otel.SetTracerProvider(sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder)))
	srv := httptest.NewServer(http.NotFoundHandler())
	t.Cleanup(srv.Close)

	res, err := get(t, httptelemetry.NewClient(0), srv.URL+"/hook?token=secret")
	require.NoError(t, err)
	require.NoError(t, res.Body.Close())

	span, ok := lo.Find(recorder.Ended(), func(span sdktrace.ReadOnlySpan) bool { return span.SpanKind() == trace.SpanKindClient })
	require.True(t, ok, "the call has a client span")
	assert.NotContains(t, attrKeys(span.Attributes()), attribute.Key("url.full"))
	assert.Contains(t, attrKeys(span.Attributes()), attribute.Key("server.address"))
}

func TestWithoutDestinationOmitsTheHostFromMetrics(t *testing.T) {
	for name, tc := range map[string]struct {
		opts []httptelemetry.Option
		want bool
	}{
		"by default the destination is kept": {want: true},
		"on request it is omitted":           {opts: []httptelemetry.Option{httptelemetry.WithoutDestination()}},
	} {
		t.Run(name, func(t *testing.T) {
			testhelper.IsolateOtel(t)
			reader := sdkmetric.NewManualReader()
			otel.SetMeterProvider(sdkmetric.NewMeterProvider(sdkmetric.WithReader(reader)))
			srv := httptest.NewServer(http.NotFoundHandler())
			t.Cleanup(srv.Close)

			res, err := get(t, httptelemetry.NewClient(0, tc.opts...), srv.URL)
			require.NoError(t, err)
			require.NoError(t, res.Body.Close())

			var metrics metricdata.ResourceMetrics
			require.NoError(t, reader.Collect(t.Context(), &metrics))
			scope, ok := lo.Find(metrics.ScopeMetrics, func(s metricdata.ScopeMetrics) bool { return s.Scope.Name == otelhttp.ScopeName })
			require.True(t, ok)
			duration, ok := lo.Find(scope.Metrics, func(m metricdata.Metrics) bool { return m.Name == "http.client.request.duration" })
			require.True(t, ok)
			points := duration.Data.(metricdata.Histogram[float64]).DataPoints
			hasHost := lo.ContainsBy(points, func(p metricdata.HistogramDataPoint[float64]) bool {
				_, ok := p.Attributes.Value("server.address")
				return ok
			})
			assert.Equal(t, tc.want, hasHost)
		})
	}
}
