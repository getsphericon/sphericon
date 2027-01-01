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

// The migration removes the subscriptions, whose sealed key no statement can read, and leaves the
// Connection with its own key, which goes on naming it.
func TestTheHookKeysMigrationEndsTheSubscriptionsAndKeepsTheConnection(t *testing.T) {
	sqlDB := testhelper.SchemaBefore(t, "connection_hook_keys", "testdata/connection_hook_keys")
	ctx := t.Context()

	_, err := db.Migrate(ctx, sqlDB)

	require.NoError(t, err)
	s := scoped.New(ent.NewClient(ent.Driver(entsql.OpenDB("postgres", sqlDB))), 1)
	kept, err := s.Connection().Get(ctx, 985007)
	require.NoError(t, err)
	assert.Equal(t, "kept-reception-key", kept.ReceptionKey)
	subscribed, err := s.ConnectionTopicSubscription().Query().Exist(ctx)
	require.NoError(t, err)
	assert.False(t, subscribed)
}
