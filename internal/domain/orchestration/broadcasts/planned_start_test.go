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
// for tomorrow and then one. Twinroute has a Send cap of 2 and two accounts, as has Widecap with one of 4,
// which each of its Broadcasts of three fits.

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
	got := codes(warnings)
	require.Equal(t, []broadcasts.WarningCode{code}, got)
	assert.WithinDuration(t, want, *warnings[0].Figures.FinishesAt, 0)
}

// agrees asserts that Needs attention, under a Send cap of sendCap, lists the Broadcasts want, and that
// the review of id, the last of them, warns of code and both name the end finish.
func agrees(t *testing.T, env *testhelper.TestEnv, workspaceID int64, sendCap *int, want []int64, id int64, code broadcasts.WarningCode, finish time.Time) {
	t.Helper()
	over := overLimits(t, env, workspaceID, sendCap)
	warnings := limitWarnings(t, env, workspaceID, id)
	listed := overIDs(over)
	require.Equal(t, want, listed)
	finishes(t, warnings, code, finish)
	last := over[len(over)-1]
	assert.WithinDuration(t, finish, last.FinishAt, 0)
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

	finish := hourAfterNow(env, 25)
	finishes(t, warnings, broadcasts.WarningProviderLimit, finish)
}

func TestNeedsAttentionAgreesWithTheReviewBehindASendingBroadcast(t *testing.T) {
	env := testhelper.SetupAtFixturesNow(t)
	finish := hourAfterNow(env, 25)

	agrees(t, env, fixtures.BacklogID, nil, []int64{fixtures.BroadcastBacklogScheduledID},
		fixtures.BroadcastBacklogScheduledID, broadcasts.WarningProviderLimit, finish)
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

		finish := hourAfterNow(env, 95)
		finishes(t, warnings, broadcasts.WarningProviderLimit, finish)
	}
}

func TestNeedsAttentionAgreesWithTheReviewBehindAScheduledBroadcast(t *testing.T) {
	env := testhelper.SetupAtFixturesNow(t)
	finish := hourAfterNow(env, 95)

	agrees(t, env, fixtures.NextdayID, nil, []int64{fixtures.BroadcastNextdayAllID, fixtures.BroadcastNextdayAnnID},
		fixtures.BroadcastNextdayAnnID, broadcasts.WarningProviderLimit, finish)
}

// The scheduled Broadcast of three is over the Send cap of 2 by itself. What the other account has left
// is sent by a start three days ahead, so only its own size sets the end.
func TestWhatAnotherAccountHasLeftUnderTheSendCapIsGoneByALaterStart(t *testing.T) {
	env := testhelper.SetupAtFixturesNow(t)

	warnings := limitWarningsAt(t, env, fixtures.TwinrouteID, fixtures.BroadcastTwinrouteScheduledID, plannedIn(env, 72))

	finish := hourAfterNow(env, 72+25)
	finishes(t, warnings, broadcasts.WarningSendCap, finish)
}

func TestWhatAnotherAccountHasLeftUnderTheSendCapDelaysAStartSoonAfter(t *testing.T) {
	env := testhelper.SetupAtFixturesNow(t)
	finish := hourAfterNow(env, 50)

	agrees(t, env, fixtures.TwinrouteID, new(2), []int64{fixtures.BroadcastTwinrouteScheduledID},
		fixtures.BroadcastTwinrouteScheduledID, broadcasts.WarningSendCap, finish)
}

// The sending Broadcast of the other account takes three of the four a day: of the three scheduled one
// goes at the start, and two wait for those to come back.
func TestABroadcastWithinTheSendCapIsWarnedOfWhatGoesBeforeALaterStart(t *testing.T) {
	env := testhelper.SetupAtFixturesNow(t)
	finish := hourAfterNow(env, 25)

	agrees(t, env, fixtures.WidecapID, new(4), []int64{fixtures.BroadcastWidecapScheduledID},
		fixtures.BroadcastWidecapScheduledID, broadcasts.WarningSendCap, finish)
}

// The draft goes through the account of the sending Broadcast, before the scheduled one.
func TestADraftWithinTheSendCapIsWarnedOfItsOwnAccountsBacklogAtALaterStart(t *testing.T) {
	env := testhelper.SetupAtFixturesNow(t)

	warnings := limitWarningsAt(t, env, fixtures.WidecapID, fixtures.BroadcastWidecapDraftID, plannedIn(env, 2))

	finish := hourAfterNow(env, 25)
	finishes(t, warnings, broadcasts.WarningSendCap, finish)
}

func TestABroadcastWithinTheSendCapIsNotWarnedOfItForNowNorOnceWhatGoesBeforeIsGone(t *testing.T) {
	env := testhelper.SetupAtFixturesNow(t)

	untimed := limitWarnings(t, env, fixtures.WidecapID, fixtures.BroadcastWidecapDraftID)
	later := limitWarningsAt(t, env, fixtures.WidecapID, fixtures.BroadcastWidecapDraftID, plannedIn(env, 72))

	assert.Empty(t, untimed)
	assert.Empty(t, later)
}
