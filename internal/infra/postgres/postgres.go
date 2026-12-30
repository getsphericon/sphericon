// Package postgres holds the server-level statements the rest of the code needs and ent cannot
// express: the transaction-scoped advisory lock and who holds an advisory lock, the session's
// backend pid and the server version. Each is written here once; callers pass any client that
// runs a statement (*sql.DB, *sql.Tx, *sql.Conn, *ent.Client, *ent.Tx).
package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"hash/fnv"
	"strconv"
	"time"
)

// Execer runs a statement that returns no rows.
type Execer interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

// Queryer runs a statement that returns rows.
type Queryer interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}

// LockTx takes the advisory lock key and holds it to the end of the surrounding transaction. Use it
// to make a value taken inside the transaction commit in the order it was taken.
func LockTx(ctx context.Context, e Execer, key int64) error {
	// raw sql: pg_advisory_xact_lock is a server function; ent has no advisory lock.
	_, err := e.ExecContext(ctx, "SELECT pg_advisory_xact_lock($1)", key)
	return err
}

// TryLockTx takes the advisory lock key, as LockTx does, only when no other transaction holds it,
// and reports whether it did: a caller that may come back later does not wait.
func TryLockTx(ctx context.Context, q Queryer, key int64) (bool, error) {
	// raw sql: pg_try_advisory_xact_lock is a server function; ent has no advisory lock.
	rows, err := q.QueryContext(ctx, "SELECT pg_try_advisory_xact_lock($1)", key)
	if err != nil {
		return false, err
	}
	defer func() { _ = rows.Close() }()
	var took bool
	if rows.Next() {
		err = rows.Scan(&took)
	}
	return took, errors.Join(err, rows.Err())
}

// LockHolder is a session that holds an advisory lock, as pg_stat_activity describes it.
type LockHolder struct {
	PID          int
	Application  string
	ClientAddr   string // empty over a Unix socket
	BackendStart time.Time
}

// LockHolders reads the sessions other than the one of pid exceptPID that hold the advisory lock
// key in the current database, by pid.
func LockHolders(ctx context.Context, q Queryer, key int64, exceptPID int) ([]LockHolder, error) {
	// raw sql: pg_locks and pg_stat_activity are server views; ent has no entity for them. An
	// advisory lock of a bigint key keeps its high half in classid, its low half in objid and 1 in
	// objsubid, and is scoped to a database: other databases of the server take the same key.
	rows, err := q.QueryContext(ctx, `
		SELECT l.pid, coalesce(a.application_name, ''), coalesce(host(a.client_addr), ''), a.backend_start
		FROM pg_locks l
		LEFT JOIN pg_stat_activity a ON a.pid = l.pid
		WHERE l.locktype = 'advisory' AND l.granted AND l.objsubid = 1 AND l.pid <> $2
			AND l.database = (SELECT oid FROM pg_database WHERE datname = current_database())
			AND ((l.classid::bigint << 32) | l.objid::bigint) = $1
		ORDER BY l.pid`, key, exceptPID)
	if err != nil {
		return nil, fmt.Errorf("read the advisory lock's holders: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var holders []LockHolder
	for rows.Next() {
		var h LockHolder
		var start sql.NullTime
		scanErr := rows.Scan(&h.PID, &h.Application, &h.ClientAddr, &start)
		if scanErr != nil {
			return nil, fmt.Errorf("read the advisory lock's holders: %w", scanErr)
		}
		h.BackendStart = start.Time
		holders = append(holders, h)
	}
	rowsErr := rows.Err()
	if rowsErr != nil {
		return nil, fmt.Errorf("read the advisory lock's holders: %w", rowsErr)
	}
	return holders, nil
}

// BackendPID is the pid of the server process of q's session: of one connection only when q is a
// *sql.Conn or a transaction.
func BackendPID(ctx context.Context, q Queryer) (int, error) {
	// raw sql: pg_backend_pid is a server function; ent has none.
	return queryOne[int](ctx, q, "SELECT pg_backend_pid()", "the backend pid")
}

// MinMajor is the oldest Postgres major the Instance runs on. The schema relies on 15 and later: a
// Workspace-owned table's composite foreign key names the one column its ON DELETE SET NULL clears
// (ADR 0017), and 16 is the oldest major still supported upstream for long enough to run on. `sphericon
// doctor` fails below it, and the self-hosting guide on the documentation site cites it.
const MinMajor = 16

// WorkspaceKey is the advisory lock key of one kind of lock of one Workspace: "workspace" for its
// removals and the writes that move Live use, "orders" for its order Events, "contacts-peak" for the
// Usage contacts peak. Every key LockTx takes for a Workspace comes from here, so the kinds hash
// apart, and two Workspaces whose keys collide only take turns.
func WorkspaceKey(kind string, workspaceID int64) int64 {
	h := fnv.New32a()
	_, _ = fmt.Fprintf(h, "%s:%d", kind, workspaceID)
	return int64(h.Sum32())
}

// OrganizationHomeKey is the advisory lock key under which the Organization a Workspace goes to is
// chosen (ADR 0411): of the Organizations of the User ownerID, or with 0 of the whole Instance,
// which on selfhosted has one.
func OrganizationHomeKey(ownerID int64) int64 { return WorkspaceKey("organization-home", ownerID) }

// OrganizationInvitationsKey is the advisory lock key under which the addresses an Organization has
// invited today are counted and added to (ADR 0411). It is taken after the locks of the Workspaces
// invited into.
func OrganizationInvitationsKey(organizationID int64) int64 {
	return WorkspaceKey("organization-invitations", organizationID)
}

// OrganizationOwnersKey is the advisory lock key under which the Organization Owners of an
// Organization are changed, and everything that depends on who they are is decided, so that it is
// never left with none (ADR 0411). It is taken after the locks of Workspaces and before the rows of
// Memberships; the row of the User who is to get the role is locked before it.
func OrganizationOwnersKey(organizationID int64) int64 {
	return WorkspaceKey("organization-owners", organizationID)
}

// DestinationKey is the advisory lock key of one kind of lock of one Destination of a Workspace on a
// Channel: "frequency-cap" for the count of its Frequency cap and the claims it is written with (ADR
// 0178). It is a 64-bit hash, apart from WorkspaceKey's, since a Workspace has many Destinations: two
// whose keys collide only wait for each other.
func DestinationKey(kind string, workspaceID int64, channel, destination string) int64 {
	h := fnv.New64a()
	_, _ = fmt.Fprintf(h, "%s:%d:%s:%s", kind, workspaceID, channel, destination)
	return int64(h.Sum64()) //nolint:gosec // the hash's 64 bits, as Postgres's bigint takes them
}

// safeHorizon is the lowest xid8 a transaction of this database may still write under, as a scalar
// subquery (ADR 0251, ADR 0347). It is the least of three, all read by the one statement in this order:
//
//   - s.xmax, the reader's snapshot xmax: a transaction that has no xid yet gets one at or above the
//     next xid, so it is above the horizon. The snapshot is taken before pg_stat_activity is read, so
//     a transaction that gets its xid in between is above s.xmax too.
//   - a, the backend_xid of every other session in current_database(): a transaction of another
//     database cannot write these tables, so it does not hold the reader back (the cluster-wide
//     pg_snapshot_xmin does). backend_xid is a 32-bit xid, widened to xid8 against s.xmax, which it
//     is within 2^31 of. A xid above s.xmax is capped by s.xmax.
//   - c, the xids in the snapshot's running list that have committed since: their rows are invisible
//     to this statement, and a session that committed between the snapshot and the activity read is in
//     no a. The dependency on a makes c run after a is read. An xid still running is in a (or is of
//     another database); one that has not committed leaves c empty. The running list covers the
//     whole server, so a commit in another database during the read can lower that one read.
//
// pg_stat_activity shows backend_xid only for sessions of the connection's own role or of a member of
// pg_read_all_stats, and the application connects as one role (SPHERICON_DATABASE_URL), so it sees
// every session that can write these tables. Prepared (two-phase) transactions are not used (nothing
// issues PREPARE TRANSACTION); one has no session, so it would be in no a and be passed.
const safeHorizon = `WITH s AS (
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
SELECT LEAST(s.xmax, (SELECT min(x) FROM a), (SELECT min(x) FROM c))::text FROM s`

// SafeHorizon is the oldest transaction still running in the current database: a row written by a
// transaction below it is committed or rolled back, so a reader that stops there never sees a row
// appear behind it (ADR 0251). It is an xid8, which never wraps.
func SafeHorizon(ctx context.Context, q Queryer) (uint64, error) {
	// raw sql: the horizon reads the server views pg_stat_activity and pg_snapshot_xip; ent has no entity for them.
	return queryXID(ctx, q, safeHorizon, "the safe horizon")
}

// Cluster is the system identifier of the server's cluster, which initdb makes up: a standby, a failover and a
// restored base backup keep it. A dump restored elsewhere meets another one, and so does pg_upgrade, whose new
// cluster comes from initdb and takes over only the count of transactions. Every role may read it, unless an
// administrator took that from PUBLIC.
func Cluster(ctx context.Context, q Queryer) (int64, error) {
	// raw sql: pg_control_system is a server function; ent has none.
	return queryOne[int64](ctx, q, "SELECT system_identifier FROM pg_control_system()", "the cluster's system identifier")
}

// NewTransactionID hands out a transaction's id, greater than every one handed out before it in this
// server. In a transaction it is that transaction's own.
func NewTransactionID(ctx context.Context, q Queryer) (uint64, error) {
	// raw sql: ent has no form for the server's transaction functions.
	return queryXID(ctx, q, "SELECT pg_current_xact_id()::text", "a transaction id")
}

// queryXID reads the xid8 that query returns as text, naming what in its errors: a driver has no type of its own
// for one.
func queryXID(ctx context.Context, q Queryer, query, what string) (uint64, error) {
	text, err := queryOne[string](ctx, q, query, what)
	if err != nil {
		return 0, err
	}
	xid, err := strconv.ParseUint(text, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("read %s %q: %w", what, text, err)
	}
	return xid, nil
}

// ServerMajor is the major version of the Postgres server (server_version_num is
// major*10000+minor from version 10 on).
func ServerMajor(ctx context.Context, q Queryer) (int, error) {
	// raw sql: SHOW is a server command; ent has no form for it.
	num, err := queryOne[int](ctx, q, "SHOW server_version_num", "the Postgres version")
	return num / 10000, err
}

// queryOne reads the one value query returns, naming what in its errors. Queryer has only
// QueryContext, so the single row is read through it.
func queryOne[T any](ctx context.Context, q Queryer, query, what string) (T, error) {
	var v T
	// raw sql: runs the server statement its caller wrote, with the reason written beside it.
	rows, err := q.QueryContext(ctx, query)
	if err != nil {
		return v, fmt.Errorf("read %s: %w", what, err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		return v, errors.Join(fmt.Errorf("read %s: no row", what), rows.Err())
	}
	if err := rows.Scan(&v); err != nil {
		return v, fmt.Errorf("read %s: %w", what, err)
	}
	return v, rows.Err()
}
