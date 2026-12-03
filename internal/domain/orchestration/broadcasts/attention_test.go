package broadcasts_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/holdreason"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// Fixtures: Meridian's scheduled Broadcast from news.meridian.test is held for that unverified domain,
// its sending one for a Workspace-level reason, and its failed one keeps the reason it was held for.
func TestOnlyABroadcastToSendHeldByItsOwnSourceIsHeld(t *testing.T) {
	env := testhelper.Setup(t)

	held, err := testhelper.Module[*broadcasts.Module](env).Held(t.Context(), env.DB.Scoped(fixtures.MeridianID))

	require.NoError(t, err)
	ids := lo.Map(held, func(b *ent.Broadcast, _ int) int64 { return b.ID })
	require.Equal(t, []int64{fixtures.BroadcastMeridianFromNewsID}, ids, "neither the suspended sending one nor the failed one")
	assert.Equal(t, new(holdreason.UnverifiedDomain), held[0].HoldReason)
}

func TestABroadcastFailedBeforeTheMomentAskedIsNotFailedSinceIt(t *testing.T) {
	env := testhelper.Setup(t)
	failedAt := time.Now().AddDate(0, 0, -2).Truncate(time.Microsecond)
	acme := env.DB.Scoped(fixtures.AcmeID)
	require.NoError(t, acme.Broadcast().UpdateOneID(fixtures.BroadcastFailedID).SetFailedAt(failedAt).Exec(t.Context()))
	m := testhelper.Module[*broadcasts.Module](env)

	since, err := m.FailedSince(t.Context(), acme, failedAt)
	require.NoError(t, err)
	after, err := m.FailedSince(t.Context(), acme, failedAt.Add(time.Microsecond))
	require.NoError(t, err)

	sinceIDs := lo.Map(since, func(b *ent.Broadcast, _ int) int64 { return b.ID })
	afterIDs := lo.Map(after, func(b *ent.Broadcast, _ int) int64 { return b.ID })
	assert.Contains(t, sinceIDs, int64(fixtures.BroadcastFailedID))
	assert.NotContains(t, afterIDs, int64(fixtures.BroadcastFailedID))
}

// withScheduledCapton places Capton's two Broadcasts, each to the same three Contacts, to start in 2 and 3
// hours from now (the fixtures' own times are as of when the template database was loaded); its
// Send cap bucket is full.
func withScheduledCapton(t *testing.T) *testhelper.TestEnv {
	t.Helper()
	env := testhelper.Setup(t)
	capton := env.DB.Scoped(fixtures.CaptonID)
	now := time.Now()
	require.NoError(t, capton.Broadcast().UpdateOneID(fixtures.BroadcastCaptonSoonerID).SetScheduledAt(now.Add(2*time.Hour)).Exec(t.Context()))
	require.NoError(t, capton.Broadcast().UpdateOneID(fixtures.BroadcastCaptonLaterID).SetScheduledAt(now.Add(3*time.Hour)).Exec(t.Context()))
	return env
}

// overSendCap is Capton's scheduled Broadcasts a Send cap of perDay will not let out in full.
func overSendCap(t *testing.T, env *testhelper.TestEnv, perDay int) []broadcasts.OverSendCap {
	t.Helper()
	over, err := testhelper.Module[*broadcasts.Module](env).ScheduledOverSendCap(t.Context(), env.DB.Scoped(fixtures.CaptonID), perDay)
	require.NoError(t, err)
	return over
}

// startOf is when the Capton Broadcast id is scheduled to start.
func startOf(t *testing.T, env *testhelper.TestEnv, id int64) time.Time {
	t.Helper()
	b, err := env.DB.Scoped(fixtures.CaptonID).Broadcast().Get(t.Context(), id)
	require.NoError(t, err)
	return *b.ScheduledAt
}

// overIDs is the id of each Broadcast over the Send cap, in the order they start.
func overIDs(over []broadcasts.OverSendCap) []int64 {
	return lo.Map(over, func(o broadcasts.OverSendCap, _ int) int64 { return o.Broadcast.ID })
}

// Under a Send cap of 6 both Broadcasts, 6 Contacts in all, go out from the full bucket.
func TestScheduledBroadcastsTheSendCapLetsOutAreNotOverIt(t *testing.T) {
	env := withScheduledCapton(t)

	over := overSendCap(t, env, 6)

	assert.Empty(t, over)
}

// Under a Send cap of 4 each Broadcast fits alone, but they draw from the same bucket: the later one
// waits for the earlier one's audience too, 2 of 6 beyond the bucket, 12 hours at 4 per 24 hours.
func TestScheduledBroadcastsAreJudgedTogetherInTheOrderTheyStart(t *testing.T) {
	env := withScheduledCapton(t)
	finish := startOf(t, env, fixtures.BroadcastCaptonLaterID).Add(12 * time.Hour)

	over := overSendCap(t, env, 4)

	require.Equal(t, []int64{fixtures.BroadcastCaptonLaterID}, overIDs(over))
	assert.Equal(t, 3, over[0].Audience, "its own audience, not the sum")
	assert.True(t, finish.Equal(over[0].FinishAt), "expected to finish at %v, got %v", finish, over[0].FinishAt)
}

// A Broadcast already sending draws its remaining recipients from the bucket before any that has yet
// to start: under a Send cap of 6, its 3 and the sooner one's 3 fill the bucket, and the later one's 3
// wait for half of it to refill, 12 hours at 6 per 24 hours.
func TestTheRecipientsLeftToASendingBroadcastComeBeforeTheScheduledOnes(t *testing.T) {
	env := withScheduledCapton(t)
	lift := env.DB.Scoped(fixtures.CaptonID).Broadcast().UpdateOneID(fixtures.BroadcastCaptonSendingID).ClearHoldReason()
	require.NoError(t, lift.Exec(t.Context()))
	finish := startOf(t, env, fixtures.BroadcastCaptonLaterID).Add(12 * time.Hour)

	over := overSendCap(t, env, 6)

	require.Equal(t, []int64{fixtures.BroadcastCaptonLaterID}, overIDs(over))
	assert.True(t, finish.Equal(over[0].FinishAt), "expected to finish at %v, got %v", finish, over[0].FinishAt)
}

func TestABroadcastScheduledAfterTheNext24HoursIsNotJudged(t *testing.T) {
	env := withScheduledCapton(t)
	capton := env.DB.Scoped(fixtures.CaptonID)
	later := time.Now().Add(30 * time.Hour)
	require.NoError(t, capton.Broadcast().UpdateOneID(fixtures.BroadcastCaptonSoonerID).SetScheduledAt(later).Exec(t.Context()))
	require.NoError(t, capton.Broadcast().UpdateOneID(fixtures.BroadcastCaptonLaterID).SetScheduledAt(later).Exec(t.Context()))

	over := overSendCap(t, env, 2)

	assert.Empty(t, over)
}

// A held Broadcast takes nothing from the bucket while it is held: the later one, alone, fits a
// Send cap of 4.
func TestAHeldScheduledBroadcastTakesNothingFromTheOthers(t *testing.T) {
	env := withScheduledCapton(t)
	hold := env.DB.Scoped(fixtures.CaptonID).Broadcast().UpdateOneID(fixtures.BroadcastCaptonSoonerID).SetHoldReason(holdreason.NoIntegration)
	require.NoError(t, hold.Exec(t.Context()))

	over := overSendCap(t, env, 4)

	assert.Empty(t, over)
}
