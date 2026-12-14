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
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/holdreason"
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
	acme := env.DB.Scoped(fixtures.AcmeID)
	failedAt := *env.Unscoped.Broadcast.GetX(t.Context(), fixtures.BroadcastFailedID).FailedAt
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

// overSendCap is the Workspace's scheduled Broadcasts a Send cap of perDay will not let out in full,
// judged on a clock at the fixtures' now, which their times (in 2 and 3 hours) count from.
func overSendCap(t *testing.T, env *testhelper.TestEnv, workspaceID int64, perDay int) []broadcasts.OverSendCap {
	t.Helper()
	over, err := testhelper.Module[*broadcasts.Module](env).ScheduledOverSendCap(t.Context(), env.DB.Scoped(workspaceID), perDay)
	require.NoError(t, err)
	return over
}

// startOf is when the Broadcast id of the Workspace is scheduled to start.
func startOf(t *testing.T, env *testhelper.TestEnv, workspaceID, id int64) time.Time {
	t.Helper()
	b, err := env.DB.Scoped(workspaceID).Broadcast().Get(t.Context(), id)
	require.NoError(t, err)
	return *b.ScheduledAt
}

// overIDs is the id of each Broadcast over the Send cap, in the order they start.
func overIDs(over []broadcasts.OverSendCap) []int64 {
	return lo.Map(over, func(o broadcasts.OverSendCap, _ int) int64 { return o.Broadcast.ID })
}

// Under a Send cap of 6 both Broadcasts, 6 Contacts in all, go out from the full bucket. Capton's
// Broadcasts are each to the same three Contacts and its sending one is held, so it takes nothing.
func TestScheduledBroadcastsTheSendCapLetsOutAreNotOverIt(t *testing.T) {
	env := testhelper.SetupAtFixturesNow(t)

	over := overSendCap(t, env, fixtures.CaptonID, 6)

	assert.Empty(t, over)
}

// Under a Send cap of 4 each Broadcast fits alone, but they draw from the same bucket: the later one
// waits for the earlier one's audience too, 2 of 6 beyond the bucket, 12 hours at 4 per 24 hours.
func TestScheduledBroadcastsAreJudgedTogetherInTheOrderTheyStart(t *testing.T) {
	env := testhelper.SetupAtFixturesNow(t)
	finish := startOf(t, env, fixtures.CaptonID, fixtures.BroadcastCaptonLaterID).Add(12 * time.Hour)

	over := overSendCap(t, env, fixtures.CaptonID, 4)

	require.Equal(t, []int64{fixtures.BroadcastCaptonLaterID}, overIDs(over))
	assert.Equal(t, 3, over[0].Audience, "its own audience, not the sum")
	assert.True(t, finish.Equal(over[0].FinishAt), "expected to finish at %v, got %v", finish, over[0].FinishAt)
}

// A Broadcast already sending draws its remaining recipients from the bucket before any that has yet
// to start: under a Send cap of 6, its 3 and the sooner one's 3 fill the bucket, and the later one's 3
// wait for half of it to refill, 12 hours at 6 per 24 hours. SendcapOpen's sending Broadcast is not held.
func TestTheRecipientsLeftToASendingBroadcastComeBeforeTheScheduledOnes(t *testing.T) {
	env := testhelper.SetupAtFixturesNow(t)
	finish := startOf(t, env, fixtures.BcSendcapOpenID, fixtures.BroadcastBcSendcapOpenLaterID).Add(12 * time.Hour)

	over := overSendCap(t, env, fixtures.BcSendcapOpenID, 6)

	require.Equal(t, []int64{fixtures.BroadcastBcSendcapOpenLaterID}, overIDs(over))
	assert.True(t, finish.Equal(over[0].FinishAt), "expected to finish at %v, got %v", finish, over[0].FinishAt)
}

// Capton's Broadcasts start in 2 and 3 hours: on a clock 28 hours before the fixtures' now they
// start after the next 24 hours.
func TestABroadcastScheduledAfterTheNext24HoursIsNotJudged(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	clock.Set(env.FixturesNow().Add(-28 * time.Hour))

	over := overSendCap(t, env, fixtures.CaptonID, 2)

	assert.Empty(t, over)
}

// A held Broadcast takes nothing from the bucket while it is held: the later one, alone, fits a
// Send cap of 4. SendcapHeld's sooner Broadcast is held for lack of an Integration.
func TestAHeldScheduledBroadcastTakesNothingFromTheOthers(t *testing.T) {
	env := testhelper.SetupAtFixturesNow(t)

	over := overSendCap(t, env, fixtures.BcSendcapHeldID, 4)

	assert.Empty(t, over)
}
