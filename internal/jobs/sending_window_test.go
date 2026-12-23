package jobs_test

import (
	"errors"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/broadcastrecipient"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging/twilio/twiliotest"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/deferralcause"
	"github.com/getsphericon/sphericon/internal/vocabulary/deliverystate"
	"github.com/getsphericon/sphericon/internal/vocabulary/runstate"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"
	"github.com/getsphericon/sphericon/internal/vocabulary/skipreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/zonejudgment"
)

// The Sending window (ADR 0134) on the surfaces that send: a Broadcast Recipient outside its window
// stays pending until it opens while the others go on schedule, and an Automation's text waits at
// its step. The fixture windows are open all day except these tests': JcWindow texts from 9:00 to
// 17:00 and JcWindowAuto from 8:00 to 20:00. One clock runs the Instance, set after the real one so
// the fixtures' times keep their meaning.

// tomorrowAt is hour o'clock in loc on the day after today there.
func tomorrowAt(loc *time.Location, hour int) time.Time {
	day := time.Now().In(loc).AddDate(0, 0, 1)
	return time.Date(day.Year(), day.Month(), day.Day(), hour, 0, 0, 0, loc)
}

// nextAt is the first hour o'clock in loc after from.
func nextAt(loc *time.Location, from time.Time, hour int) time.Time {
	day := from.In(loc)
	at := time.Date(day.Year(), day.Month(), day.Day(), hour, 0, 0, 0, loc)
	if !at.After(from) {
		at = at.AddDate(0, 0, 1)
	}
	return at
}

// readsAt reports whether t reads as hour:00 in loc, give or take the minute of jitter a wake-up
// adds to its release moment.
func readsAt(t time.Time, loc *time.Location, hour int) bool {
	local := t.In(loc)
	return local.Hour() == hour && local.Minute() == 0
}

var (
	newYork  = lo.Must(time.LoadLocation("America/New_York"))
	honolulu = lo.Must(time.LoadLocation("Pacific/Honolulu"))
)

// JcWindow texts from 9:00 to 17:00, and its news Broadcast is sending to its four texters at 10:00
// in New York. Ada's Boston number is texted on schedule; Bea's had three texts today (the fixtures hold them,
// counted at the moment they load, and the clock is the next 10:00 in New York after it) and is
// Skipped for the cap; Cyd's time zone says Tokyo, whose 9:00 to 17:00 never meets New York's, so
// she has no local time; Dot moved to a Honolulu number, where it is 5:00, so she waits. The report
// counts each, and the one send judged by a single zone. At 9:00 in Honolulu Dot's text goes too.
func TestABroadcastTextsTheRecipientsInsideTheirWindowAndTheOthersWhenItOpens(t *testing.T) {
	c := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(c.Now))
	c.Set(nextAt(newYork, env.FixturesNow(), 10))
	ctx := t.Context()
	env.JcWindowTwilio(t)
	mod := testhelper.Module[*outboundmessages.Module](env)
	id := int64(fixtures.BroadcastJcWindowHelloID)
	ids := env.Unscoped.BroadcastRecipient.Query().Where(broadcastrecipient.BroadcastID(id)).IDsX(ctx) // the four texters' recipients, pending
	dot := env.Unscoped.BroadcastRecipient.Query().Where(broadcastrecipient.BroadcastID(id), broadcastrecipient.ContactID(fixtures.ContactJcWindowDotID)).OnlyX(ctx)
	errs := lo.Map(ids, func(rid int64, _ int) error { return deliverRecipient(ctx, env, mod, rid) })

	waitingRecipients := lo.Filter(ids, func(_ int64, i int) bool { return errs[i] != nil })
	require.Equal(t, []int64{dot.ID}, waitingRecipients, "only Dot's send waits")
	deferred := lo.Filter(errs, func(err error, _ int) bool { return err != nil })
	waits, ok := errors.AsType[*broadcasts.DeferredError](deferred[0])
	require.True(t, ok)
	assert.Equal(t, deferralcause.SendingWindow, waits.Cause)
	texted := lo.Map(env.Twilio.Messages(), func(m twiliotest.Message, _ int) string { return m.To })
	assert.Equal(t, []string{fixtures.ContactJcWindowAdaPhone}, texted, "Ada's text goes on schedule; Bea's is Skipped for the cap, so nothing is texted to her")
	waiting := env.Unscoped.BroadcastRecipient.GetX(ctx, dot.ID)
	assert.Equal(t, deferralcause.SendingWindow, lo.FromPtr(waiting.DeferralCause))
	require.NotNil(t, waiting.DeferredUntil)
	assert.True(t, readsAt(*waiting.DeferredUntil, honolulu, 9), "Dot waits until 9:00 in Honolulu: %s", waiting.DeferredUntil.In(honolulu))
	figures := figuresOf(t, env, id)
	assert.Equal(t, 1, figures.Sent)
	assert.Equal(t, map[skipreason.Reason]int{skipreason.FrequencyCap: 1, skipreason.NoLocalTime: 1}, figures.SkippedBy)
	assert.Equal(t, map[deferralcause.Cause]int{deferralcause.SendingWindow: 1}, figures.Waiting)
	assert.Equal(t, 1, figures.SingleZone, "Ada's Boston number is in New York alone")

	c.Set(*waiting.DeferredUntil)
	require.NoError(t, deliverRecipient(ctx, env, mod, dot.ID))

	texted = lo.Map(env.Twilio.Messages(), func(m twiliotest.Message, _ int) string { return m.To })
	assert.Equal(t, []string{fixtures.ContactJcWindowAdaPhone, fixtures.ContactJcWindowDotPhone}, texted, "Dot is texted when her window opens")
	assert.Equal(t, sendstate.Sent, env.Unscoped.Broadcast.GetX(ctx, id).SendState)
	after := figuresOf(t, env, id)
	assert.Equal(t, 2, after.Sent)
	assert.Equal(t, 2, after.SingleZone)
	assert.Empty(t, after.Waiting)
}

// Tess's Enrollment (JcWindowAuto) stands on a text at 22:00 in Los Angeles, his number's zone: the step
// waits, queued for 8:00 there with no more than a minute of jitter and the wait shown on the
// Enrollment; at 8:00 the text is sent and the Enrollment goes on.
func TestAnAutomationTextOutsideTheWindowWaitsAtItsStepUntilItOpens(t *testing.T) {
	losAngeles := lo.Must(time.LoadLocation("America/Los_Angeles"))
	c := testhelper.NewClock(tomorrowAt(losAngeles, 22))
	env := testhelper.Setup(t, testhelper.WithClock(c.Now))
	ctx := t.Context()
	env.JcWindowAutoTwilio(t)
	stepper := stepperAt(env, testhelper.Module[*outboundmessages.Module](env), c.Now)
	runID := int64(fixtures.AutomationRunJcWindowAutoHiThenTagTessID)
	queueStep(t, env, runID)

	ran := env.RunNextStep(t, stepper)
	require.True(t, ran)

	textJob := stepJob(t, env, runID, 0)
	queued := queuedSteps(t, env)
	require.Equal(t, []map[string]any{textJob}, queued)
	at := env.JobSchedules(t, automations.RunStepArgs{}.Kind())
	due := at[0]
	assert.True(t, readsAt(due, losAngeles, 8), "queued for 8:00 in Los Angeles: %s", due.In(losAngeles))
	assert.Less(t, due.Sub(c.Now()), 12*time.Hour, "the next morning")
	waiting := env.Unscoped.AutomationRun.GetX(ctx, runID)
	assert.Equal(t, runstate.ProgressStateActive, waiting.ProgressState)
	textStep := env.StepIDAt(t, runID, 0)
	assert.Equal(t, textStep, lo.FromPtr(waiting.CurrentStepID), "the Enrollment waits at its step")
	assert.Equal(t, deferralcause.SendingWindow, lo.FromPtr(waiting.DeferralCause))
	assert.Empty(t, env.Twilio.Messages(), "nothing is texted at night")

	c.Set(due)
	env.RunQueuedSteps(t, stepper)

	texts := env.Twilio.Messages()
	textedTo := lo.Map(texts, func(m twiliotest.Message, _ int) string { return m.To })
	require.Equal(t, []string{fixtures.ContactJcWindowAutoTessPhone}, textedTo)
	assert.Contains(t, texts[0].Body, "Hi")
	assert.Equal(t, runstate.ProgressStateCompleted, env.Unscoped.AutomationRun.GetX(ctx, runID).ProgressState)
	msg := env.Unscoped.OutboundMessage.Query().Where(outboundmessage.AutomationRunID(runID)).OnlyX(ctx)
	assert.Equal(t, deferralcause.SendingWindow, lo.FromPtr(msg.DeferralCause), "the message keeps why it waited")
	assert.Equal(t, zonejudgment.OneZone, msg.WindowZones)
}

// JcWindow texts from 9:00 to 17:00 and its news Broadcast reaches Ada's Boston number at 6:00 in New
// York: her text waits, and waits again at 7:00. When her window opens it goes out, and its message
// keeps since when it waited, the first Deferral's moment, and why.
func TestABroadcastTextHeldByTheWindowKeepsItsWaitOnItsMessage(t *testing.T) {
	first := tomorrowAt(newYork, 6)
	c := testhelper.NewClock(first)
	env := testhelper.Setup(t, testhelper.WithClock(c.Now))
	ctx := t.Context()
	env.JcWindowTwilio(t)
	mod := testhelper.Module[*outboundmessages.Module](env)
	id := int64(fixtures.BroadcastJcWindowHelloID)
	ada := env.Unscoped.BroadcastRecipient.Query().Where(broadcastrecipient.BroadcastID(id), broadcastrecipient.ContactID(fixtures.ContactJcWindowAdaID)).OnlyX(ctx)
	atSix := deliverRecipient(ctx, env, mod, ada.ID)
	require.ErrorContains(t, atSix, "sending_window spent", "6:00 is outside the window")
	c.Set(tomorrowAt(newYork, 7))
	atSeven := deliverRecipient(ctx, env, mod, ada.ID)
	require.ErrorContains(t, atSeven, "sending_window spent", "so is 7:00")
	waiting := env.Unscoped.BroadcastRecipient.GetX(ctx, ada.ID)
	require.NotNil(t, waiting.DeferredUntil)

	c.Set(*waiting.DeferredUntil)
	opened := deliverRecipient(ctx, env, mod, ada.ID)
	require.NoError(t, opened)

	msg := env.Unscoped.OutboundMessage.Query().Where(outboundmessage.BroadcastRecipientID(ada.ID)).OnlyX(ctx)
	assert.Equal(t, deliverystate.Sent, msg.DeliveryState)
	require.NotNil(t, msg.DeferredSince, "the message keeps since when it waited")
	assert.WithinDuration(t, first, *msg.DeferredSince, time.Second, "since the first Deferral, not the latest")
	assert.Equal(t, deferralcause.SendingWindow, lo.FromPtr(msg.DeferralCause))
	decided := env.Unscoped.BroadcastRecipient.GetX(ctx, ada.ID)
	assert.Nil(t, decided.DeferredSince, "a decided recipient waits no more")
}
