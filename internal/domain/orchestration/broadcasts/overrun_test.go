package broadcasts_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/libs/calendar/localcalendar"
)

// Fixtures: Daycap has no Send cap, and its Broadcasts, each to the same three Contacts, go through
// Connections with a maximum per 24 hours, so what Broadcasts may use of it is all of a maximum under 10.

func overLimits(t *testing.T, env *testhelper.TestEnv, workspaceID int64, sendCap *int) []broadcasts.OverLimit {
	t.Helper()
	over, err := testhelper.Module[*broadcasts.Module](env).ScheduledOverLimits(t.Context(), scoped.New(env.DB, workspaceID), sendCap)
	require.NoError(t, err)
	return over
}

// limitWarnings is what the review of the Broadcast warns of about its maximums per 24 hours.
func limitWarnings(t *testing.T, env *testhelper.TestEnv, workspaceID, id int64) []broadcasts.Warning {
	t.Helper()
	return limitWarningsAt(t, env, workspaceID, id, nil)
}

// limitWarningsAt is limitWarnings of a review that takes a planned start, nil for none.
func limitWarningsAt(t *testing.T, env *testhelper.TestEnv, workspaceID, id int64, planned broadcasts.Schedule) []broadcasts.Warning {
	t.Helper()
	review, err := testhelper.Module[*broadcasts.Module](env).Review(t.Context(), scoped.New(env.DB, workspaceID), id, broadcasts.ReviewInput{Planned: planned})
	require.NoError(t, err)
	return lo.Filter(review.Warnings, func(w broadcasts.Warning, _ int) bool {
		return w.Code == broadcasts.WarningSendCap || w.Code == broadcasts.WarningProviderLimit
	})
}

func codes(warnings []broadcasts.Warning) []broadcasts.WarningCode {
	return lo.Map(warnings, func(w broadcasts.Warning, _ int) broadcasts.WarningCode { return w.Code })
}

// hoursAfter is n hours after the start of the hour the Broadcast id is scheduled in.
func hoursAfter(t *testing.T, env *testhelper.TestEnv, workspaceID, id int64, n int) time.Time {
	t.Helper()
	return startOf(t, env, workspaceID, id).Truncate(time.Hour).Add(time.Duration(n) * time.Hour)
}

// Of a maximum of 50,000 Broadcasts may use 45,000: with 44,997 counted the three go, with 44,998 one
// waits until what was counted comes back. A Broadcast that fits alone waits for the earlier one of
// another Integration of its Connection, and not for one of another Connection. A held Broadcast and
// one whose plan would fail take nothing.
func TestScheduledBroadcastsOverTheProviderLimitOfTheirConnection(t *testing.T) {
	env := testhelper.SetupAtFixturesNow(t)

	over := overLimits(t, env, fixtures.DaycapID, nil)

	require.Equal(t, []int64{fixtures.BroadcastDaycapFullID, fixtures.BroadcastDaycapLaterID}, overIDs(over))
	later := over[1]
	assert.Equal(t, broadcasts.LimitProviderLimit, later.Limit)
	assert.Equal(t, 3, later.Audience)
	assert.Equal(t, 5, later.PerDay)
	assert.Equal(t, &broadcasts.WarningConnection{ID: fixtures.ConnectionDaycapSharedID, Name: fixtures.ConnectionDaycapSharedName}, later.Connection)
	// What waits comes back a day after the earlier one went, at its own start.
	want := hoursAfter(t, env, fixtures.DaycapID, fixtures.BroadcastDaycapEarlierID, 25)
	assert.True(t, want.Equal(later.FinishAt), "expected to finish at %v, got %v", want, later.FinishAt)
	assert.Equal(t, 45000, over[0].PerDay)
	want = env.FixturesNow().Truncate(time.Hour).Add(25 * time.Hour)
	assert.True(t, want.Equal(over[0].FinishAt), "expected to finish at %v, got %v", want, over[0].FinishAt)
}

func TestTheReviewWarnsOfTheProviderLimit(t *testing.T) {
	env := testhelper.SetupAtFixturesNow(t)

	warnings := limitWarnings(t, env, fixtures.DaycapID, fixtures.BroadcastDaycapLaterID)

	require.Equal(t, []broadcasts.WarningCode{broadcasts.WarningProviderLimit}, codes(warnings))
	w := warnings[0]
	assert.Equal(t, 3, *w.Figures.Recipients)
	assert.Equal(t, 5, *w.Figures.PerDay)
	assert.Equal(t, &broadcasts.WarningConnection{ID: fixtures.ConnectionDaycapSharedID, Name: fixtures.ConnectionDaycapSharedName}, w.Figures.Connection)
	// What waits comes back a day after the earlier one went, at its own start.
	want := hoursAfter(t, env, fixtures.DaycapID, fixtures.BroadcastDaycapEarlierID, 25)
	assert.True(t, want.Equal(*w.Figures.FinishesAt), "expected to finish at %v, got %v", want, *w.Figures.FinishesAt)
	full := limitWarnings(t, env, fixtures.DaycapID, fixtures.BroadcastDaycapFullID)
	assert.Equal(t, []broadcasts.WarningCode{broadcasts.WarningProviderLimit}, codes(full), "45,001 of 45,000")
}

// The earlier Broadcast fits, as do one whose earlier ones go through another Connection, one of
// 45,000 of 45,000, one after a held one, and a held one.
func TestTheReviewDoesNotWarnOfAProviderLimitTheBroadcastFits(t *testing.T) {
	env := testhelper.SetupAtFixturesNow(t)

	for _, id := range []int64{
		fixtures.BroadcastDaycapEarlierID, fixtures.BroadcastDaycapElsewhereID, fixtures.BroadcastDaycapRoomID,
		fixtures.BroadcastDaycapAfterHeldID, fixtures.BroadcastDaycapHeldLastID,
	} {
		warnings := limitWarnings(t, env, fixtures.DaycapID, id)

		assert.Empty(t, warnings, "broadcast %d", id)
	}
}

// The end the review names before the send is the one the progress shows once it starts.
func TestTheReviewsEndIsTheProgressEstimateAtTheStart(t *testing.T) {
	env := testhelper.SetupAtFixturesNow(t)
	ctx := t.Context()
	s := scoped.New(env.DB, fixtures.DaycapID)
	m := testhelper.Module[*broadcasts.Module](env)
	warnings := limitWarnings(t, env, fixtures.DaycapID, fixtures.BroadcastDaycapDraftID)
	require.Equal(t, []broadcasts.WarningCode{broadcasts.WarningProviderLimit}, codes(warnings))

	// test writes: the send and its plan are the start whose progress is read
	_, err := m.Send(ctx, s, fixtures.BroadcastDaycapDraftID, testhelper.BroadcastRevisionIn(ctx, t, s, fixtures.BroadcastDaycapDraftID))
	require.NoError(t, err)
	_, err = testhelper.Module[*broadcasts.Delivery](env).Plan(ctx, s, fixtures.BroadcastDaycapDraftID)
	require.NoError(t, err)
	p := detailOf(t, env, fixtures.DaycapID, fixtures.BroadcastDaycapDraftID).Progress

	require.NotNil(t, p.EstimatedCompletion)
	assert.WithinDuration(t, *warnings[0].Figures.FinishesAt, *p.EstimatedCompletion, time.Second)
}

// Fixtures: Bothcap's Connection of one a day, spent, ends its Broadcast later than its Send cap of 2;
// Capfirst's Connection gets room back in 13 hours, sooner than its Send cap of 2 does.
func TestABroadcastOverBothLimitsIsWarnedOfOnceForTheLaterOne(t *testing.T) {
	cases := []struct {
		name        string
		workspaceID int64
		broadcastID int64
		limit       broadcasts.Limit
		code        broadcasts.WarningCode
		hours       int
	}{
		{"the Provider limit ends it later", fixtures.BothcapID, fixtures.BroadcastBothcapID, broadcasts.LimitProviderLimit, broadcasts.WarningProviderLimit, 73},
		{"the Send cap ends it later", fixtures.CapfirstID, fixtures.BroadcastCapfirstID, broadcasts.LimitSendCap, broadcasts.WarningSendCap, 25},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			env := testhelper.SetupAtFixturesNow(t)

			over := overLimits(t, env, c.workspaceID, new(2))
			warnings := limitWarnings(t, env, c.workspaceID, c.broadcastID)

			require.Equal(t, []int64{c.broadcastID}, overIDs(over))
			assert.Equal(t, c.limit, over[0].Limit)
			require.Equal(t, []broadcasts.WarningCode{c.code}, codes(warnings))
			assert.True(t, over[0].FinishAt.Equal(*warnings[0].Figures.FinishesAt), "%v and %v", over[0].FinishAt, *warnings[0].Figures.FinishesAt)
			want := hoursAfter(t, env, c.workspaceID, c.broadcastID, c.hours)
			assert.True(t, want.Equal(over[0].FinishAt), "expected to finish at %v, got %v", want, over[0].FinishAt)
		})
	}
}

// Fixtures: the shared Connection lets five go in 24 hours and two Broadcasts of three are scheduled on
// it in the next hours, so a draft of three fits now and not after them.
func TestTheReviewOfADraftPlannedAfterAScheduledBroadcastWarnsOfTheProviderLimit(t *testing.T) {
	env := testhelper.SetupAtFixturesNow(t)
	planned := env.FixturesNow().Add(5 * time.Hour)

	warnings := limitWarningsAt(t, env, fixtures.DaycapID, fixtures.BroadcastDaycapSharedDraftID, broadcasts.Moment{At: planned})

	require.Equal(t, []broadcasts.WarningCode{broadcasts.WarningProviderLimit}, codes(warnings))
	assert.Equal(t, &broadcasts.WarningConnection{ID: fixtures.ConnectionDaycapSharedID, Name: fixtures.ConnectionDaycapSharedName}, warnings[0].Figures.Connection)
	assert.True(t, warnings[0].Figures.FinishesAt.After(planned), "%v", warnings[0].Figures.FinishesAt)
	untimed := limitWarnings(t, env, fixtures.DaycapID, fixtures.BroadcastDaycapSharedDraftID)
	assert.Empty(t, untimed, "with no time it starts now, before the others")
}

// Of the Connection's 45,000, 44,998 are counted now and come back within 25 hours.
func TestTheReviewJudgesALimitSpentNowAtThePlannedStart(t *testing.T) {
	env := testhelper.SetupAtFixturesNow(t)
	now := env.FixturesNow()
	later := now.Add(72 * time.Hour)
	cases := []struct {
		name    string
		planned broadcasts.Schedule
		want    []broadcasts.WarningCode
	}{
		{"no time means now", nil, []broadcasts.WarningCode{broadcasts.WarningProviderLimit}},
		{"a past time counts as now", broadcasts.Moment{At: now.Add(-72 * time.Hour)}, []broadcasts.WarningCode{broadcasts.WarningProviderLimit}},
		{"free by the moment chosen", broadcasts.Moment{At: later}, []broadcasts.WarningCode{}},
		{"free by the start of a Local-time schedule", broadcasts.LocalTime{Date: localcalendar.DateOf(later), Time: "12:00"}, []broadcasts.WarningCode{}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			warnings := limitWarningsAt(t, env, fixtures.DaycapID, fixtures.BroadcastDaycapFullDraftID, c.planned)

			assert.Equal(t, c.want, codes(warnings))
		})
	}
}

// Fixtures: Capfirst's scheduled Broadcast of three is over its Send cap of 2, and Daycap's later one
// does not fit beside the earlier one at its own time.
func TestThePlannedStartStandsInForAScheduledBroadcastsOwnTime(t *testing.T) {
	env := testhelper.SetupAtFixturesNow(t)
	planned := env.FixturesNow().Add(72 * time.Hour)

	capped := limitWarningsAt(t, env, fixtures.CapfirstID, fixtures.BroadcastCapfirstID, broadcasts.Moment{At: planned})
	moved := limitWarningsAt(t, env, fixtures.DaycapID, fixtures.BroadcastDaycapLaterID, broadcasts.Moment{At: planned})

	require.Equal(t, []broadcasts.WarningCode{broadcasts.WarningSendCap}, codes(capped))
	assert.True(t, capped[0].Figures.FinishesAt.After(planned), "%v", capped[0].Figures.FinishesAt)
	assert.Empty(t, moved)
}
