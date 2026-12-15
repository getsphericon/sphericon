package testhelper

import (
	"database/sql"
	"testing"

	"github.com/stretchr/testify/require"
)

// RestorePresetColumns gives the integrations table of a database from SchemaBefore the columns the init
// migration made before v0.15.0 rewrote them: the Preset's, filled, in place of the Inbound adapter's.
func RestorePresetColumns(t *testing.T, sqlDB *sql.DB) {
	t.Helper()
	// raw sql: ent has no DDL for a table of an earlier release
	_, err := sqlDB.ExecContext(t.Context(), `ALTER TABLE integrations
		DROP COLUMN inbound_adapter, DROP COLUMN inbound_form, DROP COLUMN inbound_settings_encrypted,
		ADD COLUMN preset character varying NULL DEFAULT 'postmark',
		ADD COLUMN params_encrypted character varying NULL DEFAULT 'stored-params'`)
	require.NoError(t, err)
}
