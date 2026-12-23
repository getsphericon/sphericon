package analyticsstore

import (
	"context"
	"errors"
	"log/slog"
	"maps"
	"slices"
	"time"

	"github.com/getsphericon/sphericon/internal/infra/postgres"
)

// maxFirstLoads is how many Workspaces load from the beginning of their history at once, beside the
// passes over the loaded ones.
const maxFirstLoads = 2

// progress is what a pass has done to the files of the Workspaces it covers: their watermarks as the
// pass has them (metas) and as their files hold them (file), the Workspaces it gave up on, and the rows
// it loaded.
type progress struct {
	metas  map[int64]meta
	file   map[int64]meta
	failed map[int64]error
	rows   int
}

func newProgress(metas map[int64]meta) *progress {
	return &progress{metas: metas, file: maps.Clone(metas), failed: map[int64]error{}}
}

// live is the Workspaces no failure has stopped, in order.
func (p *progress) live() []int64 {
	var ids []int64
	for ws := range p.metas {
		if p.failed[ws] == nil {
			ids = append(ids, ws)
		}
	}
	slices.Sort(ids)
	return ids
}

func (p *progress) fail(ws int64, err error) { p.failed[ws] = err }

// lowest is the lowest of the cursors the live Workspaces have, the one a pass reads from.
func (p *progress) lowest(of func(int64) cursor) cursor {
	var low cursor
	for i, ws := range p.live() {
		if c := of(ws); i == 0 || c.before(low) {
			low = c
		}
	}
	return low
}

// advance brings the files of the Workspaces of p up to the horizon in one pass: the removals below
// the horizon from the lowest removal cursor, applied before the rows, then each table's rows from
// its lowest cursor, in batches read once for every Workspace and applied to each Workspace's file,
// the batch and its cursor in one DuckDB transaction. A Workspace whose file fails is left behind
// (p.failed) and the others go on. Each file then takes the horizon and the moment it was read as of.
func (s *Store) advance(ctx context.Context, p *progress, horizon uint64, readAt time.Time) error {
	if err := s.applyRemovals(ctx, p, horizon); err != nil {
		return err
	}
	for _, st := range streams {
		if err := s.advanceStream(ctx, p, st, horizon); err != nil {
			return err
		}
	}
	for _, ws := range p.live() {
		next := p.metas[ws]
		next.Horizon, next.ReadAt, next.Loaded = horizon, readAt, true
		next, err := s.write(ctx, ws, true, nil, p.file[ws], next)
		if err != nil {
			p.fail(ws, err)
			continue
		}
		p.metas[ws], p.file[ws] = next, next
	}
	return nil
}

func (s *Store) advanceStream(ctx context.Context, p *progress, st stream, horizon uint64) error {
	own := func(ws int64) cursor { m := p.metas[ws]; return *st.cursor(&m) }
	// A file loaded once replaces the rows it holds by their ids, and so does a load that was cut
	// short and resumes: a row loaded before the cut may have been updated since, and appending its
	// new state would count it twice. A load that starts from the beginning appends only.
	replace := map[int64]bool{}
	for _, ws := range p.live() {
		replace[ws] = p.metas[ws].Loaded || own(ws).XID > 0
	}
	from := p.lowest(own)
	for {
		live := p.live()
		if len(live) == 0 {
			return nil
		}
		ch, err := st.read(s, ctx, live, own, from, horizon)
		if err != nil {
			return err
		}
		if ch.rows == 0 {
			break
		}
		from = ch.last
		for ws, part := range ch.parts {
			if p.failed[ws] != nil {
				continue
			}
			next := p.metas[ws]
			*st.cursor(&next) = ch.last
			next, err := s.write(ctx, ws, replace[ws], part, p.file[ws], next)
			if err != nil {
				p.fail(ws, err)
				continue
			}
			p.metas[ws], p.file[ws] = next, next
			p.rows += part.len()
		}
	}
	// Every live Workspace has seen the rows up to where the table was read to.
	for _, ws := range p.live() {
		m := p.metas[ws]
		if c := st.cursor(&m); c.before(from) {
			*c = from
			p.metas[ws] = m
		}
	}
	return nil
}

// incremental is one pass over the loaded Workspaces: one horizon, one read of the removals and of
// each table for all of them from the lowest watermark.
func (s *Store) incremental(ctx context.Context, workspaces []int64) {
	if len(workspaces) == 0 {
		return
	}
	started := s.now()
	metas := map[int64]meta{}
	for _, ws := range workspaces {
		m, _, _ := s.state(ws)
		metas[ws] = m
	}
	p := s.pass(ctx, started, metas, "analytics store: a pass failed")
	for _, ws := range workspaces {
		s.settle(ctx, ws, p.file[ws], p.failed[ws])
	}
}

// pass brings the files of the Workspaces of metas up to the safe horizon as it is now, logs a failure
// of the whole pass as failure, and records the pass as begun at started.
func (s *Store) pass(ctx context.Context, started time.Time, metas map[int64]meta, failure string) *progress {
	p := newProgress(metas)
	readAt := s.now()
	horizon, err := postgres.SafeHorizon(ctx, s.pg)
	if err == nil {
		err = s.advance(ctx, p, horizon, readAt)
	}
	if err != nil && ctx.Err() == nil {
		slog.ErrorContext(ctx, failure, "error", err)
	}
	s.met.pass(ctx, s.now().Sub(started), p.rows)
	return p
}

// settle keeps what a pass left of the Workspace's file: rewritten when its deleted bytes have waited
// long enough, its watermark kept for the answers. A file that was made again is loaded again.
func (s *Store) settle(ctx context.Context, ws int64, m meta, failure error) {
	if errors.Is(failure, errFileChanged) {
		s.forget(ws)
		return
	}
	if failure != nil {
		if ctx.Err() == nil {
			slog.ErrorContext(ctx, "analytics store: a pass failed", "workspace", ws, "error", failure)
		}
		return
	}
	if s.rewriteDue(m) {
		var err error
		if m, err = s.files.rewrite(ctx, ws); err != nil {
			if ctx.Err() == nil {
				slog.ErrorContext(ctx, "analytics store: a rewrite failed", "workspace", ws, "error", err)
			}
			return
		}
	}
	s.setState(ws, m)
}

// classify is whether the Workspace's file is loaded, opening it (and making it again when it cannot
// be read) when the store holds nothing of it yet. A file loaded once joins the passes; one that is not
// is loaded on its own.
func (s *Store) classify(ctx context.Context, ws int64) (bool, error) {
	if _, loaded, _ := s.state(ws); loaded {
		return true, nil
	}
	m, err := s.openState(ctx, ws)
	return m.Loaded, err
}

// openState opens the Workspace's file, making it again when it cannot be read, and keeps its
// watermark as the Workspace's state.
func (s *Store) openState(ctx context.Context, ws int64) (meta, error) {
	m, l, err := s.files.open(ctx, ws)
	if err != nil {
		return meta{}, err
	}
	l.release()
	s.setState(ws, m)
	return m, nil
}

// startLoad loads the Workspace from the beginning of its history beside the passes, unless it
// already does or too many other Workspaces do: the next sweep asks again. Until it ends the store
// reports the Workspace loading.
func (s *Store) startLoad(ctx context.Context, ws int64) {
	s.mu.Lock()
	if s.loading[ws] || len(s.loading) >= maxFirstLoads {
		s.mu.Unlock()
		return
	}
	s.loading[ws] = true
	s.mu.Unlock()
	s.loads.Add(1)
	go func() {
		defer s.loads.Done()
		loaded := s.firstLoad(ctx, ws)
		s.mu.Lock()
		delete(s.loading, ws)
		s.mu.Unlock()
		// A load that ended frees a place for another Workspace's: a round now, not at the next
		// tick. One that failed waits for the tick.
		if loaded {
			select {
			case s.wake <- struct{}{}:
			default:
			}
		}
	}()
}

// firstLoad loads the Workspace from the beginning of its history, and is whether it ended loaded.
func (s *Store) firstLoad(ctx context.Context, ws int64) bool {
	started := s.now()
	// A file made again is loading, whatever it was: its Workspace is answered by Postgres.
	m, err := s.openState(ctx, ws)
	if err != nil {
		if ctx.Err() == nil {
			slog.ErrorContext(ctx, "analytics store: a load failed", "workspace", ws, "error", err)
		}
		return false
	}
	p := s.pass(ctx, started, map[int64]meta{ws: m}, "analytics store: a load failed")
	s.settle(ctx, ws, p.file[ws], p.failed[ws])
	return p.file[ws].Loaded && p.failed[ws] == nil
}
