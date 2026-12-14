package callbackinterpretation_test

import (
	"fmt"
	"net/http"
	"strconv"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/confirmation"
	"github.com/getsphericon/sphericon/ent/unsubscribe"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/channels"
	"github.com/getsphericon/sphericon/internal/kernel/sendingsource"
	"github.com/getsphericon/sphericon/internal/kernel/skipreason"
	"github.com/getsphericon/sphericon/internal/kernel/systemevent"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// Opting out and back in by text (ADR 0077): a STOP keyword from a number is the number's
// Channel-wide opt-out on sms, from a Contact's number or any other; START or UNSTOP lifts it and
// records a Confirmation with provenance keyword. Neither is a reply, and sphericon answers neither.

// knownNumber is the number of ContactTexter, which has neither a Confirmation nor an opt-out.
const knownNumber = fixtures.ContactTexterPhone

func TestRedeliveredSTOPCannotUndoLaterSTART(t *testing.T) {
	env := testhelper.Setup(t)
	sms := env.AcmeTwilio(t)
	post := func(id, text string) {
		t.Helper()
		response := env.PostTwilioCallback(t, sms.Integration.HookUrl, sms.Account.AuthToken,
			inbound(sms, id, knownNumber, text))
		require.Equal(t, http.StatusOK, response.Code, response.Body.String())
	}
	post("SM-consent-stop", "STOP")
	firstStop := optOutOf(t, env, knownNumber)
	require.NotNil(t, firstStop)
	post("SM-consent-start", "START")
	post("SM-consent-stop", "STOP")
	decision := textable(t, env, knownNumber)
	assert.True(t, decision.Eligible, "an old STOP is consumed before its synchronous reaction")
	post("SM-consent-new-stop", "STOP")
	post("SM-consent-start", "START")
	post("SM-consent-already-stopped", "STOP")
	decision = textable(t, env, knownNumber)
	assert.False(t, decision.Eligible, "an old START cannot undo a new STOP either")
	newStop := optOutOf(t, env, knownNumber)
	require.NotNil(t, newStop)
	changes := env.QueuedMatching(t, events.NameSmsOptOutRecorded, nil)
	changed := lo.Map(changes, func(m testhelper.QueuedMessage, _ int) any { return m.Data["phone"] })
	assert.Equal(t, []any{knownNumber, knownNumber}, changed, "observations of a standing opt-out do not repeat its transition")
	public := env.QueuedMatching(t, systemevent.SmsUnsubscribed, map[string]any{
		"contactId": fixtures.ContactTexterID, "via": events.UnsubscribedByKeyword,
	})
	optOuts := lo.Map(public, func(m testhelper.QueuedMessage, _ int) any { return m.Data["dedupId"] })
	assert.Equal(t, []any{fmt.Sprintf("opt-out:%d", firstStop.ID), fmt.Sprintf("opt-out:%d", newStop.ID)}, optOuts,
		"each transition, and only a transition, is the Contact's sms.unsubscribed")
}

// confirmNumber records the Confirmation an API client asserts for the number.
func confirmNumber(t *testing.T, env *testhelper.TestEnv, number string) {
	t.Helper()
	// test writes: the Confirmation is the consent the callers' STOP then ends and START restores; no Acme Contact holds one without an opt-out, and a new one would join the Broadcast audiences of other tests
	_, err := env.ExternalScoped(t, apitokens.ScopeContactsWrite).ConfirmationsCreate(t.Context(), &externalapi.CreateConfirmationInput{
		Channel: externalapi.ConsentChannelSMS, Destination: number,
		Wording: "Text me offers from Acme. Reply STOP to opt out.", Source: "checkout form", Brand: "Acme",
	}, externalapi.ConfirmationsCreateParams{})
	require.NoError(t, err)
}

// textable is Send-eligibility's decision for a marketing text to the number.
func textable(t *testing.T, env *testhelper.TestEnv, number string) eligibility.Decision {
	t.Helper()
	dec, err := eligibility.New().Check(t.Context(), env.DB.Scoped(fixtures.AcmeID), eligibility.CheckInput{Channel: channels.SMS, Destination: number, Mode: eligibility.Marketing(sendingsource.Broadcasts())})
	require.NoError(t, err)
	return dec
}

// optOutOf is the number's opt-out on sms, nil when it has none.
func optOutOf(t *testing.T, env *testhelper.TestEnv, number string) *ent.Unsubscribe {
	t.Helper()
	row, err := env.Unscoped.Unsubscribe.Query().Where(
		unsubscribe.ChannelEQ(channels.SMS), unsubscribe.DestinationEQ(number),
	).Only(t.Context())
	if ent.IsNotFound(err) {
		return nil
	}
	require.NoError(t, err, "at most one opt-out of the number")
	return row
}

// smsConfirmationOf is the number's Confirmation on sms, nil when it has none.
func smsConfirmationOf(t *testing.T, env *testhelper.TestEnv, number string) *ent.Confirmation {
	t.Helper()
	return lo.FirstOrEmpty(env.Unscoped.Confirmation.Query().Where(
		confirmation.ChannelEQ(channels.SMS), confirmation.DestinationEQ(number),
	).AllX(t.Context()))
}

func TestASTOPFromAContactsNumberOptsTheNumberOutOfEverySMS(t *testing.T) {
	env := testhelper.Setup(t)
	sms := env.AcmeTwilio(t)
	confirmNumber(t, env, knownNumber)
	before := textable(t, env, knownNumber)
	require.True(t, before.Eligible)

	posted := env.PostTwilioCallback(t, sms.Integration.HookUrl, sms.Account.AuthToken,
		inbound(sms, "SM0101", knownNumber, " Stop\n"))

	require.Equal(t, http.StatusOK, posted.Code, posted.Body.String())
	dec := textable(t, env, knownNumber)
	assert.False(t, dec.Eligible)
	assert.Equal(t, skipreason.UnsubscribedEverything, dec.Reason)
	stop := optOutOf(t, env, knownNumber)
	require.NotNil(t, stop)
	assert.Equal(t, sendingsource.KindEverything, stop.SendingSource)
	assert.Equal(t, unsubscribe.ViaKeyword, lo.FromPtr(stop.Via))
	assert.Equal(t, int64(fixtures.ContactTexterID), lo.FromPtr(stop.ContactID))
	consent := smsConfirmationOf(t, env, knownNumber)
	assert.Nil(t, consent, "the stop drops the consent it ends")
	replies := env.QueuedMatching(t, systemevent.SmsReceived, nil)
	assert.Empty(t, replies, "a STOP is no reply")
	unsubscribed := env.QueuedOne(t, systemevent.SmsUnsubscribed, nil)
	data := unsubscribed.Data
	assert.Equal(t, strconv.Itoa(fixtures.ContactTexterID), fmt.Sprint(data["contactId"]))
	assert.Equal(t, knownNumber, data["phone"])
	assert.Equal(t, events.UnsubscribedByKeyword, data["via"])
	assert.NotContains(t, data, "broadcastId", "a STOP is no reaction to a Broadcast's text (ADR 0115)")
	assert.NotContains(t, data, "automationId")
}

func TestASTOPFromANumberNoContactHasStillOptsItOut(t *testing.T) {
	env := testhelper.Setup(t)
	sms := env.AcmeTwilio(t)
	contacts := env.Unscoped.Contact.Query().IDsX(t.Context())

	posted := env.PostTwilioCallback(t, sms.Integration.HookUrl, sms.Account.AuthToken,
		inbound(sms, "SM0102", "+14155550199", "стоп"))

	require.Equal(t, http.StatusOK, posted.Code, posted.Body.String())
	stop := optOutOf(t, env, "+14155550199")
	require.NotNil(t, stop)
	assert.Nil(t, stop.ContactID)
	dec := textable(t, env, "+14155550199")
	assert.Equal(t, skipreason.UnsubscribedEverything, dec.Reason)
	contactsAfter := env.Unscoped.Contact.Query().IDsX(t.Context())
	assert.ElementsMatch(t, contacts, contactsAfter, "a stranger's STOP creates no Contact")
	unsubscribed := env.QueuedMatching(t, systemevent.SmsUnsubscribed, nil)
	assert.Empty(t, unsubscribed, "nor a Contact's Event")
}

func TestAStopInsideASentenceIsAReplyNotAnOptOut(t *testing.T) {
	env := testhelper.Setup(t)
	sms := env.AcmeTwilio(t)
	confirmNumber(t, env, knownNumber)

	posted := env.PostTwilioCallback(t, sms.Integration.HookUrl, sms.Account.AuthToken,
		inbound(sms, "SM0103", knownNumber, "please don't stop"))

	require.Equal(t, http.StatusOK, posted.Code, posted.Body.String())
	stop := optOutOf(t, env, knownNumber)
	assert.Nil(t, stop)
	dec := textable(t, env, knownNumber)
	assert.True(t, dec.Eligible)
	env.QueuedOne(t, systemevent.SmsReceived, map[string]any{"text": "please don't stop"})
}

func TestARedeliveredSTOPRecordsOneOptOut(t *testing.T) {
	env := testhelper.Setup(t)
	sms := env.AcmeTwilio(t)

	for range 2 {
		posted := env.PostTwilioCallback(t, sms.Integration.HookUrl, sms.Account.AuthToken,
			inbound(sms, "SM0104", knownNumber, "STOP"))
		require.Equal(t, http.StatusOK, posted.Code, posted.Body.String())
	}

	stop := optOutOf(t, env, knownNumber)
	assert.NotNil(t, stop)
}

func TestSTARTAfterSTOPLiftsTheOptOutWithAKeywordConfirmationAndTheNextTextGoesOut(t *testing.T) {
	env := testhelper.Setup(t)
	sms := env.AcmeTwilio(t)
	confirmNumber(t, env, knownNumber)
	stopped := env.PostTwilioCallback(t, sms.Integration.HookUrl, sms.Account.AuthToken,
		inbound(sms, "SM0105", knownNumber, "STOP"))
	require.Equal(t, http.StatusOK, stopped.Code, stopped.Body.String())
	whileStopped := textable(t, env, knownNumber)
	require.False(t, whileStopped.Eligible)

	started := env.PostTwilioCallback(t, sms.Integration.HookUrl, sms.Account.AuthToken,
		inbound(sms, "SM0106", knownNumber, "unstop"))

	require.Equal(t, http.StatusOK, started.Code, started.Body.String())
	stop := optOutOf(t, env, knownNumber)
	assert.Nil(t, stop)
	consent := smsConfirmationOf(t, env, knownNumber)
	require.NotNil(t, consent)
	assert.Equal(t, confirmation.ProvenanceKeyword, consent.Provenance)
	assert.Equal(t, int64(fixtures.ContactTexterID), lo.FromPtr(consent.ContactID))
	env.QueuedOne(t, systemevent.SmsConfirmed, map[string]any{
		"provenance": "keyword", "contactId": fixtures.ContactTexterID,
	})
	marketingConfirmed := env.QueuedMatching(t, systemevent.MarketingConfirmed, nil)
	assert.Empty(t, marketingConfirmed, "SMS consent is not email's")
	replies := env.QueuedMatching(t, systemevent.SmsReceived, nil)
	assert.Empty(t, replies, "a START is no reply")

	contact := env.Unscoped.Contact.GetX(t.Context(), int64(fixtures.ContactTexterID))
	id := testhelper.Key(sms.Integration.ID)
	// test writes: the text sent after the lift is the operation under test: it must go out
	res, err := testhelper.Module[*outboundmessages.Module](env).Send(t.Context(), env.DB.Scoped(fixtures.AcmeID), outboundmessages.Request{
		Ref: outboundmessages.BroadcastRef{BroadcastID: fixtures.BroadcastSmsSentID}, Key: "sms:after-start", Destination: knownNumber, Contact: contact,
		Content: outboundmessages.SMSContent{Text: "Welcome back"}, IntegrationID: &id,
	})
	require.NoError(t, err)
	assert.Equal(t, outboundmessages.Sent, res.Outcome)
}

func TestNeitherSTOPNorSTARTIsAnswered(t *testing.T) {
	env := testhelper.Setup(t)
	sms := env.AcmeTwilio(t)

	stopped := env.PostTwilioCallback(t, sms.Integration.HookUrl, sms.Account.AuthToken,
		inbound(sms, "SM0107", knownNumber, "STOP"))
	started := env.PostTwilioCallback(t, sms.Integration.HookUrl, sms.Account.AuthToken,
		inbound(sms, "SM0108", knownNumber, "START"))

	require.Equal(t, http.StatusOK, stopped.Code, stopped.Body.String())
	require.Equal(t, http.StatusOK, started.Code, started.Body.String())
	sent := env.Twilio.Messages()
	assert.Empty(t, sent, "no text goes back")
	assert.NotContains(t, stopped.Body.String(), "<Message")
	assert.NotContains(t, started.Body.String(), "<Message")
}

// A START from a number no Contact has lifts its stop and records its consent, keyed by the number,
// as an API client's Confirmation of a number no Contact has is: it creates no Contact.
func TestASTARTFromANumberNoContactHasLiftsItsStop(t *testing.T) {
	env := testhelper.Setup(t)
	sms := env.AcmeTwilio(t)
	contacts := env.Unscoped.Contact.Query().IDsX(t.Context())
	stopped := env.PostTwilioCallback(t, sms.Integration.HookUrl, sms.Account.AuthToken,
		inbound(sms, "SM0109", "+14155550199", "STOP"))
	require.Equal(t, http.StatusOK, stopped.Code, stopped.Body.String())

	started := env.PostTwilioCallback(t, sms.Integration.HookUrl, sms.Account.AuthToken,
		inbound(sms, "SM0110", "+14155550199", "START"))

	require.Equal(t, http.StatusOK, started.Code, started.Body.String())
	stop := optOutOf(t, env, "+14155550199")
	assert.Nil(t, stop)
	consent := smsConfirmationOf(t, env, "+14155550199")
	require.NotNil(t, consent)
	assert.Equal(t, confirmation.ProvenanceKeyword, consent.Provenance)
	assert.Nil(t, consent.ContactID)
	contactsAfter := env.Unscoped.Contact.Query().IDsX(t.Context())
	assert.ElementsMatch(t, contacts, contactsAfter)
}
