package mcpserver

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"time"

	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/metric"

	// The last version of the conventions with MCP's names: they moved to a repository of their own,
	// which the SDK has no package of yet.
	semconv "go.opentelemetry.io/otel/semconv/v1.41.0"
	"go.opentelemetry.io/otel/semconv/v1.41.0/mcpconv"
	"go.opentelemetry.io/otel/trace"
)

const otelScope = "github.com/getsphericon/sphericon/internal/mcpserver"

// callerErrors are the JSON-RPC codes of a request the server could not serve because of what the
// caller sent; the conventions do not count them as errors.
var callerErrors = []int64{jsonrpc.CodeParseError, jsonrpc.CodeInvalidRequest, jsonrpc.CodeMethodNotFound, jsonrpc.CodeInvalidParams}

// measured records a span and mcp.server.operation.duration for every MCP request by the MCP semantic
// conventions (ADR 0204), so tool calls are told apart by gen_ai.tool.name. The arguments and the
// result of a call hold a Workspace's data and are never recorded, and neither is the text of an error.
//
// The span is a child of the HTTP request's. The conventions would continue the trace the caller
// names in params._meta, which a client on the internet may not do here.
//
// tools and prompts are the names the server has: another name is the caller's own text and is left
// out. The SDK refuses an unknown method before its middleware.
func measured(tools, prompts map[string]bool, now func() time.Time) (mcp.Middleware, error) {
	duration, err := mcpconv.NewServerOperationDuration(otel.Meter(otelScope),
		metric.WithExplicitBucketBoundaries(0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10, 30, 60, 120, 300))
	if err != nil {
		return nil, fmt.Errorf("create the MCP request metric: %w", err)
	}
	tracer := otel.Tracer(otelScope)
	return func(next mcp.MethodHandler) mcp.MethodHandler {
		return func(ctx context.Context, method string, req mcp.Request) (mcp.Result, error) {
			name, attrs := method, []attribute.KeyValue(nil)
			switch params := req.GetParams().(type) {
			case *mcp.CallToolParamsRaw:
				attrs = append(attrs, semconv.GenAIOperationNameExecuteTool)
				if params != nil && tools[params.Name] {
					name += " " + params.Name
					attrs = append(attrs, semconv.GenAIToolName(params.Name))
				}
			case *mcp.GetPromptParams:
				if params != nil && prompts[params.Name] {
					name += " " + params.Name
					attrs = append(attrs, semconv.GenAIPromptName(params.Name))
				}
			}
			start := now()
			ctx, span := tracer.Start(ctx, name, trace.WithSpanKind(trace.SpanKindServer),
				trace.WithAttributes(append(slices.Clone(attrs), semconv.McpMethodNameKey.String(method))...))
			defer span.End()

			res, err := next(ctx, method, req)

			outcome, failed := outcomeOf(res, err)
			span.SetAttributes(outcome...)
			if failed {
				span.SetStatus(codes.Error, "")
			}
			duration.Record(ctx, now().Sub(start).Seconds(), mcpconv.MethodNameAttr(method), append(attrs, outcome...)...)
			return res, err
		}
	}, nil
}

// outcomeOf is what the conventions record of an answer, and whether it is a failure: a JSON-RPC
// error by its code, a tool's own error as `_OTHER`.
func outcomeOf(res mcp.Result, err error) (attrs []attribute.KeyValue, failed bool) {
	if err != nil {
		// The SDK answers an error without a code as an internal one.
		code := int64(jsonrpc.CodeInternalError)
		if wire, ok := errors.AsType[*jsonrpc.Error](err); ok {
			code = wire.Code
		}
		status := strconv.FormatInt(code, 10)
		attrs = append(attrs, semconv.RPCResponseStatusCode(status))
		if slices.Contains(callerErrors, code) {
			return attrs, false
		}
		return append(attrs, semconv.ErrorTypeKey.String(status)), true
	}
	if call, ok := res.(*mcp.CallToolResult); ok && call != nil && call.IsError {
		return []attribute.KeyValue{semconv.ErrorTypeOther}, true
	}
	return nil, false
}
