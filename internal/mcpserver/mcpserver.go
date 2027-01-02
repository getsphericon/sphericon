// Package mcpserver mounts the MCP surface at /mcp (ADR 0016). It is a projection
// of the external /api contract, not a second implementation: tools are generated
// from the embedded OpenAPI document and each call is dispatched in-process through
// the same ogen server with the caller's own Bearer token, so workspace scoping,
// token scopes, validation and RFC 7807 errors are the /api ones by construction.
//
// An MCP client does not choose an API version (ADR 0222): /mcp ignores a Sphericon-Version header,
// and a call is dispatched without one, so it is answered at the version its Connection pinned.
package mcpserver

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	apiauth "github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/api/problem"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/kernel/untrusted"
)

const instructions = "Sphericon marketing automation. Tools mirror the Sphericon external API and act on " +
	"the workspace of the Bearer API token used to connect, or, when the connection is to an Organization, on that " +
	"Organization's workspaces and people; results and errors are the API's. " +
	"An id is a string of decimal digits. " +
	"A tool that changes an Organization or sends asks the person at the client to approve it before it runs; when they do not, call it again only if they ask you to." +
	untrustedInstructions

// listTTL is how long a client may keep the lists of tools and prompts. They change with a release, and
// the tools also with the token's scopes and its User's Role.
const listTTL = time.Minute

// Authenticator validates a Bearer credential, a Workspace's or an Organization's (the external
// API's security handler). A tool call meets its operation's scopes when it is dispatched to /api.
type Authenticator interface {
	AuthenticateMCP(ctx context.Context, token string) (context.Context, error)
}

var _ Authenticator = (*apiauth.ExternalSecurityHandler)(nil)

// New builds the /mcp http.Handler: Streamable HTTP, stateless, one tool per
// operation of the projection and tool_schema. api is the external API handler serving under
// /api; auth validates the connecting Bearer token.
//
// A non-empty resourceMetadataURL is the RFC 9728 protected resource metadata URL that the
// WWW-Authenticate header of 401 responses advertises to OAuth clients (claude.ai connectors, MCP
// authorization spec). approvals asks a person before a call that sends (ADR 0365).
func New(tools *Projection, api http.Handler, auth Authenticator, resourceMetadataURL string, approvals Approvals) (http.Handler, error) {
	books, err := shippedPrompts()
	if err != nil {
		return nil, fmt.Errorf("load prompts: %w", err)
	}
	toolNames, promptNames := map[string]bool{toolSchemaName: true}, make(map[string]bool, len(books))
	for _, op := range tools.ops {
		toolNames[op.tool.Name] = true
	}
	for _, book := range books {
		promptNames[book.name] = true
	}
	measure, err := measured(toolNames, promptNames, approvals.Now)
	if err != nil {
		return nil, err
	}
	// The server is built at the first request: adding a tool encodes its whole input schema
	// (go-sdk), a cost an Instance pays once and one that serves no MCP request needs never pay.
	server := sync.OnceValue(func() *mcp.Server {
		srv := mcp.NewServer(&mcp.Implementation{Name: "sphericon", Version: "1"}, &mcp.ServerOptions{
			Instructions: instructions,
			// The defaults promise log messages and notifications of a changed list, which a stateless
			// server that answers JSON never sends.
			Capabilities: &mcp.ServerCapabilities{Tools: &mcp.ToolCapabilities{}, Prompts: &mcp.PromptCapabilities{}},
			// The lists answer what the connecting token may see: a shared cache must not serve one token's
			// to another.
			SetCacheable: func(_ context.Context, _ mcp.Request, c *mcp.Cacheable) {
				c.CacheScope = "private"
				c.TTLMs = int(listTTL.Milliseconds())
			},
		})
		for _, op := range tools.ops {
			srv.AddTool(op.tool, op.handler(api, approvals))
		}
		srv.AddTool(schemaTool(), tools.readSchema)
		for _, book := range books {
			srv.AddPrompt(book.prompt(), book.handler)
		}
		// Measured first, so that a call the access check refuses is measured too.
		srv.AddReceivingMiddleware(measure, tools.access())
		return srv
	})
	streamable := mcp.NewStreamableHTTPHandler(
		func(*http.Request) *mcp.Server { return server() },
		&mcp.StreamableHTTPOptions{Stateless: true, JSONResponse: true, PropagateRequestCancellation: true},
	)
	return requireToken(auth, resourceMetadataURL, streamable), nil
}

// access lists to the connecting token the tools it may call and no other, and refuses a direct call
// to a send-class tool unless the token carries mcp:send. A direct call to any other tool the token
// may not call is refused by /api, which says what is missing.
func (p *Projection) access() mcp.Middleware {
	ops := make(map[string]*operation, len(p.ops))
	for _, op := range p.ops {
		ops[op.tool.Name] = op
	}
	return func(next mcp.MethodHandler) mcp.MethodHandler {
		return func(ctx context.Context, method string, req mcp.Request) (mcp.Result, error) {
			switch method {
			case "prompts/list":
				// The shipped prompts are about a Workspace's tools, which an Organization's credential has
				// none of.
				res, err := next(ctx, method, req)
				list, ok := res.(*mcp.ListPromptsResult)
				if err != nil || !ok || apiauth.GetOrganizationTokenAuth(ctx) == nil {
					return res, err
				}
				kept := *list
				kept.Prompts = []*mcp.Prompt{}
				return &kept, nil
			case "prompts/get":
				if apiauth.GetOrganizationTokenAuth(ctx) != nil {
					return nil, &jsonrpc.Error{Code: jsonrpc.CodeInvalidParams, Message: "an Organization's credential has no prompts: they are about a Workspace's tools"}
				}
			case "tools/list":
				res, err := next(ctx, method, req)
				list, ok := res.(*mcp.ListToolsResult)
				if err != nil || !ok {
					return res, err
				}
				kept := *list
				kept.Tools = slices.DeleteFunc(slices.Clone(list.Tools), func(t *mcp.Tool) bool {
					if t.Name == toolSchemaName {
						return len(p.onDemand(ctx)) == 0
					}
					return !ops[t.Name].openTo(ctx)
				})
				return &kept, nil
			case "tools/call":
				if params, ok := req.GetParams().(*mcp.CallToolParamsRaw); ok && ops[params.Name].locked(ctx) {
					return toolError("refused: " + params.Name + " is a send-class tool and needs the " + string(apitokens.ScopeMcpSend) + " scope on the API token"), nil
				}
			}
			return next(ctx, method, req)
		}
	}
}

// openTo reports whether the connecting token may call the operation. An operation of an
// Organization takes an Organization's credential, and every other one, whatever scopes it asks
// for, a Workspace's (ADR 0412).
func (op *operation) openTo(ctx context.Context) bool {
	if op.organization {
		return apiauth.GetOrganizationTokenAuth(ctx) != nil &&
			apiauth.RequireOrganizationScopes(ctx, op.organizationScopes) == nil
	}
	return apiauth.GetTokenAuth(ctx) != nil && !op.locked(ctx) &&
		apiauth.RequireAccess(ctx, op.scopes, op.permissions) == nil
}

// locked reports whether the operation is send-class and the connecting Workspace token lacks
// mcp:send. A name that is no tool has no operation and is left to the SDK to refuse, and an
// Organization's credential is refused by /api, which names the one the operation takes.
func (op *operation) locked(ctx context.Context) bool {
	return op != nil && op.effect == effectSend && apiauth.GetTokenAuth(ctx) != nil && !canSend(ctx)
}

// canSend reports whether the connecting token, which requireToken authenticated, carries mcp:send.
func canSend(ctx context.Context) bool {
	return apiauth.HasScope(apiauth.GetTokenAuth(ctx), apitokens.ScopeMcpSend)
}

// requireToken rejects requests without a valid Bearer API token (401).
func requireToken(auth Authenticator, metadataURL string, next http.Handler) http.Handler {
	challenge := func(w http.ResponseWriter, params ...string) {
		if metadataURL != "" {
			params = append(params, fmt.Sprintf("resource_metadata=%q", metadataURL))
		}
		w.Header().Set("WWW-Authenticate", "Bearer "+strings.Join(params, ", "))
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := apiauth.Bearer(r.Header.Get("Authorization"))
		if token == "" {
			challenge(w)
			problem.WriteDetail(r.Context(), w, http.StatusUnauthorized, "missing bearer token")
			return
		}
		authed, err := auth.AuthenticateMCP(r.Context(), token)
		if err != nil {
			if errors.Is(err, apiauth.ErrUnauthorized) {
				challenge(w, `error="invalid_token"`)
				problem.WriteDetail(r.Context(), w, http.StatusUnauthorized, "invalid bearer token")
				return
			}
			// A rate limit, or a valid credential refused for a reason of its own (an Agent connection
			// whose User is not admitted), answers as on /api.
			problem.ErrorHandler(r.Context(), w, r, err)
			return
		}
		// The token's context goes on to every tool call of the request: the send lock reads it, and the
		// /api request a call dispatches is not authenticated or charged again (ExternalSecurityHandler).
		next.ServeHTTP(w, r.WithContext(context.WithValue(authed, mcpRequestKey{}, authed)))
	})
}

// mcpRequestKey carries the /mcp request's own context to the tool call it runs.
type mcpRequestKey struct{}

// boundToRequest ends ctx when the /mcp request that runs the call ends (a request timeout, a
// client that hung up). Before protocol 2026-07-28 the SDK runs a tool on a context that keeps the
// request's values but not its end (PropagateRequestCancellation binds only the newer protocol), so
// without this the /api call would run on after nobody can read its answer.
func boundToRequest(ctx context.Context) (context.Context, context.CancelFunc) {
	request, ok := ctx.Value(mcpRequestKey{}).(context.Context)
	if !ok {
		return context.WithCancel(ctx)
	}
	ctx, cancel := context.WithCancelCause(ctx)
	stop := context.AfterFunc(request, func() { cancel(context.Cause(request)) })
	// The request's deadline too, which a batch reads to answer before it (batch.Deadline).
	endDeadline := context.CancelFunc(func() {})
	if deadline, ok := request.Deadline(); ok {
		ctx, endDeadline = context.WithDeadline(ctx, deadline)
	}
	return ctx, func() {
		stop()
		endDeadline()
		cancel(nil)
	}
}

// handler dispatches a tool call to the /api handler as the caller, once a person approved it when
// the operation needs that (approvals.go).
func (op *operation) handler(api http.Handler, approvals Approvals) mcp.ToolHandler {
	return func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		ctx, cancel := boundToRequest(ctx)
		defer cancel()
		args := map[string]any{}
		if len(req.Params.Arguments) > 0 {
			if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
				return toolError("arguments must be a JSON object: " + err.Error()), nil
			}
			// A JSON null leaves no map to write to.
			if args == nil {
				args = map[string]any{}
			}
		}
		if refusal := op.withheldIn(args); refusal != "" {
			return toolError(refusal), nil
		}
		c := &call{op: op, api: api, approvals: approvals, req: req, args: args}
		return c.run(ctx), nil
	}
}

// request builds the in-process /api request for the given tool arguments, which it consumes.
func (op *operation) request(ctx context.Context, args map[string]any, extra *mcp.RequestExtra) (*http.Request, error) {
	path := op.path
	// The Organization is the credential's: no argument names it.
	if organization := apiauth.GetOrganizationTokenAuth(ctx); op.organization && organization != nil {
		path = strings.ReplaceAll(path, "{"+organizationParameter+"}", strconv.FormatInt(organization.Caller.OrganizationID, 10))
	}
	query := url.Values{}
	headers := http.Header{}
	for _, p := range op.params {
		v := args[p.argument]
		delete(args, p.argument)
		// A null is an argument left out.
		if v == nil {
			continue
		}
		values := scalars(v)
		switch p.in {
		case openapi3.ParameterInPath:
			path = strings.ReplaceAll(path, "{"+p.name+"}", url.PathEscape(values[0]))
		case openapi3.ParameterInQuery:
			query[p.name] = values
		case openapi3.ParameterInHeader:
			headers.Set(p.name, values[0])
		}
	}
	// Only a call /api refuses for its credential's kind leaves the Organization unfilled.
	if op.organization {
		path = strings.ReplaceAll(path, "{"+organizationParameter+"}", "0")
	}
	if strings.Contains(path, "{") {
		return nil, errors.New("missing required path argument for " + op.path)
	}

	// A request a server receives always has a body, if an empty one: the handlers read it unasked.
	var body io.Reader = http.NoBody
	switch {
	case op.bodyWhole:
		if v, ok := args[bodyArgument]; ok {
			delete(args, bodyArgument)
			raw, err := json.Marshal(v)
			if err != nil {
				return nil, err
			}
			body = bytes.NewReader(raw)
		}
	case op.bodyType != "":
		payload := map[string]any{}
		for field := range op.bodyFields {
			if v, ok := args[field]; ok {
				payload[field] = v
				delete(args, field)
			}
		}
		raw, err := json.Marshal(payload)
		if err != nil {
			return nil, err
		}
		body = bytes.NewReader(raw)
	}
	if len(args) > 0 {
		unknown := slices.Sorted(maps.Keys(args))
		return nil, errors.New("unknown arguments: " + strings.Join(unknown, ", "))
	}

	target := paths.API + path
	if len(query) > 0 {
		target += "?" + query.Encode()
	}
	httpReq, err := http.NewRequestWithContext(ctx, op.method, target, body)
	if err != nil {
		return nil, err
	}
	maps.Copy(httpReq.Header, headers)
	if body != http.NoBody {
		httpReq.Header.Set("Content-Type", op.bodyType)
	}
	httpReq.Header.Set("Accept", "application/json")
	// The caller's own token: the /api security handler authenticates and scopes it.
	if extra != nil && extra.Header != nil {
		httpReq.Header.Set("Authorization", extra.Header.Get("Authorization"))
	}
	return httpReq, nil
}

// scalars renders an argument as one or more query/path/header strings.
func scalars(v any) []string {
	if list, ok := v.([]any); ok {
		out := make([]string, 0, len(list))
		for _, item := range list {
			out = append(out, scalar(item))
		}
		if len(out) == 0 {
			return []string{""}
		}
		return out
	}
	return []string{scalar(v)}
}

func scalar(v any) string {
	if f, ok := v.(float64); ok {
		return strconv.FormatFloat(f, 'f', -1, 64)
	}
	return fmt.Sprint(v)
}

// result maps the /api response to a tool result: the body on success, with every value its
// schema marks `x-untrusted` wrapped (internal/kernel/untrusted), and the body (the RFC 7807
// problem) as a tool error otherwise. A success body its schema says is JSON and that does not
// parse is refused: passing it on would pass its untrusted values unmarked.
func (op *operation) result(code int, raw []byte) *mcp.CallToolResult {
	status := fmt.Sprintf("HTTP %d %s", code, http.StatusText(code))
	body := bytes.TrimSpace(raw)
	if code >= http.StatusBadRequest {
		if op.organization {
			body = untrustedRefusal(body)
		}
		return toolError(status + ": " + string(body))
	}
	if len(body) == 0 {
		return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: status}}}
	}
	if op.response != nil {
		wrapped, err := untrusted.WrapJSON(body, op.response)
		if err != nil {
			return toolError(status + ": the response is not the JSON its schema describes: " + err.Error())
		}
		body = wrapped
	}
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: string(body)}}}
}

func toolError(msg string) *mcp.CallToolResult {
	return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: msg}}}
}
