package providerlimit_test

import (
	"cmp"
	"slices"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/sending/providerlimit"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/deferralcause"
)

func TestTwoWorkersShareAConnectionLimit(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	ctx := t.Context()
	clock := testhelper.NewClock(env.FixturesNow())
	acme := env.DB.Scoped(fixtures.AcmeID)
	globex := env.DB.Scoped(fixtures.GlobexID)
	reserve := func(s *ent.Scoped, account int64) (providerlimit.Shortfall, error) {
		worker := providerlimit.NewBuckets(env.Bus.WithinAuditTx, clock.Now)
		// test writes: workers reserve the same Connection limit on behalf of distinct Sending integrations.
		return worker.Reserve(ctx, s, providerlimit.Reservation{
			ConnectionID: account, Limits: providerlimit.Limits{PerSecond: new(1)},
		})
	}

	type result struct {
		short providerlimit.Shortfall
		err   error
	}
	results := make(chan result, 2)
	for range 2 {
		go func() {
			short, err := reserve(acme, fixtures.ConnectionAcmeVonageID)
			results <- result{short, err}
		}()
	}
	replies := []result{<-results, <-results}
	slices.SortFunc(replies, func(a, b result) int { return cmp.Compare(a.short.Wait, b.short.Wait) })
	granted, denied := replies[0], replies[1]
	require.NoError(t, granted.err)
	require.NoError(t, denied.err)
	assert.Zero(t, granted.short, "a granted reservation names no limit")
	assert.Equal(t, time.Second, denied.short.Wait)
	assert.Equal(t, deferralcause.ProviderLimit, denied.short.Cause)

	healthy, err := reserve(globex, fixtures.ConnectionGlobexVonageID)
	require.NoError(t, err)
	assert.Zero(t, healthy.Wait)

	clock.Advance(time.Second)
	retry, err := reserve(acme, fixtures.ConnectionAcmeVonageID)
	require.NoError(t, err)
	assert.Zero(t, retry.Wait, "the wait the denial reported was enough")
}

// Two workers reserving at once never pass the maximum together, whether or not the row is there yet,
// under the Send cap and the Provider limit alike.
func TestWorkersReservingAtOnceNeverPassTheMaximum(t *testing.T) {
	const maximum, asked = 5, 12
	for name, r := range map[string]providerlimit.Reservation{
		"provider limit": {ConnectionID: fixtures.ConnectionAcmeSesID, Limits: providerlimit.Limits{PerDay: new(maximum)}},
		"send cap":       {SendCap: new(maximum)},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t, testhelper.Committed())
			clock := testhelper.NewClock(env.FixturesNow())
			s := env.DB.Scoped(fixtures.AcmeID)
			shorts := make(chan providerlimit.Shortfall, asked)
			errs := make(chan error, asked)
			for range asked {
				go func() {
					// test writes: the reservations racing for the same maximum are the operation under test.
					short, err := providerlimit.NewBuckets(env.Bus.WithinAuditTx, clock.Now).Reserve(t.Context(), s, r)
					errs <- err
					shorts <- short
				}()
			}

			granted := 0
			for range asked {
				require.NoError(t, <-errs)
				short := <-shorts
				granted += lo.Ternary(short.Wait == 0, 1, 0)
			}
			assert.Equal(t, maximum, granted)
		})
	}
}

// A Transactional spend counts past the maximum, and marketing waits until the messages come back.
func TestTransactionalSpendCountsPastTheConnectionsMaximum(t *testing.T) {
	env := testhelper.Setup(t)
	clock := testhelper.NewClock(env.FixturesNow())
	buckets := providerlimit.NewBuckets(env.Bus.WithinAuditTx, clock.Now)
	s := env.DB.Scoped(fixtures.AcmeID)
	ctx := t.Context()
	r := providerlimit.Reservation{
		ConnectionID: fixtures.ConnectionAcmeVonageID,
		Limits:       providerlimit.Limits{PerDay: new(1)},
	}
	// test writes: the transactional calls count even when the maximum is spent.
	require.NoError(t, buckets.Spend(ctx, s, r))
	clock.Advance(3 * time.Hour)
	// test writes: this second spend goes past the maximum, three hours after the first.
	require.NoError(t, buckets.Spend(ctx, s, r))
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
	assert.Zero(t, retry)
}

func TestIntegrationsOfAConnectionSendAtTheirOwnRatesWithinItsLimit(t *testing.T) {
	env := testhelper.Setup(t)
	clock := testhelper.NewClock(env.FixturesNow())
	buckets := providerlimit.NewBuckets(env.Bus.WithinAuditTx, clock.Now)
	s := env.DB.Scoped(fixtures.AcmeID)
	send := func(integration int64) providerlimit.Shortfall {
		t.Helper()
		// test writes: a send through one of the Connection's Integrations spends both limits.
		short, err := buckets.Reserve(t.Context(), s, providerlimit.Reservation{
			ConnectionID: fixtures.ConnectionAcmeVonageID, IntegrationID: integration,
			Limits: providerlimit.Limits{PerSecond: new(3), IntegrationPerSecond: new(2)},
		})
		require.NoError(t, err)
		return short
	}
	first, second := int64(fixtures.IntegrationAcmeGenericAID), int64(fixtures.IntegrationAcmeGenericBID)

	assert.Zero(t, send(first).Wait)
	assert.Zero(t, send(first).Wait)
	assert.Equal(t, 500*time.Millisecond, send(first).Wait, "the first is at its own limit")
	assert.Zero(t, send(second).Wait, "the second still sends at its own rate")
	assert.NotZero(t, send(second).Wait, "together they are at the Connection's limit")
}
