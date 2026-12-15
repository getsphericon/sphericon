package db_test

import (
	"database/sql"
	"testing"

	entsql "entgo.io/ent/dialect/sql"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/inboundadapter"
)

// v0.15.0 changed the Integration's columns inside the init migration, so two shapes of the table carry
// the same history: the one an earlier release made and the one v0.15.0 made. After the migration
// integration_inbound_columns an Integration of either is read and takes an Inbound adapter.
func TestTheInboundColumnsMigrationServesBothShapesOfTheInit(t *testing.T) {
	tests := map[string]func(*testing.T, *sql.DB){
		"made before v0.15.0": testhelper.RestorePresetColumns,
		"made by v0.15.0":     func(*testing.T, *sql.DB) {},
	}
	for name, shape := range tests {
		t.Run(name, func(t *testing.T) {
			sqlDB := testhelper.SchemaBefore(t, "integration_inbound_columns", "testdata/integration_inbound_columns")
			ctx := t.Context()
			shape(t, sqlDB)

			_, err := db.Migrate(ctx, sqlDB)

			require.NoError(t, err)
			s := ent.NewClient(ent.Driver(entsql.OpenDB("postgres", sqlDB))).Scoped(1)
			stored, err := s.Integration().Get(ctx, 1)
			require.NoError(t, err)
			assert.Equal(t, "stored-config", stored.ConfigEncrypted)
			assert.Nil(t, stored.InboundAdapter)
			// test writes: the migrated columns take a write
			require.NoError(t, s.Integration().UpdateOneID(1).SetInboundAdapter(inboundadapter.Adapter("postmark")).Exec(ctx))
			updated, err := s.Integration().Get(ctx, 1)
			require.NoError(t, err)
			require.NotNil(t, updated.InboundAdapter)
			assert.Equal(t, inboundadapter.Adapter("postmark"), *updated.InboundAdapter)
		})
	}
}
