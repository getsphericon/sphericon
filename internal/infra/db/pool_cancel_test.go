package db_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/kernel/cleanup"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A query cut off by its context closes its connection, and the pool drops it at once: kept, it
// would go to another request, which fails with "driver: bad connection" after a few of them.
func TestPoolDropsTheConnectionOfACutOffQuery(t *testing.T) {
	sqlDB, err := db.OpenSQLDB(testConfig(t).DatabaseURL, config.DBPool{MaxOpenConns: 1, MaxIdleConns: 1, ConnMaxLifetime: time.Minute})
	require.NoError(t, err)
	t.Cleanup(func() { cleanup.Close(sqlDB, "sqlDB") })

	testhelper.CutOffQuery(t, sqlDB)

	require.Zero(t, sqlDB.Stats().Idle)
	require.NoError(t, sqlDB.PingContext(t.Context()))
}
