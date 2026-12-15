package external_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The Instance's clock for the tests of a Local-time schedule (ADR 0157): noon UTC on 10 November.
var localTimeNow = time.Date(2026, time.November, 10, 12, 0, 0, 0, time.UTC)

func localTimeEnv(t *testing.T) *testhelper.TestEnv {
	t.Helper()
	return testhelper.Setup(t, testhelper.WithClock(func() time.Time { return localTimeNow }))
}

func scheduleLocalTime(env *testhelper.TestEnv, t *testing.T, c *externalapi.Client, date time.Time, timeOfDay string) (*externalapi.BroadcastSummaryHeaders, error) {
	t.Helper()
	return c.BroadcastsSchedule(t.Context(), &externalapi.ScheduleBroadcastInput{Schedule: testhelper.ExternalLocalTime(date, timeOfDay)},
		externalapi.BroadcastsScheduleParams{IfMatch: testhelper.ETag(env.BroadcastRevision(t.Context(), t, fixtures.BroadcastDraftID)), ID: draftBroadcast})
}

// A Local-time schedule reads back as the union with its span: from the time in UTC+14, the first
// zone to reach it, to the time in UTC-12, the last (ADR 0157).
func TestExternalScheduleByALocalTimeReadsBackItsSpan(t *testing.T) {
	env := localTimeEnv(t)
	c := env.ExternalScoped(t, apitokens.ScopeBroadcastsSend, apitokens.ScopeBroadcastsRead)

	scheduled, err := scheduleLocalTime(env, t, c, time.Date(2026, time.November, 21, 0, 0, 0, 0, time.UTC), "10:00")

	require.NoError(t, err)
	assert.Equal(t, externalapi.BroadcastSendStateScheduled, scheduled.Response.SendState)
	read, err := testhelper.GetEmailBroadcast(t.Context(), c, externalapi.BroadcastsGetParams{ID: draftBroadcast})
	require.NoError(t, err)
	schedule, ok := read.Schedule.Get()
	require.True(t, ok)
	local, ok := schedule.OneOf.GetLocalTimeSchedule()
	require.True(t, ok, "the schedule is the local-time form")
	assert.Equal(t, "2026-11-21", local.Date.Format(time.DateOnly))
	assert.Equal(t, externalapi.LocalTime("10:00"), local.Time)
	assert.True(t, time.Date(2026, time.November, 20, 20, 0, 0, 0, time.UTC).Equal(time.Time(local.StartsAt)), "10:00 in UTC+14, got %v", time.Time(local.StartsAt))
	assert.True(t, time.Date(2026, time.November, 21, 22, 0, 0, 0, time.UTC).Equal(time.Time(local.EndsAt)), "10:00 in UTC-12, got %v", time.Time(local.EndsAt))
}

// A local time that has already come in UTC+14 is refused, so no zone is sent late: the Broadcast
// stays a draft, and the refusal names the earliest date the time of day can still take.
func TestExternalScheduleByALocalTimeThatHasPassedIsRefused(t *testing.T) {
	env := localTimeEnv(t)
	c := env.ExternalScoped(t, apitokens.ScopeBroadcastsSend, apitokens.ScopeBroadcastsRead)

	// 10 November 10:00 came at 20:00 UTC on the 9th in UTC+14: it is 12:00 UTC on the 10th.
	_, err := scheduleLocalTime(env, t, c, time.Date(2026, time.November, 10, 0, 0, 0, 0, time.UTC), "10:00")

	problem := testhelper.ExternalRefusal(t, err, http.StatusConflict)
	assert.Equal(t, externalapi.ProblemCodeLocalTimePassed, problem.Code)
	assert.Contains(t, problem.Detail.Value, "2026-11-11", "the earliest date 10:00 can still take")
	read, err := testhelper.GetEmailBroadcast(t.Context(), c, externalapi.BroadcastsGetParams{ID: draftBroadcast})
	require.NoError(t, err)
	assert.Equal(t, externalapi.BroadcastSendStateDraft, read.SendState)
	_, scheduled := read.Schedule.Get()
	assert.False(t, scheduled)
}

// The earliest date is the first whose span has not started: a time of day later than now in UTC+14
// can still take today's date there.
func TestExternalScheduleByALocalTimeNamesTheEarliestDateThatStillHolds(t *testing.T) {
	env := localTimeEnv(t)
	c := env.ExternalScoped(t, apitokens.ScopeBroadcastsSend)

	// 02:00 on the 10th came at 12:00 UTC on the 9th in UTC+14; on the 11th it starts at 12:00 UTC on the 10th, which is now, so not yet.
	_, err := scheduleLocalTime(env, t, c, time.Date(2026, time.November, 11, 0, 0, 0, 0, time.UTC), "02:00")

	problem := testhelper.ExternalRefusal(t, err, http.StatusConflict)
	assert.Equal(t, externalapi.ProblemCodeLocalTimePassed, problem.Code)
	assert.Contains(t, problem.Detail.Value, "2026-11-12")
}

// Unschedule clears a Local-time schedule and returns a draft; scheduling again as a moment works,
// and the resource reads the moment, not the local time it had.
func TestExternalUnscheduleOfALocalTimeAndAScheduleAsAMomentAfterIt(t *testing.T) {
	env := localTimeEnv(t)
	c := env.ExternalScoped(t, apitokens.ScopeBroadcastsSend, apitokens.ScopeBroadcastsRead)
	_, err := scheduleLocalTime(env, t, c, time.Date(2026, time.November, 21, 0, 0, 0, 0, time.UTC), "10:00")
	require.NoError(t, err)

	unscheduled, err := c.BroadcastsUnschedule(t.Context(), externalapi.BroadcastsUnscheduleParams{ID: draftBroadcast})

	require.NoError(t, err)
	assert.Equal(t, externalapi.BroadcastSendStateDraft, unscheduled.Response.SendState)
	_, scheduled := unscheduled.Response.Schedule.Get()
	assert.False(t, scheduled, "the schedule is cleared")
	at := localTimeNow.Add(48 * time.Hour)
	_, err = c.BroadcastsSchedule(t.Context(), &externalapi.ScheduleBroadcastInput{Schedule: testhelper.ExternalMoment(at)},
		externalapi.BroadcastsScheduleParams{IfMatch: testhelper.ETag(env.BroadcastRevision(t.Context(), t, fixtures.BroadcastDraftID)), ID: draftBroadcast})
	require.NoError(t, err)
	read, err := testhelper.GetEmailBroadcast(t.Context(), c, externalapi.BroadcastsGetParams{ID: draftBroadcast})
	require.NoError(t, err)
	schedule, ok := read.Schedule.Get()
	require.True(t, ok)
	moment, ok := schedule.OneOf.GetMomentSchedule()
	require.True(t, ok, "the schedule is the moment form")
	assert.True(t, at.Equal(time.Time(moment.At)))
}
