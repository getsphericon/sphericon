package testhelper

// Temporary profile of a test process's start (not to commit).

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/getsphericon/sphericon/config"
	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"
)

func TestZZStartupProfile(t *testing.T) {
	ctx := context.Background()
	lap := time.Now()
	step := func(name string) {
		t.Logf("%-28s %v", name, time.Since(lap).Round(time.Millisecond))
		lap = time.Now()
	}

	cfg, err := config.Load(config.EnvTest)
	require.NoError(t, err)
	step("config.Load")

	_, err = process()
	require.NoError(t, err)
	step("process() (template build+lease+clone+fixtures)")

	shared, err := sharedDatabaseURL()
	require.NoError(t, err)
	// Find the schema template (builds it if missing) by leasing through a cleaner without setup.
	_ = shared
	conn, err := pgx.Connect(ctx, shared)
	require.NoError(t, err)
	defer conn.Close(ctx)
	var tpl string
	err = conn.QueryRow(ctx, `SELECT datname FROM pg_database WHERE datname LIKE '%\_tpl\_%' ORDER BY oid DESC LIMIT 1`).Scan(&tpl)
	require.NoError(t, err)
	step("find template " + tpl)

	clone := "zz_startup_profile_test"
	_, _ = conn.Exec(ctx, `DROP DATABASE IF EXISTS `+clone+` WITH (FORCE)`)
	lap = time.Now()
	_, err = conn.Exec(ctx, `CREATE DATABASE `+clone+` TEMPLATE `+pgx.Identifier{tpl}.Sanitize())
	require.NoError(t, err)
	step("CREATE DATABASE TEMPLATE")
	_, _ = conn.Exec(ctx, `DROP DATABASE `+clone+` WITH (FORCE)`)
	lap = time.Now()
	_, err = conn.Exec(ctx, `CREATE DATABASE `+clone+` TEMPLATE `+pgx.Identifier{tpl}.Sanitize()+` STRATEGY FILE_COPY`)
	require.NoError(t, err)
	step("... STRATEGY FILE_COPY")
	defer conn.Exec(ctx, `DROP DATABASE IF EXISTS `+clone+` WITH (FORCE)`) //nolint:errcheck

	cloneURL := withDB(t, shared, clone)
	db, err := sql.Open("pgx", cloneURL)
	require.NoError(t, err)
	defer db.Close()
	err = db.PingContext(ctx)
	require.NoError(t, err)
	lap = time.Now()
	err = loadFixtures(ctx, db, cfg, projectRoot())
	require.NoError(t, err)
	step("loadFixtures (first)")
	err = loadFixtures(ctx, db, cfg, projectRoot())
	require.NoError(t, err)
	step("loadFixtures (second)")
	lap = time.Now()
	_, err = conn.Exec(ctx, `DROP DATABASE `+clone+` WITH (FORCE)`)
	require.NoError(t, err)
	_, err = conn.Exec(ctx, `CREATE DATABASE `+clone+` TEMPLATE `+pgx.Identifier{tpl}.Sanitize()+` STRATEGY FILE_COPY`)
	require.NoError(t, err)
	step("drop+clone again")

	t.Run("first Setup", func(t *testing.T) { lap = time.Now(); Setup(t); step("Setup #1") })
	t.Run("second Setup", func(t *testing.T) { lap = time.Now(); Setup(t); step("Setup #2") })
	t.Run("third Setup", func(t *testing.T) { lap = time.Now(); Setup(t); step("Setup #3") })
}

func withDB(t *testing.T, raw, name string) string {
	t.Helper()
	cfg, err := pgx.ParseConfig(raw)
	require.NoError(t, err)
	cfg.Database = name
	return cfg.ConnString()
}
