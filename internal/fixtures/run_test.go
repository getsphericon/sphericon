package fixtures_test

import (
	"database/sql"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A run that follows another one closely keeps its instant, and so the template its fixtures are in.
func TestMarkRunKeepsTheInstantOfARecentRun(t *testing.T) {
	db, err := sql.Open("pgx", testhelper.EmptyDBURL(t))
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, db.Close()) })
	_, err = fixtures.RunInstant(t.Context(), db)
	require.ErrorIs(t, err, fixtures.ErrNoRun)

	var last time.Time
	for _, step := range []struct {
		name   string
		loader string
		reuse  time.Duration
		kept   bool
	}{
		{"the first run", "one", time.Hour, false},
		{"soon after it", "one", time.Hour, true},
		{"another loader", "the loader's second", time.Hour, false},
		{"soon after that", "the loader's second", time.Hour, true},
		{"after the time a run is kept", "the loader's second", 0, false},
	} {
		marked, err := fixtures.MarkRun(t.Context(), db, step.loader, step.reuse)
		require.NoError(t, err, step.name)
		require.Equal(t, step.kept, marked.Equal(last), step.name)
		read, err := fixtures.RunInstant(t.Context(), db)
		require.NoError(t, err, step.name)
		require.True(t, read.Equal(marked), "%s: marked %s, read %s", step.name, marked, read)
		last = marked
	}
}
