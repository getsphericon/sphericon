package broadcasts_test

import (
	"errors"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/libs/calendar/localcalendar"
)

// The share of a Broadcast's audience its Sending window would hold at a scheduled moment (ADR 0134).
// OrWindowNY's texters Ada, Bea, Cyd and Dot (and BcWindowLA's and BcWindowBkk's) have Boston numbers, in New York's zone alone; the
// fixture window of each Workspace is 8:00 to 20:00 every day, and each test names its moment as the
// frontend does, a local date and time on the Workspace's clock (ADR 0206), which it gives as New
// York's (newYorkClock). 2027-01-15 is a Friday.

var (
	newYork    = lo.Must(time.LoadLocation("America/New_York"))
	losAngeles = lo.Must(time.LoadLocation("America/Los_Angeles"))
)

// newYorkClock is a Workspace time zone of New York's, OrWindowNY's texters' own.
var newYorkClock = new("America/New_York")

func outsideWindow(t *testing.T, env *testhelper.TestEnv, workspaceID int64, in broadcasts.WindowInput) broadcasts.OutsideWindow {
	t.Helper()
	got, err := testhelper.Module[*broadcasts.Module](env).OutsideWindow(t.Context(), scoped.New(env.DB, workspaceID), in)
	require.NoError(t, err)
	return got
}

func TestAnSMSBroadcastAt21InItsRecipientsZoneHoldsThemUntil8There(t *testing.T) {
	env := testhelper.Setup(t)

	got := outsideWindow(t, env, fixtures.OrWindowNYID, broadcasts.WindowInput{
		SegmentID: fixtures.SegmentOrWindowNYAllID, Channel: channels.SMS, Schedule: broadcasts.LocalSchedule{At: "2027-01-15T21:00"}, WorkspaceZone: newYorkClock,
	})

	assert.Equal(t, 4, got.Held, "Ada, Bea, Cyd and Dot; Uma has no Confirmation and Sal is suppressed")
	require.NotNil(t, got.ReachedAt)
	assert.WithinDuration(t, time.Date(2027, time.January, 16, 8, 0, 0, 0, newYork), *got.ReachedAt, 0)
}

func TestAnSMSBroadcastInsideTheWindowHoldsNone(t *testing.T) {
	env := testhelper.Setup(t)

	got := outsideWindow(t, env, fixtures.OrWindowNYID, broadcasts.WindowInput{
		SegmentID: fixtures.SegmentOrWindowNYAllID, Channel: channels.SMS, Schedule: broadcasts.LocalSchedule{At: "2027-01-15T14:00"}, WorkspaceZone: newYorkClock,
	})

	assert.Zero(t, got.Held)
	assert.Nil(t, got.ReachedAt)
}

// Textham's only number that can be texted is Bea's.
func TestTheWindowCountsOnlyTheAudienceOfTheCondition(t *testing.T) {
	env := testhelper.Setup(t)

	got := outsideWindow(t, env, fixtures.OrWindowNYID, broadcasts.WindowInput{
		SegmentID: fixtures.SegmentOrWindowNYTexthamID, Channel: channels.SMS, Schedule: broadcasts.LocalSchedule{At: "2027-01-15T21:00"}, WorkspaceZone: newYorkClock,
	})

	assert.Equal(t, 1, got.Held)
}

// Ada lives in Los Angeles (WindowLA's): her window opens when it is 8:00 there, three hours after the others'.
func TestTheLastRecipientIsReachedWhenTheLatestWindowOpens(t *testing.T) {
	env := testhelper.Setup(t)

	got := outsideWindow(t, env, fixtures.BcWindowLAID, broadcasts.WindowInput{
		SegmentID: fixtures.SegmentBcWindowLAAllID, Channel: channels.SMS, Schedule: broadcasts.LocalSchedule{At: "2027-01-15T21:00"}, WorkspaceZone: newYorkClock,
	})

	assert.Equal(t, 4, got.Held, "Ada, Bea, Cyd and Dot")
	require.NotNil(t, got.ReachedAt)
	assert.WithinDuration(t, time.Date(2027, time.January, 16, 8, 0, 0, 0, losAngeles), *got.ReachedAt, 0)
}

// From 8:00 to 20:00, New York and Bangkok, twelve hours apart in January, are never open at once:
// Ada in Bangkok (WindowBkk's) has no local time, so she is Skipped, not held.
func TestARecipientWithNoLocalTimeIsNotHeld(t *testing.T) {
	env := testhelper.Setup(t)

	got := outsideWindow(t, env, fixtures.BcWindowBkkID, broadcasts.WindowInput{
		SegmentID: fixtures.SegmentBcWindowBkkAllID, Channel: channels.SMS, Schedule: broadcasts.LocalSchedule{At: "2027-01-15T21:00"}, WorkspaceZone: newYorkClock,
	})

	assert.Equal(t, 3, got.Held)
	require.NotNil(t, got.ReachedAt)
	assert.WithinDuration(t, time.Date(2027, time.January, 16, 8, 0, 0, 0, newYork), *got.ReachedAt, 0)
}

// No law sets hours for email: no window holds it.
func TestAnEmailBroadcastHoldsNoneAtAnyHour(t *testing.T) {
	env := testhelper.Setup(t)

	got := outsideWindow(t, env, fixtures.AcmeID, broadcasts.WindowInput{
		SegmentID: fixtures.SegmentAllContactsAcmeID, Channel: channels.Email, Schedule: broadcasts.LocalSchedule{At: "2027-01-16T03:00"},
	})

	assert.Zero(t, got.Held)
	assert.Nil(t, got.ReachedAt)
}

// A Workspace that has set no time zone keeps its clock in UTC (ADR 0057): 2:00 UTC is 21:00 the
// evening before in New York, where OrWindowNY's texters are held.
func TestTheMomentIsReadInUTCWhileTheWorkspaceHasNoTimeZone(t *testing.T) {
	env := testhelper.Setup(t)

	got := outsideWindow(t, env, fixtures.OrWindowNYID, broadcasts.WindowInput{
		SegmentID: fixtures.SegmentOrWindowNYAllID, Channel: channels.SMS, Schedule: broadcasts.LocalSchedule{At: "2027-01-16T02:00"},
	})

	assert.Equal(t, 4, got.Held)
	require.NotNil(t, got.ReachedAt)
	assert.WithinDuration(t, time.Date(2027, time.January, 16, 8, 0, 0, 0, newYork), *got.ReachedAt, 0)
}

// A date its month does not have names no moment: the question is refused at schedule.at, on a
// Channel no window holds too.
func TestAMomentPastItsMonthsEndIsRefusedAtItsField(t *testing.T) {
	env := testhelper.Setup(t)

	_, err := testhelper.Module[*broadcasts.Module](env).OutsideWindow(t.Context(), scoped.New(env.DB, fixtures.AcmeID), broadcasts.WindowInput{
		SegmentID: fixtures.SegmentAllContactsAcmeID, Channel: channels.Email, Schedule: broadcasts.LocalSchedule{At: "2027-02-30T09:30"},
	})

	require.ErrorIs(t, err, validation.ErrPatternMismatch)
	refusal, ok := errors.AsType[*validation.RefusalError](err)
	require.True(t, ok)
	assert.Equal(t, "schedule.at", refusal.Field())
}

// Under a Local-time schedule (ADR 0157) each Recipient is judged at its own due moment, in its own
// zone. BcWindowLA's Ada lives in Los Angeles and the other three, on Boston numbers, in the
// Workspace's New York; the window is 8:00 to 20:00 where a text is received and where it is read.
func TestUnderALocalTimeEachRecipientIsJudgedAtItsDueMomentInItsOwnZone(t *testing.T) {
	env := testhelper.Setup(t)
	ask := func(timeOfDay string) broadcasts.OutsideWindow {
		return outsideWindow(t, env, fixtures.BcWindowLAID, broadcasts.WindowInput{
			SegmentID: fixtures.SegmentBcWindowLAAllID, Channel: channels.SMS, WorkspaceZone: newYorkClock,
			Schedule: broadcasts.LocalSchedule{LocalTime: &broadcasts.LocalTime{Date: localcalendar.NewDate(2027, time.January, 15), Time: timeOfDay}},
		})
	}

	beforeOpening := ask("07:00")
	evening := ask("18:00")
	midday := ask("12:00")

	assert.Equal(t, 4, beforeOpening.Held, "07:00 is before the window opens in both zones")
	require.NotNil(t, beforeOpening.ReachedAt)
	assert.WithinDuration(t, time.Date(2027, time.January, 15, 8, 0, 0, 0, losAngeles), *beforeOpening.ReachedAt, 0, "Ada's 07:00 is 10:00 in New York: she waits for Los Angeles to open")
	assert.Equal(t, 1, evening.Held, "18:00 is inside the window in New York, but Ada's is 21:00 there")
	require.NotNil(t, evening.ReachedAt)
	assert.WithinDuration(t, time.Date(2027, time.January, 16, 8, 0, 0, 0, losAngeles), *evening.ReachedAt, 0)
	assert.Zero(t, midday.Held)
}

// The question names the schedule it read, whatever the Channel and whoever is held: a Local-time
// schedule's span is the start and the end of the send, and a moment is the instant its local date
// and time names on the Workspace's clock; none is now.
func TestTheQuestionAnswersTheScheduleItReadOnAnyChannel(t *testing.T) {
	env := testhelper.Setup(t)
	local := broadcasts.LocalTime{Date: localcalendar.NewDate(2027, time.January, 15), Time: "10:00"}

	atLocalTime := outsideWindow(t, env, fixtures.AcmeID, broadcasts.WindowInput{SegmentID: fixtures.SegmentAllContactsAcmeID, Channel: channels.Email, Schedule: broadcasts.LocalSchedule{LocalTime: &local}})
	atMoment := outsideWindow(t, env, fixtures.AcmeID, broadcasts.WindowInput{SegmentID: fixtures.SegmentAllContactsAcmeID, Channel: channels.Email, WorkspaceZone: newYorkClock, Schedule: broadcasts.LocalSchedule{At: "2027-01-15T09:30"}})
	now := outsideWindow(t, env, fixtures.AcmeID, broadcasts.WindowInput{SegmentID: fixtures.SegmentAllContactsAcmeID, Channel: channels.Email})

	assert.Zero(t, atLocalTime.Held)
	assert.Equal(t, local, atLocalTime.Schedule, "the span is read from it")
	moment, ok := atMoment.Schedule.(broadcasts.Moment)
	require.True(t, ok)
	assert.WithinDuration(t, time.Date(2027, time.January, 15, 14, 30, 0, 0, time.UTC), moment.At, 0)
	assert.Nil(t, now.Schedule)
}

// A local time that has already come in UTC+14 is still answered: Schedule refuses it, but the
// question only reads it, so the dialog that asks stays open to show it.
func TestALocalTimeThatHasPassedIsStillAnswered(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return time.Date(2027, time.January, 20, 12, 0, 0, 0, time.UTC) }))
	local := broadcasts.LocalTime{Date: localcalendar.NewDate(2027, time.January, 15), Time: "10:00"}

	got := outsideWindow(t, env, fixtures.AcmeID, broadcasts.WindowInput{SegmentID: fixtures.SegmentAllContactsAcmeID, Channel: channels.Email, Schedule: broadcasts.LocalSchedule{LocalTime: &local}})

	assert.Equal(t, local, got.Schedule)
}
