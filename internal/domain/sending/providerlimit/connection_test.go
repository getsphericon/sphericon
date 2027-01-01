package providerlimit_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/providerlimit"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/deferralcause"
)

func TestTwoWorkersShareAConnectionLimit(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	clock := testhelper.NewClock(env.FixturesNow())
	acme := scoped.New(env.DB, fixtures.AcmeID)
	globex := scoped.New(env.DB, fixtures.GlobexID)
	reserve := func(s *scoped.Scoped, account int64) (providerlimit.Reserved, error) {
		worker := providerlimit.NewBuckets(env.Bus.WithinAuditTx, clock.Now)
		// test writes: workers reserve the same Connection limit on behalf of distinct Sending integrations.
		short, err := worker.Reserve(ctx, s, providerlimit.Reservation{
			ConnectionID: account, Limits: providerlimit.Limits{PerSecond: new(1)},
		})
		return short, err
	}

	now, err := reserve(acme, fixtures.ConnectionAcmeVonageID)
	require.NoError(t, err)
	next, err := reserve(acme, fixtures.ConnectionAcmeVonageID)
	require.NoError(t, err)
	assert.Zero(t, now.Slot)
	assert.Equal(t, time.Second, next.Slot, "the second takes the slot after the first")
	denied, err := reserve(acme, fixtures.ConnectionAcmeVonageID)
	require.NoError(t, err)
	assert.Equal(t, 2*time.Second, denied.Wait, "a slot further ahead is not taken")
	assert.Equal(t, deferralcause.ProviderLimit, denied.Cause)

	healthy, err := reserve(globex, fixtures.ConnectionGlobexVonageID)
	require.NoError(t, err)
	assert.Zero(t, healthy.Wait)

	clock.Advance(2 * time.Second)
	retry, err := reserve(acme, fixtures.ConnectionAcmeVonageID)
	require.NoError(t, err)
	assert.Zero(t, retry.Wait, "the wait the denial reported was enough")
}

// A Transactional spend counts past the maximum, and marketing waits until the messages come back.
func TestTransactionalSpendCountsPastTheConnectionsMaximum(t *testing.T) {
	env := testhelper.Setup(t)
	clock := testhelper.NewClock(env.FixturesNow())
	buckets := providerlimit.NewBuckets(env.Bus.WithinAuditTx, clock.Now)
	s := scoped.New(env.DB, fixtures.AcmeID)
	ctx := t.Context()
	r := providerlimit.Reservation{
		ConnectionID: fixtures.ConnectionAcmeVonageID,
		Limits:       providerlimit.Limits{PerDay: new(1)},
	}
	// test writes: the transactional calls count even when the maximum is spent.
	_, err := buckets.Spend(ctx, s, r)
	require.NoError(t, err)
	clock.Advance(3 * time.Hour)
	// test writes: this second spend goes past the maximum, three hours after the first.
	_, err = buckets.Spend(ctx, s, r)
	require.NoError(t, err)
	back := clock.Now().Truncate(time.Hour).Add(25 * time.Hour)

	// test writes: reserving for marketing observes both spends.
	short, err := buckets.Reserve(ctx, s, r)
	require.NoError(t, err)
	assert.Equal(t, deferralcause.ProviderLimit, short.Cause)
	assert.WithinDuration(t, back, clock.Now().Add(short.Wait), time.Millisecond, "until the second comes back, not only the first")
	clock.Advance(short.Wait)
	// test writes: the reported wait is sufficient to send.
	retry, err := buckets.Reserve(ctx, s, r)
	require.NoError(t, err)
	assert.Zero(t, retry.Wait)
}

// both is a reservation under a Provider limit and a Send cap of the same n messages per 24 hours.
func both(n int) providerlimit.Reservation {
	return providerlimit.Reservation{
		ConnectionID: fixtures.ConnectionAcmeVonageID, Limits: providerlimit.Limits{PerDay: new(n)}, SendCap: new(n),
	}
}

// A message given back in a later hour comes off the hour it was counted in: the ones counted since
// come back when their own hour does.
func TestAMessageGivenBackLaterComesOffItsOwnHour(t *testing.T) {
	env := testhelper.Setup(t)
	clock := testhelper.NewClock(env.FixturesNow())
	buckets := providerlimit.NewBuckets(env.Bus.WithinAuditTx, clock.Now)
	s, ctx := scoped.New(env.DB, fixtures.AcmeID), t.Context()
	// test writes: the reservations and the give-back are the operations under test.
	early, err := buckets.Reserve(ctx, s, both(2))
	require.NoError(t, err)
	clock.Advance(3 * time.Hour)
	_, err = buckets.Reserve(ctx, s, both(2))
	require.NoError(t, err)

	require.NoError(t, buckets.GiveBack(ctx, s, early.Spent))

	room, err := buckets.Reserve(ctx, s, both(2))
	require.NoError(t, err)
	assert.Zero(t, room.Wait, "the message given back left room for one")
	short, err := buckets.Reserve(ctx, s, both(2))
	require.NoError(t, err)
	back := clock.Now().Truncate(time.Hour).Add(25 * time.Hour)
	assert.WithinDuration(t, back, clock.Now().Add(short.Wait), time.Millisecond, "both that count went in this hour")
}

// A part of what a message spent is given back alone: the call to the Provider limit, the message to
// the Send cap.
func TestEachMaximumIsGivenBackOnItsOwn(t *testing.T) {
	for name, c := range map[string]struct {
		part func(providerlimit.Spent) providerlimit.Spent
		want deferralcause.Cause
	}{
		"the provider limit": {providerlimit.Spent.UnderProviderLimit, deferralcause.SendCap},
		"the send cap":       {providerlimit.Spent.UnderSendCap, deferralcause.ProviderLimit},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			buckets := providerlimit.NewBuckets(env.Bus.WithinAuditTx, testhelper.NewClock(env.FixturesNow()).Now)
			s, ctx := scoped.New(env.DB, fixtures.AcmeID), t.Context()
			// test writes: the reservations and the give-back are the operations under test.
			reserved, err := buckets.Reserve(ctx, s, both(1))
			require.NoError(t, err)

			require.NoError(t, buckets.GiveBack(ctx, s, c.part(reserved.Spent)))

			short, err := buckets.Reserve(ctx, s, both(1))
			require.NoError(t, err)
			assert.Equal(t, c.want, short.Cause, "the other maximum still counts it")
		})
	}
}

func TestIntegrationsOfAConnectionSendAtTheirOwnRatesWithinItsLimit(t *testing.T) {
	env := testhelper.Setup(t)
	clock := testhelper.NewClock(env.FixturesNow())
	buckets := providerlimit.NewBuckets(env.Bus.WithinAuditTx, clock.Now)
	s := scoped.New(env.DB, fixtures.AcmeID)
	send := func(integration int64) providerlimit.Reserved {
		t.Helper()
		// test writes: a send through one of the Connection's Integrations spends both limits.
		reserved, err := buckets.Reserve(t.Context(), s, providerlimit.Reservation{
			ConnectionID: fixtures.ConnectionAcmeVonageID, IntegrationID: integration,
			Limits: providerlimit.Limits{PerSecond: new(3), IntegrationPerSecond: new(2)},
		})
		require.NoError(t, err)
		return reserved
	}
	first, second := int64(fixtures.IntegrationAcmeGenericAID), int64(fixtures.IntegrationAcmeGenericBID)

	slots := make([]time.Duration, 0, 4)
	for range 4 {
		slots = append(slots, send(first).Slot)
	}
	assert.Equal(t, []time.Duration{0, 500 * time.Millisecond, time.Second, 1500 * time.Millisecond}, slots)
	own := send(first)
	assert.Equal(t, 2*time.Second, own.Wait, "the first is at its own limit")
	other := send(second)
	assert.Zero(t, other.Wait, "the second still sends")
	assert.InDelta(t, 4*time.Second/3, other.Slot, float64(time.Millisecond), "in the Connection's turn")
	together := send(second)
	assert.NotZero(t, together.Wait, "together they are at the Connection's limit")
}
