package db_test

import (
	"testing"
	"time"

	entsql "entgo.io/ent/dialect/sql"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/businesseventdelivery"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/businesseventprocessing"
)

// The migration settles what a Connection deleted earlier left behind, and leaves a kept Connection's alone.
func TestTheMigrationSettlesTheDeliveriesOfDeletedConnections(t *testing.T) {
	sqlDB := testhelper.SchemaBefore(t, "settle_deleted_connection_deliveries", "testdata/settle_deleted_connection_deliveries")
	ctx := t.Context()

	_, err := db.Migrate(ctx, sqlDB)

	require.NoError(t, err)
	s := scoped.New(ent.NewClient(ent.Driver(entsql.OpenDB("postgres", sqlDB))), 1)
	rows, err := s.BusinessEventDelivery().Query().Order(ent.Asc(businesseventdelivery.FieldID)).All(ctx)
	require.NoError(t, err)
	byID := lo.KeyBy(rows, func(row *ent.BusinessEventDelivery) int64 { return row.ID })
	states := lo.MapValues(byID, func(row *ent.BusinessEventDelivery, _ int64) businesseventprocessing.State {
		return row.ProcessingState
	})
	assert.Equal(t, map[int64]businesseventprocessing.State{
		1: businesseventprocessing.Discarded, 2: businesseventprocessing.Discarded, 3: businesseventprocessing.Discarded,
		4: businesseventprocessing.Conflict, 5: businesseventprocessing.Applied,
		6: businesseventprocessing.Pending, 7: businesseventprocessing.Conflict,
	}, states)
	for _, id := range []int64{1, 2, 3} {
		assert.Empty(t, byID[id].NormalizedDelivery)
		assert.Empty(t, byID[id].PersonDigests)
		assert.Empty(t, byID[id].NotificationFactsEncrypted)
		assert.NotNil(t, byID[id].SettledAt)
	}
	assert.Equal(t, []businesseventprocessing.Operation{{Kind: businesseventprocessing.Order, Outcome: businesseventprocessing.OperationDiscarded}}, byID[1].Operations)
	assert.Equal(t, []businesseventprocessing.Operation{
		{Kind: businesseventprocessing.Identify, Outcome: businesseventprocessing.OperationAccepted},
		{Kind: businesseventprocessing.Order, Outcome: businesseventprocessing.OperationDiscarded},
		{Kind: businesseventprocessing.Track, Outcome: businesseventprocessing.OperationDiscarded},
	}, byID[2].Operations)
	assert.Empty(t, byID[3].Operations)
	assert.NotNil(t, byID[4].ConflictAcknowledgedAt)
	assert.Nil(t, byID[4].ConflictAcknowledgedBy)
	assert.NotNil(t, byID[4].SettledAt)
	require.NotNil(t, byID[5].SettledAt)
	settledBefore := byID[5].SettledAt.UTC()
	assert.Equal(t, time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), settledBefore)
	assert.NotEmpty(t, byID[6].NormalizedDelivery)
	assert.NotEmpty(t, byID[6].PersonDigests)
	assert.Nil(t, byID[7].ConflictAcknowledgedAt)
	assert.Nil(t, byID[7].SettledAt)
}
