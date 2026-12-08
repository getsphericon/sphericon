package db_test

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/auditentry"
	"github.com/getsphericon/sphericon/ent/segmentauthor"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/kernel/authorkind"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// What an Agent connection wrote before the kind was renamed reads back as an Agent connection's,
// and every other credential and author keeps its kind.
func TestTheAgentConnectionMigrationRenamesTheStoredKinds(t *testing.T) {
	sqlDB := testhelper.SchemaBefore(t, "agent_connections", filepath.Join("testdata", "agent_connections"))

	_, err := db.Migrate(t.Context(), sqlDB)
	require.NoError(t, err)

	client := poolClient(sqlDB)
	ctx := t.Context()
	authors, err := client.SegmentAuthor.Query().Order(ent.Asc(segmentauthor.FieldID)).All(ctx)
	require.NoError(t, err)
	kinds := make([]authorkind.Kind, 0, len(authors))
	for _, a := range authors {
		kinds = append(kinds, a.Kind)
	}
	assert.Equal(t, []authorkind.Kind{authorkind.AgentConnection, authorkind.User}, kinds)

	entries, err := client.AuditEntry.Query().Order(ent.Asc(auditentry.FieldID)).All(ctx)
	require.NoError(t, err)
	credentials := make([]auditentry.CredentialKind, 0, len(entries))
	for _, e := range entries {
		require.NotNil(t, e.CredentialKind)
		credentials = append(credentials, *e.CredentialKind)
	}
	assert.Equal(t, []auditentry.CredentialKind{auditentry.CredentialKindAgentConnection, auditentry.CredentialKindSession}, credentials)
}
