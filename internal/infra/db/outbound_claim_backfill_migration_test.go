package db_test

import (
	"testing"
	"time"

	entsql "entgo.io/ent/dialect/sql"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The claims in flight when the lease columns were added (migration 20261214000100) are not read as
// released: a live one gets the lease its claimed_at stood for (the five minutes of
// outboundmessages.DefaultLease), one released with the epoch keeps none, both are claimed when
// they were created, and a message no longer pending keeps its claim.
func TestTheOutboundClaimBackfillGivesALiveClaimItsLeaseAndAReleasedOneNone(t *testing.T) {
	sqlDB := testhelper.SchemaBefore(t, "outbound_claim_backfill", "testdata/outbound_claim_backfill")
	ctx := t.Context()

	_, err := db.Migrate(ctx, sqlDB)

	require.NoError(t, err)
	s := ent.NewClient(ent.Driver(entsql.OpenDB("postgres", sqlDB))).Scoped(1)
	noon := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	live, err := s.OutboundMessage().Get(ctx, 1)
	require.NoError(t, err)
	require.NotNil(t, live.LeaseEndsAt, "a claim in flight keeps its lease: it is not free to take over at once")
	assert.True(t, noon.Add(5*time.Minute).Equal(*live.LeaseEndsAt), "the lease ends five minutes after the claim, at %s", live.LeaseEndsAt)
	assert.True(t, live.CreatedAt.Equal(live.ClaimedAt), "claimed when it was created")
	released, err := s.OutboundMessage().Get(ctx, 2)
	require.NoError(t, err)
	assert.Nil(t, released.LeaseEndsAt, "a released claim is free to take over")
	assert.True(t, released.CreatedAt.Equal(released.ClaimedAt), "claimed when it was created")
	sent, err := s.OutboundMessage().Get(ctx, 3)
	require.NoError(t, err)
	assert.Nil(t, sent.LeaseEndsAt)
	assert.True(t, time.Date(2026, 6, 1, 9, 30, 0, 0, time.UTC).Equal(sent.ClaimedAt), "a sent message keeps its claim")
}
