package analyticsstore

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/getsphericon/sphericon/internal/vocabulary/analyticsremovalkind"
)

const (
	// defaultRewriteAfter is how long a file may hold the bytes of a deleted row since its last
	// rewrite: GDPR allows a month and the removals are kept for it (ADR 0347).
	defaultRewriteAfter = 7 * 24 * time.Hour
	// defaultRewriteRows is how many deleted rows bring a file's rewrite forward.
	defaultRewriteRows = 100_000
	// removalBatch is how many removals one DuckDB transaction applies with the cursor.
	removalBatch = 500
)

type removal struct {
	ws      int64
	id      int64
	kind    analyticsremovalkind.Kind
	subject int64
	xid     uint64
}

// rewriteDue is whether the file holds deleted rows, and either they passed the threshold or the file
// was last written whole more than the configured time ago.
func (s *Store) rewriteDue(m meta) bool {
	if m.Deleted == 0 {
		return false
	}
	after, rows := s.cfg.RewriteAfter, s.cfg.RewriteRows
	if after <= 0 {
		after = defaultRewriteAfter
	}
	if rows <= 0 {
		rows = defaultRewriteRows
	}
	return m.Deleted >= int64(rows) || !s.now().Before(m.RewrittenAt.Add(after))
}

// applyRemovals applies the removals below the horizon to the files of the Workspaces, in batches
// read once for all of them from the lowest removal cursor, each Workspace's committed with its cursor.
// A Contact's Events and Orders are deleted by their Contact, whether Postgres deleted them or
// anonymized them (an anonymized Event no longer names the Contact, and its new state is loaded
// after); a row Postgres deleted is deleted by its id.
func (s *Store) applyRemovals(ctx context.Context, p *progress, horizon uint64) error {
	own := func(ws int64) cursor { return cursor{p.metas[ws].RemovalXID, p.metas[ws].RemovalID} }
	from := p.lowest(own)
	for {
		live := p.live()
		if len(live) == 0 {
			return nil
		}
		batch, err := s.readRemovals(ctx, live, from, horizon)
		if err != nil {
			return err
		}
		if len(batch) == 0 {
			return nil
		}
		last := batch[len(batch)-1]
		from = cursor{last.xid, last.id}
		by := map[int64][]removal{}
		for _, r := range batch {
			if !(cursor{r.xid, r.id}).before(own(r.ws)) {
				by[r.ws] = append(by[r.ws], r)
			}
		}
		for ws, rs := range by {
			next := p.metas[ws]
			next.RemovalXID, next.RemovalID = from.XID, from.ID
			deleted, err := s.applyRemoved(ctx, ws, rs, p.file[ws], next)
			if err != nil {
				p.fail(ws, err)
				continue
			}
			next.Deleted += deleted
			p.metas[ws], p.file[ws] = next, next
		}
	}
}

// applyRemoved deletes from the Workspace's file what the removals name, with the removals' cursor
// in next, and returns how many rows it deleted.
func (s *Store) applyRemoved(ctx context.Context, ws int64, rs []removal, prev, next meta) (int64, error) {
	file, l, err := s.files.open(ctx, ws)
	if err != nil {
		return 0, err
	}
	defer l.release()
	if !prev.sameProgress(file) {
		return 0, errFileChanged
	}
	tx, err := s.files.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()
	deleted, err := deleteRemoved(ctx, tx, ws, rs)
	if err != nil {
		return 0, err
	}
	next.Deleted = prev.Deleted + deleted
	if err := setMeta(ctx, tx, ws, next); err != nil {
		return 0, err
	}
	return deleted, tx.Commit()
}

// deleteRemoved deletes from the Workspace's file what the batch of removals names, and returns how
// many rows it deleted.
func deleteRemoved(ctx context.Context, tx *sql.Tx, ws int64, batch []removal) (int64, error) {
	byKind := map[analyticsremovalkind.Kind][]string{}
	for _, r := range batch {
		byKind[r.kind] = append(byKind[r.kind], strconv.FormatInt(r.subject, 10))
	}
	a := alias(ws)
	// raw sql: DuckDB; the ids are numbers read from Postgres.
	in := func(k analyticsremovalkind.Kind) string { return strings.Join(byKind[k], ",") }
	var stmts []string
	if len(byKind[analyticsremovalkind.Contact]) > 0 {
		// An Order of an erased Contact leaves with its lines and Movements: Postgres keeps the Order
		// with no Contact, which no test counts.
		orders := "SELECT id FROM " + a + ".orders WHERE contact_id IN (" + in(analyticsremovalkind.Contact) + ")"
		stmts = append(stmts,
			"DELETE FROM "+a+".order_lines WHERE order_id IN ("+orders+")",
			"DELETE FROM "+a+".order_movements WHERE order_id IN ("+orders+")",
			"DELETE FROM "+a+".orders WHERE contact_id IN ("+in(analyticsremovalkind.Contact)+")",
			"DELETE FROM "+a+".events WHERE contact_id IN ("+in(analyticsremovalkind.Contact)+")")
	}
	if len(byKind[analyticsremovalkind.Event]) > 0 {
		stmts = append(stmts, "DELETE FROM "+a+".events WHERE id IN ("+in(analyticsremovalkind.Event)+")")
	}
	if len(byKind[analyticsremovalkind.Order]) > 0 {
		stmts = append(stmts,
			"DELETE FROM "+a+".order_lines WHERE order_id IN ("+in(analyticsremovalkind.Order)+")",
			"DELETE FROM "+a+".order_movements WHERE order_id IN ("+in(analyticsremovalkind.Order)+")",
			"DELETE FROM "+a+".orders WHERE id IN ("+in(analyticsremovalkind.Order)+")")
	}
	if len(byKind[analyticsremovalkind.OrderMovement]) > 0 {
		stmts = append(stmts, "DELETE FROM "+a+".order_movements WHERE id IN ("+in(analyticsremovalkind.OrderMovement)+")")
	}
	var deleted int64
	for _, stmt := range stmts {
		res, err := tx.ExecContext(ctx, stmt)
		if err != nil {
			return 0, fmt.Errorf("apply the removals of Workspace %d: %w", ws, err)
		}
		n, err := res.RowsAffected()
		if err != nil {
			return 0, err
		}
		deleted += n
	}
	return deleted, nil
}

// readRemovals is the next batch of the Workspaces' removals after the cursor and below the horizon,
// those of a whole Workspace aside: the file of an erased Workspace is dropped.
func (s *Store) readRemovals(ctx context.Context, workspaces []int64, from cursor, horizon uint64) ([]removal, error) {
	// raw sql: the loader reads xid8, as it does for the Events.
	rows, err := s.pg.QueryContext(ctx, `
		SELECT workspace_id, id, kind, subject_id, written_xid::text
		FROM analytics_removals
		WHERE workspace_id = ANY($1::bigint[]) AND kind <> $6
			AND (written_xid, id) > ($2::text::xid8, $3::bigint) AND written_xid < $4::text::xid8
		ORDER BY written_xid, id LIMIT $5`,
		workspaces, strconv.FormatUint(from.XID, 10), from.ID, strconv.FormatUint(horizon, 10), removalBatch, analyticsremovalkind.Workspace)
	if err != nil {
		return nil, fmt.Errorf("read the removals of %d Workspaces: %w", len(workspaces), err)
	}
	defer func() { _ = rows.Close() }()
	var batch []removal
	for rows.Next() {
		var r removal
		var xid string
		if err := rows.Scan(&r.ws, &r.id, &r.kind, &r.subject, &xid); err != nil {
			return nil, err
		}
		if r.xid, err = strconv.ParseUint(xid, 10, 64); err != nil {
			return nil, err
		}
		batch = append(batch, r)
	}
	return batch, rows.Err()
}

// erasedWorkspaces are the Workspaces whose final erasure is recorded below the horizon.
func (s *Store) erasedWorkspaces(ctx context.Context, horizon uint64) ([]int64, error) {
	// raw sql: the removals' xid8 against the horizon.
	rows, err := s.pg.QueryContext(ctx,
		"SELECT DISTINCT workspace_id FROM analytics_removals WHERE kind = $2 AND written_xid < $1::text::xid8",
		strconv.FormatUint(horizon, 10), analyticsremovalkind.Workspace)
	if err != nil {
		return nil, fmt.Errorf("read the erased Workspaces: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}
