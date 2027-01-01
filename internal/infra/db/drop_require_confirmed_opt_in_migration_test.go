package db_test

import (
	"testing"

	entsql "entgo.io/ent/dialect/sql"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// An Instance rolled back before the verified address rule and upgraded again has Confirmations the old switch
// asserted: the migration deletes them and keeps a person's.
func TestTheMigrationThatDropsConfirmedOptInDeletesTheConfirmationsItAsserted(t *testing.T) {
	sqlDB := testhelper.SchemaBefore(t, "drop_require_confirmed_opt_in", "testdata/drop_require_confirmed_opt_in")
	ctx := t.Context()

	_, err := db.Migrate(ctx, sqlDB)

	require.NoError(t, err)
	client := ent.NewClient(ent.Driver(entsql.OpenDB("postgres", sqlDB)))
	kept, err := scoped.New(client, 1).Confirmation().Query().IDs(ctx)
	require.NoError(t, err)
	assert.Equal(t, []int64{1}, kept)
}
