package analyticsstore

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"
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
	id        int64
	contactID int64
	xid       uint64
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

// applyRemovals deletes the Events and Orders of each Contact erased below the horizon from the file, in batches,
// each committed with the removals' cursor. A Contact's Events are deleted by their Contact, whether
// Postgres deleted them or anonymized them (an anonymized Event no longer names the Contact, and its
// new state is loaded after).
func (s *Store) applyRemovals(ctx context.Context, ws int64, m meta, horizon uint64) (meta, error) {
	for {
		batch, err := s.readRemovals(ctx, ws, m, horizon)
		if err != nil {
			return meta{}, err
		}
		if len(batch) == 0 {
			return m, nil
		}
		ids := make([]string, len(batch))
		for i, r := range batch {
			ids[i] = strconv.FormatInt(r.contactID, 10)
		}
		last := batch[len(batch)-1]
		m.RemovalXID, m.RemovalID = last.xid, last.id
		tx, err := s.files.db.BeginTx(ctx, nil)
		if err != nil {
			return meta{}, err
		}
		// raw sql: DuckDB; the ids are numbers read from Postgres.
		in, a := strings.Join(ids, ","), alias(ws)
		// An Order of an erased Contact leaves with its lines and Movements: Postgres keeps the Order
		// with no Contact, which no test counts.
		orders := "SELECT id FROM " + a + ".orders WHERE contact_id IN (" + in + ")"
		var deleted int64
		for _, stmt := range []string{
			"DELETE FROM " + a + ".order_lines WHERE order_id IN (" + orders + ")",
			"DELETE FROM " + a + ".order_movements WHERE order_id IN (" + orders + ")",
			"DELETE FROM " + a + ".orders WHERE contact_id IN (" + in + ")",
			"DELETE FROM " + a + ".events WHERE contact_id IN (" + in + ")",
		} {
			res, err := tx.ExecContext(ctx, stmt)
			if err != nil {
				_ = tx.Rollback()
				return meta{}, fmt.Errorf("apply the removals of Workspace %d: %w", ws, err)
			}
			n, err := res.RowsAffected()
			if err != nil {
				_ = tx.Rollback()
				return meta{}, err
			}
			deleted += n
		}
		m.Deleted += deleted
		if err := setMeta(ctx, tx, ws, m); err != nil {
			_ = tx.Rollback()
			return meta{}, err
		}
		if err := tx.Commit(); err != nil {
			return meta{}, err
		}
	}
}

// readRemovals is the next batch of the Workspace's Contact removals after the cursor of m and below
// the horizon.
func (s *Store) readRemovals(ctx context.Context, ws int64, m meta, horizon uint64) ([]removal, error) {
	// raw sql: the loader reads xid8, as it does for the Events.
	rows, err := s.pg.QueryContext(ctx, `
		SELECT id, contact_id, written_xid::text
		FROM analytics_removals
		WHERE workspace_id = $1 AND contact_id IS NOT NULL
			AND (written_xid, id) > ($2::text::xid8, $3::bigint) AND written_xid < $4::text::xid8
		ORDER BY written_xid, id LIMIT $5`,
		ws, strconv.FormatUint(m.RemovalXID, 10), m.RemovalID, strconv.FormatUint(horizon, 10), removalBatch)
	if err != nil {
		return nil, fmt.Errorf("read the removals of Workspace %d: %w", ws, err)
	}
	defer func() { _ = rows.Close() }()
	var batch []removal
	for rows.Next() {
		var r removal
		var xid string
		if err := rows.Scan(&r.id, &r.contactID, &xid); err != nil {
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
		"SELECT DISTINCT workspace_id FROM analytics_removals WHERE contact_id IS NULL AND written_xid < $1::text::xid8",
		strconv.FormatUint(horizon, 10))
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
