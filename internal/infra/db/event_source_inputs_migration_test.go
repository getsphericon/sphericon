package db_test

import (
	"testing"
	"time"

	entsql "entgo.io/ent/dialect/sql"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/eventsourceinput"
	"github.com/getsphericon/sphericon/ent/trackingattempt"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/inputtrust"
)

func TestEventSourceUpgradePreservesAccessTrustAndDeliveryHistory(t *testing.T) {
	sqlDB := testhelper.SchemaBefore(t, "event_source_inputs", "testdata/event_source_inputs")
	ctx := t.Context()

	_, err := db.Migrate(ctx, sqlDB)

	require.NoError(t, err)
	s := ent.NewClient(ent.Driver(entsql.OpenDB("postgres", sqlDB))).Scoped(1)
	inputs, err := s.EventSourceInput().Query().
		Where(eventsourceinput.IsDefault(true)).
		Order(ent.Asc(eventsourceinput.FieldEventSourceID)).WithKeys().All(ctx)
	require.NoError(t, err)
	sourceIDs := lo.Map(inputs, func(input *ent.EventSourceInput, _ int) int64 { return input.EventSourceID })
	require.Equal(t, []int64{1, 2}, sourceIDs)
	connected, disconnected := inputs[0], inputs[1]
	assert.Equal(t, "Default", connected.Name)
	assert.True(t, connected.Enabled)
	assert.Equal(t, inputtrust.ServerOnly, connected.TrustState)
	require.NotNil(t, connected.LastDeliveredAt)
	assert.Equal(t, time.Date(2026, 1, 3, 0, 0, 0, 0, time.UTC), connected.LastDeliveredAt.UTC())
	prefixes := lo.Map(connected.Edges.Keys, func(key *ent.EventSourceKey, _ int) string { return key.Prefix })
	require.Equal(t, []string{"migratedkey1"}, prefixes)
	key := connected.Edges.Keys[0]
	assert.True(t, credentials.VerifySecret("migrated-event-source-secret-00000000000", key.Hash))
	assert.Equal(t, time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC), key.IssuedAt.UTC())
	assert.Nil(t, key.ExpiresAt)
	assert.Nil(t, key.LastUsedAt)

	assert.Equal(t, "Default", disconnected.Name)
	assert.True(t, disconnected.Enabled)
	assert.Empty(t, disconnected.Edges.Keys)

	receipt, err := s.EventSourceIdentify().Query().Only(ctx)
	require.NoError(t, err)
	assert.Equal(t, disconnected.ID, receipt.EventSourceInputID)
	assert.Equal(t, []byte("migration-receipt"), receipt.MessageIDHash)
	assert.Equal(t, time.Date(2026, 1, 4, 0, 0, 0, 0, time.UTC), receipt.CreatedAt.UTC())

	attempts, err := s.TrackingAttempt().Query().Where(
		trackingattempt.RequestIDIn("legacy-platform-attempt", "legacy-tracker-attempt"),
	).All(ctx)
	require.NoError(t, err)
	assert.Equal(t, map[string]*int64{
		"legacy-platform-attempt": &connected.ID, "legacy-tracker-attempt": nil,
	}, lo.SliceToMap(attempts, func(row *ent.TrackingAttempt) (string, *int64) {
		return row.RequestID, row.EventSourceInputID
	}))

	tracks, err := s.Event().Query().Where(event.ActionIn("Anonymous visit", "Named visit", "Tracker visit")).All(ctx)
	require.NoError(t, err)
	assert.Equal(t, map[string]*int64{
		"Anonymous visit": &connected.ID, "Named visit": &disconnected.ID, "Tracker visit": nil,
	}, lo.SliceToMap(tracks, func(row *ent.Event) (string, *int64) { return row.Action, row.EventSourceInputID }))
}
