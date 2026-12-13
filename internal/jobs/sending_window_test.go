package jobs_test

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/automationrun"
	"github.com/getsphericon/sphericon/ent/broadcast"
	"github.com/getsphericon/sphericon/ent/broadcastrecipient"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging/twilio/twiliotest"
	"github.com/getsphericon/sphericon/internal/kernel/deferralcause"
	"github.com/getsphericon/sphericon/internal/kernel/skipreason"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The Sending window (ADR 0134) on the surfaces that send: a Broadcast Recipient outside its window
// stays pending until it opens while the others go on schedule, and an Automation's text waits at
// its step. The fixture windows are open all day: each test narrows the one it reads. One clock runs the Instance, set after the real one so the fixtures' times keep their
// meaning.

// tomorrowAt is hour o'clock in loc on the day after today there.
func tomorrowAt(loc *time.Location, hour int) time.Time {
	day := time.Now().In(loc).AddDate(0, 0, 1)
	return time.Date(day.Year(), day.Month(), day.Day(), hour, 0, 0, 0, loc)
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

const dotInHonolulu = "+18085557743"

// Lacuna texts from 9:00 to 17:00, and its news Broadcast is sending to its four texters at 10:00
// in New York. Ada's Boston number is texted on schedule; Bea's had three texts today and is
// Skipped for the cap; Cyd's time zone says Tokyo, whose 9:00 to 17:00 never meets New York's, so
// she has no local time; Dot moved to a Honolulu number, where it is 5:00, so she waits. The report
// counts each, and the one send judged by a single zone. At 9:00 in Honolulu Dot's text goes too.
func TestABroadcastTextsTheRecipientsInsideTheirWindowAndTheOthersWhenItOpens(t *testing.T) {
	c := testhelper.NewClock(tomorrowAt(newYork, 10))
	env := testhelper.Setup(t, testhelper.WithClock(c.Now))
	ctx := t.Context()
	account := env.LacunaTwilio(t)
	mod := testhelper.Module[*outboundmessages.Module](env)
	lacuna := env.DB.Scoped(fixtures.LacunaID)
	id := int64(fixtures.BroadcastLacunaSmsHelloID)
	bea := env.Unscoped.Contact.GetX(ctx, fixtures.ContactLacunaBeaID)
	integrationID := testhelper.Key(account.Integration.ID)
	for i := range 3 {
		res, err := mod.Send(ctx, lacuna, outboundmessages.Request{
			Ref: outboundmessages.BroadcastRef{BroadcastID: fixtures.BroadcastLacunaSmsGreetingID}, Key: fmt.Sprintf("earlier:%d", i),
			Contact: bea, Destination: *bea.Phone, IntegrationID: &integrationID, Content: outboundmessages.SMSContent{Text: "Sale"},
		})
		require.NoError(t, err)
		require.Equal(t, outboundmessages.Sent, res.Outcome)
	}
	env.WindowSMS(t, fixtures.LacunaID, 9*time.Hour, 17*time.Hour)
	env.Unscoped.Contact.UpdateOneID(fixtures.ContactLacunaCydID).SetTimeZone("Asia/Tokyo").ExecX(ctx)
	env.Unscoped.Contact.UpdateOneID(fixtures.ContactLacunaDotID).SetPhone(dotInHonolulu).ExecX(ctx)
	env.Unscoped.Confirmation.UpdateOneID(fixtures.ConfirmationLacunaDotID).SetDestination(dotInHonolulu).ExecX(ctx)
	ids, err := planAudience(ctx, env, mod, id)
	require.NoError(t, err)
	env.Unscoped.Broadcast.UpdateOneID(id).SetSendState(broadcast.SendStateSending).SetSendingStartedAt(time.Now()).ExecX(ctx)
	dot := env.Unscoped.BroadcastRecipient.Query().Where(broadcastrecipient.BroadcastID(id), broadcastrecipient.ContactID(fixtures.ContactLacunaDotID)).OnlyX(ctx)
	errs := lo.Map(ids, func(rid int64, _ int) error { return deliverRecipient(ctx, env, mod, rid) })

	waitingRecipients := lo.Filter(ids, func(_ int64, i int) bool { return errs[i] != nil })
	require.Equal(t, []int64{dot.ID}, waitingRecipients, "only Dot's send waits")
	deferred := lo.Filter(errs, func(err error, _ int) bool { return err != nil })
	waits, ok := errors.AsType[*broadcasts.DeferredError](deferred[0])
	require.True(t, ok)
	assert.Equal(t, deferralcause.SendingWindow, waits.Cause)
	texted := lo.Map(env.Twilio.Messages(), func(m twiliotest.Message, _ int) string { return m.To })
	bea3 := []string{fixtures.ContactLacunaBeaPhone, fixtures.ContactLacunaBeaPhone, fixtures.ContactLacunaBeaPhone}
	assert.Equal(t, append(bea3, fixtures.ContactLacunaAdaPhone), texted, "Bea's three earlier texts, then Ada's on schedule")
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
	assert.Equal(t, append(bea3, fixtures.ContactLacunaAdaPhone, dotInHonolulu), texted, "Dot is texted when her window opens")
	assert.Equal(t, broadcast.SendStateSent, env.Unscoped.Broadcast.GetX(ctx, id).SendState)
	after := figuresOf(t, env, id)
	assert.Equal(t, 2, after.Sent)
	assert.Equal(t, 2, after.SingleZone)
	assert.Empty(t, after.Waiting)
}

// ContactTexter's Enrollment stands on a text at 22:00 in Los Angeles, his number's zone: the step
// waits, queued for 8:00 there with no more than a minute of jitter and the wait shown on the
// Enrollment; at 8:00 the text is sent and the Enrollment goes on.
func TestAnAutomationTextOutsideTheWindowWaitsAtItsStepUntilItOpens(t *testing.T) {
	losAngeles := lo.Must(time.LoadLocation("America/Los_Angeles"))
	c := testhelper.NewClock(tomorrowAt(losAngeles, 22))
	env := testhelper.Setup(t, testhelper.WithClock(c.Now))
	ctx := t.Context()
	env.AcmeTwilio(t)
	confirmSMS(t, env, fixtures.ContactTexterPhone)
	env.WindowSMS(t, fixtures.AcmeID, 8*time.Hour, 20*time.Hour)
	stepper := stepperAt(env, testhelper.Module[*outboundmessages.Module](env), c.Now)
	runID := int64(fixtures.AutomationRunJobsSMSHiThenTagTexterID)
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
	assert.Equal(t, automationrun.ProgressStateActive, waiting.ProgressState)
	textStep := env.StepIDAt(t, runID, 0)
	assert.Equal(t, textStep, lo.FromPtr(waiting.CurrentStepID), "the Enrollment waits at its step")
	assert.Equal(t, deferralcause.SendingWindow, lo.FromPtr(waiting.DeferralCause))
	assert.Empty(t, env.Twilio.Messages(), "nothing is texted at night")

	c.Set(due)
	env.RunQueuedSteps(t, stepper)

	texts := env.Twilio.Messages()
	textedTo := lo.Map(texts, func(m twiliotest.Message, _ int) string { return m.To })
	require.Equal(t, []string{fixtures.ContactTexterPhone}, textedTo)
	assert.Contains(t, texts[0].Body, "Hi")
	assert.Equal(t, automationrun.ProgressStateCompleted, env.Unscoped.AutomationRun.GetX(ctx, runID).ProgressState)
	msg := env.Unscoped.OutboundMessage.Query().Where(outboundmessage.AutomationRunID(runID)).OnlyX(ctx)
	assert.Equal(t, deferralcause.SendingWindow, lo.FromPtr(msg.DeferralCause), "the message keeps why it waited")
	assert.Equal(t, outboundmessage.WindowZonesOneZone, msg.WindowZones)
}

// Lacuna texts from 9:00 to 17:00 and its news Broadcast reaches Ada's Boston number at 6:00 in New
// York: her text waits, and waits again at 7:00. When her window opens it goes out, and its message
// keeps since when it waited, the first Deferral's moment, and why.
func TestABroadcastTextHeldByTheWindowKeepsItsWaitOnItsMessage(t *testing.T) {
	first := tomorrowAt(newYork, 6)
	c := testhelper.NewClock(first)
	env := testhelper.Setup(t, testhelper.WithClock(c.Now))
	ctx := t.Context()
	env.LacunaTwilio(t)
	mod := testhelper.Module[*outboundmessages.Module](env)
	id := int64(fixtures.BroadcastLacunaSmsHelloID)
	env.WindowSMS(t, fixtures.LacunaID, 9*time.Hour, 17*time.Hour)
	_, err := planAudience(ctx, env, mod, id)
	require.NoError(t, err)
	env.Unscoped.Broadcast.UpdateOneID(id).SetSendState(broadcast.SendStateSending).SetSendingStartedAt(time.Now()).ExecX(ctx)
	ada := env.Unscoped.BroadcastRecipient.Query().Where(broadcastrecipient.BroadcastID(id), broadcastrecipient.ContactID(fixtures.ContactLacunaAdaID)).OnlyX(ctx)
	atSix := deliverRecipient(ctx, env, mod, ada.ID)
	require.Error(t, atSix, "6:00 is outside the window")
	c.Set(tomorrowAt(newYork, 7))
	atSeven := deliverRecipient(ctx, env, mod, ada.ID)
	require.Error(t, atSeven, "so is 7:00")
	waiting := env.Unscoped.BroadcastRecipient.GetX(ctx, ada.ID)
	require.NotNil(t, waiting.DeferredUntil)

	c.Set(*waiting.DeferredUntil)
	opened := deliverRecipient(ctx, env, mod, ada.ID)
	require.NoError(t, opened)

	msg := env.Unscoped.OutboundMessage.Query().Where(outboundmessage.BroadcastRecipientID(ada.ID)).OnlyX(ctx)
	assert.Equal(t, outboundmessage.DeliveryStateSent, msg.DeliveryState)
	require.NotNil(t, msg.DeferredSince, "the message keeps since when it waited")
	assert.WithinDuration(t, first, *msg.DeferredSince, time.Second, "since the first Deferral, not the latest")
	assert.Equal(t, deferralcause.SendingWindow, lo.FromPtr(msg.DeferralCause))
	decided := env.Unscoped.BroadcastRecipient.GetX(ctx, ada.ID)
	assert.Nil(t, decided.DeferredSince, "a decided recipient waits no more")
}
