package releasehost_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/propagation"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.opentelemetry.io/otel/trace"

	"github.com/getsphericon/sphericon/internal/infra/releasehost"
	"github.com/getsphericon/sphericon/internal/infra/releasehost/releasehosttest"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestReleaseFetchTracesAPIAndDownloadWithoutExposingTheSignedURL(t *testing.T) {
	testhelper.IsolateOtel(t)
	recorder := tracetest.NewSpanRecorder()
	tp := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder))
	propagator := propagation.TraceContext{}
	otel.SetTextMapPropagator(propagator)
	ctx, parent := tp.Tracer("test").Start(t.Context(), "fetch release")
	t.Cleanup(func() { parent.End() })

	type receipt struct {
		remote trace.SpanContext
		query  string
	}
	received := make(chan receipt, 10)
	observe := func(r *http.Request) {
		remote := trace.SpanContextFromContext(propagator.Extract(r.Context(), propagation.HeaderCarrier(r.Header)))
		received <- receipt{remote: remote, query: r.URL.RawQuery}
	}
	cdn := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		observe(r)
		_, _ = w.Write([]byte("release asset"))
	}))
	t.Cleanup(cdn.Close)

	mux := http.NewServeMux()
	base := "/repos/" + releasehosttest.Repo + "/releases"
	mux.HandleFunc("GET "+base+"/tags/v0.2.0", func(w http.ResponseWriter, r *http.Request) {
		observe(r)
		assert.NoError(t, json.NewEncoder(w).Encode(map[string]any{
			"tag_name": "v0.2.0",
			"assets": []map[string]any{
				{"id": 1, "name": "sphericon_0.2.0_linux_arm64.tar.gz"},
				{"id": 2, "name": "checksums.txt"},
			},
		}))
	})
	const signed = "token=short-lived-credential"
	mux.HandleFunc("GET "+base+"/assets/{id}", func(w http.ResponseWriter, r *http.Request) {
		observe(r)
		http.Redirect(w, r, cdn.URL+"/asset?"+signed, http.StatusFound)
	})
	api := httptest.NewServer(mux)
	t.Cleanup(api.Close)

	github, err := releasehost.NewGitHub(api.URL)
	require.NoError(t, err)
	release, err := github.Fetch(ctx, "0.2.0", releasehost.Platform{OS: "linux", Arch: "arm64"})
	require.NoError(t, err)
	t.Cleanup(release.Cleanup)

	spans := recorder.Ended()
	for _, query := range []string{"", "", signed, "", signed} {
		hit := testhelper.Receive(t, received, "the request sent by the traced release client")
		assert.Equal(t, query, hit.query)
		span, ok := lo.Find(spans, func(span sdktrace.ReadOnlySpan) bool {
			return span.SpanContext().WithRemote(true).Equal(hit.remote)
		})
		require.True(t, ok, "the received traceparent identifies a completed client span")
		assert.Equal(t, trace.SpanKindClient, span.SpanKind())
		assert.Equal(t, parent.SpanContext(), span.Parent())
		_, hasURL := lo.Find(span.Attributes(), func(a attribute.KeyValue) bool { return a.Key == "url.full" })
		assert.Equal(t, hit.query != signed, hasURL)
	}
}
