---
status: accepted
build: [2738]
---

# Intake is counted where it is written, with no tenant label

## Context

An operator could not tell whether data was still arriving: an Event source's platform stopped
forwarding, every call it had made was answered 200, and nothing failed, so nothing alarmed. Request
metrics show that calls arrive; nothing shows what each call became. Products that ingest events count
the stages apart: PostHog's capture service, Sentry's Relay and RudderStack each have separate series for
received, accepted and dropped. A count of zero must also read as zero, not as a missing series, or an
alarm cannot tell a quiet Instance from a broken exporter.

## Decision

The app exports four OpenTelemetry counters, each added at the point the fact happens, not at the request:

| Counter                  | Unit        | Labels                          | Counted when                                              |
| ------------------------ | ----------- | ------------------------------- | --------------------------------------------------------- |
| `ingest.events.received` | `{event}`   | `channel`, `platform`           | An Event or Identify is read off a call, before any check |
| `ingest.events.written`  | `{event}`   | `channel`, `platform`           | It is stored (a Backfill included)                        |
| `ingest.refusals`        | `{event}`   | `channel`, `platform`, `reason` | It is refused, with the refusal's reason                  |
| `contacts.writes`        | `{contact}` | `op`, `origin`                  | A Contact is created, updated, merged or erased           |

- `channel` is `source` (an Event source), `api` (the external API) or `tracker` (the first-party tracker).
- `platform` is the Event source's platform, from its closed enum, and `none` for the other channels.
- `reason`, `op` and `origin` are closed enums (rule 19 of docs/standards/review-rules.md), declared next
  to the counters.
- Names follow the OpenTelemetry naming rules: lowercase, dot-separated, no `_total` and no unit in the
  name. Each counter is created at start with every label combination at 0, as the queue gauges report 0
  while idle, so silence is a value.

No label names a Workspace, an Event source or a Contact (ADR 0018). Plausible keeps per-site figures out
of its Prometheus metrics for the same reason; RudderStack and Jitsu put tenant labels on theirs, which
grows the series with every customer and lets a scrape read across tenants. What one Workspace receives is
answered from its own rows: a **Quiet Event source** is a Needs attention item, read from when the source
last delivered.

## Consequences

The names and labels are a contract with every dashboard and alert a self-hoster builds on them: a
rename is a breaking change of the release that makes it. A new channel, platform, reason, operation or
origin is an addition, not a break.
