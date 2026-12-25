---
status: accepted
build: done
---

# Every request is measured at the edge, and ogen measures its operations

> Extends [[0018-metrics-opt-in-internal-listener]]: what reaches `/metrics` about HTTP. The order
> of [[0025-rate-limiting-hybrid-store-workspace-key]] gains an outermost layer.

Only the ogen servers measured HTTP: each operation has a span and `ogen.server.*` metrics, from the
global providers `telemetry.Setup` installs. A request that no operation answered was not measured
at all:

- a route no ogen server serves: the tracking links and pixel, the short links, unsubscribe and
  confirm, OAuth, JWKS, the SPA;
- a refusal before an API: the body limit's 413, the timeout's 504, a panic the recoverer answered
  with 500. The limiter's 429 has a counter of its own (`ratelimit_rejected`), without a duration.

Those were in the access log and nowhere in metrics or traces.

## Decisions

- **OpenTelemetry's net/http instrumentation (`otelhttp`) is the outermost layer of both
  listeners** (`internal/server`, `instrument`). It measures every request with the status the
  client got: a span named by the semantic conventions and `http.server.request.duration` with the
  request and response body sizes, from the global providers like every other instrument.
- **ogen keeps its own instrumentation**, as it generates it. Its span becomes a child of the
  edge's, and `ogen.server.*` stays the measure of an operation, by `operation_id`. The alerts read
  it as before.
- **A request is named by its route** (`GET /site/workspaces/{workspaceId}/contacts`), as the semantic
  conventions name a server span, and `http.route` is on the edge's span and metrics. The layers
  between copy the request, so the route goes through otelhttp's own `WithRouteTracking` and
  `RouteMiddleware`, placed directly around each router; for an ogen server that is
  `httptelemetry.APIRoute`, which adds the prefix ogen leaves out, since `/site` and `/api` share
  paths. A path no operation takes keeps the prefix it fell under (`/site/`), and a request refused
  before a router (a 413, a 429, a host that serves no such path) has no route. A tool call is a
  request to `/mcp`, not to the `/api` operation it runs in-process (`httptelemetry.EntryRoute`).
- **An MCP request has a span and a metric of its own** by the MCP semantic conventions
  (`internal/mcpserver`, `measured`): `tools/call contacts_list` under `POST /mcp`, and
  `mcp.server.operation.duration`, both by `mcp.method.name` and `gen_ai.tool.name`. The names are
  the server's own; a name it does not have, the arguments, the results and the text of an error are
  not recorded. The conventions continue the trace a caller names in `params._meta`; here the span
  stays in the HTTP request's trace, by the rule of the public listener below.
- **`server.address` and `server.port` are the Instance's** (`SPHERICON_APP_URL`, with the scheme's
  port when it names none), never the request's `Host`. By default `otelhttp` labels with the
  `Host`: a tracking domain is a Workspace's, which ADR 0018 keeps out of labels, and any client may
  send any `Host` or port, each a series of its own.
- **The public listener starts a new trace for every request** (`WithPublicEndpointFn`) and links a
  caller's trace context instead of continuing it, so a client on the internet neither joins our
  traces nor decides their sampling. The internal listener (ADR 0026) continues its caller's trace.
  ogen extracts no trace context of its own.
- **The edge's span holds no credential of the URL**, as the access log holds none: `url.path` is
  `logging.RedactedPath`'s, and a query is recorded as `{redacted}`.
- **The probes are not measured**, as they are not logged.

## Considered options

- **`otelhttp` only, with ogen's instrumentation turned off** (`ogen/otel`): rejected. The edge
  cannot see the operation or its route, which would have to be carried out of ogen by code of our
  own, and the generated clients would lose their spans too.
- **`otelhttp` only around the routes ogen does not serve**: rejected. A refusal before the APIs
  stays unmeasured, and two layers cover parts of the traffic with no measure of the whole.
- **Our own middleware with a histogram**: rejected. `otelhttp` is the conventions' implementation,
  and it is maintained with the SDK we already use.

## Consequences

A self-hoster who scrapes `/metrics` or exports over OTLP gets
`http_server_request_duration_seconds` and the body size histograms for every request, labelled by
method, route, status, scheme, protocol and the Instance's address. A route is a template of the
contract, so the series are bounded by the operations, as those of `ogen.server.*` are. A trace of an API request has two
server spans, the edge's and the operation's below it.
