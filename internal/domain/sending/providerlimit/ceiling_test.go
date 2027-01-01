package providerlimit_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/providerlimit"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/deferralcause"
)

// perDay is a reservation through Acme's SES Connection, which has no limiter yet, under a Provider limit of perDay
// messages per 24 hours.
func perDay(n int) providerlimit.Reservation {
	return providerlimit.Reservation{ConnectionID: fixtures.ConnectionAcmeSesID, Limits: providerlimit.Limits{PerDay: new(n)}}
}

// granted reserves r until it is denied, at most limit times, and reports how many were granted.
func granted(t *testing.T, b *providerlimit.Buckets, env *testhelper.TestEnv, r providerlimit.Reservation, limit int) int {
	t.Helper()
	s := scoped.New(env.DB, fixtures.AcmeID)
	for n := range limit {
		// test writes: Reserve is the operation under test: every caller asserts how many reservations the maximum grants
		short, err := b.Reserve(t.Context(), s, r)
		require.NoError(t, err)
		if short.Wait != 0 {
			return n
		}
	}
	return limit
}

// The row stores what went out and not the maximum, so a changed one takes effect at the next call and
// what was sent under the old one still counts.
func TestAChangedMaximumCountsWhatWasSentUnderTheOldOne(t *testing.T) {
	env := testhelper.Setup(t)
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	b := providerlimit.NewBuckets(env.Bus.WithinAuditTx, func() time.Time { return now })

	atTwenty := granted(t, b, env, perDay(20), 100)
	raised := granted(t, b, env, perDay(30), 100)
	lowered := granted(t, b, env, perDay(10), 100)

	assert.Equal(t, 20, atTwenty)
	assert.Equal(t, 10, raised, "the rest of the 30")
	assert.Zero(t, lowered)
}

// Messages asked for without pause over 48 hours, Broadcast and Automation ones in turn, never pass the
// maximum in any 24 hours, under the Send cap and the Provider limit alike; a Broadcast's stop at the
// maximum less its Daily headroom.
func TestNoTwentyFourHoursOfFortyEightHoldMoreThanTheMaximum(t *testing.T) {
	const maximum = 20
	start := time.Date(2026, 1, 1, 12, 25, 0, 0, time.UTC)
	for name, r := range map[string]providerlimit.Reservation{
		"provider limit": perDay(maximum),
		"send cap":       {SendCap: new(maximum)},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			now := start
			b := providerlimit.NewBuckets(env.Bus.WithinAuditTx, func() time.Time { return now })
			ofBroadcast := r
			ofBroadcast.Broadcast = true
			var perAsk []int
			for ; now.Before(start.Add(48 * time.Hour)); now = now.Add(time.Hour) {
				perAsk = append(perAsk, granted(t, b, env, ofBroadcast, 100), granted(t, b, env, r, 1))
			}

			// Every ask is one hour after the one before it, so 24 hours hold those of 24 hours in a row.
			most := 0
			for i := 0; i+48 <= len(perAsk); i += 2 {
				most = max(most, lo.Sum(perAsk[i:i+48]))
			}
			assert.Equal(t, 18, perAsk[0], "a Broadcast alone leaves the last tenth")
			assert.Equal(t, maximum, most)
		})
	}
}

// Of two limits that stop a message, the one it waits for longer is named, the Send cap of two alike.
func TestTheStricterLimitIsNamed(t *testing.T) {
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	env := testhelper.Setup(t)
	b := providerlimit.NewBuckets(env.Bus.WithinAuditTx, func() time.Time { return now })
	s := scoped.New(env.DB, fixtures.AcmeID)
	both := perDay(1)
	both.SendCap = new(1)
	// test writes: the spend that fills both limits is part of the operation under test
	_, err := b.Spend(t.Context(), s, both)
	require.NoError(t, err)

	alike, err := b.Reserve(t.Context(), s, both)
	require.NoError(t, err)
	both.SendCap = new(2)
	stricter, err := b.Reserve(t.Context(), s, both)
	require.NoError(t, err)

	assert.Equal(t, providerlimit.Shortfall{Wait: 25 * time.Hour, Cause: deferralcause.SendCap}, alike.Shortfall)
	assert.Equal(t, providerlimit.Shortfall{Wait: 25 * time.Hour, Cause: deferralcause.ProviderLimit}, stricter.Shortfall)
}
