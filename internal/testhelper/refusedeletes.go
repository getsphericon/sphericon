package testhelper

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// RefuseFreeingFrequencyPlaces makes the database refuse every delete from frequency_counts for the
// rest of the test: freeing a frequency place is a write no client can make fail, and a test of what
// follows its failure needs the database to refuse it. The trigger goes with the test's
// transaction, or with a committed env's database.
func (env *TestEnv) RefuseFreeingFrequencyPlaces(tb testing.TB) {
	tb.Helper()
	// raw sql: a trigger is the database's own refusal, and ent models no trigger or function
	_, err := env.SQLDB.ExecContext(tb.Context(), `CREATE FUNCTION refuse_delete() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'refused'; END $$;
		CREATE TRIGGER refuse_delete BEFORE DELETE ON frequency_counts FOR EACH ROW EXECUTE FUNCTION refuse_delete()`)
	require.NoError(tb, err)
}

// RefuseEventWrites makes the database refuse every insert of an Event row for the rest of the test:
// publishing an event is a write no client can make fail, and a test of what the hook answers when
// the store is down needs the database to refuse it. The trigger goes with the test's transaction,
// or with a committed env's database.
func (env *TestEnv) RefuseEventWrites(tb testing.TB) {
	tb.Helper()
	// raw sql: a trigger is the database's own refusal, and ent models no trigger or function
	_, err := env.SQLDB.ExecContext(tb.Context(), `CREATE FUNCTION refuse_events() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'the store is down'; END $$;
		CREATE TRIGGER refuse_events BEFORE INSERT ON events FOR EACH ROW EXECUTE FUNCTION refuse_events()`)
	require.NoError(tb, err)
}
