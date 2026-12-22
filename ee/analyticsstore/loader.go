package analyticsstore

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/getsphericon/sphericon/internal/infra/postgres"
)

// batchSize is how many Events one DuckDB transaction commits with the cursor. The writer paces
// itself with batches: reads beside it are slower while it writes (ADR 0347).
const batchSize = 2000

// insertChunk is how many rows one INSERT statement carries.
const insertChunk = 250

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
	replace := m.Loaded || m.CursorXID > 0
	for {
		batch, err := s.read(ctx, ws, m, horizon)
		if err != nil {
			return meta{}, err
		}
		if len(batch) == 0 {
			break
		}
		rows += len(batch)
		last := batch[len(batch)-1]
		m.CursorXID, m.CursorID = last.xid, last.id
		if err := s.write(ctx, ws, replace, batch, m); err != nil {
			return meta{}, err
		}
	}
	m.Horizon, m.ReadAt, m.Loaded = horizon, readAt, true
	if err := s.write(ctx, ws, true, nil, m); err != nil {
		return meta{}, err
	}
	return m, nil
}

// read is the next batch of the Workspace's Events after the cursor of m and below the horizon.
func (s *Store) read(ctx context.Context, ws int64, m meta, horizon uint64) ([]event, error) {
	// raw sql: the loader reads xid8, which ent maps to a number but cannot compare as a row with
	// the cursor; the statement is led by the index (workspace_id, written_xid, id).
	rows, err := s.pg.QueryContext(ctx, `
		SELECT id, contact_id, action, occurred_at, machine, source_id, properties::text, written_xid::text
		FROM events
		WHERE workspace_id = $1 AND (written_xid, id) > ($2::text::xid8, $3::bigint) AND written_xid < $4::text::xid8
		ORDER BY written_xid, id LIMIT $5`,
		ws, strconv.FormatUint(m.CursorXID, 10), m.CursorID, strconv.FormatUint(horizon, 10), batchSize)
	if err != nil {
		return nil, fmt.Errorf("read the Events of Workspace %d: %w", ws, err)
	}
	defer func() { _ = rows.Close() }()
	var batch []event
	for rows.Next() {
		var e event
		var xid string
		if err := rows.Scan(&e.id, &e.contactID, &e.action, &e.occurredAt, &e.machine, &e.sourceID, &e.properties, &xid); err != nil {
			return nil, err
		}
		if e.xid, err = strconv.ParseUint(xid, 10, 64); err != nil {
			return nil, err
		}
		batch = append(batch, e)
	}
	return batch, rows.Err()
}

// write commits the batch and the watermark m in one DuckDB transaction. A file that has been loaded
// once replaces the rows it holds by their ids, and a load appends only.
func (s *Store) write(ctx context.Context, ws int64, replace bool, batch []event, m meta) error {
	tx, err := s.files.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	a := alias(ws)
	if replace && len(batch) > 0 {
		ids := make([]string, len(batch))
		for i, e := range batch {
			ids[i] = strconv.FormatInt(e.id, 10)
		}
		// raw sql: DuckDB; the ids are numbers read from Postgres.
		if _, err := tx.ExecContext(ctx, "DELETE FROM "+a+".events WHERE id IN ("+strings.Join(ids, ",")+")"); err != nil {
			return fmt.Errorf("replace the Events of Workspace %d: %w", ws, err)
		}
	}
	for start := 0; start < len(batch); start += insertChunk {
		chunk := batch[start:min(start+insertChunk, len(batch))]
		args := make([]any, 0, len(chunk)*7)
		values := make([]string, len(chunk))
		for i, e := range chunk {
			values[i] = "(?,?,?,?,?,?,?)"
			args = append(args, e.id, e.contactID, e.action, e.occurredAt, e.machine, e.sourceID, e.properties)
		}
		if _, err := tx.ExecContext(ctx, "INSERT INTO "+a+".events VALUES "+strings.Join(values, ","), args...); err != nil {
			return fmt.Errorf("append the Events of Workspace %d: %w", ws, err)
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
	if _, err := tx.ExecContext(ctx, "UPDATE "+alias(ws)+".meta SET horizon = ?, read_at = ?, cursor_xid = ?, cursor_id = ?, loaded = ?, removal_xid = ?, removal_id = ?, deleted = ?",
		m.Horizon, m.ReadAt, m.CursorXID, m.CursorID, m.Loaded, m.RemovalXID, m.RemovalID, m.Deleted); err != nil {
		return fmt.Errorf("commit the watermark of Workspace %d: %w", ws, err)
	}
	return nil
}
