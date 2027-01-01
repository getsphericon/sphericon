package outboundmessages_test

import (
	"fmt"
	"strconv"
	"testing"

	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/confirmation"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/unsubscribe"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/deferralcause"
	"github.com/getsphericon/sphericon/internal/vocabulary/deliverystate"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/skipreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
	"github.com/getsphericon/sphericon/internal/vocabulary/unsubscribevia"
)

// SMS through the Instance's own send path (ADR 0079): the Provider limit of the Integration
// paces its texts, and the Workspace's Send cap counts them with every other Channel's messages.

// textTo is the marketing SMS Request of key to the confirmed ContactDomTexter, through the account.
func textTo(t *testing.T, env *testhelper.TestEnv, account testhelper.SMSSender, key string) outboundmessages.Request {
	t.Helper()
	return textToIn(t, env, account, fixtures.ContactDomTexterID, fixtures.BroadcastDmTexterSmsID, key)
}

// textToIn is the marketing SMS Request of key to the Contact, through the account, for the SMS
// Broadcast of the Contact's Workspace.
func textToIn(t *testing.T, env *testhelper.TestEnv, account testhelper.SMSSender, contactID, broadcastID int64, key string) outboundmessages.Request {
	t.Helper()
	c := env.Unscoped.Contact.GetX(t.Context(), contactID)
	id := testhelper.Key(account.ID)
	return outboundmessages.Request{
		Ref:           outboundmessages.BroadcastRef{BroadcastID: broadcastID},
		Key:           key,
		Destination:   *c.Phone,
		Contact:       c,
		Content:       outboundmessages.SMSContent{Text: "Hello"},
		IntegrationID: &id,
	}
}

// dmTexter is the scope of the Workspace the texts of these tests are sent in.
func dmTexter(env *testhelper.TestEnv) *scoped.Scoped { return scoped.New(env.DB, fixtures.DmTexterID) }

// connectConfirmedTexter is DmTexter's SMS Integration, whose texter ContactDomTexter
// holds the Confirmation of its phone.
func connectConfirmedTexter(t *testing.T, env *testhelper.TestEnv) testhelper.SMSSender {
	t.Helper()
	return env.SMSSender(fixtures.IntegrationDmTexterSmsID, fixtures.IntegrationDmTexterSmsIngestKey)
}

// sendTextIn is sendText through the fixture Workspace ws.
func sendTextIn(t *testing.T, env *testhelper.TestEnv, ws int64, req outboundmessages.Request) outboundmessages.Result {
	t.Helper()
	// test writes: Send is the operation under test: every caller asserts the result of the text
	res, err := testhelper.Module[*outboundmessages.Module](env).Send(t.Context(), scoped.New(env.DB, ws), req)
	require.NoError(t, err)
	return res
}

func sendText(t *testing.T, env *testhelper.TestEnv, req outboundmessages.Request) outboundmessages.Result {
	t.Helper()
	// test writes: Send is the operation under test: every caller asserts the result of the text
	res, err := testhelper.Module[*outboundmessages.Module](env).Send(t.Context(), dmTexter(env), req)
	require.NoError(t, err)
	return res
}

func TestTheProviderLimitOfAnSMSIntegrationPacesItsTexts(t *testing.T) {
	env := testhelper.Setup(t)
	account := env.SMSSender(fixtures.IntegrationDmTexterSmsDay1ID, fixtures.IntegrationDmTexterSmsDay1IngestKey)

	first := sendText(t, env, textTo(t, env, account, "sms:1"))
	second := sendText(t, env, textTo(t, env, account, "sms:2"))

	assert.Equal(t, outboundmessages.Sent, first.Outcome)
	assert.Equal(t, outboundmessages.Deferral, second.Outcome)
	assert.Equal(t, deferralcause.ProviderLimit, second.Cause)
	assert.Positive(t, second.Wait)
	sentText := providerIDsOf(t, env, first.MessageID)
	inbox := env.SMS.Texts()
	assert.Equal(t, sentText, textIDs(inbox), "the Provider is not asked for the deferred text")
}

// The Provider refuses a text to a number that texted STOP to the sender at its side: that is the
// number's Channel-wide opt-out here too (ADR 0077), and the message is Skipped as the next one
// would be.
func TestATextTheProviderRefusesAsOptedOutRecordsTheOptOutAndIsSkipped(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	account := connectConfirmedTexter(t, env)
	env.SMS.RefuseNext(integrationv1.FailureKind_FAILURE_KIND_OPTED_OUT, 21610)

	res := sendText(t, env, textTo(t, env, account, "sms:1"))

	assert.Equal(t, outboundmessages.Skipped, res.Outcome)
	assert.Equal(t, skipreason.UnsubscribedEverything, res.SkippedReason)
	msg := env.Unscoped.OutboundMessage.GetX(ctx, res.MessageID)
	assert.Equal(t, deliverystate.Skipped, msg.DeliveryState)
	assert.Equal(t, skipreason.UnsubscribedEverything, lo.FromPtr(msg.SkippedReason))
	stop := env.Unscoped.Unsubscribe.Query().Where(unsubscribe.ChannelEQ(channels.SMS), unsubscribe.DestinationEQ(fixtures.ContactDomTexterPhone)).OnlyX(ctx)
	assert.Equal(t, sendingsource.KindEverything, stop.SendingSource)
	assert.Equal(t, unsubscribevia.RefusedSend, lo.FromPtr(stop.Via))
	assert.Equal(t, int64(fixtures.ContactDomTexterID), lo.FromPtr(stop.ContactID))
	consented := env.Unscoped.Confirmation.Query().Where(confirmation.ChannelEQ(channels.SMS), confirmation.DestinationEQ(fixtures.ContactDomTexterPhone)).ExistX(ctx)
	assert.False(t, consented, "the refused number's consent ends with its stop")
	unsubscribed := env.QueuedOne(t, systemevent.SmsUnsubscribed, nil)
	assert.Equal(t, strconv.Itoa(fixtures.ContactDomTexterID), fmt.Sprint(unsubscribed.Data["contactId"]))
	assert.Equal(t, events.UnsubscribedByRefusedSend, unsubscribed.Data["via"])
	assert.NotContains(t, unsubscribed.Data, "broadcastId", "the refused send did not cause the stop (ADR 0115)")

	again := sendText(t, env, textTo(t, env, account, "sms:2"))

	assert.Equal(t, outboundmessages.Skipped, again.Outcome)
	inbox := env.SMS.Texts()
	assert.Empty(t, inbox, "the Provider is not asked again for a number that stopped, though it would accept now")
}

func TestTheSendCapCountsTextsWithEmail(t *testing.T) {
	env := testhelper.Setup(t)
	account := env.SMSSender(fixtures.IntegrationDomCap1SmsID, fixtures.IntegrationDomCap1SmsIngestKey)
	send := sendIn(fixtures.DomCap1ID, fixtures.ContactDomCap1ID)
	textTo := func(t *testing.T, env *testhelper.TestEnv, account testhelper.SMSSender, key string) outboundmessages.Request {
		t.Helper()
		return textToIn(t, env, account, fixtures.ContactDomCap1TexterID, fixtures.BroadcastDomCap1SmsID, key)
	}

	email := send(t, testhelper.Module[*outboundmessages.Module](env), env, "bc:1")
	text := sendTextIn(t, env, fixtures.DomCap1ID, textTo(t, env, account, "sms:1"))

	require.Equal(t, outboundmessages.Sent, email.Outcome)
	assert.Equal(t, outboundmessages.Deferral, text.Outcome)
	assert.Equal(t, deferralcause.SendCap, text.Cause)
	inbox := env.SMS.Texts()
	assert.Empty(t, inbox)
}

func TestAnSMSSentCountsAgainstTheSendCapOfLaterEmail(t *testing.T) {
	env := testhelper.Setup(t)
	account := env.SMSSender(fixtures.IntegrationDomCap1SmsID, fixtures.IntegrationDomCap1SmsIngestKey)
	send := sendIn(fixtures.DomCap1ID, fixtures.ContactDomCap1ID)
	textTo := func(t *testing.T, env *testhelper.TestEnv, account testhelper.SMSSender, key string) outboundmessages.Request {
		t.Helper()
		return textToIn(t, env, account, fixtures.ContactDomCap1TexterID, fixtures.BroadcastDomCap1SmsID, key)
	}

	text := sendTextIn(t, env, fixtures.DomCap1ID, textTo(t, env, account, "sms:1"))
	email := send(t, testhelper.Module[*outboundmessages.Module](env), env, "bc:1")

	require.Equal(t, outboundmessages.Sent, text.Outcome)
	assert.Equal(t, outboundmessages.Deferral, email.Outcome)
	assert.Equal(t, deferralcause.SendCap, email.Cause)
}
