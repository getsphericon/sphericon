---
status: accepted
build: [2364, 2365, 2366, 2367, 2368]
---

# Logs stay on stdout and join traces by id; telemetry leaves only over OTLP

> Extends [[0018-metrics-opt-in-internal-listener]] and
> [[0204-every-request-is-measured-at-the-edge-and-ogen-measures-its-operations]]: what the app
> measures beyond the edge, and how an operator's backend receives it.

An operator should see why a request was slow or failed without reading the code. The app already
has spans and metrics at the HTTP edge, per ogen operation and per river job, and one JSON access
log line per request. It had gaps: no span for a database query or for an outbound call (the
system email provider, the messaging channels, webhooks, the sign-in provider), no way to go from a
log line to its trace, a recovered panic visible only in the log, and no example of the
`OTEL_CONFIG_FILE` it reads, so no test that an export actually leaves.

The app stays neutral about where its telemetry goes. It speaks the standards, and an operator's
collector does the rest.

## Decisions

- **Logs are JSON lines on stdout, and only there.** No OpenTelemetry log bridge, no OTLP logs:
  the container's log driver or an operator's agent collects stdout, as for any container. The
  configuration reference stops promising a logs signal.
- **Every line logged inside a span carries `trace_id` and `span_id`**, the field names of the
  OpenTelemetry logs data model, beside `request_id` and `correlation_id`. A log line and its trace
  are joined by id, which is what the log bridge would have bought.
- **Traces and metrics leave over OTLP**, configured by the declarative `OTEL_CONFIG_FILE`, with no
  exporter or vendor of the app's own. The documentation carries an example file (OTLP/HTTP to a
  local collector, traces and metrics, `parentbased_always_on`), and a test loads that file and
  checks that spans and metrics reach an OTLP receiver. `/metrics` stays the opt-in pull
  alternative of ADR 0018.
- **Database queries have spans**: a pgx tracer on both pools (database/sql through pgx and
  river's). The span carries the statement text, never its arguments.
- **Outbound calls have spans and client metrics**: every outbound `http.Client` goes through
  `otelhttp`'s transport, and the AWS SDK client of the system email provider through the SDK's
  OpenTelemetry middleware. The instrumentation redacts its known sensitive query keys by default.
  For clients whose URLs can carry credentials in paths or other query parameters (webhooks,
  Telegram and signed release downloads), client spans omit the full URL and free-form error
  descriptions.
- **A recovered panic is recorded on its span**: status Error and an `exception` event with the
  stack, besides the log line it already has.
- **What stays out**: process metrics (CPU, memory, descriptors) are the orchestrator's to report;
  `/readyz` keeps checking only the database, since a lagging job queue would take every replica out
  of the load balancer at once. A lagging queue is an alert on `river.queue.oldest_available_age`.
