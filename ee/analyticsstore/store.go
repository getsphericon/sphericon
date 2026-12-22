package analyticsstore

import (
	"context"
	"crypto/ed25519"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"

	"github.com/getsphericon/sphericon/ee/licensekey"
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/workspace"
	"github.com/getsphericon/sphericon/internal/infra/postgres"
)

// Config is what the store reads: the database address, its data directory, the shared token, the
// license key, the memory limit and the threads (ADR 0347).
type Config struct {
	// DatabaseURL is the Instance's Postgres, read over a read-only connection.
	DatabaseURL string
	// Dir is the data directory, on a local disk: one DuckDB file per Workspace.
	Dir string
	// Token is the shared token the app presents; it must not be empty.
	Token string
	// LicenseKey is the same setting as the app's, verified against VerifyingKey.
	LicenseKey   string
	VerifyingKey ed25519.PublicKey
	// MemoryLimit (such as "2GB") and Threads bound DuckDB; zero leaves its defaults.
	MemoryLimit string
	Threads     int
	// MaxOpenFiles is how many Workspaces' files stay open at once, the least recently used detached
	// first; zero is 64.
	MaxOpenFiles int
	// RewriteAfter is the longest a file keeps the bytes of a deleted row since its last rewrite; zero
	// is a week. RewriteRows is how many deleted rows rewrite it sooner; zero is 100,000.
	RewriteAfter time.Duration
	RewriteRows  int
	// Sweep is how often a pass brings every Workspace's file up to the horizon.
	Sweep time.Duration
	// Now is the clock the watermark's moment is read from; time.Now when nil.
	Now func() time.Time
}

// Store is the Analytics store.
type Store struct {
	cfg Config
	pg  *sql.DB
	// unscoped reads the tables the store has no use of xid8 for (the Workspaces, the Contacts), over
	// the same read-only connection.
	unscoped *ent.Unscoped
	files    *files
	now      func() time.Time
	met      *metrics

	mu     sync.Mutex
	ready  bool
	states map[int64]meta
	// loading is the Workspaces loading from the beginning of their history, beside the passes; loads
	// waits for them to end.
	loading map[int64]bool
	loads   sync.WaitGroup
	// wake asks for a round now: a load that ended frees a place for another Workspace's.
	wake chan struct{}
}

// New builds the store. It refuses to serve without the `analytics_store` license feature, read from
// the app's own setting (ADR 0014, ADR 0035): an expired key licenses nothing.
func New(cfg Config) (*Store, error) {
	if cfg.Token == "" {
		return nil, errors.New("analyticsstore: a shared token is required")
	}
	now := cfg.Now
	if now == nil {
		now = time.Now
	}
	lic, err := licensekey.Load(cfg.LicenseKey, cfg.VerifyingKey, now(), slog.Default())
	if err != nil {
		return nil, fmt.Errorf("analyticsstore: %w", err)
	}
	if !lic.Has(licensekey.FeatureAnalyticsStore) {
		return nil, fmt.Errorf("analyticsstore: the license key does not include the %s feature: the store does not serve", licensekey.FeatureAnalyticsStore)
	}
	pgConfig, err := pgx.ParseConfig(cfg.DatabaseURL)
	if err != nil {
		return nil, fmt.Errorf("analyticsstore: the database address: %w", err)
	}
	// The store never writes to Postgres.
	pgConfig.RuntimeParams["default_transaction_read_only"] = "on"
	pg := stdlib.OpenDB(*pgConfig)
	f, err := openFiles(cfg.Dir, cfg.MemoryLimit, cfg.Threads, cfg.MaxOpenFiles, now)
	if err != nil {
		_ = pg.Close()
		return nil, err
	}
	s := &Store{cfg: cfg, pg: pg, unscoped: ent.NewUnscoped(ent.NewClient(ent.Driver(entsql.OpenDB(dialect.Postgres, pg)))), files: f, now: now, states: map[int64]meta{}, loading: map[int64]bool{}, wake: make(chan struct{}, 1)}
	if s.met, err = newMetrics(s); err != nil {
		_ = f.close()
		_ = pg.Close()
		return nil, fmt.Errorf("analyticsstore: register the metrics: %w", err)
	}
	f.met = s.met
	return s, nil
}

// Run holds the writer's lock, then keeps every Workspace's file up to date until ctx ends. A second
// process waits for the lock and serves nothing meanwhile (ADR 0347).
func (s *Store) Run(ctx context.Context) error {
	ctx, stop := context.WithCancel(ctx)
	defer func() { stop(); s.loads.Wait(); _ = s.files.close(); _ = s.pg.Close() }()
	conn, err := s.pg.Conn(ctx)
	if err != nil {
		return fmt.Errorf("analyticsstore: connect to Postgres: %w", err)
	}
	defer func() { _ = conn.Close() }()
	// raw sql: a session advisory lock is held by the connection until it closes, which ends with the
	// process: a crashed writer frees it.
	if _, err := conn.ExecContext(ctx, "SELECT pg_advisory_lock($1)", postgres.WorkspaceKey("analytics-store", 0)); err != nil {
		return fmt.Errorf("analyticsstore: take the writer's lock: %w", err)
	}
	s.mu.Lock()
	s.ready = true
	s.mu.Unlock()
	sweep := s.cfg.Sweep
	if sweep <= 0 {
		sweep = 30 * time.Second
	}
	for {
		// The lock lives as long as the connection: a connection that dropped has lost it, and a
		// second process may be writing, so this one stops (the supervisor starts it again).
		if err := conn.PingContext(ctx); err != nil && ctx.Err() == nil {
			return fmt.Errorf("analyticsstore: the writer's lock connection is lost: %w", err)
		}
		s.sweep(ctx)
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(sweep):
		case <-s.wake:
		}
	}
}

// sweep is one round: the files of erased Workspaces are dropped, the loaded Workspaces are passed
// together (incremental), and a Workspace that is not loaded starts loading on its own, beside the
// pass, so a large first load holds none of the others back. A failure of one Workspace is logged and
// does not stop the rest.
func (s *Store) sweep(ctx context.Context) {
	erased := s.dropErased(ctx)
	ids, err := s.unscoped.Workspace.Query().Order(ent.Asc(workspace.FieldID)).IDs(ctx)
	if err != nil {
		slog.ErrorContext(ctx, "analytics store: list the Workspaces", "error", err)
		return
	}
	var loaded []int64
	for _, ws := range ids {
		if ctx.Err() != nil {
			return
		}
		if erased[ws] || s.isLoading(ws) {
			continue
		}
		ok, err := s.classify(ctx, ws)
		switch {
		case err != nil:
			if ctx.Err() == nil {
				slog.ErrorContext(ctx, "analytics store: open a file failed", "workspace", ws, "error", err)
			}
		case ok:
			loaded = append(loaded, ws)
		default:
			s.startLoad(ctx, ws)
		}
	}
	s.incremental(ctx, loaded)
}

func (s *Store) isLoading(ws int64) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.loading[ws]
}

// dropErased deletes the file of each Workspace whose final erasure is recorded, forgets its state,
// and returns them: an erased Workspace is passed no more.
func (s *Store) dropErased(ctx context.Context) map[int64]bool {
	erased := map[int64]bool{}
	horizon, err := postgres.SafeHorizon(ctx, s.pg)
	if err == nil {
		var ids []int64
		if ids, err = s.erasedWorkspaces(ctx, horizon); err == nil {
			for _, ws := range ids {
				erased[ws] = true
				if err = s.files.drop(ctx, ws); err != nil {
					break
				}
				s.forget(ws)
			}
		}
	}
	if err != nil && ctx.Err() == nil {
		slog.ErrorContext(ctx, "analytics store: drop the files of erased Workspaces", "error", err)
	}
	return erased
}

func (s *Store) forget(ws int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.states, ws)
}

func (s *Store) setState(ws int64, m meta) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.states[ws] = m
}

// state is the Workspace's watermark once loaded, and whether the process serves yet.
func (s *Store) state(ws int64) (m meta, loaded, ready bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	m, ok := s.states[ws]
	return m, ok && m.Loaded, s.ready
}

// watermarks is how many Workspaces are loaded and the oldest moment any of them was read as of.
func (s *Store) watermarks() (count int, oldest time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, m := range s.states {
		if !m.Loaded {
			continue
		}
		if count == 0 || m.ReadAt.Before(oldest) {
			oldest = m.ReadAt
		}
		count++
	}
	return count, oldest
}
