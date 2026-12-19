package jobs_test

import (
	"testing"
	"time"

	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/broadcastrecipient"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging/twilio/twiliotest"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/deliverystate"
	"github.com/getsphericon/sphericon/internal/vocabulary/skipreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// An SMS Broadcast (ADR 0080) goes to the Contacts whose phone passes SMS Send-eligibility (a
// phone, a Confirmation, no opt-out, no Suppression), one text per Contact through the Twilio account it names;
// eligibility is checked again at each send. Twilio is the fake REST API.

// Lacuna's Segment Textham holds Bea's confirmed phone, Uma's without a Confirmation and Sal's
// suppressed one.
func TestAnSMSBroadcastTextsOnlyTheConfirmedNumbers(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	account := env.LacunaTwilio(t)
	id := int64(fixtures.BroadcastLacunaSmsGreetingID)

	// test writes: the Textham send is the operation under test: only Bea's confirmed number may be texted, not Uma's unconfirmed or Sal's suppressed one
	err := env.SendBroadcastThrough(t, testhelper.Module[*outboundmessages.Module](env), id)
	require.NoError(t, err)

	recipients := env.Unscoped.BroadcastRecipient.Query().Where(broadcastrecipient.BroadcastID(id)).AllX(ctx)
	frozen := lo.Map(recipients, func(r *ent.BroadcastRecipient, _ int) int64 { return r.ContactID })
	assert.Equal(t, []int64{fixtures.ContactLacunaBeaID}, frozen, "a phone without a Confirmation, or a suppressed one, is not frozen")
	sent := env.Twilio.Messages()
	texted := lo.Map(sent, func(m twiliotest.Message, _ int) string { return m.To })
	require.Equal(t, []string{fixtures.ContactLacunaBeaPhone}, texted)
	assert.Equal(t, "Hi Bea & co, <sale> today", sent[0].Body)
	assert.Equal(t, account.Integration.HookUrl, sent[0].StatusCallback)
	b := env.Unscoped.Broadcast.GetX(ctx, id)
	assert.Equal(t, sendstate.SendStateSent, b.SendState)
	msg := env.Unscoped.OutboundMessage.Query().Where(outboundmessage.BroadcastID(id)).OnlyX(ctx)
	assert.Equal(t, channels.SMS, msg.Channel)
	assert.Equal(t, sent[0].SID, lo.FromPtr(msg.ProviderMessageID))
	smsSent := env.QueuedOne(t, systemevent.MessageSent, map[string]any{"broadcastId": id, "contactId": fixtures.ContactLacunaBeaID})
	assert.Equal(t, fixtures.ContactLacunaBeaPhone, smsSent.Data["destination"])
	figures := figuresOf(t, env, id)
	assert.Equal(t, broadcasts.Stats{Recipients: 1, Sent: 1, SingleZone: 1}, figures, "a Boston number is judged by one zone")
}

// A Recipient frozen with a confirmed phone is checked again when its text is sent: one that lost
// its phone, opted out or was suppressed since is Skipped with that reason, and the figures add up.
// JcSms's sending Broadcast holds four frozen recipients, each in the state its delivery must see: Ada
// has no phone, Bea's phone is opted out of every text, Cyd's is suppressed and Dot's is clear.
func TestAnSMSBroadcastSkipsARecipientThatLostItsPhoneOrOptedOutWithTheReason(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	env.JcSmsTwilio(t)
	id := int64(fixtures.BroadcastJcSmsNewsID)
	mod := testhelper.Module[*outboundmessages.Module](env)
	ids := lo.Map([]int64{fixtures.ContactJcSmsAdaID, fixtures.ContactJcSmsBeaID, fixtures.ContactJcSmsCydID, fixtures.ContactJcSmsDotID},
		func(contactID int64, _ int) int64 { return env.RecipientOf(ctx, id, contactID) })
	for _, rid := range ids {
		require.NoError(t, deliverRecipient(ctx, env, mod, rid))
	}

	sent := env.Twilio.Messages()
	texted := lo.Map(sent, func(m twiliotest.Message, _ int) string { return m.To })
	assert.Equal(t, []string{fixtures.ContactJcSmsDotPhone}, texted)
	skipped := env.Unscoped.OutboundMessage.Query().Where(outboundmessage.BroadcastID(id), outboundmessage.DeliveryStateEQ(deliverystate.Skipped)).AllX(ctx)
	reasons := lo.Associate(skipped, func(m *ent.OutboundMessage) (int64, skipreason.Reason) {
		return lo.FromPtr(m.ContactID), lo.FromPtr(m.SkippedReason)
	})
	assert.Equal(t, map[int64]skipreason.Reason{
		fixtures.ContactJcSmsAdaID: skipreason.NoDestination,
		fixtures.ContactJcSmsBeaID: skipreason.UnsubscribedEverything,
		fixtures.ContactJcSmsCydID: skipreason.Suppressed,
	}, reasons)
	figures := figuresOf(t, env, id)
	assert.Equal(t, broadcasts.Stats{Recipients: 4, Sent: 1, SingleZone: 1, Skipped: 3, SkippedBy: map[skipreason.Reason]int{
		skipreason.NoDestination: 1, skipreason.UnsubscribedEverything: 1, skipreason.Suppressed: 1,
	}}, figures)
}

// Tess's number got three Broadcast texts three hours ago, at JcCap's cap of three a day: the
// Greeting's Recipient for her is Skipped with frequency_cap, not texted (ADR 0137).
func TestAnSMSBroadcastSkipsARecipientOverItsFrequencyCap(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	env.JcCapTwilio(t)
	id := int64(fixtures.BroadcastJcCapGreetingID)

	// test writes: the Greeting send is the operation under test: Tess's recipient must be Skipped with frequency_cap and no text sent
	err := env.SendBroadcastThrough(t, testhelper.Module[*outboundmessages.Module](env), id)
	require.NoError(t, err)

	assert.Empty(t, env.Twilio.Messages(), "nothing is texted: the number is at its cap")
	msg := env.Unscoped.OutboundMessage.Query().Where(outboundmessage.BroadcastID(id)).OnlyX(ctx)
	assert.Equal(t, deliverystate.Skipped, msg.DeliveryState)
	assert.Equal(t, skipreason.FrequencyCap, lo.FromPtr(msg.SkippedReason))
	figures := figuresOf(t, env, id)
	assert.Equal(t, broadcasts.Stats{Recipients: 1, Skipped: 1, SkippedBy: map[skipreason.Reason]int{skipreason.FrequencyCap: 1}}, figures)
}

// Pacer's four confirmed phones are paced: their recipients are pending in the sending Broadcast.
func TestAnSMSBroadcastPacesAtTheProviderLimit(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	id := int64(fixtures.BroadcastPacerSmsHelloID)
	del := testhelper.Module[*broadcasts.Delivery](env)
	s := env.DB.Scoped(fixtures.PacerID)

	ids := env.Unscoped.BroadcastRecipient.Query().Where(broadcastrecipient.BroadcastID(id)).IDsX(ctx)
	// test writes: pacing the planned recipients is the operation under test: the test asserts the times it assigns at the provider limit
	times, err := del.Pace(ctx, s, id, ids)
	require.NoError(t, err)

	require.NotEmpty(t, times)
	offsets := lo.Map(times, func(at time.Time, _ int) time.Duration { return at.Sub(times[0]) })
	assert.Equal(t, []time.Duration{0, 250 * time.Millisecond, 500 * time.Millisecond, 750 * time.Millisecond}, offsets, "four a second is 250ms apart")
}
