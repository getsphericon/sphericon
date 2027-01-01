package httptelemetry_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/trace"

	"github.com/getsphericon/sphericon/internal/infra/httptelemetry"
	"github.com/getsphericon/sphericon/internal/kernel/applink"
	"github.com/getsphericon/sphericon/internal/kernel/origin"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func get(t *testing.T, client *http.Client, address string) (*http.Response, error) {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, address, http.NoBody)
	require.NoError(t, err)
	return client.Do(req)
}

func TestNewClientTracesWithoutTheFullURL(t *testing.T) {
	recorder := testhelper.RecordSpans(t)
	srv := httptest.NewServer(http.NotFoundHandler())
	t.Cleanup(srv.Close)

	res, err := get(t, httptelemetry.New(), applink.At("/hook").With(url.Values{"token": {"secret"}}).On(origin.Origin(srv.URL)))
	require.NoError(t, err)
	require.NoError(t, res.Body.Close())

	span, ok := lo.Find(recorder.Ended(), func(span sdktrace.ReadOnlySpan) bool { return span.SpanKind() == trace.SpanKindClient })
	require.True(t, ok, "the call has a client span")
	assert.NotContains(t, testhelper.AttrKeys(span), attribute.Key("url.full"))
	assert.Contains(t, testhelper.AttrKeys(span), attribute.Key("server.address"))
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

			res, err := get(t, httptelemetry.New(tc.opts...), srv.URL)
			require.NoError(t, err)
			require.NoError(t, res.Body.Close())

			duration := testhelper.OtelhttpMetric(t, reader, "http.client.request.duration")
			points := duration.Data.(metricdata.Histogram[float64]).DataPoints
			hasHost := lo.ContainsBy(points, func(p metricdata.HistogramDataPoint[float64]) bool {
				_, ok := p.Attributes.Value("server.address")
				return ok
			})
			assert.Equal(t, tc.want, hasHost)
		})
	}
}
