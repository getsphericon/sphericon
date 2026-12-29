package db_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/kernel/buildinfo"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// migrateAs is `sphericon migrate` of the build version, named as the release build names it.
func migrateAs(t *testing.T, url, version string) {
	t.Helper()
	was := buildinfo.Version
	buildinfo.Version = version
	defer func() { buildinfo.Version = was }()
	_, err := db.ApplyMigrations(t.Context(), url)
	require.NoError(t, err)
}

func assertRefused(t *testing.T, err error) {
	t.Helper()
	var refusal *db.RefusalError
	require.ErrorAs(t, err, &refusal)
	assert.Contains(t, err.Error(), "docker compose run --rm migrate && docker compose up -d")
}

func TestRequireReleaseRefusesUntilTheReleaseHasMigrated(t *testing.T) {
	url := testhelper.EmptyDBURL(t)
	migrateAs(t, url, "999.0.0")

	before := db.RequireRelease(t.Context(), url, "999.1.0")
	migrateAs(t, url, "999.1.0")
	after := db.RequireRelease(t.Context(), url, "999.1.0")

	assertRefused(t, before)
	require.NoError(t, after)
}

// A build with no release number migrates and leaves no release behind.
func TestRequireReleaseRefusesADatabaseNoReleaseHasMigrated(t *testing.T) {
	url := testhelper.EmptyDBURL(t)
	migrateAs(t, url, "dev")

	assertRefused(t, db.RequireRelease(t.Context(), url, "999.0.0"))
}

// The previous compose.yaml put back passes, and its own `migrate` takes nothing from the newer release.
func TestAnOlderReleaseThatMigratesAgainKeepsTheNewestOnRecord(t *testing.T) {
	url := testhelper.EmptyDBURL(t)
	migrateAs(t, url, "999.1.0")

	previous := db.RequireRelease(t.Context(), url, "999.0.0")
	migrateAs(t, url, "999.0.0")
	newest := db.RequireRelease(t.Context(), url, "999.1.0")

	require.NoError(t, previous)
	require.NoError(t, newest)
}

func TestRequireReleasePassesWhenThereIsNothingToCompare(t *testing.T) {
	url := testhelper.EmptyDBURL(t)
	migrateAs(t, url, "dev")

	tag := db.RequireRelease(t.Context(), url, "latest")
	unreachable := db.RequireRelease(t.Context(), "postgres://sphericon@127.0.0.1:1/sphericon?sslmode=disable", "999.0.0")

	require.NoError(t, tag, "an image tag that is not a release")
	require.NoError(t, unreachable, "a database that does not answer")
}
