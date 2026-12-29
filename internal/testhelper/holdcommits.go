package testhelper

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

// HoldCommits makes the COMMIT of every transaction that stores an Event or claims an Identify of an
// Event source wait until the returned release is called: no client and no ent hook runs inside a COMMIT, and a test of what a request
// that ends during one leaves needs the database to hold it, by a deferred constraint trigger that
// waits for a lock the test holds. The env is a committed one, where a COMMIT is a real one.
func (env *TestEnv) HoldCommits(tb testing.TB) (release func()) {
	tb.Helper()
	env.requireCommitted(tb, "HoldCommits")
	lock, err := env.SQLDB.Conn(tb.Context())
	require.NoError(tb, err)
	release = func() {
		// raw sql: an advisory lock is a server function, and ent has no query for it
		_, err := lock.ExecContext(context.WithoutCancel(tb.Context()), `SELECT pg_advisory_unlock_all()`)
		require.NoError(tb, err)
	}
	// A test that failed before releasing leaves no COMMIT waiting and no lock on a pooled connection.
	tb.Cleanup(func() {
		release()
		require.NoError(tb, lock.Close())
	})
	// raw sql: an advisory lock is a server function, and ent has no query for it
	_, err = lock.ExecContext(tb.Context(), `SELECT pg_advisory_lock(1)`)
	require.NoError(tb, err)
	// raw sql: ent models no trigger or function
	_, err = env.SQLDB.ExecContext(tb.Context(), `CREATE FUNCTION hold_commit() RETURNS trigger LANGUAGE plpgsql AS
		$$ BEGIN PERFORM pg_advisory_xact_lock(1); RETURN NULL; END $$;
		CREATE CONSTRAINT TRIGGER hold_commit AFTER INSERT ON events
		DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION hold_commit();
		CREATE CONSTRAINT TRIGGER hold_commit AFTER INSERT ON event_source_identifies
		DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION hold_commit()`)
	require.NoError(tb, err)
	return release
}
