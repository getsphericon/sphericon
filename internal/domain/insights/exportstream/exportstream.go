// Package exportstream is what every Export stream shares (ADR 0045 and 0251, GLOSSARY: Export
// stream): the opaque (written_xid, id) cursor, the keyset query predicates, the page
// size, the NDJSON page encoder and the check of an encoded row against the TypeSpec
// row schema. A stream adds only its row type (with Position), its fetch query and its
// operation; see events.go for the smallest example.
//
// Core code: Streams asks the Edition whether the `export` license is on (and the Audit log
// whether the `audit` one is) before it serves a stream; without it a stream is ErrNotOffered,
// which every surface maps once (review rule 15).
package exportstream

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"

	"entgo.io/ent/dialect/sql"

	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// ErrBadCursor means a cursor token is not one this package issued: a malformed or foreign
// value is refused (an unknown reference) instead of silently restarting a consumer from zero.
var ErrBadCursor = validation.InvalidReference("exportstream: invalid cursor", i18n.ErrorsExportCursorInvalid)

// ErrNotOffered means the Instance does not offer the Export streams: without the `export`
// license the feature is absent, like /staff, and a stream is not found (ADR 0045).
var ErrNotOffered = validation.NotFound("exportstream: the export streams are not offered", i18n.ErrorsNotFound)

// License is the Edition's answer whether the `export` feature is licensed (ADR 0045).
type License interface {
	Licensed() bool
}

// Streams serves the Export streams of a Workspace behind their licenses.
type Streams struct {
	export   License
	audit    AuditReader
	erasures ErasureReader
	removals RemovalReader
}

// New builds the streams over the export license and the Edition's readers.
func New(export License, audit AuditReader, erasures ErasureReader, removals RemovalReader) *Streams {
	return &Streams{export: export, audit: audit, erasures: erasures, removals: removals}
}

// offered reports whether the Instance offers the Export streams.
func (st *Streams) offered() bool { return st != nil && st.export != nil && st.export.Licensed() }

// Cursor is a position in a stream: every row at or after (XID, ID) in (written_xid, id)
// order, XID being the transaction that last wrote the row (ADR 0251). The zero Cursor is the
// beginning of the stream. It is inclusive, and the cursor a page hands back is the position
// right after its last row (Following), so a row that shares its transaction with the last row of
// a page is never skipped and never repeated.
type Cursor struct {
	XID uint64
	ID  int64
}

// IsZero reports whether c is the beginning of the stream.
func (c Cursor) IsZero() bool { return c.XID == 0 && c.ID == 0 }

// Following is the position right after c: ids are integers, so the successor of
// (written_xid, id) among the rows of one transaction is (written_xid, id+1).
func (c Cursor) Following() Cursor {
	return Cursor{XID: c.XID, ID: c.ID + 1}
}

// cursorVersion starts what a token encodes: the order it positions in. A release before the
// transaction order issued `<updated_at microseconds>:<id>`, which read as a transaction id is far
// past every transaction and would page forever with no row; without this prefix it is refused.
const cursorVersion = "xid:"

// String is the opaque token of c, empty for the beginning of the stream.
func (c Cursor) String() string {
	if c.IsZero() {
		return ""
	}
	raw := cursorVersion + strconv.FormatUint(c.XID, 10) + ":" + strconv.FormatInt(c.ID, 10)
	return base64.RawURLEncoding.EncodeToString([]byte(raw))
}

// ParseCursor reads a token String issued. An empty token is the beginning of the stream;
// anything else that String could not have produced is ErrBadCursor.
func ParseCursor(token string) (Cursor, error) {
	if token == "" {
		return Cursor{}, nil
	}
	raw, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil {
		return Cursor{}, ErrBadCursor
	}
	body, ok := strings.CutPrefix(string(raw), cursorVersion)
	if !ok {
		return Cursor{}, ErrBadCursor
	}
	xid, id, ok := strings.Cut(body, ":")
	if !ok {
		return Cursor{}, ErrBadCursor
	}
	x, err := strconv.ParseUint(xid, 10, 63)
	if err != nil {
		return Cursor{}, ErrBadCursor
	}
	n, err := strconv.ParseInt(id, 10, 64)
	if err != nil || n < 1 {
		return Cursor{}, ErrBadCursor
	}
	return Cursor{XID: x, ID: n}, nil
}

// Seek is the keyset predicate of a stream's query: rows at or after the cursor and written by a
// transaction below the oldest one still running, so a page never passes a row that has yet to
// commit (ADR 0251). Pass it to an ent query's Where as a predicate of that entity
// (`predicate.Event(exportstream.Seek(c))`). It reads the entity's `written_xid` and `id`
// columns, which the index on (workspace_id, written_xid, id) covers.
func Seek(after Cursor) func(*sql.Selector) {
	return func(s *sql.Selector) {
		// raw sql: the horizon reads the server views pg_stat_activity and pg_snapshot_xip, and a keyset
		// row-value comparison (written_xid, id) >= (...); ent has no entity for the views, and its tuple
		// comparisons (sql.CompositeGT, sql.CompositeLT) have no inclusive form.
		s.Where(sql.P(func(b *sql.Builder) {
			b.WriteString(s.C(columnWrittenXID) + " < " + horizon)
		}))
		if after.IsZero() {
			return
		}
		// raw sql: the keyset row-value comparison (written_xid, id) >= (...), which ent has no inclusive form of.
		s.Where(sql.P(func(b *sql.Builder) {
			b.WriteString("(" + s.C(columnWrittenXID) + ", " + s.C(columnID) + ") >= (")
			b.Arg(after.XID)
			b.WriteString("::xid8")
			b.Comma()
			b.Arg(after.ID)
			b.WriteByte(')')
		}))
	}
}

// horizon is the lowest xid8 a transaction of this database may still write under, as a scalar
// subquery. It is the least of three, all read by the one statement in this order:
//
//   - s.xmax, the reader's snapshot xmax: a transaction that has no xid yet gets one at or above the
//     next xid, so it is above the horizon. The snapshot is taken before pg_stat_activity is read, so
//     a transaction that gets its xid in between is above s.xmax too.
//   - a, the backend_xid of every other session in current_database(): a transaction of another
//     database cannot write these tables, so it does not hold the stream back (the cluster-wide
//     pg_snapshot_xmin does). backend_xid is a 32-bit xid, widened to xid8 against s.xmax, which it
//     is within 2^31 of. A xid above s.xmax is capped by s.xmax.
//   - c, the xids in the snapshot's running list that have committed since: their rows are invisible
//     to this statement, and a session that committed between the snapshot and the activity read is in
//     no a. The dependency on a makes c run after a is read. An xid still running is in a (or is of
//     another database); one that has not committed leaves c empty.
//
// pg_stat_activity shows backend_xid only for sessions of the connection's own role or of a member of
// pg_read_all_stats, and the application connects as one role (SPHERICON_DATABASE_URL), so it sees
// every session that can write these tables. Prepared (two-phase) transactions are not used (nothing
// issues PREPARE TRANSACTION); one has no session, so it would be in no a and be passed.
const horizon = `(WITH s AS (
	SELECT pg_current_snapshot() AS snap, pg_snapshot_xmax(pg_current_snapshot())::text::numeric AS xmax
), a AS MATERIALIZED (
	SELECT s.xmax - ((s.xmax - backend_xid::text::numeric) % 4294967296) AS x
	FROM s, pg_stat_activity
	WHERE datname = current_database() AND pid <> pg_backend_pid() AND backend_xid IS NOT NULL
), c AS MATERIALIZED (
	SELECT i::text::numeric AS x
	FROM s, pg_snapshot_xip(s.snap) AS i
	WHERE (SELECT count(*) FROM a) >= 0 AND pg_xact_status(i) = 'committed'
)
SELECT LEAST(s.xmax, (SELECT min(x) FROM a), (SELECT min(x) FROM c))::text::xid8 FROM s)`

// columnWrittenXID and columnID are the columns every streamed table keys its position by: the
// transaction that last wrote the row and the id ent gives every entity.
const (
	columnWrittenXID = "written_xid"
	columnID         = "id"
)

// Order is the order of a stream's query: oldest writing transaction first, ties by id.
func Order(s *sql.Selector) {
	s.OrderBy(sql.Asc(s.C(columnWrittenXID)), sql.Asc(s.C(columnID)))
}

// Row is one line of a stream: a flat struct whose JSON is the TypeSpec row schema, and
// which knows its own position.
type Row interface {
	// Position is the row's own (written_xid, id).
	Position() Cursor
}

// Page is one answer of a stream: the body (NDJSON, one row per line, no envelope) and the
// token of the cursor for the next request.
type Page struct {
	Cursor string
	Body   io.Reader
}

// Read serves one page of a stream. token is the request's cursor; fetch returns the rows
// at or after a cursor in (written_xid, id) order, at most limit of them. The page's cursor
// is the position after the last row, or token itself when the page is empty, so a poller
// can loop on it without special cases. A malformed token is ErrBadCursor.
func Read[R Row](token string, limit int, fetch func(after Cursor, limit int) ([]R, error)) (Page, error) {
	after, err := ParseCursor(token)
	if err != nil {
		return Page{}, err
	}
	rows, err := fetch(after, limit)
	if err != nil {
		return Page{}, err
	}
	var body bytes.Buffer
	enc := json.NewEncoder(&body)
	enc.SetEscapeHTML(false)
	next := token
	for _, row := range rows {
		if err := enc.Encode(row); err != nil {
			return Page{}, fmt.Errorf("exportstream: encode row: %w", err)
		}
		next = row.Position().Following().String()
	}
	return Page{Cursor: next, Body: &body}, nil
}
