package analyticsstore

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/getsphericon/sphericon/internal/infra/postgres"
)

// batchSize is how many rows one DuckDB transaction commits with the cursor. The writer paces
// itself with batches: reads beside it are slower while it writes (ADR 0347).
const batchSize = 2000

// insertChunk is how many rows one INSERT statement carries.
const insertChunk = 250

// batch is rows of one table read from Postgres, in the order of the loader's index.
type batch interface {
	len() int
	// last is the cursor of the last row.
	last() cursor
	// delete removes the rows the batch holds from the file, by id, so that a row changed in Postgres is
	// replaced and never updated.
	delete(ctx context.Context, tx *sql.Tx, alias string) error
	// insert appends the rows.
	insert(ctx context.Context, tx *sql.Tx, alias string) error
}

// stream is one table the loader copies: where its cursor is kept and how a batch of it is read.
type stream struct {
	name   string
	cursor func(m *meta) *cursor
	read   func(s *Store, ctx context.Context, ws int64, from cursor, horizon uint64) (batch, error)
}

var streams = []stream{
	{"Events", func(m *meta) *cursor { return &m.Events }, (*Store).readEvents},
	{"Orders", func(m *meta) *cursor { return &m.Orders }, (*Store).readOrders},
	{"Order movements", func(m *meta) *cursor { return &m.Movements }, (*Store).readMovements},
}

// pass brings the Workspace's file up to the safe horizon: the Events written after its cursor and
// below the horizon, in batches, each committed with its new cursor. The first pass is the Workspace's
// load from the beginning of its history. The removals below the horizon are applied before the rows,
// and a file whose deleted bytes have waited long enough or grown past the threshold is then
// rewritten. It returns the watermark the file ends as of.
func (s *Store) pass(ctx context.Context, ws int64) (meta, error) {
	m, err := s.load(ctx, ws)
	if err != nil || !s.rewriteDue(m) {
		return m, err
	}
	return s.files.rewrite(ctx, ws)
}

func (s *Store) load(ctx context.Context, ws int64) (meta, error) {
	started := s.now()
	rows := 0
	defer func() { s.met.pass(ctx, s.now().Sub(started), rows) }()
	m, lease, err := s.files.open(ctx, ws)
	if err != nil {
		return meta{}, err
	}
	defer lease.release()
	if !m.Loaded {
		// A file made again is loading, whatever it was: its Workspace is answered by Postgres.
		s.setState(ws, m)
	}
	readAt := s.now()
	horizon, err := postgres.SafeHorizon(ctx, s.pg)
	if err != nil {
		return meta{}, err
	}
	if m, err = s.applyRemovals(ctx, ws, m, horizon); err != nil {
		return meta{}, err
	}
	// A file loaded once replaces the rows it holds by their ids, and so does a load that was cut
	// short and resumes: a row loaded before the cut may have been updated since, and appending its
	// new state would count it twice. A load that starts from the beginning appends only.
	for _, st := range streams {
		replace := m.Loaded || st.cursor(&m).XID > 0
		for {
			batch, err := st.read(s, ctx, ws, *st.cursor(&m), horizon)
			if err != nil {
				return meta{}, err
			}
			if batch.len() == 0 {
				break
			}
			rows += batch.len()
			*st.cursor(&m) = batch.last()
			if err := s.write(ctx, ws, replace, batch, m); err != nil {
				return meta{}, err
			}
		}
	}
	m.Horizon, m.ReadAt, m.Loaded = horizon, readAt, true
	if err := s.write(ctx, ws, true, nil, m); err != nil {
		return meta{}, err
	}
	return m, nil
}

// query reads one table's batch after the cursor and below the horizon, leaving the columns to scan.
func (s *Store) query(ctx context.Context, table, columns string, ws int64, from cursor, horizon uint64) (*sql.Rows, error) {
	// raw sql: the loader reads xid8, which ent maps to a number but cannot compare as a row with
	// the cursor; the statement is led by the index (workspace_id, written_xid, id).
	rows, err := s.pg.QueryContext(ctx, `
		SELECT `+columns+`, written_xid::text
		FROM `+table+`
		WHERE workspace_id = $1 AND (written_xid, id) > ($2::text::xid8, $3::bigint) AND written_xid < $4::text::xid8
		ORDER BY written_xid, id LIMIT $5`,
		ws, strconv.FormatUint(from.XID, 10), from.ID, strconv.FormatUint(horizon, 10), batchSize)
	if err != nil {
		return nil, fmt.Errorf("read %s of Workspace %d: %w", table, ws, err)
	}
	return rows, nil
}

func parseXID(xid string) (uint64, error) { return strconv.ParseUint(xid, 10, 64) }

type event struct {
	id         int64
	contactID  sql.NullInt64
	action     string
	occurredAt time.Time
	machine    bool
	sourceID   sql.NullString
	properties sql.NullString
	xid        uint64
}

type eventRows []event

func (b eventRows) len() int     { return len(b) }
func (b eventRows) last() cursor { return cursor{XID: b[len(b)-1].xid, ID: b[len(b)-1].id} }

func (b eventRows) delete(ctx context.Context, tx *sql.Tx, alias string) error {
	return deleteIDs(ctx, tx, alias+".events", "id", len(b), func(i int) int64 { return b[i].id })
}

func (b eventRows) insert(ctx context.Context, tx *sql.Tx, alias string) error {
	return insertRows(ctx, tx, alias+".events", 7, len(b), func(i int) []any {
		e := b[i]
		return []any{e.id, e.contactID, e.action, e.occurredAt, e.machine, e.sourceID, e.properties}
	})
}

func (s *Store) readEvents(ctx context.Context, ws int64, from cursor, horizon uint64) (batch, error) {
	rows, err := s.query(ctx, "events", "id, contact_id, action, occurred_at, machine, source_id, properties::text", ws, from, horizon)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out eventRows
	for rows.Next() {
		var e event
		var xid string
		if err := rows.Scan(&e.id, &e.contactID, &e.action, &e.occurredAt, &e.machine, &e.sourceID, &e.properties, &xid); err != nil {
			return nil, err
		}
		if e.xid, err = parseXID(xid); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

type order struct {
	id        int64
	contactID sql.NullInt64
	currency  string
	// lines are the Order's lines as JSON, one text each; an Order whose lines are no list has none.
	lines []string
	xid   uint64
}

type orderRows []order

func (b orderRows) len() int     { return len(b) }
func (b orderRows) last() cursor { return cursor{XID: b[len(b)-1].xid, ID: b[len(b)-1].id} }

func (b orderRows) delete(ctx context.Context, tx *sql.Tx, alias string) error {
	id := func(i int) int64 { return b[i].id }
	if err := deleteIDs(ctx, tx, alias+".order_lines", "order_id", len(b), id); err != nil {
		return err
	}
	return deleteIDs(ctx, tx, alias+".orders", "id", len(b), id)
}

func (b orderRows) insert(ctx context.Context, tx *sql.Tx, alias string) error {
	if err := insertRows(ctx, tx, alias+".orders", 3, len(b), func(i int) []any {
		return []any{b[i].id, b[i].contactID, b[i].currency}
	}); err != nil {
		return err
	}
	type line struct {
		order int64
		json  string
	}
	var lines []line
	for _, o := range b {
		for _, l := range o.lines {
			lines = append(lines, line{o.id, l})
		}
	}
	return insertRows(ctx, tx, alias+".order_lines", 2, len(lines), func(i int) []any { return []any{lines[i].order, lines[i].json} })
}

func (s *Store) readOrders(ctx context.Context, ws int64, from cursor, horizon uint64) (batch, error) {
	rows, err := s.query(ctx, "orders", "id, contact_id, currency, lines::text", ws, from, horizon)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out orderRows
	for rows.Next() {
		var o order
		var lines sql.NullString
		var xid string
		if err := rows.Scan(&o.id, &o.contactID, &o.currency, &lines, &xid); err != nil {
			return nil, err
		}
		if o.xid, err = parseXID(xid); err != nil {
			return nil, err
		}
		o.lines = splitLines(lines.String)
		out = append(out, o)
	}
	return out, rows.Err()
}

// splitLines is the elements of a JSON list, each as its own JSON text; text that is no list has none.
func splitLines(list string) []string {
	var elements []json.RawMessage
	if err := json.Unmarshal([]byte(list), &elements); err != nil {
		return nil
	}
	out := make([]string, len(elements))
	for i, e := range elements {
		out[i] = string(e)
	}
	return out
}

type movement struct {
	id         int64
	orderID    int64
	kind       string
	amount     int64
	occurredAt time.Time
	xid        uint64
}

type movementRows []movement

func (b movementRows) len() int     { return len(b) }
func (b movementRows) last() cursor { return cursor{XID: b[len(b)-1].xid, ID: b[len(b)-1].id} }

func (b movementRows) delete(ctx context.Context, tx *sql.Tx, alias string) error {
	return deleteIDs(ctx, tx, alias+".order_movements", "id", len(b), func(i int) int64 { return b[i].id })
}

func (b movementRows) insert(ctx context.Context, tx *sql.Tx, alias string) error {
	return insertRows(ctx, tx, alias+".order_movements", 5, len(b), func(i int) []any {
		m := b[i]
		return []any{m.id, m.orderID, m.kind, m.amount, m.occurredAt}
	})
}

func (s *Store) readMovements(ctx context.Context, ws int64, from cursor, horizon uint64) (batch, error) {
	rows, err := s.query(ctx, "order_movements", "id, order_id, kind, amount, occurred_at", ws, from, horizon)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out movementRows
	for rows.Next() {
		var m movement
		var xid string
		if err := rows.Scan(&m.id, &m.orderID, &m.kind, &m.amount, &m.occurredAt, &xid); err != nil {
			return nil, err
		}
		if m.xid, err = parseXID(xid); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

// deleteIDs removes the rows of table whose column is one of the n ids.
func deleteIDs(ctx context.Context, tx *sql.Tx, table, column string, n int, id func(int) int64) error {
	if n == 0 {
		return nil
	}
	ids := make([]string, n)
	for i := range ids {
		ids[i] = strconv.FormatInt(id(i), 10)
	}
	// raw sql: DuckDB; the ids are numbers read from Postgres.
	if _, err := tx.ExecContext(ctx, "DELETE FROM "+table+" WHERE "+column+" IN ("+strings.Join(ids, ",")+")"); err != nil {
		return fmt.Errorf("replace rows of %s: %w", table, err)
	}
	return nil
}

// insertRows appends n rows of width columns, insertChunk to a statement.
func insertRows(ctx context.Context, tx *sql.Tx, table string, width, n int, row func(int) []any) error {
	mark := "(" + strings.TrimSuffix(strings.Repeat("?,", width), ",") + ")"
	for start := 0; start < n; start += insertChunk {
		end := min(start+insertChunk, n)
		args := make([]any, 0, (end-start)*width)
		values := make([]string, 0, end-start)
		for i := start; i < end; i++ {
			values = append(values, mark)
			args = append(args, row(i)...)
		}
		if _, err := tx.ExecContext(ctx, "INSERT INTO "+table+" VALUES "+strings.Join(values, ","), args...); err != nil {
			return fmt.Errorf("append rows of %s: %w", table, err)
		}
	}
	return nil
}

// write commits the batch and the watermark m in one DuckDB transaction. A file that has been loaded
// once replaces the rows it holds by their ids, and a load appends only.
func (s *Store) write(ctx context.Context, ws int64, replace bool, rows batch, m meta) error {
	tx, err := s.files.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	a := alias(ws)
	if rows != nil {
		if replace {
			if err := rows.delete(ctx, tx, a); err != nil {
				return err
			}
		}
		if err := rows.insert(ctx, tx, a); err != nil {
			return err
		}
	}
	if err := setMeta(ctx, tx, ws, m); err != nil {
		return err
	}
	return tx.Commit()
}

// setMeta writes the watermark and the cursors of m in the transaction.
func setMeta(ctx context.Context, tx *sql.Tx, ws int64, m meta) error {
	// raw sql: DuckDB; the table is the Workspace's.
	if _, err := tx.ExecContext(ctx, "UPDATE "+alias(ws)+".meta SET horizon = ?, read_at = ?, events_xid = ?, events_id = ?, orders_xid = ?, orders_id = ?, movements_xid = ?, movements_id = ?, loaded = ?, removal_xid = ?, removal_id = ?, deleted = ?",
		m.Horizon, m.ReadAt, m.Events.XID, m.Events.ID, m.Orders.XID, m.Orders.ID, m.Movements.XID, m.Movements.ID, m.Loaded, m.RemovalXID, m.RemovalID, m.Deleted); err != nil {
		return fmt.Errorf("commit the watermark of Workspace %d: %w", ws, err)
	}
	return nil
}
