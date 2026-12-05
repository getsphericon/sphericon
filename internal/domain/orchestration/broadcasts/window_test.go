package broadcasts_test

import (
	"errors"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/channels"
	"github.com/getsphericon/sphericon/internal/kernel/conditiontree"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The share of a Broadcast's audience its Sending window would hold at a scheduled moment (ADR 0134).
// Lacuna's texters Ada, Bea, Cyd and Dot have Boston numbers, in New York's zone alone; its
// fixture window is open all day, so each test narrows it to 8:00 to 20:00 (env.WindowSMS), and
// names its moment as the console does, a local date and time on the Workspace's clock (ADR 0206),
// which it sets to New York's (onNewYorkClock). 2027-01-15 is a Friday.

// The condition of a Segment with no tests, which every Contact matches (ADR 0169).
var everyone = conditiontree.Segment{Group: conditiontree.Empty()}

var (
	newYork    = lo.Must(time.LoadLocation("America/New_York"))
	losAngeles = lo.Must(time.LoadLocation("America/Los_Angeles"))
)

// onNewYorkClock sets Lacuna's Workspace time zone to New York's, its texters' own.
func onNewYorkClock(t *testing.T, env *testhelper.TestEnv) {
	t.Helper()
	env.DB.Workspace.UpdateOneID(fixtures.LacunaID).SetTimezone("America/New_York").ExecX(t.Context())
}

func outsideWindow(t *testing.T, env *testhelper.TestEnv, workspaceID int64, in broadcasts.WindowInput) broadcasts.OutsideWindow {
	t.Helper()
	got, err := testhelper.Module[*broadcasts.Module](env).OutsideWindow(t.Context(), env.DB.Scoped(workspaceID), in)
	require.NoError(t, err)
	return got
}

func TestAnSMSBroadcastAt21InItsRecipientsZoneHoldsThemUntil8There(t *testing.T) {
	env := testhelper.Setup(t)
	env.WindowSMS(t, fixtures.LacunaID, 8*time.Hour, 20*time.Hour)
	onNewYorkClock(t, env)

	got := outsideWindow(t, env, fixtures.LacunaID, broadcasts.WindowInput{
		Condition: everyone, Channel: channels.SMS, ScheduledAt: "2027-01-15T21:00",
	})

	assert.Equal(t, 4, got.Held, "Ada, Bea, Cyd and Dot; Uma has no Confirmation and Sal is suppressed")
	require.NotNil(t, got.ReachedAt)
	assert.WithinDuration(t, time.Date(2027, time.January, 16, 8, 0, 0, 0, newYork), *got.ReachedAt, 0)
}

func TestAnSMSBroadcastInsideTheWindowHoldsNone(t *testing.T) {
	env := testhelper.Setup(t)
	env.WindowSMS(t, fixtures.LacunaID, 8*time.Hour, 20*time.Hour)
	onNewYorkClock(t, env)

	got := outsideWindow(t, env, fixtures.LacunaID, broadcasts.WindowInput{
		Condition: everyone, Channel: channels.SMS, ScheduledAt: "2027-01-15T14:00",
	})

	assert.Zero(t, got.Held)
	assert.Nil(t, got.ReachedAt)
}

// Textham's only number that can be texted is Bea's.
func TestTheWindowCountsOnlyTheAudienceOfTheCondition(t *testing.T) {
	env := testhelper.Setup(t)
	env.WindowSMS(t, fixtures.LacunaID, 8*time.Hour, 20*time.Hour)
	onNewYorkClock(t, env)
	textham := env.DB.Segment.GetX(t.Context(), fixtures.SegmentLacunaTexthamID)

	got := outsideWindow(t, env, fixtures.LacunaID, broadcasts.WindowInput{
		Condition: textham.Condition, Channel: channels.SMS, ScheduledAt: "2027-01-15T21:00",
	})

	assert.Equal(t, 1, got.Held)
}

// Ada lives in Los Angeles: her window opens when it is 8:00 there, three hours after the others'.
func TestTheLastRecipientIsReachedWhenTheLatestWindowOpens(t *testing.T) {
	env := testhelper.Setup(t)
	env.WindowSMS(t, fixtures.LacunaID, 8*time.Hour, 20*time.Hour)
	onNewYorkClock(t, env)
	env.DB.Contact.UpdateOneID(fixtures.ContactLacunaAdaID).SetTimeZone("America/Los_Angeles").ExecX(t.Context())

	got := outsideWindow(t, env, fixtures.LacunaID, broadcasts.WindowInput{
		Condition: everyone, Channel: channels.SMS, ScheduledAt: "2027-01-15T21:00",
	})

	assert.Equal(t, 4, got.Held)
	require.NotNil(t, got.ReachedAt)
	assert.WithinDuration(t, time.Date(2027, time.January, 16, 8, 0, 0, 0, losAngeles), *got.ReachedAt, 0)
}

// From 8:00 to 20:00, New York and Bangkok, twelve hours apart in January, are never open at once:
// Ada in Bangkok has no local time, so she is Skipped, not held.
func TestARecipientWithNoLocalTimeIsNotHeld(t *testing.T) {
	env := testhelper.Setup(t)
	env.WindowSMS(t, fixtures.LacunaID, 8*time.Hour, 20*time.Hour)
	onNewYorkClock(t, env)
	env.DB.Contact.UpdateOneID(fixtures.ContactLacunaAdaID).SetTimeZone("Asia/Bangkok").ExecX(t.Context())

	got := outsideWindow(t, env, fixtures.LacunaID, broadcasts.WindowInput{
		Condition: everyone, Channel: channels.SMS, ScheduledAt: "2027-01-15T21:00",
	})

	assert.Equal(t, 3, got.Held)
	require.NotNil(t, got.ReachedAt)
	assert.WithinDuration(t, time.Date(2027, time.January, 16, 8, 0, 0, 0, newYork), *got.ReachedAt, 0)
}

// No law sets hours for email: no window holds it.
func TestAnEmailBroadcastHoldsNoneAtAnyHour(t *testing.T) {
	env := testhelper.Setup(t)

	got := outsideWindow(t, env, fixtures.AcmeID, broadcasts.WindowInput{
		Condition: everyone, Channel: channels.Email, ScheduledAt: "2027-01-16T03:00",
	})

	assert.Zero(t, got.Held)
	assert.Nil(t, got.ReachedAt)
}

// A Workspace that has set no time zone keeps its clock in UTC (ADR 0057): 2:00 UTC is 21:00 the
// evening before in New York, where Lacuna's texters are held.
func TestTheMomentIsReadInUTCWhileTheWorkspaceHasNoTimeZone(t *testing.T) {
	env := testhelper.Setup(t)
	env.WindowSMS(t, fixtures.LacunaID, 8*time.Hour, 20*time.Hour)

	got := outsideWindow(t, env, fixtures.LacunaID, broadcasts.WindowInput{
		Condition: everyone, Channel: channels.SMS, ScheduledAt: "2027-01-16T02:00",
	})

	assert.Equal(t, 4, got.Held)
	require.NotNil(t, got.ReachedAt)
	assert.WithinDuration(t, time.Date(2027, time.January, 16, 8, 0, 0, 0, newYork), *got.ReachedAt, 0)
}

// A date its month does not have names no moment: the question is refused at scheduledAt, on a
// Channel no window holds too.
func TestAMomentPastItsMonthsEndIsRefusedAtScheduledAt(t *testing.T) {
	env := testhelper.Setup(t)

	_, err := testhelper.Module[*broadcasts.Module](env).OutsideWindow(t.Context(), env.DB.Scoped(fixtures.AcmeID), broadcasts.WindowInput{
		Condition: everyone, Channel: channels.Email, ScheduledAt: "2027-02-30T09:30",
	})

	require.ErrorIs(t, err, validation.ErrPatternMismatch)
	refusal, ok := errors.AsType[*validation.RefusalError](err)
	require.True(t, ok)
	assert.Equal(t, "scheduledAt", refusal.Field())
}
