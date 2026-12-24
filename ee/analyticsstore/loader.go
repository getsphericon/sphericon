package analyticsstore

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// batchSize is how many rows one DuckDB transaction commits with the cursor. The writer paces
// itself with batches: reads beside it are slower while it writes (ADR 0347).
const batchSize = 2000

// insertChunk is how many rows one INSERT statement carries.
const insertChunk = 250

// batch is rows of one table read from Postgres, in the order of the loader's index.
type batch interface {
	len() int
	// delete removes the rows the batch holds from the file, by id, so that a row changed in Postgres is
	// replaced and never updated, and returns how many it removed.
	delete(ctx context.Context, tx *sql.Tx, alias string) (int64, error)
	// insert appends the rows.
	insert(ctx context.Context, tx *sql.Tx, alias string) error
}

// stream is one table the loader copies: where its cursor is kept and how a chunk of it is read.
type stream struct {
	name   string
	cursor func(m *meta) *cursor
	read   func(s *Store, ctx context.Context, workspaces []int64, own func(int64) cursor, from cursor, horizon uint64) (chunk, error)
}

var streams = []stream{
	{"Events", func(m *meta) *cursor { return &m.Events }, (*Store).readEvents},
	{"Orders", func(m *meta) *cursor { return &m.Orders }, (*Store).readOrders},
	{"Order movements", func(m *meta) *cursor { return &m.Movements }, (*Store).readMovements},
}

// chunk is the next rows of one table after a cursor and below the horizon, in the order of the
// loader's index, over several Workspaces: rows is how many were read, last the cursor of the last,
// and parts the rows each Workspace still has to load, those at or before its own cursor left out.
type chunk struct {
	parts map[int64]batch
	rows  int
	last  cursor
}

// before is whether a row's cursor is at or before another, in the order of the loader's index.
func (c cursor) before(o cursor) bool { return c.XID < o.XID || (c.XID == o.XID && c.ID <= o.ID) }

// chunkOf groups the rows read, in order, by their Workspace, leaving out those a Workspace has loaded
// already, and wraps each Workspace's in its batch.
func chunkOf[R any](rows []R, ws func(R) int64, at func(R) cursor, own func(int64) cursor, wrap func([]R) batch) chunk {
	c := chunk{parts: map[int64]batch{}, rows: len(rows)}
	if len(rows) == 0 {
		return c
	}
	c.last = at(rows[len(rows)-1])
	by := map[int64][]R{}
	for _, r := range rows {
		if !at(r).before(own(ws(r))) {
			by[ws(r)] = append(by[ws(r)], r)
		}
	}
	for w, rs := range by {
		c.parts[w] = wrap(rs)
	}
	return c
}

// query reads one table's rows of the Workspaces after the cursor and below the horizon, leaving the
// columns to scan after the Workspace.
func (s *Store) query(ctx context.Context, table, columns string, workspaces []int64, from cursor, horizon uint64) (*sql.Rows, error) {
	// raw sql: the loader reads xid8, which ent maps to a number but cannot compare as a row with
	// the cursor; the statement is led by the index (written_xid, id).
	rows, err := s.pg.QueryContext(ctx, `
		SELECT workspace_id, `+columns+`, written_xid::text
		FROM `+table+`
		WHERE workspace_id = ANY($1::bigint[]) AND (written_xid, id) > ($2::text::xid8, $3::bigint) AND written_xid < $4::text::xid8
		ORDER BY written_xid, id LIMIT $5`,
		workspaces, strconv.FormatUint(from.XID, 10), from.ID, strconv.FormatUint(horizon, 10), batchSize)
	if err != nil {
		return nil, fmt.Errorf("read %s of %d Workspaces: %w", table, len(workspaces), err)
	}
	return rows, nil
}

// scanRows reads every row into an R, scanned where dest points, and closes rows.
func scanRows[R any](rows *sql.Rows, dest func(*R) []any) ([]R, error) {
	defer func() { _ = rows.Close() }()
	var out []R
	for rows.Next() {
		var r R
		if err := rows.Scan(dest(&r)...); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

type event struct {
	ws         int64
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

func (b eventRows) len() int { return len(b) }

func (b eventRows) delete(ctx context.Context, tx *sql.Tx, alias string) (int64, error) {
	return deleteIDs(ctx, tx, alias+".events", "id", len(b), func(i int) int64 { return b[i].id })
}

func (b eventRows) insert(ctx context.Context, tx *sql.Tx, alias string) error {
	return insertRows(ctx, tx, alias+".events", 7, len(b), func(i int) []any {
		e := b[i]
		return []any{e.id, e.contactID, e.action, e.occurredAt, e.machine, e.sourceID, e.properties}
	})
}

func (s *Store) readEvents(ctx context.Context, workspaces []int64, own func(int64) cursor, from cursor, horizon uint64) (chunk, error) {
	rows, err := s.query(ctx, "events", "id, contact_id, action, occurred_at, machine, source_id, properties::text", workspaces, from, horizon)
	if err != nil {
		return chunk{}, err
	}
	out, err := scanRows(rows, func(e *event) []any {
		return []any{&e.ws, &e.id, &e.contactID, &e.action, &e.occurredAt, &e.machine, &e.sourceID, &e.properties, &e.xid}
	})
	if err != nil {
		return chunk{}, err
	}
	return chunkOf(out, func(e event) int64 { return e.ws }, func(e event) cursor { return cursor{e.xid, e.id} }, own,
		func(rs []event) batch { return eventRows(rs) }), nil
}

type order struct {
	ws        int64
	id        int64
	contactID sql.NullInt64
	currency  string
	// lines is the Order's lines as the JSON list Postgres holds.
	lines sql.NullString
	xid   uint64
}

type orderRows []order

func (b orderRows) len() int { return len(b) }

func (b orderRows) delete(ctx context.Context, tx *sql.Tx, alias string) (int64, error) {
	id := func(i int) int64 { return b[i].id }
	lines, err := deleteIDs(ctx, tx, alias+".order_lines", "order_id", len(b), id)
	if err != nil {
		return 0, err
	}
	orders, err := deleteIDs(ctx, tx, alias+".orders", "id", len(b), id)
	return lines + orders, err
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
		for _, l := range splitLines(o.lines.String) {
			lines = append(lines, line{o.id, l})
		}
	}
	return insertRows(ctx, tx, alias+".order_lines", 2, len(lines), func(i int) []any { return []any{lines[i].order, lines[i].json} })
}

func (s *Store) readOrders(ctx context.Context, workspaces []int64, own func(int64) cursor, from cursor, horizon uint64) (chunk, error) {
	rows, err := s.query(ctx, "orders", "id, contact_id, currency, lines::text", workspaces, from, horizon)
	if err != nil {
		return chunk{}, err
	}
	out, err := scanRows(rows, func(o *order) []any {
		return []any{&o.ws, &o.id, &o.contactID, &o.currency, &o.lines, &o.xid}
	})
	if err != nil {
		return chunk{}, err
	}
	return chunkOf(out, func(o order) int64 { return o.ws }, func(o order) cursor { return cursor{o.xid, o.id} }, own,
		func(rs []order) batch { return orderRows(rs) }), nil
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
	ws         int64
	id         int64
	orderID    int64
	kind       string
	amount     int64
	occurredAt time.Time
	xid        uint64
}

type movementRows []movement

func (b movementRows) len() int { return len(b) }

func (b movementRows) delete(ctx context.Context, tx *sql.Tx, alias string) (int64, error) {
	return deleteIDs(ctx, tx, alias+".order_movements", "id", len(b), func(i int) int64 { return b[i].id })
}

func (b movementRows) insert(ctx context.Context, tx *sql.Tx, alias string) error {
	return insertRows(ctx, tx, alias+".order_movements", 5, len(b), func(i int) []any {
		m := b[i]
		return []any{m.id, m.orderID, m.kind, m.amount, m.occurredAt}
	})
}

func (s *Store) readMovements(ctx context.Context, workspaces []int64, own func(int64) cursor, from cursor, horizon uint64) (chunk, error) {
	rows, err := s.query(ctx, "order_movements", "id, order_id, kind, amount, occurred_at", workspaces, from, horizon)
	if err != nil {
		return chunk{}, err
	}
	out, err := scanRows(rows, func(m *movement) []any {
		return []any{&m.ws, &m.id, &m.orderID, &m.kind, &m.amount, &m.occurredAt, &m.xid}
	})
	if err != nil {
		return chunk{}, err
	}
	return chunkOf(out, func(m movement) int64 { return m.ws }, func(m movement) cursor { return cursor{m.xid, m.id} }, own,
		func(rs []movement) batch { return movementRows(rs) }), nil
}

// deleteIDs removes the rows of table whose column is one of the n ids, and returns how many.
func deleteIDs(ctx context.Context, tx *sql.Tx, table, column string, n int, id func(int) int64) (int64, error) {
	if n == 0 {
		return 0, nil
	}
	ids := make([]string, n)
	for i := range ids {
		ids[i] = strconv.FormatInt(id(i), 10)
	}
	// raw sql: DuckDB; the ids are numbers read from Postgres.
	res, err := tx.ExecContext(ctx, "DELETE FROM "+table+" WHERE "+column+" IN ("+strings.Join(ids, ",")+")")
	if err != nil {
		return 0, fmt.Errorf("replace rows of %s: %w", table, err)
	}
	return res.RowsAffected()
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

// errFileChanged is a file that is no longer as the loader left it: it was made again, and its
// Workspace is loading from the beginning.
var errFileChanged = errors.New("the file is not as the loader left it")

// write commits the batch and the watermark next in one DuckDB transaction, to the file as prev left
// it, and returns next with the rows it deleted counted. A file that has been loaded once replaces the
// rows it holds by their ids, and a load appends only.
func (s *Store) write(ctx context.Context, ws int64, replace bool, rows batch, prev, next meta) (meta, error) {
	err := s.commit(ctx, ws, prev, func(tx *sql.Tx) (meta, error) {
		if rows == nil {
			return next, nil
		}
		a := alias(ws)
		if replace {
			deleted, err := rows.delete(ctx, tx, a)
			if err != nil {
				return meta{}, err
			}
			next.Deleted += deleted
		}
		return next, rows.insert(ctx, tx, a)
	})
	return next, err
}

// commit runs change on the Workspace's file and writes the watermark and the cursors it returns, in
// one DuckDB transaction, to the file as prev left it.
func (s *Store) commit(ctx context.Context, ws int64, prev meta, change func(*sql.Tx) (meta, error)) error {
	file, l, err := s.files.open(ctx, ws)
	if err != nil {
		return err
	}
	defer l.release()
	if !prev.sameProgress(file) {
		return errFileChanged
	}
	tx, err := s.files.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	next, err := change(tx)
	if err != nil {
		return err
	}
	if err := setMeta(ctx, tx, ws, next); err != nil {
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
