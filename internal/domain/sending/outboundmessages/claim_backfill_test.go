package outboundmessages_test

import (
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The claims in flight when the lease columns were added (migration 20261214000100) are not read as
// released: a live one gets the lease its claimed_at stood for, one released with the epoch keeps
// none, and both are claimed when they were created.
func TestTheBackfillGivesALiveClaimItsLeaseAndAReleasedOneNone(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	provider := &answeringSender{EmailSender: env.CustomerMail, err: errors.New("smtp unavailable")}
	m := moduleHanding(env, provider, outboundmessages.Config{})
	for _, key := range []string{"tx:backfill:live", "tx:backfill:released"} {
		_, err := m.Send(ctx, acme(env), transactional(key, "a@example.com"))
		require.Error(t, err)
	}
	liveSince := time.Now().Add(-2 * time.Minute).Truncate(time.Microsecond)
	// raw sql: the rows as the old code left them (a lease start in claimed_at, the epoch for a release) are what the backfill reads
	_, err := env.SQLDB.ExecContext(ctx, `UPDATE outbound_messages SET lease_ends_at = NULL, claimed_at = $1::timestamptz, created_at = $1::timestamptz - interval '1 hour' WHERE idempotency_key = 'tx:backfill:live'`, liveSince)
	require.NoError(t, err)
	_, err = env.SQLDB.ExecContext(ctx, `UPDATE outbound_messages SET lease_ends_at = NULL, claimed_at = 'epoch' WHERE idempotency_key = 'tx:backfill:released'`)
	require.NoError(t, err)
	released := byKey(t, env, "tx:backfill:released")
	src, err := os.ReadFile("../../../../migrations/20261214000100_outbound_claim_backfill.sql")
	require.NoError(t, err)
	up, _, _ := strings.Cut(string(src), "-- +goose Down")

	_, err = env.SQLDB.ExecContext(ctx, up)

	require.NoError(t, err)
	live := byKey(t, env, "tx:backfill:live")
	require.NotNil(t, live.LeaseEndsAt, "a claim in flight keeps its lease: it is not free to take over at once")
	assert.WithinDuration(t, liveSince.Add(outboundmessages.DefaultLease), *live.LeaseEndsAt, time.Millisecond)
	assert.WithinDuration(t, live.CreatedAt, live.ClaimedAt, time.Millisecond, "claimed when it was first claimed")
	after := byKey(t, env, "tx:backfill:released")
	assert.Nil(t, after.LeaseEndsAt, "a released claim is free to take over")
	assert.WithinDuration(t, released.CreatedAt, after.ClaimedAt, time.Millisecond)
	assert.Equal(t, outboundmessage.DeliveryStatePending, after.DeliveryState)
}
