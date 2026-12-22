// Package analyticsstore is the Analytics store (ADR 0347): a process of its own that keeps a copy of
// each Workspace's Events in an embedded DuckDB file and answers the Event tests of a Condition as the
// sets of Contact ids that pass them. It is a Go module of its own because it is the only code that
// links DuckDB (cgo); the main module and its image never import it, and the app reaches the store
// over the HTTP API whose format ee/domain/insights/analyticsclient defines.
//
// Postgres stays the source of truth. The store loads from it over a read-only connection, one pass at
// a time up to the safe horizon (ADR 0251), and commits each batch with its cursor in one DuckDB
// transaction. A Workspace answers 409 (loading) until its first load is done, and every answer
// carries the watermark it is as of, so the app falls back to Postgres whenever the store cannot
// answer in time.
//
// Governed by ee/LICENSE.
package analyticsstore
