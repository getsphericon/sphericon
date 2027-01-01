package broadcasts_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/holdreason"
)

// Fixtures: Meridian's scheduled Broadcast from news.meridian.test is held for that unverified domain,
// its sending one for a Workspace-level reason, and its failed one keeps the reason it was held for.
func TestOnlyABroadcastToSendHeldByItsOwnSourceIsHeld(t *testing.T) {
	env := testhelper.Setup(t)

	held, err := testhelper.Module[*broadcasts.Module](env).Held(t.Context(), scoped.New(env.DB, fixtures.MeridianID))

	require.NoError(t, err)
	ids := lo.Map(held, func(b *ent.Broadcast, _ int) int64 { return b.ID })
	require.Equal(t, []int64{fixtures.BroadcastMeridianFromNewsID}, ids, "neither the suspended sending one nor the failed one")
	assert.Equal(t, new(holdreason.UnverifiedDomain), held[0].HoldReason)
}

func TestABroadcastFailedBeforeTheMomentAskedIsNotFailedSinceIt(t *testing.T) {
	env := testhelper.Setup(t)
	acme := scoped.New(env.DB, fixtures.AcmeID)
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
func overSendCap(t *testing.T, env *testhelper.TestEnv, workspaceID int64, perDay int) []broadcasts.OverLimit {
	t.Helper()
	over, err := testhelper.Module[*broadcasts.Module](env).ScheduledOverLimits(t.Context(), scoped.New(env.DB, workspaceID), &perDay)
	require.NoError(t, err)
	return over
}

// startOf is when the Broadcast id of the Workspace is scheduled to start.
func startOf(t *testing.T, env *testhelper.TestEnv, workspaceID, id int64) time.Time {
	t.Helper()
	b, err := scoped.New(env.DB, workspaceID).Broadcast().Get(t.Context(), id)
	require.NoError(t, err)
	return *b.ScheduledAt
}

// overIDs is the id of each Broadcast over the Send cap, in the order they start.
func overIDs(over []broadcasts.OverLimit) []int64 {
	return lo.Map(over, func(o broadcasts.OverLimit, _ int) int64 { return o.Broadcast.ID })
}

// Under a Send cap of 6 both Broadcasts, 6 Contacts in all, go out at once. Capton's
// Broadcasts are each to the same three Contacts and its sending one is held, so it takes nothing.
func TestScheduledBroadcastsTheSendCapLetsOutAreNotOverIt(t *testing.T) {
	env := testhelper.SetupAtFixturesNow(t)

	over := overSendCap(t, env, fixtures.CaptonID, 6)

	assert.Empty(t, over)
}

// Under a Send cap of 4 each Broadcast fits alone, but they go under the same cap: the later one
// waits for the earlier one's audience too, and 2 of the 6 go when the first 3 come back, a day after the
// sooner one started.
func TestScheduledBroadcastsAreJudgedTogetherInTheOrderTheyStart(t *testing.T) {
	env := testhelper.SetupAtFixturesNow(t)
	finish := startOf(t, env, fixtures.CaptonID, fixtures.BroadcastCaptonSoonerID).Truncate(time.Hour).Add(25 * time.Hour)

	over := overSendCap(t, env, fixtures.CaptonID, 4)

	require.Equal(t, []int64{fixtures.BroadcastCaptonLaterID}, overIDs(over))
	assert.Equal(t, 3, over[0].Audience, "its own audience, not the sum")
	assert.True(t, finish.Equal(over[0].FinishAt), "expected to finish at %v, got %v", finish, over[0].FinishAt)
}

// A Broadcast already sending sends its remaining recipients before any that has yet to start:
// under a Send cap of 6, its 3 and the sooner one's 3 fill the cap, and the later one's 3 wait until
// they come back. SendcapOpen's sending Broadcast is not held.
func TestTheRecipientsLeftToASendingBroadcastComeBeforeTheScheduledOnes(t *testing.T) {
	env := testhelper.SetupAtFixturesNow(t)
	// The sending one's three go now.
	finish := env.FixturesNow().Truncate(time.Hour).Add(25 * time.Hour)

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

// A held Broadcast takes nothing from the Send cap while it is held: the later one, alone, fits a
// Send cap of 4. SendcapHeld's sooner Broadcast is held for lack of an Integration.
func TestAHeldScheduledBroadcastTakesNothingFromTheOthers(t *testing.T) {
	env := testhelper.SetupAtFixturesNow(t)

	over := overSendCap(t, env, fixtures.BcSendcapHeldID, 4)

	assert.Empty(t, over)
}
