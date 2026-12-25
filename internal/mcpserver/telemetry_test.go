package mcpserver_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel/attribute"
	otelcodes "go.opentelemetry.io/otel/codes"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"

	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/testhelper/metricstest"
)

// A tool call has a span of its own, named by the tool, between the request to /mcp and the /api
// operation it runs. Its arguments, and a name that is no tool, are the caller's text and are nowhere.
func TestMCPToolCallHasASpanNamedByTheTool(t *testing.T) {
	spans := testhelper.RecordSpans(t)
	env := testhelper.Setup(t)
	session := env.MCPClient(t, env.ScopedBearerFor(t, fixtures.AcmeID, apitokens.ScopeContactsRead))

	listed := call(t, session, "contacts_list", nil)
	refused := call(t, session, "contacts_get", map[string]any{"contactId": "999999"})
	_, err := session.CallTool(t.Context(), &mcp.CallToolParams{Name: "made_up_tool"})
	require.False(t, listed.IsError, listed.Text)
	require.True(t, refused.IsError, refused.Text)
	require.ErrorContains(t, err, "unknown tool")

	ended := spans.Ended()
	named := lo.KeyBy(ended, func(span sdktrace.ReadOnlySpan) string { return span.Name() })
	list, missing, unknown := named["tools/call contacts_list"], named["tools/call contacts_get"], named["tools/call"]
	require.NotNil(t, list)
	require.NotNil(t, missing)
	require.NotNil(t, unknown)
	assert.Subset(t, list.Attributes(), []attribute.KeyValue{
		attribute.String("mcp.method.name", "tools/call"),
		attribute.String("gen_ai.tool.name", "contacts_list"),
	})
	assert.Equal(t, otelcodes.Unset, list.Status().Code)
	assert.Equal(t, otelcodes.Error, missing.Status().Code)
	assert.Contains(t, missing.Attributes(), attribute.String("error.type", "_OTHER"))
	assert.Equal(t, otelcodes.Unset, unknown.Status().Code)
	assert.Contains(t, unknown.Attributes(), attribute.String("rpc.response.status_code", "-32602"))

	parent, found := lo.Find(ended, func(span sdktrace.ReadOnlySpan) bool { return span.SpanContext().SpanID() == list.Parent().SpanID() })
	require.True(t, found)
	assert.Equal(t, http.MethodPost+" /mcp", parent.Name())
	_, found = lo.Find(ended, func(span sdktrace.ReadOnlySpan) bool { return span.Parent().SpanID() == list.SpanContext().SpanID() })
	assert.True(t, found, "the /api operation is under the tool call")

	recorded := lo.FlatMap([]sdktrace.ReadOnlySpan{list, missing, unknown}, func(span sdktrace.ReadOnlySpan, _ int) []string {
		return lo.Map(span.Attributes(), func(attr attribute.KeyValue, _ int) string { return attr.Value.String() })
	})
	callersOwn := lo.Filter(recorded, func(value string, _ int) bool {
		return strings.Contains(value, "999999") || strings.Contains(value, "made_up_tool")
	})
	assert.Empty(t, callersOwn)
}

// The request metric tells the tools apart, and a failed call from one that worked.
func TestMCPToolCallsAreMeasuredByTool(t *testing.T) {
	metricstest.StartMetrics(t)
	env := testhelper.Setup(t)
	session := env.MCPClient(t, env.ScopedBearerFor(t, fixtures.AcmeID, apitokens.ScopeContactsRead))

	listed := call(t, session, "contacts_list", nil)
	refused := call(t, session, "contacts_get", map[string]any{"contactId": "999999"})

	scrape := metricstest.ScrapeMetrics(t)
	worked := scrape.Value(t, "mcp_server_operation_duration_seconds", map[string]string{
		"mcp_method_name": "tools/call", "gen_ai_tool_name": "contacts_list",
	})
	failed := scrape.Value(t, "mcp_server_operation_duration_seconds", map[string]string{
		"mcp_method_name": "tools/call", "gen_ai_tool_name": "contacts_get", "error_type": "_OTHER",
	})

	require.False(t, listed.IsError, listed.Text)
	require.True(t, refused.IsError, refused.Text)
	assert.InDelta(t, 1, worked, 0)
	assert.InDelta(t, 1, failed, 0)
}
