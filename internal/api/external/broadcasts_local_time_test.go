package external_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/riverqueue/river/rivertype"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"
)

// The Instance's clock for the tests of a Local-time schedule (ADR 0157): noon UTC on 10 November.
var localTimeNow = time.Date(2026, time.November, 10, 12, 0, 0, 0, time.UTC)

func localTimeEnv(t *testing.T) *testhelper.TestEnv {
	t.Helper()
	return testhelper.Setup(t, testhelper.WithClock(func() time.Time { return localTimeNow }))
}

func scheduleLocalTime(t *testing.T, c *externalapi.Client, date time.Time, timeOfDay string) (*externalapi.BroadcastSummaryHeaders, error) {
	t.Helper()
	// test writes: the schedule is the operation under test: every caller asserts its answer, its refusal or what the plan queues
	return c.EmailBroadcastsSchedule(t.Context(), &externalapi.ScheduleBroadcastInput{Schedule: testhelper.ExternalLocalTime(date, timeOfDay)},
		externalapi.EmailBroadcastsScheduleParams{IfMatch: testhelper.ETag(1), BroadcastID: draftBroadcast})
}

// localSpanOf is the Local-time form of a schedule.
func localSpanOf(t *testing.T, schedule externalapi.NilBroadcastSchedule) externalapi.LocalTimeSchedule {
	t.Helper()
	got, ok := schedule.Get()
	require.True(t, ok)
	local, ok := got.OneOf.GetLocalTimeSchedule()
	require.True(t, ok, "the schedule is the local-time form")
	return local
}

// A Local-time schedule answers the union with its span: from the time in UTC+14, the first zone to
// reach it, to the time in UTC-12, the last (ADR 0157).
func TestExternalScheduleByALocalTimeAnswersItsSpan(t *testing.T) {
	env := localTimeEnv(t)
	c := env.ExternalScoped(t, apitokens.ScopeBroadcastsSend)

	scheduled, err := scheduleLocalTime(t, c, time.Date(2026, time.November, 21, 0, 0, 0, 0, time.UTC), "10:00")

	require.NoError(t, err)
	assert.Equal(t, externalapi.BroadcastSendStateScheduled, scheduled.Response.SendState)
	local := localSpanOf(t, scheduled.Response.Schedule)
	assert.Equal(t, "2026-11-21", local.Date.Format(time.DateOnly))
	assert.Equal(t, externalapi.LocalTime("10:00"), local.Time)
	assert.True(t, time.Date(2026, time.November, 20, 20, 0, 0, 0, time.UTC).Equal(time.Time(local.StartsAt)), "10:00 in UTC+14, got %v", time.Time(local.StartsAt))
	assert.True(t, time.Date(2026, time.November, 21, 22, 0, 0, 0, time.UTC).Equal(time.Time(local.EndsAt)), "10:00 in UTC-12, got %v", time.Time(local.EndsAt))
	stored := storedBroadcast(t, env, fixtures.BroadcastDraftID)
	assert.Equal(t, "2026-11-21", lo.FromPtr(stored.LocalDate).Format(time.DateOnly))
	assert.Equal(t, "10:00", lo.FromPtr(stored.LocalTime))
}

// The read of a Broadcast under a Local-time schedule has the same span. BcZoned Local is for 10:00 on
// 21 November 2026.
func TestExternalReadOfALocalTimeScheduleHasItsSpan(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, credentials.APIToken.Value(fixtures.BcZonedReaderPrefix, fixtures.BcZonedReaderSecret))
	params := externalapi.EmailBroadcastsGetParams{BroadcastID: entityIDString(fixtures.BroadcastBcZonedLocalID)}

	read, err := testhelper.GetEmailBroadcast(t.Context(), c, params)

	require.NoError(t, err)
	local := localSpanOf(t, read.Schedule)
	assert.Equal(t, "2026-11-21", local.Date.Format(time.DateOnly))
	assert.True(t, time.Date(2026, time.November, 20, 20, 0, 0, 0, time.UTC).Equal(time.Time(local.StartsAt)), "10:00 in UTC+14, got %v", time.Time(local.StartsAt))
	assert.True(t, time.Date(2026, time.November, 21, 22, 0, 0, 0, time.UTC).Equal(time.Time(local.EndsAt)), "10:00 in UTC-12, got %v", time.Time(local.EndsAt))
}

// The plan runs when the send starts: the job Schedule queues waits for the time in UTC+14, the first
// zone to reach it, so the earliest Recipients go out on time and none is sent early.
func TestExternalScheduleByALocalTimeQueuesThePlanForTheStartOfItsSpan(t *testing.T) {
	env := localTimeEnv(t)
	c := env.ExternalScoped(t, apitokens.ScopeBroadcastsSend)

	_, err := scheduleLocalTime(t, c, time.Date(2026, time.November, 21, 0, 0, 0, 0, time.UTC), "10:00")

	require.NoError(t, err)
	starts := lo.Map(env.JobRowsOf(t, broadcasts.SendArgs{}.Kind()), func(plan *rivertype.JobRow, _ int) time.Time { return plan.ScheduledAt.UTC() })
	assert.Equal(t, []time.Time{time.Date(2026, time.November, 20, 20, 0, 0, 0, time.UTC)}, starts, "10:00 in UTC+14")
}

// A local time that has already come in UTC+14 is refused, so no zone is sent late: the Broadcast
// stays a draft, and the refusal names the earliest date the time of day can still take.
func TestExternalScheduleByALocalTimeThatHasPassedIsRefused(t *testing.T) {
	env := localTimeEnv(t)
	c := env.ExternalScoped(t, apitokens.ScopeBroadcastsSend)

	// 10 November 10:00 came at 20:00 UTC on the 9th in UTC+14: it is 12:00 UTC on the 10th.
	_, err := scheduleLocalTime(t, c, time.Date(2026, time.November, 10, 0, 0, 0, 0, time.UTC), "10:00")

	problem := testhelper.ExternalRefusal(t, err, http.StatusConflict)
	assert.Equal(t, externalapi.ProblemCodeLocalTimePassed, problem.Code)
	assert.Contains(t, problem.Detail.Value, "2026-11-11", "the earliest date 10:00 can still take")
	stored := storedBroadcast(t, env, fixtures.BroadcastDraftID)
	assert.Equal(t, sendstate.Draft, stored.SendState)
	assert.Nil(t, stored.ScheduledAt)
	assert.Nil(t, stored.LocalDate)
	assertNoSendJobQueued(t, env)
}

// The earliest date is the first whose span has not started: a time of day later than now in UTC+14
// can still take today's date there.
func TestExternalScheduleByALocalTimeNamesTheEarliestDateThatStillHolds(t *testing.T) {
	env := localTimeEnv(t)
	c := env.ExternalScoped(t, apitokens.ScopeBroadcastsSend)

	// 02:00 on the 10th came at 12:00 UTC on the 9th in UTC+14; on the 11th it starts at 12:00 UTC on the 10th, which is now, so not yet.
	_, err := scheduleLocalTime(t, c, time.Date(2026, time.November, 11, 0, 0, 0, 0, time.UTC), "02:00")

	problem := testhelper.ExternalRefusal(t, err, http.StatusConflict)
	assert.Equal(t, externalapi.ProblemCodeLocalTimePassed, problem.Code)
	assert.Contains(t, problem.Detail.Value, "2026-11-12")
	assertNoSendJobQueued(t, env)
}

// The report gives how a Local-time schedule spread the sending (ADR 0157): the first and the last
// moment a Recipient is due, and how many are not yet. BcZoned's Backlog is sending with Bea and Nia
// due at 11:00 and Tomo at 18:00 on 4 March 2030.
func TestExternalReportOfABroadcastUnderALocalTimeGivesItsSpread(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, credentials.APIToken.Value(fixtures.BcZonedReaderPrefix, fixtures.BcZonedReaderSecret))

	report, err := c.EmailBroadcastsReport(t.Context(), externalapi.EmailBroadcastsReportParams{BroadcastID: testhelper.EID[externalapi.EntityID](fixtures.BroadcastBcZonedBacklogID)})

	require.NoError(t, err)
	first, ok := report.FirstDueAt.Get()
	require.True(t, ok)
	last, ok := report.LastDueAt.Get()
	require.True(t, ok)
	assert.True(t, time.Date(2030, time.March, 4, 11, 0, 0, 0, time.UTC).Equal(time.Time(first)))
	assert.True(t, time.Date(2030, time.March, 4, 18, 0, 0, 0, time.UTC).Equal(time.Time(last)))
	assert.Equal(t, int32(3), report.NotYetDueCount)
}

// Unschedule clears a Local-time schedule and returns a draft.
func TestExternalUnscheduleClearsALocalTimeSchedule(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.BcZonedID, apitokens.ScopeBroadcastsRead, apitokens.ScopeBroadcastsSend))
	params := externalapi.EmailBroadcastsUnscheduleParams{BroadcastID: entityIDString(fixtures.BroadcastBcZonedLocalID)}

	unscheduled, err := c.EmailBroadcastsUnschedule(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, externalapi.BroadcastSendStateDraft, unscheduled.Response.SendState)
	_, scheduled := unscheduled.Response.Schedule.Get()
	assert.False(t, scheduled, "the schedule is cleared")
	stored := storedBroadcast(t, env, fixtures.BroadcastBcZonedLocalID)
	assert.Nil(t, stored.ScheduledAt)
	assert.Nil(t, stored.LocalDate)
	assert.Nil(t, stored.LocalTime)
}
