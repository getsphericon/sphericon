package analyticsstore

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/duckdb/duckdb-go/v2"
)

// format is the version of a file's layout. A file of another version is deleted and loaded again,
// as a file DuckDB cannot read is (ADR 0347).
const format = 2

var memoryLimit = regexp.MustCompile(`^[0-9]+(\.[0-9]+)? ?[KMGT]i?B$`)

// meta is a file's own watermark and the cursor its next batch continues from.
type meta struct {
	// Horizon is the safe horizon the file holds every row below, and ReadAt the moment it was read.
	Horizon uint64
	ReadAt  time.Time
	// Events, Orders and Movements are the last row loaded of each table, in the order of the loader's index.
	Events, Orders, Movements cursor
	// Loaded is whether the history was loaded to its end once: until then the Workspace is loading.
	Loaded bool
}

// cursor is the last row a table's loader read: its transaction and its id.
type cursor struct {
	XID uint64
	ID  int64
}

// files is the one DuckDB instance of the process, which attaches each Workspace's file on demand.
type files struct {
	db  *sql.DB
	dir string

	mu       sync.Mutex
	attached map[int64]bool
}

func openFiles(dir, limit string, threads int) (*files, error) {
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return nil, fmt.Errorf("analyticsstore: create the data directory: %w", err)
	}
	dsn := ""
	var settings []string
	if limit != "" {
		if !memoryLimit.MatchString(limit) {
			return nil, fmt.Errorf("analyticsstore: the memory limit %q is not a size such as 2GB", limit)
		}
		settings = append(settings, "memory_limit="+strings.ReplaceAll(limit, " ", ""))
	}
	if threads > 0 {
		settings = append(settings, "threads="+strconv.Itoa(threads))
	}
	if len(settings) > 0 {
		dsn = "?" + strings.Join(settings, "&")
	}
	connector, err := duckdb.NewConnector(dsn, nil)
	if err != nil {
		return nil, fmt.Errorf("analyticsstore: open DuckDB: %w", err)
	}
	return &files{db: sql.OpenDB(connector), dir: dir, attached: map[int64]bool{}}, nil
}

func (f *files) close() error { return f.db.Close() }

func (f *files) path(ws int64) string {
	return filepath.Join(f.dir, "workspace_"+strconv.FormatInt(ws, 10)+".duckdb")
}

// alias is the name the Workspace's file is attached as: its id, so it is never user text.
func alias(ws int64) string { return "ws_" + strconv.FormatInt(ws, 10) }

const schema = `
CREATE TABLE IF NOT EXISTS %[1]s.events (
	id BIGINT NOT NULL, contact_id BIGINT, action VARCHAR NOT NULL, occurred_at TIMESTAMPTZ NOT NULL,
	machine BOOLEAN NOT NULL, source_id VARCHAR, properties VARCHAR);
CREATE TABLE IF NOT EXISTS %[1]s.meta (
	format INTEGER NOT NULL, horizon UBIGINT NOT NULL, read_at TIMESTAMPTZ NOT NULL,
	events_xid UBIGINT NOT NULL, events_id BIGINT NOT NULL,
	orders_xid UBIGINT NOT NULL, orders_id BIGINT NOT NULL,
	movements_xid UBIGINT NOT NULL, movements_id BIGINT NOT NULL, loaded BOOLEAN NOT NULL);
-- An Order's lines are one row each, kept as the JSON the line is, so a line filter reads them.
CREATE TABLE IF NOT EXISTS %[1]s.orders (id BIGINT NOT NULL, contact_id BIGINT, currency VARCHAR NOT NULL);
CREATE TABLE IF NOT EXISTS %[1]s.order_lines (order_id BIGINT NOT NULL, line VARCHAR NOT NULL);
CREATE TABLE IF NOT EXISTS %[1]s.order_movements (
	id BIGINT NOT NULL, order_id BIGINT NOT NULL, kind VARCHAR NOT NULL, amount BIGINT NOT NULL, occurred_at TIMESTAMPTZ NOT NULL);`

// open attaches the Workspace's file, creating it when it is absent. A file that fails to open, or
// whose layout is another version, is deleted and made again: its Workspace is then loading. It
// returns the file's watermark.
func (f *files) open(ctx context.Context, ws int64) (meta, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.attached[ws] {
		return f.meta(ctx, ws)
	}
	m, err := f.attach(ctx, ws)
	if err != nil {
		if err := f.drop(ctx, ws); err != nil {
			return meta{}, err
		}
		if m, err = f.attach(ctx, ws); err != nil {
			return meta{}, err
		}
	}
	f.attached[ws] = true
	return m, nil
}

func (f *files) attach(ctx context.Context, ws int64) (meta, error) {
	// raw sql: DuckDB's ATTACH and DDL; the path and alias come from the Workspace's id.
	if _, err := f.db.ExecContext(ctx, fmt.Sprintf("ATTACH '%s' AS %s", f.path(ws), alias(ws))); err != nil {
		return meta{}, fmt.Errorf("attach the file of Workspace %d: %w", ws, err)
	}
	for _, stmt := range strings.Split(fmt.Sprintf(schema, alias(ws)), ";") {
		if strings.TrimSpace(stmt) == "" {
			continue
		}
		if _, err := f.db.ExecContext(ctx, stmt); err != nil {
			return meta{}, fmt.Errorf("create the tables of Workspace %d: %w", ws, err)
		}
	}
	m, err := f.meta(ctx, ws)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		_, err = f.db.ExecContext(ctx, fmt.Sprintf("INSERT INTO %s.meta VALUES (?, 0, to_timestamp(0), 0, 0, 0, 0, 0, 0, false)", alias(ws)), format)
		return meta{ReadAt: time.Unix(0, 0)}, err
	case err != nil:
		return meta{}, err
	}
	return m, nil
}

// meta reads the file's watermark; a file of another format is an error, which rebuilds it.
func (f *files) meta(ctx context.Context, ws int64) (meta, error) {
	var m meta
	var version int
	err := f.db.QueryRowContext(ctx, fmt.Sprintf("SELECT format, horizon, read_at, events_xid, events_id, orders_xid, orders_id, movements_xid, movements_id, loaded FROM %s.meta", alias(ws))).
		Scan(&version, &m.Horizon, &m.ReadAt, &m.Events.XID, &m.Events.ID, &m.Orders.XID, &m.Orders.ID, &m.Movements.XID, &m.Movements.ID, &m.Loaded)
	if err != nil {
		return meta{}, err
	}
	if version != format {
		return meta{}, fmt.Errorf("the file of Workspace %d has format %d, this store reads %d", ws, version, format)
	}
	return m, nil
}

// drop detaches the Workspace's file and deletes it.
func (f *files) drop(ctx context.Context, ws int64) error {
	// raw sql: DuckDB's DETACH; a file that never attached makes it fail, which is fine.
	_, _ = f.db.ExecContext(ctx, "DETACH "+alias(ws))
	delete(f.attached, ws)
	for _, p := range []string{f.path(ws), f.path(ws) + ".wal"} {
		if err := os.Remove(p); err != nil && !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("delete the file of Workspace %d: %w", ws, err)
		}
	}
	return nil
}
