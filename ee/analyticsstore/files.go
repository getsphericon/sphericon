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

	"github.com/getsphericon/sphericon/internal/domain/insights/analyticsstore"
)

// format is the version of a file's layout. A file of another version is deleted and loaded again,
// as a file DuckDB cannot read is (ADR 0347).
const format = 3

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
	// RemovalXID and RemovalID are the last removal applied, in the order of the removals' index.
	RemovalXID uint64
	RemovalID  int64
	// Deleted is how many rows the removals applied since the last rewrite deleted: their bytes are
	// still in the file. RewrittenAt is when the file was last written whole.
	Deleted     int64
	RewrittenAt time.Time
}

// sameProgress is whether o is the watermark and the cursors of m: a file the loader did not write
// (it was made again) differs.
func (m meta) sameProgress(o meta) bool {
	return m.Horizon == o.Horizon && m.Loaded == o.Loaded && m.Events == o.Events && m.Orders == o.Orders &&
		m.Movements == o.Movements && m.RemovalXID == o.RemovalXID && m.RemovalID == o.RemovalID && m.Deleted == o.Deleted
}

// defaultMaxOpen is how many files are kept open when the setting is zero.
const defaultMaxOpen = 64

// errNotReady is a file a reader finds absent, unreadable or of another version: only the writer
// rebuilds it, and its Workspace is answered by Postgres until then.
var errNotReady = errors.New("the file is not ready")

// files is the one DuckDB instance of the process, which attaches each Workspace's file on demand and
// keeps the most recently used open up to max (ADR 0347).
type files struct {
	db  *sql.DB
	dir string
	max int
	now func() time.Time
	// met records rebuilds; set once by New, before any file opens.
	met *metrics

	mu       sync.Mutex
	attached map[int64]*attachment
	tick     uint64
	// released is closed, and made again, whenever a lease ends: a caller waiting for a file to
	// detach wakes then.
	released chan struct{}
}

// attachment is an open file: pins are the leases holding it, used the tick of its latest lease.
type attachment struct {
	pins int
	used uint64
	// swapping is a rewrite or a drop waiting for the leases to end: no new lease is given meanwhile.
	swapping bool
}

func openFiles(dir, limit string, threads, maxOpen int, now func() time.Time) (*files, error) {
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return nil, fmt.Errorf("analyticsstore: create the data directory: %w", err)
	}
	if maxOpen < 0 {
		return nil, fmt.Errorf("analyticsstore: the open file limit %d is negative", maxOpen)
	}
	if maxOpen == 0 {
		maxOpen = defaultMaxOpen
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
	return &files{db: sql.OpenDB(connector), dir: dir, max: maxOpen, now: now,
		attached: map[int64]*attachment{}, released: make(chan struct{})}, nil
}

func (f *files) close() error { return f.db.Close() }

func (f *files) path(ws int64) string {
	return filepath.Join(f.dir, "workspace_"+strconv.FormatInt(ws, 10)+".duckdb")
}

// cursor is the last row a table's loader read: its transaction and its id.
type cursor struct {
	XID uint64
	ID  int64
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
	movements_xid UBIGINT NOT NULL, movements_id BIGINT NOT NULL, loaded BOOLEAN NOT NULL,
	removal_xid UBIGINT NOT NULL, removal_id BIGINT NOT NULL, deleted BIGINT NOT NULL, rewritten_at TIMESTAMPTZ NOT NULL);
-- An Order's lines are one row each, kept as the JSON the line is, so a line filter reads them.
CREATE TABLE IF NOT EXISTS %[1]s.orders (id BIGINT NOT NULL, contact_id BIGINT, currency VARCHAR NOT NULL);
CREATE TABLE IF NOT EXISTS %[1]s.order_lines (order_id BIGINT NOT NULL, line VARCHAR NOT NULL);
CREATE TABLE IF NOT EXISTS %[1]s.order_movements (
	id BIGINT NOT NULL, order_id BIGINT NOT NULL, kind VARCHAR NOT NULL, amount BIGINT NOT NULL, occurred_at TIMESTAMPTZ NOT NULL);`

// createTables creates the tables of the file attached as name, those it does not have yet.
func (f *files) createTables(ctx context.Context, name string) error {
	for _, stmt := range strings.Split(fmt.Sprintf(schema, name), ";") {
		if strings.TrimSpace(stmt) == "" {
			continue
		}
		if _, err := f.db.ExecContext(ctx, stmt); err != nil {
			return err
		}
	}
	return nil
}

// insertMeta writes the one row of the watermark of the file attached as name.
func (f *files) insertMeta(ctx context.Context, name string, m meta) error {
	// raw sql: DuckDB; the table is the Workspace's.
	_, err := f.db.ExecContext(ctx, fmt.Sprintf("INSERT INTO %s.meta VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)", name),
		format, m.Horizon, m.ReadAt, m.Events.XID, m.Events.ID, m.Orders.XID, m.Orders.ID, m.Movements.XID, m.Movements.ID, m.Loaded, m.RemovalXID, m.RemovalID, m.Deleted, m.RewrittenAt)
	return err
}

// wait lets go of f.mu until a lease ends or ctx does, and holds it again when it returns.
func (f *files) wait(ctx context.Context) error {
	released := f.released
	f.mu.Unlock()
	defer f.mu.Lock()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-released:
		return nil
	}
}

// lease is the right to use an attached file: it stays attached until released.
type lease struct {
	f    *files
	ws   int64
	once sync.Once
}

func (l *lease) release() {
	l.once.Do(func() {
		l.f.mu.Lock()
		defer l.f.mu.Unlock()
		l.f.attached[l.ws].pins--
		close(l.f.released)
		l.f.released = make(chan struct{})
	})
}

// open leases the Workspace's file for the writer, creating it when it is absent. A file that fails
// to open, is of another version, or was last read before the oldest removal kept (so a removal it
// missed may be pruned) is deleted and made again: its Workspace is then loading. It returns the
// file's watermark.
func (f *files) open(ctx context.Context, ws int64) (meta, *lease, error) {
	return f.acquire(ctx, ws, true)
}

// read leases the Workspace's file for a reader, which never creates or rebuilds one: errNotReady
// when the file cannot be read as it is.
func (f *files) read(ctx context.Context, ws int64) (*lease, error) {
	_, l, err := f.acquire(ctx, ws, false)
	return l, err
}

func (f *files) acquire(ctx context.Context, ws int64, rebuild bool) (meta, *lease, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for {
		if a, ok := f.attached[ws]; ok && a.swapping {
			if err := f.wait(ctx); err != nil {
				return meta{}, nil, err
			}
			continue
		}
		if a, ok := f.attached[ws]; ok {
			m, err := f.meta(ctx, ws)
			if err != nil && !rebuild {
				return meta{}, nil, fmt.Errorf("%w: %w", errNotReady, err)
			}
			if err == nil {
				return m, f.lease(ws, a), nil
			}
			// The writer finds its attached file unreadable.
			if a.pins > 0 {
				return meta{}, nil, err
			}
			f.detach(ctx, ws)
			continue
		}
		if len(f.attached) >= f.max {
			if victim, ok := f.oldestUnpinned(); ok {
				f.detach(ctx, victim)
				continue
			}
			if err := f.wait(ctx); err != nil {
				return meta{}, nil, err
			}
			continue
		}
		if !rebuild {
			if _, err := os.Stat(f.path(ws)); err != nil {
				return meta{}, nil, fmt.Errorf("%w: %w", errNotReady, err)
			}
		}
		m, err := f.attach(ctx, ws)
		if err != nil {
			f.detach(ctx, ws)
			if !rebuild {
				return meta{}, nil, fmt.Errorf("%w: %w", errNotReady, err)
			}
			if err := f.remove(ws); err != nil {
				return meta{}, nil, err
			}
			f.met.rebuilt(ctx)
			if m, err = f.attach(ctx, ws); err != nil {
				f.detach(ctx, ws)
				return meta{}, nil, err
			}
		}
		a := &attachment{}
		f.attached[ws] = a
		return m, f.lease(ws, a), nil
	}
}

func (f *files) lease(ws int64, a *attachment) *lease {
	f.tick++
	a.pins++
	a.used = f.tick
	return &lease{f: f, ws: ws}
}

// oldestUnpinned is the least recently used attached file that no lease holds.
func (f *files) oldestUnpinned() (int64, bool) {
	var victim int64
	found := false
	for ws, a := range f.attached {
		if a.pins == 0 && !a.swapping && (!found || a.used < f.attached[victim].used) {
			victim, found = ws, true
		}
	}
	return victim, found
}

func (f *files) openCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.attached)
}

// memoryBytes is the memory DuckDB holds.
func (f *files) memoryBytes(ctx context.Context) (int64, error) {
	var total sql.NullInt64
	// raw sql: DuckDB's own table function.
	err := f.db.QueryRowContext(ctx, "SELECT sum(memory_usage_bytes)::BIGINT FROM duckdb_memory()").Scan(&total)
	return total.Int64, err
}

// attach attaches the file and returns its watermark; the attachment is left to the caller to detach
// when it fails.
func (f *files) attach(ctx context.Context, ws int64) (meta, error) {
	// raw sql: DuckDB's ATTACH and DDL; the path and alias come from the Workspace's id.
	if _, err := f.db.ExecContext(ctx, fmt.Sprintf("ATTACH '%s' AS %s", f.path(ws), alias(ws))); err != nil {
		return meta{}, fmt.Errorf("attach the file of Workspace %d: %w", ws, err)
	}
	if err := f.createTables(ctx, alias(ws)); err != nil {
		return meta{}, fmt.Errorf("create the tables of Workspace %d: %w", ws, err)
	}
	m, err := f.meta(ctx, ws)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		m = meta{ReadAt: time.Unix(0, 0), RewrittenAt: f.now()}
		return m, f.insertMeta(ctx, alias(ws), m)
	case err != nil:
		return meta{}, err
	}
	return m, nil
}

// meta reads the file's watermark; a file of another format, or one last read before the oldest
// removal kept, is an error, which rebuilds it.
func (f *files) meta(ctx context.Context, ws int64) (meta, error) {
	var m meta
	var version int
	err := f.db.QueryRowContext(ctx, fmt.Sprintf("SELECT format, horizon, read_at, events_xid, events_id, orders_xid, orders_id, movements_xid, movements_id, loaded, removal_xid, removal_id, deleted, rewritten_at FROM %s.meta", alias(ws))).
		Scan(&version, &m.Horizon, &m.ReadAt, &m.Events.XID, &m.Events.ID, &m.Orders.XID, &m.Orders.ID, &m.Movements.XID, &m.Movements.ID, &m.Loaded, &m.RemovalXID, &m.RemovalID, &m.Deleted, &m.RewrittenAt)
	if err != nil {
		return meta{}, err
	}
	if version != format {
		return meta{}, fmt.Errorf("the file of Workspace %d has format %d, this store reads %d", ws, version, format)
	}
	// Removals are pruned after Retention, so a file last read before the oldest one kept may have
	// missed a removal that is gone.
	if m.Loaded && m.ReadAt.Before(f.now().Add(-analyticsstore.Retention)) {
		return meta{}, fmt.Errorf("the file of Workspace %d was last read at %s, before the removals kept", ws, m.ReadAt.Format(time.RFC3339))
	}
	return m, nil
}

// detach detaches the Workspace's file; the file stays on disk.
func (f *files) detach(ctx context.Context, ws int64) {
	// raw sql: DuckDB's DETACH; a file that never attached makes it fail, which is fine.
	_, _ = f.db.ExecContext(ctx, "DETACH "+alias(ws))
	delete(f.attached, ws)
}

// remove deletes the Workspace's file.
func (f *files) remove(ws int64) error {
	if err := removeAll(f.path(ws), f.path(ws)+".wal"); err != nil {
		return fmt.Errorf("delete the file of Workspace %d: %w", ws, err)
	}
	return nil
}

// rewritten is the suffix of a file being written whole beside the one it replaces.
const rewritten = ".rewrite"

// rewrite writes the Workspace's file whole into a new file and swaps it in: a DuckDB DELETE leaves
// the deleted bytes in the file, and a new file has none (ADR 0347). Readers keep reading the old file
// while the new one is built; the swap waits for their leases to end. It returns the new file's
// watermark.
func (f *files) rewrite(ctx context.Context, ws int64) (meta, error) {
	m, l, err := f.open(ctx, ws)
	if err != nil {
		return meta{}, err
	}
	fresh := f.path(ws) + rewritten
	tmp := alias(ws) + "_rw"
	built := func() error {
		defer l.release()
		if err := removeAll(fresh, fresh+".wal"); err != nil {
			return err
		}
		// raw sql: DuckDB's ATTACH, DDL and a copy; the path and alias come from the Workspace's id.
		if _, err := f.db.ExecContext(ctx, fmt.Sprintf("ATTACH '%s' AS %s", fresh, tmp)); err != nil {
			return fmt.Errorf("attach the new file of Workspace %d: %w", ws, err)
		}
		// The detach checkpoints the new file.
		defer func() { _, _ = f.db.ExecContext(context.WithoutCancel(ctx), "DETACH "+tmp) }()
		if err := f.createTables(ctx, tmp); err != nil {
			return fmt.Errorf("create the new tables of Workspace %d: %w", ws, err)
		}
		for _, table := range []string{"events", "orders", "order_lines", "order_movements"} {
			if _, err := f.db.ExecContext(ctx, fmt.Sprintf("INSERT INTO %[1]s.%[3]s SELECT * FROM %[2]s.%[3]s", tmp, alias(ws), table)); err != nil {
				return fmt.Errorf("copy %s of Workspace %d: %w", table, ws, err)
			}
		}
		m.Deleted, m.RewrittenAt = 0, f.now()
		return f.insertMeta(ctx, tmp, m)
	}()
	if built != nil {
		_ = removeAll(fresh, fresh+".wal")
		return meta{}, built
	}
	if err := f.swap(ctx, ws, func() error {
		if err := removeAll(f.path(ws) + ".wal"); err != nil {
			return err
		}
		return os.Rename(fresh, f.path(ws))
	}); err != nil {
		return meta{}, err
	}
	f.met.rewrote(ctx)
	return m, nil
}

// drop deletes the Workspace's file, after the leases on it end: its Workspace was erased.
func (f *files) drop(ctx context.Context, ws int64) error {
	return f.swap(ctx, ws, func() error {
		return errors.Join(f.remove(ws), removeAll(f.path(ws)+rewritten, f.path(ws)+rewritten+".wal"))
	})
}

// swap detaches the Workspace's file once no lease holds it, runs change on the closed file, and
// leaves it detached: the next lease attaches what change left.
func (f *files) swap(ctx context.Context, ws int64, change func() error) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if a, ok := f.attached[ws]; ok {
		a.swapping = true
		for a.pins > 0 {
			if err := f.wait(ctx); err != nil {
				a.swapping = false
				return err
			}
		}
		f.detach(ctx, ws)
		// Readers waiting on the swap start again.
		defer func() { close(f.released); f.released = make(chan struct{}) }()
	}
	return change()
}

func removeAll(paths ...string) error {
	for _, p := range paths {
		if err := os.Remove(p); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	return nil
}
