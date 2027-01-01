package server_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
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
	collectapi "github.com/getsphericon/sphericon/gen/collect"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/apilinks"
	"github.com/getsphericon/sphericon/internal/kernel/applink"
	"github.com/getsphericon/sphericon/internal/kernel/origin"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/kernel/sitelinks"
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
		strings.NewReader(testhelper.JSONOf(t, &collectapi.CollectIdentifyInput{VisitorID: strings.Repeat("x", 100)})))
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

// No span of a request holds a credential of its path or its query: not the edge's, not the one of
// the operation below it (ADR 0204).
func TestSpansHoldNoCredentialOfTheRequestURL(t *testing.T) {
	spans := testhelper.RecordSpans(t)
	env := testhelper.Setup(t)
	for _, target := range []string{
		paths.Hooks + "secret-credential",
		paths.LinkUnsubscribe + "secret-credential",
		applink.At(paths.Site, "join-links", "secret-credential").String(),
		"/preferences?token=secret-credential",
	} {
		env.Serve(httptest.NewRequestWithContext(t.Context(), http.MethodGet, target, nil))
	}

	recorded := spans.Ended()

	attrs := lo.FlatMap(recorded, func(span sdktrace.ReadOnlySpan, _ int) []attribute.KeyValue {
		events := lo.FlatMap(span.Events(), func(event sdktrace.Event, _ int) []attribute.KeyValue { return event.Attributes })
		return append(events, span.Attributes()...)
	})
	values := lo.Map(attrs, func(attr attribute.KeyValue, _ int) string { return string(attr.Key) + "=" + attr.Value.String() })
	named := lo.FlatMap(recorded, func(span sdktrace.ReadOnlySpan, _ int) []string {
		return []string{span.Name(), span.Status().Description}
	})
	leaked := lo.Filter(append(values, named...), func(value string, _ int) bool {
		return strings.Contains(value, "secret-credential")
	})
	assert.Empty(t, leaked)
	recordedPaths := lo.FilterMap(attrs, func(attr attribute.KeyValue, _ int) (string, bool) {
		return attr.Value.AsString(), attr.Key == "url.path"
	})
	assert.ElementsMatch(t, []string{
		paths.Hooks + "{redacted}",
		paths.LinkUnsubscribe + "{redacted}",
		"/ui/join-links/{redacted}",
		"/preferences",
	}, recordedPaths)
	assert.Contains(t, values, "url.query={redacted}")
}

// A request is named by the route that answered it, with the prefix of the API and never with a value
// of the path, so two APIs that share a path stay apart. A path no route takes keeps the prefix it
// fell under.
func TestTheEdgeNamesARequestByItsRoute(t *testing.T) {
	spans := testhelper.RecordSpans(t)
	env := testhelper.Setup(t)
	requests := []struct{ method, target, name string }{
		{http.MethodGet, sitelinks.ContactsList("1").String(), "GET /ui/workspaces/{workspaceId}/contacts"},
		{http.MethodGet, apilinks.ContactsList().String(), "GET /api/contacts"},
		{http.MethodPost, applink.At(paths.Collect, "events").String(), "POST /collect/events"},
		{http.MethodGet, applink.At(paths.Forms, "config").On(origin.Origin(env.AppURL)), "GET /forms/config"},
		{http.MethodGet, applink.At(paths.Staff, "me").String(), "GET /ui-staff/me"},
		{http.MethodGet, paths.Hooks + "missing", "GET /hooks/{key}"},
		{http.MethodGet, paths.Media + "missing", "GET /media/{key}"},
		{http.MethodGet, paths.LinkUnsubscribe + "missing", "GET /e/u/{token}"},
		{http.MethodGet, applink.At(paths.Site, "no-such-route").String(), "GET /ui/"},
		{http.MethodGet, applink.At(paths.Staff, "no-such-route").String(), "GET /ui-staff/"},
		{http.MethodGet, "/preferences", "GET /"},
	}
	for _, request := range requests {
		env.Serve(httptest.NewRequestWithContext(t.Context(), request.method, request.target, nil))
	}
	// A Workspace's own Tracking host serves the links beside the router of the Instance's host.
	onTrackingHost := httptest.NewRequestWithContext(t.Context(), http.MethodGet, paths.LinkClick+"missing", nil)
	onTrackingHost.Host = fixtures.TrackingDomainServingHost
	env.Serve(onTrackingHost)

	want := lo.Map(requests, func(request struct{ method, target, name string }, _ int) string { return request.name })
	assert.ElementsMatch(t, append(want, "GET /e/c/{token}"), lo.Map(edgeSpans(spans), func(span sdktrace.ReadOnlySpan, _ int) string { return span.Name() }))
}

// The request metrics carry the same route.
func TestTheEdgeMeasuresARequestUnderItsRoute(t *testing.T) {
	metricstest.StartMetrics(t)
	env := testhelper.Setup(t)

	rec := env.Serve(httptest.NewRequestWithContext(t.Context(), http.MethodGet, apilinks.ContactsList().String(), nil))

	require.Equal(t, http.StatusUnauthorized, rec.Code)
	measured := metricstest.ScrapeMetrics(t).Value(t, "http_server_request_duration_seconds", map[string]string{
		"http_route":                "/api/contacts",
		"http_response_status_code": "401",
	})
	assert.InDelta(t, 1, measured, 0)
}

// A tool call runs an operation of /api inside the request to /mcp, whose route stays its own.
func TestTheEdgeNamesAToolCallByTheMCPRoute(t *testing.T) {
	spans := testhelper.RecordSpans(t)
	env := testhelper.Setup(t)
	session := env.MCPClient(t, env.ScopedBearerFor(t, fixtures.AcmeID, apitokens.ScopeContactsRead))

	_, err := session.CallTool(t.Context(), &mcp.CallToolParams{Name: "contacts_list"})
	require.NoError(t, err)

	names := lo.Uniq(lo.Map(edgeSpans(spans), func(span sdktrace.ReadOnlySpan, _ int) string { return span.Name() }))
	assert.Contains(t, names, "POST "+paths.MCP)
	assert.Empty(t, lo.Filter(names, func(name string, _ int) bool { return strings.Contains(name, paths.API+"/") }))
}

// edgeSpans are the spans of the requests themselves, not those of the operations below them.
func edgeSpans(spans *tracetest.SpanRecorder) []sdktrace.ReadOnlySpan {
	return lo.Filter(spans.Ended(), func(span sdktrace.ReadOnlySpan, _ int) bool {
		return !span.Parent().IsValid() && span.SpanKind() == trace.SpanKindServer
	})
}
