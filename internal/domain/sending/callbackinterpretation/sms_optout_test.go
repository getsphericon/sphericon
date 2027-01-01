package callbackinterpretation_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/confirmation"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/unsubscribe"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/provenance"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/skipreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
	"github.com/getsphericon/sphericon/internal/vocabulary/unsubscribevia"
)

// Opting out and back in by text (ADR 0077): a STOP keyword from a number is the number's
// Channel-wide opt-out on sms, from a Contact's number or any other; START or UNSTOP lifts it and
// records a Confirmation with provenance keyword. Neither is a reply, and sphericon answers neither.

// knownNumber is the number of ContactTexter, which has neither a Confirmation nor an opt-out.
const knownNumber = fixtures.ContactTexterPhone

// krustyNumber is the number of Krusty's ContactKrustyConfirmed, which has an SMS Confirmation and no opt-out.
const krustyNumber = fixtures.ContactKrustyConfirmedPhone

func TestRedeliveredSTOPCannotUndoLaterSTART(t *testing.T) {
	env := testhelper.Setup(t)
	sms := env.SMSSender(fixtures.IntegrationAcmeSmsID, fixtures.IntegrationAcmeSmsIngestKey)
	post := func(id, text string) {
		t.Helper()
		response := env.PostText(t, sms.HookURL, id, knownNumber, text)
		require.Equal(t, http.StatusOK, response.Code, response.Body.String())
	}
	post("SM-consent-stop", "STOP")
	firstStop := optOutOf(t, env, knownNumber)
	require.NotNil(t, firstStop)
	post("SM-consent-start", "START")
	post("SM-consent-stop", "STOP")
	decision := textable(t, env, fixtures.AcmeID, knownNumber)
	assert.True(t, decision.Eligible, "an old STOP is consumed before its synchronous reaction")
	post("SM-consent-new-stop", "STOP")
	post("SM-consent-start", "START")
	post("SM-consent-already-stopped", "STOP")
	decision = textable(t, env, fixtures.AcmeID, knownNumber)
	assert.False(t, decision.Eligible, "an old START cannot undo a new STOP either")
	newStop := optOutOf(t, env, knownNumber)
	require.NotNil(t, newStop)
	changes := env.QueuedMatching(t, contactevents.NameSmsOptOutRecorded, nil)
	changed := lo.Map(changes, func(m testhelper.QueuedMessage, _ int) any { return m.Data["phone"] })
	assert.Equal(t, []any{knownNumber, knownNumber}, changed, "observations of a standing opt-out do not repeat its transition")
	public := env.QueuedMatching(t, systemevent.SmsUnsubscribed, map[string]any{
		"contactId": fixtures.ContactTexterID, "via": events.UnsubscribedByKeyword,
	})
	optOuts := lo.Map(public, func(m testhelper.QueuedMessage, _ int) any { return m.Data["dedupId"] })
	assert.Equal(t, []any{fmt.Sprintf("opt-out:%d", firstStop.ID), fmt.Sprintf("opt-out:%d", newStop.ID)}, optOuts,
		"each transition, and only a transition, is the Contact's sms.unsubscribed")
}

// A STOP and a START in one callback carry no time, so they tie and the refusal stands (ADR 0154),
// on a retry too: a callback with texts is written whole, however large (ADR 0389).
func TestALargeCallbackOfTextsKeepsItsSTOPOnARetry(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	sms := env.SMSSender(fixtures.IntegrationAcmeSmsID, fixtures.IntegrationAcmeSmsIngestKey)
	text := func(id, number, body string) *integrationv1.SMSUpdate {
		return &integrationv1.SMSUpdate{EventId: id, MessageId: id, Destination: number, Text: body}
	}
	others := lo.Times(500, func(i int) *integrationv1.SMSUpdate { return text("SM-large-"+strconv.Itoa(i), krustyNumber, "hello") })
	updates := slices.Concat([]*integrationv1.SMSUpdate{text("SM-large-stop", knownNumber, "STOP")}, others,
		[]*integrationv1.SMSUpdate{text("SM-large-start", knownNumber, "START")})
	callback := testhelper.SMSReply(&integrationv1.SMSEvents{Updates: updates})
	var failing atomic.Bool
	failing.Store(true)
	testhelper.Module[*events.Bus](env).UseSubscribers(events.Subscriber{
		Wants: func(_ events.Envelope, ev events.DomainEvent) bool {
			_, start := ev.(*sendingevents.SmsStartObserved)
			return start && failing.Load()
		},
		Handle: func(context.Context, *scoped.Scoped, events.Envelope, events.DomainEvent) error {
			return errors.New("the START cannot be recorded")
		},
	})

	failed := env.PostSMSCallback(t, sms.HookURL, callback)
	require.Equal(t, http.StatusInternalServerError, failed.Code, failed.Body.String())
	failing.Store(false)
	clock.Advance(time.Hour)
	retried := env.PostSMSCallback(t, sms.HookURL, callback)

	require.Equal(t, http.StatusOK, retried.Code, retried.Body.String())
	decision := textable(t, env, fixtures.AcmeID, knownNumber)
	assert.False(t, decision.Eligible)
}

// textable is Send-eligibility's decision for a marketing text of the Workspace to the number.
func textable(t *testing.T, env *testhelper.TestEnv, workspaceID int64, number string) eligibility.Decision {
	t.Helper()
	dec, err := eligibility.New().Check(t.Context(), scoped.New(env.DB, workspaceID), eligibility.CheckInput{Channel: channels.SMS, Destination: number, Mode: eligibility.Marketing(sendingsource.Broadcasts())})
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
	sms := env.SMSSender(fixtures.IntegrationKrustySmsID, fixtures.IntegrationKrustySmsIngestKey)
	before := textable(t, env, fixtures.KrustyID, krustyNumber)
	require.True(t, before.Eligible)

	posted := env.PostText(t, sms.HookURL, "SM0101", krustyNumber, " Stop\n")

	require.Equal(t, http.StatusOK, posted.Code, posted.Body.String())
	dec := textable(t, env, fixtures.KrustyID, krustyNumber)
	assert.False(t, dec.Eligible)
	assert.Equal(t, skipreason.UnsubscribedEverything, dec.Reason)
	stop := optOutOf(t, env, krustyNumber)
	require.NotNil(t, stop)
	assert.Equal(t, sendingsource.KindEverything, stop.SendingSource)
	assert.Equal(t, unsubscribevia.Keyword, lo.FromPtr(stop.Via))
	assert.Equal(t, int64(fixtures.ContactKrustyConfirmedID), lo.FromPtr(stop.ContactID))
	consent := smsConfirmationOf(t, env, krustyNumber)
	assert.Nil(t, consent, "the stop drops the consent it ends")
	replies := env.QueuedMatching(t, systemevent.SmsReceived, nil)
	assert.Empty(t, replies, "a STOP is no reply")
	unsubscribed := env.QueuedOne(t, systemevent.SmsUnsubscribed, nil)
	data := unsubscribed.Data
	assert.Equal(t, strconv.Itoa(fixtures.ContactKrustyConfirmedID), fmt.Sprint(data["contactId"]))
	assert.Equal(t, krustyNumber, data["phone"])
	assert.Equal(t, events.UnsubscribedByKeyword, data["via"])
	assert.NotContains(t, data, "broadcastId", "a STOP is no reaction to a Broadcast's text (ADR 0115)")
	assert.NotContains(t, data, "automationId")
}

func TestASTOPFromANumberNoContactHasStillOptsItOut(t *testing.T) {
	env := testhelper.Setup(t)
	sms := env.SMSSender(fixtures.IntegrationAcmeSmsID, fixtures.IntegrationAcmeSmsIngestKey)
	contacts := env.Unscoped.Contact.Query().IDsX(t.Context())

	posted := env.PostText(t, sms.HookURL, "SM0102", "+14155550199", "stop")

	require.Equal(t, http.StatusOK, posted.Code, posted.Body.String())
	stop := optOutOf(t, env, "+14155550199")
	require.NotNil(t, stop)
	assert.Nil(t, stop.ContactID)
	dec := textable(t, env, fixtures.AcmeID, "+14155550199")
	assert.Equal(t, skipreason.UnsubscribedEverything, dec.Reason)
	// A distinct, repeated START cannot create another proof.
	repeated := env.PostText(t, sms.HookURL, "SM0110-repeat", "+14155550199", "START")
	require.Equal(t, http.StatusOK, repeated.Code, repeated.Body.String())
	env.QueuedOne(t, "sms.confirmed", map[string]any{"phone": "+14155550199", "provenance": "keyword"})
	contactsAfter := env.Unscoped.Contact.Query().IDsX(t.Context())
	assert.ElementsMatch(t, contacts, contactsAfter, "a stranger's STOP creates no Contact")
	unsubscribed := env.QueuedMatching(t, systemevent.SmsUnsubscribed, nil)
	assert.Empty(t, unsubscribed, "nor a Contact's Event")
}

func TestAStopInsideASentenceIsAReplyNotAnOptOut(t *testing.T) {
	env := testhelper.Setup(t)
	sms := env.SMSSender(fixtures.IntegrationKrustySmsID, fixtures.IntegrationKrustySmsIngestKey)

	posted := env.PostText(t, sms.HookURL, "SM0103", krustyNumber, "please don't stop")

	require.Equal(t, http.StatusOK, posted.Code, posted.Body.String())
	stop := optOutOf(t, env, krustyNumber)
	assert.Nil(t, stop)
	dec := textable(t, env, fixtures.KrustyID, krustyNumber)
	assert.True(t, dec.Eligible)
	env.QueuedOne(t, systemevent.SmsReceived, map[string]any{"text": "please don't stop"})
}

func TestARedeliveredSTOPRecordsOneOptOut(t *testing.T) {
	env := testhelper.Setup(t)
	sms := env.SMSSender(fixtures.IntegrationAcmeSmsID, fixtures.IntegrationAcmeSmsIngestKey)

	for range 2 {
		posted := env.PostText(t, sms.HookURL, "SM0104", knownNumber, "STOP")
		require.Equal(t, http.StatusOK, posted.Code, posted.Body.String())
	}

	stop := optOutOf(t, env, knownNumber)
	assert.NotNil(t, stop)
}

func TestSTARTAfterSTOPLiftsTheOptOutWithAKeywordConfirmationAndTheNextTextGoesOut(t *testing.T) {
	env := testhelper.Setup(t)
	sms := env.SMSSender(fixtures.IntegrationKrustySmsID, fixtures.IntegrationKrustySmsIngestKey)
	stopped := env.PostText(t, sms.HookURL, "SM0105", krustyNumber, "STOP")
	require.Equal(t, http.StatusOK, stopped.Code, stopped.Body.String())
	whileStopped := textable(t, env, fixtures.KrustyID, krustyNumber)
	require.False(t, whileStopped.Eligible)

	started := env.PostText(t, sms.HookURL, "SM0106", krustyNumber, "unstop")

	require.Equal(t, http.StatusOK, started.Code, started.Body.String())
	stop := optOutOf(t, env, krustyNumber)
	assert.Nil(t, stop)
	consent := smsConfirmationOf(t, env, krustyNumber)
	require.NotNil(t, consent)
	assert.Equal(t, provenance.Keyword, consent.Provenance)
	assert.Equal(t, int64(fixtures.ContactKrustyConfirmedID), lo.FromPtr(consent.ContactID))
	env.QueuedOne(t, systemevent.SmsConfirmed, map[string]any{
		"provenance": "keyword", "contactId": fixtures.ContactKrustyConfirmedID, "liftedRefusal": true,
	})
	emailConfirmed := env.QueuedMatching(t, systemevent.EmailConfirmed, nil)
	assert.Empty(t, emailConfirmed, "SMS consent is not email's")
	replies := env.QueuedMatching(t, systemevent.SmsReceived, nil)
	assert.Empty(t, replies, "a START is no reply")

	contact := env.Unscoped.Contact.GetX(t.Context(), int64(fixtures.ContactKrustyConfirmedID))
	id := testhelper.Key(sms.ID)
	// test writes: the text sent after the lift is the operation under test: it must go out
	res, err := testhelper.Module[*outboundmessages.Module](env).Send(t.Context(), scoped.New(env.DB, fixtures.KrustyID), outboundmessages.Request{
		Ref: outboundmessages.BroadcastRef{BroadcastID: fixtures.BroadcastKrustySmsSentID}, Key: "sms:after-start", Destination: krustyNumber, Contact: contact,
		Content: outboundmessages.SMSContent{Text: "Welcome back"}, IntegrationID: &id,
	})
	require.NoError(t, err)
	assert.Equal(t, outboundmessages.Sent, res.Outcome)
}

func TestNeitherSTOPNorSTARTIsAnswered(t *testing.T) {
	env := testhelper.Setup(t)
	sms := env.SMSSender(fixtures.IntegrationAcmeSmsID, fixtures.IntegrationAcmeSmsIngestKey)

	stopped := env.PostText(t, sms.HookURL, "SM0107", knownNumber, "STOP")
	started := env.PostText(t, sms.HookURL, "SM0108", knownNumber, "START")

	require.Equal(t, http.StatusOK, stopped.Code, stopped.Body.String())
	require.Equal(t, http.StatusOK, started.Code, started.Body.String())
	sent := env.SMS.Texts()
	assert.Empty(t, sent, "no text goes back")
	assert.NotContains(t, stopped.Body.String(), "<Message")
	assert.NotContains(t, started.Body.String(), "<Message")
}

// A START from a number no Contact has lifts its stop and records its consent, keyed by the number,
// as an API client's Confirmation of a number no Contact has is: it creates no Contact.
func TestASTARTFromANumberNoContactHasLiftsItsStop(t *testing.T) {
	env := testhelper.Setup(t)
	sms := env.SMSSender(fixtures.IntegrationAcmeSmsID, fixtures.IntegrationAcmeSmsIngestKey)
	contacts := env.Unscoped.Contact.Query().IDsX(t.Context())
	stopped := env.PostText(t, sms.HookURL, "SM0109", "+14155550199", "STOP")
	require.Equal(t, http.StatusOK, stopped.Code, stopped.Body.String())

	started := env.PostText(t, sms.HookURL, "SM0110", "+14155550199", "START")

	require.Equal(t, http.StatusOK, started.Code, started.Body.String())
	stop := optOutOf(t, env, "+14155550199")
	assert.Nil(t, stop)
	consent := smsConfirmationOf(t, env, "+14155550199")
	require.NotNil(t, consent)
	assert.Equal(t, provenance.Keyword, consent.Provenance)
	assert.Nil(t, consent.ContactID)
	// A distinct, repeated START cannot create another proof.
	repeated := env.PostText(t, sms.HookURL, "SM0110-repeat", "+14155550199", "START")
	require.Equal(t, http.StatusOK, repeated.Code, repeated.Body.String())
	env.QueuedOne(t, "sms.confirmed", map[string]any{"phone": "+14155550199", "provenance": "keyword"})
	contactsAfter := env.Unscoped.Contact.Query().IDsX(t.Context())
	assert.ElementsMatch(t, contacts, contactsAfter)
}

func TestSTARTWithoutARefusalRecordsKeywordProof(t *testing.T) {
	env := testhelper.Setup(t)
	sms := env.SMSSender(fixtures.IntegrationAcmeSmsID, fixtures.IntegrationAcmeSmsIngestKey)

	started := env.PostText(t, sms.HookURL, "SM3094", "+14155550198", "START")

	require.Equal(t, http.StatusOK, started.Code, started.Body.String())
	proof := env.QueuedOne(t, "sms.confirmed", map[string]any{"phone": "+14155550198", "provenance": "keyword"})
	assert.Equal(t, false, proof.Data["liftedRefusal"])
}

// A Provider may report a text as an opt-out it took itself, whatever it says, in one callback with delivery reports.
func TestAReplyTheProviderTookAsAnOptOutStopsTheNumberWhateverItSays(t *testing.T) {
	env := testhelper.Setup(t)
	sms := env.SMSSender(fixtures.IntegrationKrustySmsID, fixtures.IntegrationKrustySmsIngestKey)

	posted := env.PostSMSCallback(t, sms.HookURL, testhelper.SMSReply(&integrationv1.SMSEvents{
		Notices: []*integrationv1.DeliveryNotice{{EventId: "SM0300-delivered", MessageId: "SM-unknown", Status: integrationv1.DeliveryStatus_DELIVERY_STATUS_DELIVERED}},
		Updates: []*integrationv1.SMSUpdate{{EventId: "SM0300", MessageId: "SM0300", Destination: krustyNumber, Text: "please leave me alone", OptedOut: true}},
	}))

	require.Equal(t, http.StatusOK, posted.Code, posted.Body.String())
	stop := optOutOf(t, env, krustyNumber)
	assert.NotNil(t, stop)
	replies := env.QueuedMatching(t, systemevent.SmsReceived, nil)
	assert.Empty(t, replies, "an opt-out is no reply")
}

func TestACallbackTheAdapterDoesNotSupportIsAcknowledgedAndRecordsNothing(t *testing.T) {
	env := testhelper.Setup(t)
	sms := env.SMSSender(fixtures.IntegrationKrustySmsID, fixtures.IntegrationKrustySmsIngestKey)
	callback := testhelper.InboundText("SM0301", krustyNumber, "STOP")
	callback.Reply.Outcome = integrationv1.CallbackOutcome_CALLBACK_OUTCOME_UNSUPPORTED

	posted := env.PostSMSCallback(t, sms.HookURL, callback)

	require.Equal(t, http.StatusOK, posted.Code, posted.Body.String())
	stop := optOutOf(t, env, krustyNumber)
	assert.Nil(t, stop)
}
