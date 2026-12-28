package broadcasts_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// Fixtures: what goes before a planned start is sent by then (ADR 0272). Backlog's Connection lets four go in
// 24 hours, and three are left in its sending Broadcast. Nextday's lets one go, with three scheduled
// for tomorrow and then one. Twinroute has a Send cap of 2 and two accounts.

// hourAfterNow is n hours after the start of the hour of the fixtures' now.
func hourAfterNow(env *testhelper.TestEnv, n int) time.Time {
	return env.FixturesNow().Truncate(time.Hour).Add(time.Duration(n) * time.Hour)
}

// plannedIn is a planned start n hours after the fixtures' now.
func plannedIn(env *testhelper.TestEnv, n int) broadcasts.Schedule {
	return broadcasts.Moment{At: env.FixturesNow().Add(time.Duration(n) * time.Hour)}
}

// finishes asserts that the only warning is of code and names the end want.
func finishes(t *testing.T, warnings []broadcasts.Warning, code broadcasts.WarningCode, want time.Time) {
	t.Helper()
	require.Equal(t, []broadcasts.WarningCode{code}, codes(warnings))
	got := *warnings[0].Figures.FinishesAt
	assert.True(t, want.Equal(got), "expected to finish at %v, got %v", want, got)
}

func TestWhatASendingBroadcastHasLeftIsGoneByALaterStart(t *testing.T) {
	env := testhelper.SetupAtFixturesNow(t)

	warnings := limitWarningsAt(t, env, fixtures.BacklogID, fixtures.BroadcastBacklogDraftID, plannedIn(env, 72))

	assert.Empty(t, warnings)
}

// Three of four are counted when the draft starts: one of it goes, and two wait for those to come back.
func TestWhatASendingBroadcastHasLeftStillCountsAtAStartSoonAfter(t *testing.T) {
	env := testhelper.SetupAtFixturesNow(t)

	warnings := limitWarningsAt(t, env, fixtures.BacklogID, fixtures.BroadcastBacklogDraftID, plannedIn(env, 2))

	finishes(t, warnings, broadcasts.WarningProviderLimit, hourAfterNow(env, 25))
}

func TestNeedsAttentionAgreesWithTheReviewBehindASendingBroadcast(t *testing.T) {
	env := testhelper.SetupAtFixturesNow(t)

	over := overLimits(t, env, fixtures.BacklogID, nil)
	warnings := limitWarnings(t, env, fixtures.BacklogID, fixtures.BroadcastBacklogScheduledID)

	require.Equal(t, []int64{fixtures.BroadcastBacklogScheduledID}, overIDs(over))
	finishes(t, warnings, broadcasts.WarningProviderLimit, hourAfterNow(env, 25))
	assert.True(t, over[0].FinishAt.Equal(*warnings[0].Figures.FinishesAt), "%v", over[0].FinishAt)
}

// Nextday's three go one a day, at 20, 45 and 70 hours, and the last comes back at 95.
func TestAScheduledBroadcastDoneByThePlannedStartGivesNoWarning(t *testing.T) {
	env := testhelper.SetupAtFixturesNow(t)

	warnings := limitWarningsAt(t, env, fixtures.NextdayID, fixtures.BroadcastNextdayAnnID, plannedIn(env, 96))

	assert.Empty(t, warnings)
}

// The three are still going, or counted, days after they started.
func TestAScheduledBroadcastNotDoneByThePlannedStartCountsHoweverLongBeforeItStarted(t *testing.T) {
	for _, hours := range []int{36, 80} {
		env := testhelper.SetupAtFixturesNow(t)

		warnings := limitWarningsAt(t, env, fixtures.NextdayID, fixtures.BroadcastNextdayAnnID, plannedIn(env, hours))

		finishes(t, warnings, broadcasts.WarningProviderLimit, hourAfterNow(env, 95))
	}
}

func TestNeedsAttentionAgreesWithTheReviewBehindAScheduledBroadcast(t *testing.T) {
	env := testhelper.SetupAtFixturesNow(t)

	over := overLimits(t, env, fixtures.NextdayID, nil)
	warnings := limitWarnings(t, env, fixtures.NextdayID, fixtures.BroadcastNextdayAnnID)

	require.Equal(t, []int64{fixtures.BroadcastNextdayAllID, fixtures.BroadcastNextdayAnnID}, overIDs(over))
	finishes(t, warnings, broadcasts.WarningProviderLimit, hourAfterNow(env, 95))
	assert.True(t, over[1].FinishAt.Equal(*warnings[0].Figures.FinishesAt), "%v", over[1].FinishAt)
}

// The scheduled Broadcast of three is over the Send cap of 2 by itself. What the other account has left
// is sent by a start three days ahead, so only its own size sets the end.
func TestWhatAnotherAccountHasLeftUnderTheSendCapIsGoneByALaterStart(t *testing.T) {
	env := testhelper.SetupAtFixturesNow(t)

	warnings := limitWarningsAt(t, env, fixtures.TwinrouteID, fixtures.BroadcastTwinrouteScheduledID, plannedIn(env, 72))

	finishes(t, warnings, broadcasts.WarningSendCap, hourAfterNow(env, 72+25))
}

func TestWhatAnotherAccountHasLeftUnderTheSendCapDelaysAStartSoonAfter(t *testing.T) {
	env := testhelper.SetupAtFixturesNow(t)

	over := overLimits(t, env, fixtures.TwinrouteID, new(2))
	warnings := limitWarnings(t, env, fixtures.TwinrouteID, fixtures.BroadcastTwinrouteScheduledID)

	finishes(t, warnings, broadcasts.WarningSendCap, hourAfterNow(env, 50))
	require.Equal(t, []int64{fixtures.BroadcastTwinrouteScheduledID}, overIDs(over))
	assert.True(t, over[0].FinishAt.Equal(*warnings[0].Figures.FinishesAt), "%v", over[0].FinishAt)
}
